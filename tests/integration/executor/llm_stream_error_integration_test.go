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

package executor_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
)

// openRouterBusy is the line OpenRouter streams after HTTP 200 when the
// upstream host of a model is busy.
const openRouterBusy = `data: {"error":{"code":503,"message":"Provider returned error",` +
	`"metadata":{"raw":"upstream is temporarily rate-limited","provider_name":"Venice"}}}`

// streamServer answers every chat request with HTTP 200, an SSE content type
// and the given lines, each followed by a blank line.
func streamServer(t *testing.T, lines ...string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, l := range lines {
			fmt.Fprint(w, l+"\n\n")
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func streamChat(t *testing.T, url string) (string, error) {
	t.Helper()
	// The local file backend is OpenAI-compatible and needs no key.
	cfg := &domain.ChatConfig{Model: "tinyllama1.1", Backend: llm.BackendFile, BaseURL: url, Prompt: "hi"}
	var out bytes.Buffer
	content, _, err := llm.NewAdapter(t.Context(), url).StreamChat(t.Context(), cfg, &out)
	return content, err
}

// TestStreamChat_ProviderErrorInStreamFails: an error data line after HTTP 200
// fails the call with the provider's code and messages. Without the stream
// error transport, langchaingo drops the line and the call returns an empty
// answer and no error.
func TestStreamChat_ProviderErrorInStreamFails(t *testing.T) {
	t.Parallel()
	srv := streamServer(t, ": OPENROUTER PROCESSING", openRouterBusy)

	content, err := streamChat(t, srv.URL)
	if err == nil {
		t.Fatalf("StreamChat returned no error, content %q: the provider error was dropped", content)
	}
	if !errors.Is(err, llm.ErrProviderStream) {
		t.Errorf("error does not wrap ErrProviderStream: %v", err)
	}
	for _, want := range []string{"code 503", "provider Venice", "Provider returned error", "upstream is temporarily rate-limited"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
	if !llm.IsTransientError(err) {
		t.Errorf("a 503 in the stream must be retryable: %v", err)
	}
}

// TestStreamChat_ProviderErrorAfterText: an error line after some answer text
// fails the call. The partial text is not returned as a complete answer.
func TestStreamChat_ProviderErrorAfterText(t *testing.T) {
	t.Parallel()
	srv := streamServer(t,
		`data: {"choices":[{"index":0,"delta":{"content":"Half an ans"}}]}`,
		`data: {"error":{"code":429,"message":"Rate limit exceeded"}}`,
	)

	content, err := streamChat(t, srv.URL)
	if err == nil {
		t.Fatalf("StreamChat returned no error, content %q", content)
	}
	if !strings.Contains(err.Error(), "code 429") || !strings.Contains(err.Error(), "Rate limit exceeded") {
		t.Errorf("error %q does not name the 429 and its message", err)
	}
}

// TestStreamChat_NormalStreamUnchanged: a stream with no error line still
// answers through the transport.
func TestStreamChat_NormalStreamUnchanged(t *testing.T) {
	t.Parallel()
	srv := streamServer(t,
		": keep-alive",
		`data: {"choices":[{"index":0,"delta":{"content":"the error field is fine"}}]}`,
		`data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
		"data: [DONE]",
	)

	content, err := streamChat(t, srv.URL)
	if err != nil {
		t.Fatalf("StreamChat: %v", err)
	}
	if strings.TrimSpace(content) != "the error field is fine" {
		t.Errorf("content = %q", content)
	}
}

// TestStreamChat_OverlappingStreams: streams that run at the same time do not
// share state. The failed one returns its error; the others answer.
func TestStreamChat_OverlappingStreams(t *testing.T) {
	t.Parallel()
	bad := streamServer(t, openRouterBusy)
	good := streamServer(t,
		`data: {"choices":[{"index":0,"delta":{"content":"ok"}}]}`,
		`data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
		"data: [DONE]",
	)

	const n = 8
	errs := make([]error, n)
	contents := make([]string, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			url := good.URL
			if i == 0 {
				url = bad.URL
			}
			contents[i], errs[i] = streamChat(t, url)
		})
	}
	wg.Wait()

	if !errors.Is(errs[0], llm.ErrProviderStream) {
		t.Errorf("failed stream: want ErrProviderStream, got %v (content %q)", errs[0], contents[0])
	}
	for i := 1; i < n; i++ {
		if errs[i] != nil || strings.TrimSpace(contents[i]) != "ok" {
			t.Errorf("stream %d: content %q, err %v", i, contents[i], errs[i])
		}
	}
}
