// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

// Package lsp is a small language server: it shows the mistakes that
// kdeps validate finds in an editor, while a person types. It speaks the
// Language Server Protocol on a reader and a writer, and it knows nothing of
// kdeps files itself: the checks are those of the Validate function.
package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

// Problem is one mistake of a project. File is a path from the folder of the
// project, or a whole path. A problem with no file is about the project.
type Problem struct {
	File     string `json:"file,omitempty"`
	Line     int    `json:"line,omitempty"`   // from 1; 0 is not known
	Column   int    `json:"column,omitempty"` // from 1, in characters; 0 is not known
	Severity string `json:"severity"`         // "error" or "warning"
	Message  string `json:"message"`
}

// Server is one session with an editor.
type Server struct {
	// Validate returns the mistakes of the project in dir, as they are on disk.
	Validate func(ctx context.Context, dir string) ([]Problem, error)
	// Root returns the manifest of the project that file belongs to, or "".
	Root func(file string) string
	// Delay is the time without a change after which the project is checked.
	Delay time.Duration
	// Version is the version of kdeps, which the editor shows.
	Version string
	// Log gets one line for each thing that went wrong. It can be nil.
	Log io.Writer

	writeMu sync.Mutex
	out     io.Writer

	mu        sync.Mutex
	docs      map[string]string        // the text of each open file, by path
	pending   map[string]chan struct{} // closed to stop the check that waits or runs, by manifest
	published map[string][]string      // the files with marks, by manifest
	runMu     sync.Mutex               // one check at a time
	checks    sync.WaitGroup
}

// The error codes of JSON-RPC that the server answers with.
const (
	codeMethodNotFound = -32601
	codeInvalidRequest = -32600
)

type message struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  any              `json:"result,omitempty"`
	Error   *rpcError        `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type textDocument struct {
	TextDocument struct {
		URI  string `json:"uri"`
		Text string `json:"text"`
	} `json:"textDocument"`
	ContentChanges []struct {
		Text string `json:"text"`
	} `json:"contentChanges"`
}

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type diagnostic struct {
	Range struct {
		Start position `json:"start"`
		End   position `json:"end"`
	} `json:"range"`
	Severity int    `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

// Serve answers the editor until it sends exit, or until in ends. The error
// is nil when the editor sent shutdown first, as the protocol asks.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer s.checks.Wait()
	defer cancel()
	s.out = out
	s.docs = map[string]string{}
	s.pending = map[string]chan struct{}{}
	s.published = map[string][]string{}
	reader := bufio.NewReader(in)
	shutdown := false
	for {
		msg, err := readMessage(reader)
		if errors.Is(err, io.EOF) {
			return nil // the editor closed the pipe
		}
		if err != nil {
			return err
		}
		switch msg.Method {
		case "exit":
			if !shutdown {
				return errors.New("the editor sent exit before shutdown")
			}
			return nil
		case "shutdown":
			shutdown = true
			s.reply(msg, nil)
		default:
			s.handle(ctx, msg)
		}
	}
}

func (s *Server) handle(ctx context.Context, msg *message) {
	switch msg.Method {
	case "initialize":
		s.reply(msg, map[string]any{
			"capabilities": map[string]any{
				// 1 is the whole text with each change.
				"textDocumentSync": map[string]any{"openClose": true, "change": 1, "save": true},
			},
			"serverInfo": map[string]any{"name": "kdeps", "version": s.Version},
		})
	case "textDocument/didOpen", "textDocument/didChange", "textDocument/didSave", "textDocument/didClose":
		var doc textDocument
		if err := json.Unmarshal(msg.Params, &doc); err != nil {
			s.logf("%s: %v", msg.Method, err)
			return
		}
		s.changed(ctx, msg.Method, &doc)
	default:
		// A notification that the server does not know needs no answer.
		if msg.ID != nil && msg.Method != "" {
			s.write(&message{ID: msg.ID, Error: &rpcError{codeMethodNotFound, "kdeps does not have " + msg.Method}})
		}
		if msg.ID != nil && msg.Method == "" && msg.Result == nil && msg.Error == nil {
			s.write(&message{ID: msg.ID, Error: &rpcError{codeInvalidRequest, "the message has no method"}})
		}
	}
}

