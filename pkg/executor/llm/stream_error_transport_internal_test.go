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

package llm

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/tmc/langchaingo/llms"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// respond returns a transport whose responses have the content type and body.
func respond(contentType string, body io.Reader) http.RoundTripper {
	return withStreamErrors(roundTripFunc(func(*http.Request) (*http.Response, error) {
		h := http.Header{}
		h.Set("Content-Type", contentType)
		return &http.Response{StatusCode: http.StatusOK, Header: h, Body: io.NopCloser(body)}, nil
	}))
}

func readAll(t *testing.T, rt http.RoundTripper) (string, error) {
	t.Helper()
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://x/v1/chat/completions", nil)
	resp, err := rt.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

func TestStreamErrorTransport_PassesNormalStream(t *testing.T) {
	stream := ": keep-alive\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"an \\\"error\\\" word\"}}]}\n\ndata: [DONE]\n\n"
	got, err := readAll(t, respond("text/event-stream; charset=utf-8", strings.NewReader(stream)))
	if err != nil || got != stream {
		t.Fatalf("got %q, %v; want the stream unchanged", got, err)
	}
}

func TestStreamErrorTransport_ErrorLineSplitAcrossReads(t *testing.T) {
	stream := "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\n" +
		`data: {"error":{"code":503,"message":"Provider returned error","metadata":{"raw":"busy"}}}` + "\n\n" +
		"data: [DONE]\n\n"
	// One byte per read: the error line arrives in many pieces.
	got, err := readAll(t, respond("text/event-stream", iotest.OneByteReader(strings.NewReader(stream))))
	if !errors.Is(err, ErrProviderStream) {
		t.Fatalf("err = %v, want ErrProviderStream", err)
	}
	if want := "model provider error (code 503): Provider returned error: busy"; err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
	if !strings.Contains(got, `"content":"hi"`) || strings.Contains(got, "[DONE]") {
		t.Errorf("text before the error must pass and nothing after it: %q", got)
	}
}

func TestStreamErrorTransport_ErrorLineAtEOFWithoutNewline(t *testing.T) {
	_, err := readAll(t, respond("text/event-stream", strings.NewReader(`data:{"error":{"message":"gone"}}`)))
	if err == nil || err.Error() != "model provider error: gone" {
		t.Fatalf("err = %v", err)
	}
}

func TestStreamErrorTransport_NonStreamBodiesUntouched(t *testing.T) {
	body := `{"error":{"code":503,"message":"x"}}`
	for _, ct := range []string{"application/json", "", "not a/type;;"} {
		got, err := readAll(t, respond(ct, strings.NewReader("data: "+body)))
		if err != nil || got != "data: "+body {
			t.Errorf("content type %q: got %q, %v; want the body unchanged", ct, got, err)
		}
	}
}

func TestStreamErrorTransport_BaseErrorAndNilBase(t *testing.T) {
	boom := errors.New("dial failed")
	rt := withStreamErrors(roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, boom }))
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://x", nil)
	if _, err := rt.RoundTrip(req); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want the base error", err)
	}
	if tr, ok := withStreamErrors(nil).(*streamErrorTransport); !ok || tr.base != http.DefaultTransport {
		t.Fatalf("nil base must use http.DefaultTransport")
	}
}

func TestStreamErrorBody_ReadErrorAndClose(t *testing.T) {
	readErr := errors.New("connection reset")
	src := io.NopCloser(io.MultiReader(strings.NewReader("data: {}\n"), iotest.ErrReader(readErr)))
	b := &streamErrorBody{src: src, r: bufio.NewReader(src)}
	got, err := io.ReadAll(b)
	if string(got) != "data: {}\n" || !errors.Is(err, readErr) {
		t.Fatalf("got %q, %v", got, err)
	}
	if closeErr := b.Close(); closeErr != nil {
		t.Fatalf("Close: %v", closeErr)
	}
}

func TestStreamLineError(t *testing.T) {
	cases := []struct {
		line string
		want string // "" = no error
	}{
		{
			`data: {"error":{"code":429,"message":"Rate limit exceeded"}}`,
			"model provider error (code 429): Rate limit exceeded",
		},
		{`data: {"error":{"code":"server_error","message":"boom"}}`, "model provider error (code server_error): boom"},
		{`data: {"error":{"code":null,"type":"overloaded_error"}}`, "model provider error: overloaded_error"},
		{`data: {"error":{"code":502}}`, "model provider error (code 502): no message"},
		{
			`data: {"error":{"message":"m","metadata":{"raw":"m","provider_name":"P"}}}`,
			"model provider error (provider P): m",
		},
		{`data: {"error":null,"choices":[]}`, ""},
		{`data: {"choices":[{"delta":{"content":"\"error\""}}]}`, ""},
		{`data: {"error":"a string"}`, ""},
		{`data: [DONE]`, ""},
		{`data:`, ""},
		{`: comment with "error"`, ""},
		{`event: error`, ""},
	}
	for _, c := range cases {
		err := streamLineError([]byte(c.line))
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: unexpected error %v", c.line, err)
		case c.want != "" && (err == nil || err.Error() != c.want):
			t.Errorf("%s: err = %v, want %q", c.line, err, c.want)
		}
	}
}

// A backend with its own transport (DeepSeek's reasoning echo) still gets the
// stream error transport in the same client chain.
func TestBuildOpenAICompatLLM_ChainKeepsStreamErrors(t *testing.T) {
	t.Setenv(providerAPIKeyEnvVar("deepseek"), "k")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"error":{"code":503,"message":"busy"}}`+"\n\n")
	}))
	defer srv.Close()

	model, err := buildOpenAICompatLLM(&domain.ChatConfig{Model: "deepseek-chat", BaseURL: srv.URL}, "deepseek")
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	_, err = model.GenerateContent(t.Context(),
		[]llms.MessageContent{llms.TextParts(llms.ChatMessageTypeHuman, "hi")},
		llms.WithStreamingFunc(func(context.Context, []byte) error { return nil }))
	if !errors.Is(err, ErrProviderStream) {
		t.Fatalf("err = %v, want ErrProviderStream", err)
	}
}

func TestOverrideLLM_CarriesStreamErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"error":{"code":503,"message":"busy"}}`+"\n\n")
	}))
	defer srv.Close()

	model, err := overrideLLM(&domain.ChatConfig{Model: "m"}, srv.URL)
	if err != nil {
		t.Fatalf("overrideLLM: %v", err)
	}
	_, err = model.GenerateContent(t.Context(),
		[]llms.MessageContent{llms.TextParts(llms.ChatMessageTypeHuman, "hi")},
		llms.WithStreamingFunc(func(context.Context, []byte) error { return nil }))
	if !errors.Is(err, ErrProviderStream) {
		t.Fatalf("err = %v, want ErrProviderStream", err)
	}
}
