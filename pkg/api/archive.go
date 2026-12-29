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

package api

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/bundle"
)

const (
	toolArchiveRead  = "archive_read"
	toolArchiveWrite = "archive_write"

	argExtractTo = "extract_to"

	// archiveMaxBytes is the size of all files of one archive together.
	archiveMaxBytes = 1 << 30
	newFilePerm     = 0o644
)

// archiveEntries is the files of an archive, or the attachments of a saved
// email. The attachments of each email of a mailbox are in a folder with the
// number of the email.
func archiveEntries(name string, data []byte) ([]bundle.File, []bundle.Skipped, error) {
	if bundle.MailKind(name, data) == "" {
		return bundle.Files(name, data, bundle.Limits{MaxBytes: archiveMaxBytes})
	}
	messages, err := bundle.Messages(name, data, bundle.Limits{})
	if err != nil {
		return nil, nil, err
	}
	var files []bundle.File
	for i, msg := range messages {
		for _, file := range msg.Attachments {
			if len(messages) > 1 {
				file.Name = path.Join(strconv.Itoa(i+1), file.Name)
			}
			files = append(files, file)
		}
	}
	return files, nil, nil
}

// wantedEntry reports a file that one of the patterns names: with its
// folders, or by its name alone.
func wantedEntry(name string, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, pattern := range patterns {
		pattern = strings.TrimPrefix(filepath.ToSlash(pattern), "./")
		for _, candidate := range []string{name, path.Base(name)} {
			if matched, err := path.Match(pattern, candidate); err == nil && matched {
				return true
			}
		}
		if strings.HasPrefix(name, strings.TrimSuffix(pattern, "/")+"/") {
			return true // a folder
		}
	}
	return false
}

// diskName is the name of a file of an archive as a name on any disk:
// Windows refuses some characters that a subject of an email can have.
func diskName(name string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"|?*`, r) || r < ' ' {
			return '_'
		}
		return r
	}, name)
}

// ArchiveRead lists the files of a zip or tar archive, or the attachments of
// a saved email, and unpacks them when the call names a folder.
func ArchiveRead(ctx context.Context, args map[string]any) (string, error) {
	source, err := documentPath(ctx, toolArchiveRead, args)
	if err != nil {
		return "", err
	}
	files, skipped, err := openArchiveFile(source)
	if err != nil {
		return "", fmt.Errorf("%s: %s: %w", toolArchiveRead, source, err)
	}
	patterns, err := textListArg(args, "files")
	if err != nil {
		return "", fmt.Errorf("%s: %w", toolArchiveRead, err)
	}
	folder := stringArg(args, argExtractTo)
	if folder != "" {
		if folder, err = documentPath(ctx, toolArchiveRead, map[string]any{argFilePath: folder}); err != nil {
			return "", err
		}
	}
	listed := make([]map[string]any, 0, len(files))
	var paths []string
	for _, file := range files {
		if !wantedEntry(file.Name, patterns) {
			continue
		}
		listed = append(listed, map[string]any{"name": file.Name, "size": len(file.Data)})
		if folder == "" {
			continue
		}
		target, writeErr := unpack(folder, file)
		if writeErr != nil {
			return "", fmt.Errorf("%s: %s: %w", toolArchiveRead, file.Name, writeErr)
		}
		paths = append(paths, target)
	}
	if len(listed) == 0 && len(patterns) > 0 {
		return "", fmt.Errorf("%s: no file of %s matches %s. It has %d files",
			toolArchiveRead, source, strings.Join(patterns, ", "), len(files))
	}
	out := map[string]any{"files": listed, "count": len(listed)}
	if folder != "" {
		out[argExtractTo], out["paths"] = folder, paths
	}
	if len(skipped) > 0 {
		out["notRead"] = skipped
	}
	return marshalIndent(out)
}

