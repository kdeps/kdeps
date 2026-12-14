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
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
)

// openRouterBusy is the data line OpenRouter streams after HTTP 200 when the
// model host is busy.
const openRouterBusy = `data: {"error":{"message":"Provider returned error","code":503,` +
	`"metadata":{"raw":"{\"error\":{\"code\":503,\"message\":\"This model is currently ` +
	`experiencing high demand.\"}}"}},"choices":[{"index":0,"delta":{},"finish_reason":"error"}]}`

// A provider that fails after HTTP 200 sends the error inside the stream. The
// call returns that error. Before, it returned an empty answer with no error,
// and the agent loop said the model's response was reasoning only.
func TestStreamChat_ErrorInsideTheStream(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": OPENROUTER PROCESSING\n\n")
		fmt.Fprint(w, openRouterBusy+"\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	cfg := &domain.ChatConfig{Model: "m", Backend: llm.BackendFile, BaseURL: srv.URL, Prompt: "hi"}
	var out bytes.Buffer
	content, _, err := llm.NewAdapter(t.Context(), srv.URL).StreamChat(t.Context(), cfg, &out)
	if err == nil {
		t.Fatalf("StreamChat returned no error, content %q", content)
	}
	for _, want := range []string{"503", "Provider returned error", "high demand"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
}

// A stream with no error object still gives its answer, also when the text
// has the word "error" in it.
func TestStreamChat_TextWithTheWordError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":%q}}]}\n\n", `no "error" here`)
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	cfg := &domain.ChatConfig{Model: "m", Backend: llm.BackendFile, BaseURL: srv.URL, Prompt: "hi"}
	var out bytes.Buffer
	content, _, err := llm.NewAdapter(t.Context(), srv.URL).StreamChat(t.Context(), cfg, &out)
	if err != nil {
		t.Fatalf("StreamChat: %v", err)
	}
	if strings.TrimSpace(content) != `no "error" here` {
		t.Errorf("content = %q", content)
	}
}

// An error after some text: the call returns the error. The partial text is
// not an answer.
func TestStreamChat_ErrorAfterSomeText(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":\"Hel\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"error\":{\"code\":429,\"message\":\"rate limited\"}}\n\n")
	}))
	defer srv.Close()

	cfg := &domain.ChatConfig{Model: "m", Backend: llm.BackendFile, BaseURL: srv.URL, Prompt: "hi"}
	var out bytes.Buffer
	_, _, err := llm.NewAdapter(t.Context(), srv.URL).StreamChat(t.Context(), cfg, &out)
	if err == nil || !strings.Contains(err.Error(), "429") || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("StreamChat error = %v, want the 429", err)
	}
}