// changed keeps the text of an open file, and starts a check of its project.
func (s *Server) changed(ctx context.Context, method string, doc *textDocument) {
	path := PathOf(doc.TextDocument.URI)
	if path == "" {
		return // not a file on this computer
	}
	s.mu.Lock()
	switch method {
	case "textDocument/didOpen":
		s.docs[path] = doc.TextDocument.Text
	case "textDocument/didChange":
		if n := len(doc.ContentChanges); n > 0 {
			s.docs[path] = doc.ContentChanges[n-1].Text
		}
	case "textDocument/didClose":
		delete(s.docs, path)
	}
	s.mu.Unlock()
	manifest := s.Root(path)
	if manifest == "" {
		return
	}
	s.mu.Lock()
	if old := s.pending[manifest]; old != nil {
		close(old) // a newer text makes the result of the old check wrong
	}
	stopped := make(chan struct{})
	s.pending[manifest] = stopped
	s.mu.Unlock()
	s.checks.Go(func() {
		checkCtx, stop := context.WithCancel(ctx)
		defer stop()
		go func() {
			select {
			case <-stopped:
				stop()
			case <-checkCtx.Done():
			}
		}()
		select {
		case <-checkCtx.Done():
			return
		case <-time.After(s.Delay):
		}
		s.check(checkCtx, manifest)
	})
}

// check validates the project of manifest with the text of the open files,
// and sends the marks of each of its files.
func (s *Server) check(ctx context.Context, manifest string) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if ctx.Err() != nil {
		return
	}
	root := filepath.Dir(manifest)
	unsaved := s.unsaved(root)

	dir, cleanup, err := overlay(root, unsaved)
	if err != nil {
		s.logf("%s: %v", root, err)
		dir, cleanup = root, func() {} // the mistakes of the files as they were saved
	}
	defer cleanup()
	problems, err := s.Validate(ctx, dir)
	if ctx.Err() != nil {
		return // a newer check is on its way
	}
	if err != nil {
		s.logf("%s: %v", root, err)
		return // keep the marks: the check itself did not work
	}

	s.publishAll(manifest, s.marks(manifest, dir, problems))
}

// unsaved returns the text of each open file of root that is not as on the
// disk, by its path from root.
func (s *Server) unsaved(root string) map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	unsaved := map[string]string{}
	for path, text := range s.docs {
		rel, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		if onDisk, readErr := os.ReadFile(path); readErr != nil || string(onDisk) != text {
			unsaved[rel] = text
		}
	}
	return unsaved
}

// marks returns the marks of each file of the project. dir is the folder
// that was checked: a place in it is a place in the project.
func (s *Server) marks(manifest, dir string, problems []Problem) map[string][]diagnostic {
	root := filepath.Dir(manifest)
	marks := map[string][]diagnostic{}
	for _, p := range problems {
		file := manifest
		if p.File != "" {
			file = p.File
			if !filepath.IsAbs(file) {
				file = filepath.Join(dir, file)
			}
			if rel, relErr := filepath.Rel(dir, file); relErr == nil && filepath.IsLocal(rel) {
				file = filepath.Join(root, rel)
			}
		}
		p.Message = strings.ReplaceAll(p.Message, dir, root)
		marks[file] = append(marks[file], s.mark(file, p))
	}
	return marks
}

// publishAll sends the marks of each file, and no marks for a file that had
// some after the check before.
func (s *Server) publishAll(manifest string, marks map[string][]diagnostic) {
	s.mu.Lock()
	before := s.published[manifest]
	now := make([]string, 0, len(marks))
	for file := range marks {
		now = append(now, file)
	}
	slices.Sort(now)
	s.published[manifest] = now
	s.mu.Unlock()
	for _, file := range before {
		if _, still := marks[file]; !still {
			s.publish(file, []diagnostic{})
		}
	}
	for _, file := range now {
		s.publish(file, marks[file])
	}
}

