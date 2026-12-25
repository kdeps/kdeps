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

package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

// Provider errors inside an SSE stream.
//
// An OpenAI-compatible host can accept a streaming request with HTTP 200 and
// then report a failure as a data line: OpenRouter sends
// `data: {"error":{"code":503,"message":"Provider returned error",...}}` when
// the upstream model host is busy. langchaingo v0.1.15 decodes that line into
// StreamedChatResponsePayload, whose Error field is `json:"-"`, so the error
// is dropped: the call returns an empty answer and no error, and the caller
// reports the model's turn as empty or "reasoning only".
//
// This transport reads the response body line by line and turns such a line
// into a read error. langchaingo returns a body read error from the call
// ("error reading streaming response: ..."), so the chat fails with the
// provider's code and message instead of an empty success.

// ErrProviderStream marks a provider error that arrived inside a stream.
var ErrProviderStream = errors.New("model provider error")

// streamErrorTransport wraps the body of every SSE response so that an error
// data line becomes a read error.
type streamErrorTransport struct {
	base http.RoundTripper
}

// withStreamErrors returns base (http.DefaultTransport when nil) wrapped so
// that a provider error inside an SSE stream fails the read.
func withStreamErrors(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &streamErrorTransport{base: base}
}

func (t *streamErrorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		noteCause(req.Context(), err)
	}
	if err != nil || resp == nil || resp.Body == nil {
		return resp, err
	}
	switch mediaType(resp.Header.Get("Content-Type")) {
	case "text/event-stream":
		resp.Body = &streamErrorBody{src: resp.Body, r: bufio.NewReader(resp.Body)}
	case "application/json":
		if resp.StatusCode == http.StatusOK {
			return errorBodyAsStatus(resp)
		}
	}
	return resp, nil
}

func mediaType(contentType string) string {
	mt, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	return mt
}

// errorBodyAsStatus handles a non-streamed answer of HTTP 200 whose body is
// only an error object, as OpenRouter sends when the upstream host fails.
// langchaingo finds no choices in it and reports "empty response", which
// drops the provider's code and message. The response gets the error's code
// as its status (502 when the code is not an HTTP error status) and a body
// with the message, so langchaingo reports "API returned unexpected status
// code: 503: ..." like any other failed call. Other bodies pass unchanged.
func errorBodyAsStatus(resp *http.Response) (*http.Response, error) {
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		// langchaingo reports the short body as a decode error.
		return resp, nil //nolint:nilerr // the caller reads the partial body
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' || !bytes.Contains(trimmed, []byte(`"error"`)) {
		return resp, nil
	}
	var probe struct {
		Choices json.RawMessage `json:"choices"`
	}
	var payload streamErrorPayload
	if !decodes(trimmed, &payload) || payload.Error == nil || !decodes(trimmed, &probe) || len(probe.Choices) > 0 {
		return resp, nil
	}
	me := payload.modelError()
	status := me.Status
	if status < http.StatusBadRequest || status > 599 {
		status = http.StatusBadGateway
	}
	out, _ := json.Marshal(map[string]any{"error": map[string]any{"message": me.Message}})
	resp.StatusCode = status
	resp.Status = fmt.Sprintf("%d %s", status, http.StatusText(status))
	resp.Body = io.NopCloser(bytes.NewReader(out))
	resp.ContentLength = int64(len(out))
	resp.Header.Del("Content-Length")
	return resp, nil
}

// streamErrorBody passes SSE lines through unchanged until one carries an
// error object; from then on every read returns that error.
type streamErrorBody struct {
	src     io.ReadCloser
	r       *bufio.Reader
	pending []byte
	err     error
}

func (b *streamErrorBody) Read(p []byte) (int, error) {
	for len(b.pending) == 0 {
		if b.err != nil {
			return 0, b.err
		}
		// Whole lines, so an error line split across two network reads is
		// still seen as one line.
		line, err := b.r.ReadBytes('\n')
		if perr := streamLineError(line); perr != nil {
			b.err = perr
			return 0, perr
		}
		b.pending = line
		if err != nil {
			b.err = err
		}
	}
	n := copy(p, b.pending)
	b.pending = b.pending[n:]
	return n, nil
}

func (b *streamErrorBody) Close() error { return b.src.Close() }

// streamErrorPayload is the error object some hosts send as a data line.
type streamErrorPayload struct {
	Error *struct {
		Code     json.RawMessage `json:"code"`
		Message  string          `json:"message"`
		Type     string          `json:"type"`
		Metadata struct {
			Raw          string `json:"raw"`
			ProviderName string `json:"provider_name"`
		} `json:"metadata"`
	} `json:"error"`
}

// streamLineError returns the provider error a `data:` line carries, or nil.
func streamLineError(line []byte) error {
	data, ok := bytes.CutPrefix(bytes.TrimSpace(line), []byte("data:"))
	if !ok {
		return nil
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 || data[0] != '{' || !bytes.Contains(data, []byte(`"error"`)) {
		return nil
	}
	var payload streamErrorPayload
	// A line that is not an error object is answer data: langchaingo parses it.
	if !decodes(data, &payload) || payload.Error == nil {
		return nil
	}
	return payload.modelError()
}

// modelError describes the error object: its code, the host that sent it and
// the messages, wrapped in ErrProviderStream.
func (payload *streamErrorPayload) modelError() *ModelError {
	e := payload.Error
	var parts []string
	status := 0
	if code := strings.Trim(string(e.Code), `"`); code != "" && code != "null" {
		parts = append(parts, "code "+code)
		status, _ = strconv.Atoi(code)
	}
	if e.Metadata.ProviderName != "" {
		parts = append(parts, "provider "+e.Metadata.ProviderName)
	}
	msg := e.Message
	if msg == "" {
		msg = e.Type
	}
	if msg == "" {
		msg = "no message"
	}
	if e.Metadata.Raw != "" && e.Metadata.Raw != msg {
		msg += ": " + e.Metadata.Raw
	}
	err := fmt.Errorf("%w: %s", ErrProviderStream, msg)
	if len(parts) > 0 {
		err = fmt.Errorf("%w (%s): %s", ErrProviderStream, strings.Join(parts, ", "), msg)
	}
	if e.Metadata.ProviderName != "" {
		msg = "provider " + e.Metadata.ProviderName + ": " + msg
	}
	return &ModelError{Status: status, Message: msg, Err: err}
}

// decodes reports whether data is JSON that fits v.
func decodes(data []byte, v any) bool { return json.Unmarshal(data, v) == nil }