// openArchiveFile reads the files of the archive or saved email at source.
func openArchiveFile(source string) ([]bundle.File, []bundle.Skipped, error) {
	if info, statErr := os.Stat(source); statErr == nil && info.Size() > archiveMaxBytes {
		return nil, nil, errors.New("it is larger than 1 GiB")
	}
	data, err := os.ReadFile(source)
	if err != nil {
		return nil, nil, bareError(err)
	}
	files, skipped, err := archiveEntries(filepath.Base(source), data)
	if errors.Is(err, bundle.ErrTooLarge) {
		err = fmt.Errorf("%w: more than 1 GiB", err)
	}
	return files, skipped, err
}

// unpack writes one file of an archive in folder and gives its path. A name
// cannot lead out of the folder.
func unpack(folder string, file bundle.File) (string, error) {
	name := diskName(file.Name)
	if strings.Contains(name, "..") {
		return "", errors.New(`its name has ".." in it`)
	}
	target := filepath.Join(folder, filepath.FromSlash(name))
	if !strings.HasPrefix(target, filepath.Clean(folder)+string(filepath.Separator)) {
		return "", errors.New("its name leads out of the folder")
	}
	if err := os.MkdirAll(filepath.Dir(target), newFolderPerm); err != nil {
		return "", bareError(err)
	}
	if info, err := os.Lstat(target); err == nil && info.Mode()&fs.ModeSymlink != 0 {
		return "", errors.New("a link with this name is in the folder")
	}
	if err := os.WriteFile(target, file.Data, newFilePerm); err != nil {
		return "", bareError(err)
	}
	return target, nil
}

// textListArg is a list of texts. A model and a text template can give it as
// JSON text, and one text is a list of one.
func textListArg(args map[string]any, name string) ([]string, error) {
	text, isText := args[name].(string)
	if isText && !strings.HasPrefix(strings.TrimSpace(text), "[") {
		if strings.TrimSpace(text) == "" {
			return nil, nil
		}
		return []string{text}, nil
	}
	value, err := jsonArg(args, name)
	if err != nil {
		return nil, err
	}
	return stringListArg(map[string]any{name: value}, name), nil
}

// archiveSource is one file or folder for archive_write, and its name in the
// archive.
type archiveSource struct{ file, name string }

func archiveSources(args map[string]any) ([]archiveSource, error) {
	given := args[argSources]
	if text, isText := given.(string); isText && !strings.HasPrefix(strings.TrimSpace(text), "[") {
		given = []any{text}
	} else if isText {
		var err error
		if given, err = jsonArg(args, argSources); err != nil {
			return nil, err
		}
	}
	list, isList := given.([]any)
	if !isList {
		list = []any{given}
	}
	var out []archiveSource
	for _, item := range list {
		var one archiveSource
		switch v := item.(type) {
		case string:
			one.file = v
		case map[string]any:
			one.file, one.name = stringArg(v, argFile), stringArg(v, "name")
		}
		if strings.TrimSpace(one.file) == "" {
			return nil, fmt.Errorf(`%s is a list of files and folders, such as %s`,
				argSources, `["report.pdf", "data", {"file": "out/a.csv", "name": "orders.csv"}]`)
		}
		out = append(out, one)
	}
	return out, nil
}

// archiveWriteFiles are the files that a call names, for the check of the
// workspace boundary.
func archiveWriteFiles(args map[string]any) []string {
	out := namedFiles(args, argFilePath)
	sources, _ := archiveSources(args) // the call itself reports the error
	for _, one := range sources {
		out = append(out, one.file)
	}
	return out
}

// packed is the files for a new archive, in their order.
type packed struct {
	target string // the archive itself, which is not put in itself
	files  []bundle.File
	seen   map[string]string
	size   int64
	notes  []string
}

func (p *packed) add(name, from string) error {
	if same, _ := filepath.Abs(from); same == p.target {
		return nil
	}
	name = strings.TrimPrefix(path.Clean("/"+filepath.ToSlash(name)), "/")
	if other, taken := p.seen[name]; taken {
		return fmt.Errorf("%s and %s would both be %s in the archive: give one of them a name", other, from, name)
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return fmt.Errorf("%s: %w", from, bareError(err))
	}
	if p.size += int64(len(data)); p.size > archiveMaxBytes {
		return errors.New("the files are together larger than 1 GiB")
	}
	p.seen[name] = from
	p.files = append(p.files, bundle.File{Name: name, Data: data})
	return nil
}