// mark is the problem as the editor shows it: from its column to the end of
// the line, or the text of the line when the column is not known.
func (s *Server) mark(file string, p Problem) diagnostic {
	d := diagnostic{Severity: 1, Source: "kdeps", Message: p.Message}
	if p.Severity == "warning" {
		d.Severity = 2
	}
	s.mu.Lock()
	text, open := s.docs[file]
	s.mu.Unlock()
	if !open {
		data, _ := os.ReadFile(file)
		text = string(data)
	}
	lines := strings.Split(text, "\n")
	line := max(p.Line, 1) - 1
	if line >= len(lines) {
		line = max(len(lines)-1, 0)
	}
	row := []rune(strings.TrimRight(lines[line], "\r"))
	start := p.Column - 1
	if p.Column <= 0 || start >= len(row) {
		start = len(row) - len([]rune(strings.TrimLeft(string(row), " \t")))
	}
	end := len([]rune(strings.TrimRight(string(row), " \t")))
	if end <= start {
		end = len(row)
	}
	d.Range.Start = position{Line: line, Character: len(utf16.Encode(row[:start]))}
	d.Range.End = position{Line: line, Character: len(utf16.Encode(row[:end]))}
	return d
}

func (s *Server) publish(file string, marks []diagnostic) {
	s.write(&message{Method: "textDocument/publishDiagnostics", Params: mustJSON(map[string]any{
		"uri": URIOf(file), "diagnostics": marks,
	})})
}

func (s *Server) reply(to *message, result any) {
	if to.ID == nil {
		return
	}
	data := mustJSON(result)
	s.write(&message{ID: to.ID, Result: &data})
}

func (s *Server) write(msg *message) {
	msg.JSONRPC = "2.0"
	body := mustJSON(msg)
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := fmt.Fprintf(s.out, "Content-Length: %d\r\n\r\n%s", len(body), body); err != nil {
		s.logf("write: %v", err)
	}
}

func (s *Server) logf(format string, args ...any) {
	if s.Log != nil {
		fmt.Fprintf(s.Log, "kdeps lsp: "+format+"\n", args...)
	}
}

func mustJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil { // the values are maps, texts and numbers of this file
		return json.RawMessage("null")
	}
	return data
}

// maxMessage is the longest message that the server reads: a file of kdeps is
// far below it.
const maxMessage = 64 << 20

// readMessage reads one message: its header lines, an empty line, its body.
func readMessage(r *bufio.Reader) (*message, error) {
	length, err := readLength(r)
	if err != nil {
		return nil, err
	}
	body := make([]byte, length)
	if _, err = io.ReadFull(r, body); err != nil {
		return nil, err
	}
	msg := &message{}
	if err = json.Unmarshal(body, msg); err != nil {
		return nil, fmt.Errorf("the message is not JSON: %w", err)
	}
	return msg, nil
}

// readLength reads the header lines of a message, and returns the length of
// its body.
func readLength(r *bufio.Reader) (int, error) {
	length := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && (line != "" || length >= 0) {
				return 0, io.ErrUnexpectedEOF
			}
			return 0, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" && length >= 0 {
			return length, nil
		}
		name, value, _ := strings.Cut(line, ":")
		if !strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
			continue // another header, or an empty line between messages
		}
		length, err = strconv.Atoi(strings.TrimSpace(value))
		if err != nil || length < 0 || length > maxMessage {
			return 0, fmt.Errorf("Content-Length %q is not a length", strings.TrimSpace(value))
		}
	}
}

// PathOf is the path of a file: address, or "" for another kind of address.
func PathOf(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	return pathOf(u, runtime.GOOS == "windows")
}

func pathOf(u *url.URL, windows bool) string {
	path := u.Path
	if !windows {
		return filepath.Clean(path)
	}
	if u.Host != "" { // file://server/share/file
		return `\\` + u.Host + strings.ReplaceAll(path, "/", `\`)
	}
	// file:///c:/folder is /c:/folder here.
	if len(path) >= 3 && path[0] == '/' && path[2] == ':' {
		path = strings.ToUpper(path[1:2]) + path[2:]
	}
	return strings.ReplaceAll(path, "/", `\`)
}

// URIOf is the file: address of a path.
func URIOf(path string) string {
	return uriOf(path, runtime.GOOS == "windows")
}

func uriOf(path string, windows bool) string {
	if windows {
		path = strings.ReplaceAll(path, `\`, "/")
		if strings.HasPrefix(path, "//") { // \\server\share
			host, rest, _ := strings.Cut(path[2:], "/")
			return (&url.URL{Scheme: "file", Host: host, Path: "/" + rest}).String()
		}
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}
