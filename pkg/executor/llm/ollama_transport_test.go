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

package llm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/overflow"
)

// fakeOllama answers each request with the next reply, and records the paths
// and bodies.
type fakeOllama struct {
	*httptest.Server
	paths  []string
	bodies []map[string]any
}

type ollamaReply struct {
	status int
	body   string
}

func newFakeOllama(t *testing.T, replies ...ollamaReply) *fakeOllama {
	t.Helper()
	f := &fakeOllama{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.paths, f.bodies = append(f.paths, r.URL.Path), append(f.bodies, body)
		reply := replies[min(len(f.paths), len(replies))-1]
		w.WriteHeader(reply.status)
		_, _ = io.WriteString(w, reply.body)
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *fakeOllama) ask(t *testing.T, cfg domain.ChatConfig, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, f.URL+openAIChatPath, strings.NewReader(body))
	require.NoError(t, err)
	resp, err := (&ollamaTransport{base: http.DefaultTransport, cfg: &cfg}).RoundTrip(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(out)
}

const ollamaOK = `{"model":"m","message":{"role":"assistant","content":"hi"},"done":true,"done_reason":"stop",` +
	`"prompt_eval_count":3,"eval_count":2}`

func TestOllamaTransport_Request(t *testing.T) {
	withNoAskedContext(t)
	f := newFakeOllama(t, ollamaReply{200, ollamaOK})
	status, out := f.ask(t, domain.ChatConfig{ContextLength: 16384, OllamaKeepAlive: "-1", OllamaThink: true}, `{
		"model":"m","max_completion_tokens":9,"temperature":0.5,"top_k":4,"repetition_penalty":1.1,"stop":["END"],
		"tools":[{"type":"function","function":{"name":"f"}}],
		"response_format":{"type":"json_schema","json_schema":{"schema":{"type":"object"}}},
		"messages":[
			{"role":"user","content":[{"type":"text","text":"look"},
				{"type":"image_url","image_url":{"url":"data:image/png;base64,AAAA"}}]},
			{"role":"assistant","content":null,"tool_calls":[{"id":"c1","function":{"name":"f","arguments":"{\"a\":1}"}}]},
			{"role":"tool","tool_call_id":"c1","content":"result"}]}`)
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"object":"chat.completion","model":"m",
		"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5},
		"choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"hi"}}]}`, out)

	require.Equal(t, []string{ollamaChatPath}, f.paths)
	got, err := json.Marshal(f.bodies[0])
	require.NoError(t, err)
	assert.JSONEq(t, `{"model":"m","stream":false,"truncate":false,"shift":false,"think":true,"keep_alive":-1,
		"format":{"type":"object"},"tools":[{"type":"function","function":{"name":"f"}}],
		"options":{"num_ctx":16384,"num_predict":9,"temperature":0.5,"top_k":4,"repeat_penalty":1.1,"stop":["END"]},
		"messages":[
			{"role":"user","content":"look","images":["AAAA"]},
			{"role":"assistant","content":"",
				"tool_calls":[{"id":"c1","function":{"index":0,"name":"f","arguments":{"a":1}}}]},
			{"role":"tool","content":"result","tool_name":"f","tool_call_id":"c1"}]}`, string(got))
}

func TestOllamaTransport_ToolCallsAndThinking(t *testing.T) {
	withNoAskedContext(t)
	f := newFakeOllama(t, ollamaReply{200, `{"message":{"role":"assistant","content":"","thinking":"hm",` +
		`"tool_calls":[{"function":{"name":"f","arguments":{"a":1}}}]},"done":true,"done_reason":"stop"}`})
	_, out := f.ask(t, domain.ChatConfig{}, `{"model":"m","messages":[{"role":"user","content":"x"}]}`)
	assert.Contains(t, out, `"finish_reason":"tool_calls"`)
	assert.Contains(t, out, `"arguments":"{\"a\":1}"`)
	assert.Contains(t, out, `"id":"call_`)
	assert.Contains(t, out, `"reasoning_content":"hm"`)
	assert.NotContains(t, f.bodies[0]["options"], "num_ctx", "no size set: Ollama's own default")
}

func TestOllamaTransport_Stream(t *testing.T) {
	withNoAskedContext(t)
	f := newFakeOllama(t, ollamaReply{200, `{"message":{"content":"a"}}` + "\n" +
		`{"message":{"content":"b","tool_calls":[{"id":"1","function":{"name":"f","arguments":{}}}]}}` + "\n" +
		`{"message":{"content":""},"done":true,"done_reason":"length","eval_count":2}`})
	_, out := f.ask(t, domain.ChatConfig{}, `{"model":"m","stream":true,"messages":[{"role":"user","content":"x"}]}`)
	events := strings.Split(strings.TrimSpace(out), "\n\n")
	require.Len(t, events, 4)
	assert.Contains(t, events[0], `"content":"a"`)
	assert.Contains(t, events[1], `"name":"f"`)
	assert.Contains(t, events[2], `"finish_reason":"length"`)
	assert.Contains(t, events[2], `"completion_tokens":2`)
	assert.Equal(t, "data: [DONE]", events[3])

	f = newFakeOllama(t, ollamaReply{200, `{"error":"runner stopped"}`})
	_, out = f.ask(t, domain.ChatConfig{}, `{"model":"m","stream":true,"messages":[{"role":"user","content":"x"}]}`)
	assert.Contains(t, out, `{"error":{"message":"runner stopped"}}`)
}

// A prompt over Ollama's own small default gets the context size of kdeps; one
// over a size that the chat sets is an error that names the size.
func TestOllamaTransport_TooLong(t *testing.T) {
	const tooLong = `{"error":"request (6010 tokens) exceeds the available context size (4096 tokens), try increasing it"}`
	const ask = `{"model":"m","messages":[{"role":"user","content":"x"}]}`
	withNoAskedContext(t)
	f := newFakeOllama(t, ollamaReply{400, tooLong}, ollamaReply{200, ollamaOK})
	status, _ := f.ask(t, domain.ChatConfig{}, ask)
	assert.Equal(t, http.StatusOK, status)
	require.Len(t, f.bodies, 2)
	assert.InDelta(t, 8192, f.bodies[1]["options"].(map[string]any)["num_ctx"], 0)
	assert.Equal(t, 8192, AskedContextSize(backendOllama, "m"), "the next call asks at once")

	withNoAskedContext(t)
	f = newFakeOllama(t, ollamaReply{400, tooLong})
	status, out := f.ask(t, domain.ChatConfig{ContextLength: 4096}, ask)
	assert.Equal(t, http.StatusBadRequest, status)
	assert.Len(t, f.bodies, 1)
	assert.Equal(t, 4096, overflow.Limit(assertError(out)))
}

type assertError string

func (e assertError) Error() string { return string(e) }

func TestOllamaTransport_MissingModel(t *testing.T) {
	const missing = `{"error":"model 'm' not found"}`
	const ask = `{"model":"m","messages":[{"role":"user","content":"x"}]}`
	withNoAskedContext(t)
	f := newFakeOllama(t, ollamaReply{404, missing})
	status, out := f.ask(t, domain.ChatConfig{}, ask)
	assert.Equal(t, http.StatusNotFound, status)
	assert.JSONEq(t, `{"error":{"message":"model 'm' not found"}}`, out)

	f = newFakeOllama(t,
		ollamaReply{404, missing}, ollamaReply{200, `{"status":"success"}`}, ollamaReply{200, ollamaOK})
	status, _ = f.ask(t, domain.ChatConfig{Model: "m", OllamaPullModel: true, OllamaPullTimeout: "1m"}, ask)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, []string{ollamaChatPath, ollamaPullPath, ollamaChatPath}, f.paths)
}

// A server at the Ollama address that has only the OpenAI endpoint.
func TestOllamaTransport_OpenAIServer(t *testing.T) {
	withNoAskedContext(t)
	f := newFakeOllama(t, ollamaReply{404, `404 page not found`}, ollamaReply{200, `{"choices":[]}`})
	status, out := f.ask(t, domain.ChatConfig{}, `{"model":"m","messages":[{"role":"user","content":"x"}]}`)
	assert.Equal(t, http.StatusOK, status)
	assert.JSONEq(t, `{"choices":[]}`, out)
	assert.Equal(t, []string{ollamaChatPath, openAIChatPath}, f.paths)
}