// addFolder adds the files of a folder, with the name of the folder in front.
// A link is left out: it can point outside the folder.
func (p *packed) addFolder(name, folder string) error {
	return filepath.WalkDir(folder, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("%s: %w", file, bareError(err))
		}
		if entry.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(folder, file)
		if !entry.Type().IsRegular() {
			link := path.Join(name, filepath.ToSlash(rel))
			p.notes = append(p.notes, link+" is a link or a special file, and is left out")
			return nil
		}
		return p.add(path.Join(name, filepath.ToSlash(rel)), file)
	})
}

// ArchiveWrite makes a zip or tar.gz archive of files and folders.
func ArchiveWrite(ctx context.Context, args map[string]any) (string, error) {
	target, err := documentPath(ctx, toolArchiveWrite, args)
	if err != nil {
		return "", err
	}
	write := archiveWriter(target)
	if write == nil {
		return "", fmt.Errorf("%s: %s: the name of an archive ends with .zip, .tar.gz, .tgz or .tar",
			toolArchiveWrite, target)
	}
	sources, err := archiveSources(args)
	if err != nil {
		return "", fmt.Errorf("%s: %w", toolArchiveWrite, err)
	}
	abs, _ := filepath.Abs(target)
	pack := &packed{target: abs, seen: map[string]string{}}
	for _, one := range sources {
		from, pathErr := documentPath(ctx, toolArchiveWrite, map[string]any{argFilePath: one.file})
		if pathErr != nil {
			return "", pathErr
		}
		info, statErr := os.Stat(from)
		if statErr != nil {
			return "", fmt.Errorf("%s: %s: %w", toolArchiveWrite, from, bareError(statErr))
		}
		name := one.name
		if name == "" {
			name = filepath.Base(from)
		}
		if info.IsDir() {
			err = pack.addFolder(name, from)
		} else {
			err = pack.add(name, from)
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", toolArchiveWrite, err)
		}
	}
	if len(pack.files) == 0 {
		return "", fmt.Errorf("%s: there is no file in %s", toolArchiveWrite, argSources)
	}
	data, err := write(pack.files)
	if err != nil {
		return "", fmt.Errorf("%s: %w", toolArchiveWrite, err)
	}
	if err = changeDocument(target, func([]byte) ([]byte, error) { return data, nil }); err != nil {
		return "", fmt.Errorf("%s: %s: %w", toolArchiveWrite, target, err)
	}
	out := map[string]any{argFilePath: target, "files": len(pack.files), "bytes": len(data)}
	if len(pack.notes) > 0 {
		out["notes"] = pack.notes
	}
	return marshalIndent(out)
}

// archiveWriter is the function that writes the kind of archive that the
// name of the file asks for, or nil.
func archiveWriter(target string) func([]bundle.File) ([]byte, error) {
	lower := strings.ToLower(target)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return zipArchive
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return func(files []bundle.File) ([]byte, error) { return tarArchive(files, true) }
	case strings.HasSuffix(lower, ".tar"):
		return func(files []bundle.File) ([]byte, error) { return tarArchive(files, false) }
	}
	return nil
}

func zipArchive(files []bundle.File) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, file := range files {
		entry, err := w.CreateHeader(&zip.FileHeader{Name: file.Name, Method: zip.Deflate, Modified: time.Now()})
		if err != nil {
			return nil, err
		}
		if _, err = entry.Write(file.Data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func tarArchive(files []bundle.File, small bool) ([]byte, error) {
	var buf bytes.Buffer
	var out io.Writer = &buf
	var zw *gzip.Writer
	if small {
		zw = gzip.NewWriter(&buf)
		out = zw
	}
	w := tar.NewWriter(out)
	for _, file := range files {
		header := &tar.Header{Name: file.Name, Mode: newFilePerm, Size: int64(len(file.Data)), ModTime: time.Now()}
		if err := w.WriteHeader(header); err != nil {
			return nil, err
		}
		if _, err := w.Write(file.Data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	if zw != nil {
		if err := zw.Close(); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}
