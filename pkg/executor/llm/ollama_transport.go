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
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
	"github.com/kdeps/kdeps/v3/pkg/overflow"
)

// ollamaTransport sends an OpenAI chat request to Ollama's own chat endpoint
// (/api/chat), and gives the answer back in the OpenAI format. Ollama's OpenAI
// endpoint has no field for the context size, and it drops the oldest messages
// (or the start of the only one) of a prompt that is too long, with no error.
// Here such a prompt is an error, and kdeps makes room for it.
type ollamaTransport struct {
	base http.RoundTripper
	cfg  *domain.ChatConfig
}

const (
	openAIChatPath = "/v1/chat/completions"
	ollamaChatPath = "/api/chat"
	ollamaPullPath = "/api/pull"

	doneReasonStop = "stop"
	toolChoiceNone = "none"
)

func (t *ollamaTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	root, isChat := strings.CutSuffix(req.URL.Path, openAIChatPath)
	if !isChat || req.Body == nil {
		return t.base.RoundTrip(req)
	}
	body, err := io.ReadAll(req.Body)
	_ = req.Body.Close()
	if err != nil {
		return nil, err
	}
	chat, ok := t.nativeRequest(body)
	if !ok {
		return t.post(req, req.URL.Path, body)
	}
	resp, failure, err := t.sendChat(req, root, chat)
	if err != nil {
		return nil, err
	}
	switch {
	case (resp.StatusCode == http.StatusNotFound && !strings.Contains(failure, "model")) ||
		resp.StatusCode == http.StatusMethodNotAllowed:
		// An OpenAI-compatible server at the Ollama address, not Ollama itself.
		return t.post(req, req.URL.Path, body)
	case failure != "":
		body, err = json.Marshal(map[string]any{fieldError: map[string]any{jsonFieldMessage: failure}})
		return withBody(resp, body), err
	case resp.StatusCode != http.StatusOK:
		return resp, nil
	case chat.Stream:
		resp.Body = newOllamaStream(resp.Body)
		resp.Header = http.Header{"Content-Type": {"text/event-stream"}}
		resp.ContentLength = -1
		return resp, nil
	}
	return nativeAnswer(resp)
}

// sendChat sends chat, and returns the error text of a refusal next to the
// response. It gets a missing model first when the chat asks for it
// (ollamaPullModel), and it asks for a larger context when Ollama's own default
// is smaller than the one kdeps expects.
func (t *ollamaTransport) sendChat(
	req *http.Request, root string, chat *ollamaRequest,
) (*http.Response, string, error) {
	resp, failure, err := t.tryChat(req, root, chat)
	if err != nil || failure == "" {
		return resp, failure, err
	}
	if resp.StatusCode == http.StatusNotFound && t.cfg.OllamaPullModel && strings.Contains(failure, "model") {
		if err = t.pull(req, root); err != nil {
			return nil, "", err
		}
		resp, failure, err = t.tryChat(req, root, chat)
	}
	refused := errors.New(failure)
	have, want := overflow.Limit(refused), LocalContextSize()
	if _, set := chat.Options["num_ctx"]; err != nil || set || !overflow.Is(refused) || have >= want {
		return resp, failure, err
	}
	kdepslog.Info("Ollama has a small default context, so kdeps asks for a larger one",
		"model", chat.Model, "default", have, "context", want)
	askContextSize(backendOllama, chat.Model, want)
	chat.Options["num_ctx"] = want
	return t.tryChat(req, root, chat)
}

func (t *ollamaTransport) tryChat(
	req *http.Request, root string, chat *ollamaRequest,
) (*http.Response, string, error) {
	resp, err := t.postJSON(req, root+ollamaChatPath, chat)
	if err != nil || resp.StatusCode == http.StatusOK {
		return resp, "", err
	}
	text, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return withBody(resp, text), nativeErrorText(text), err
}

func (t *ollamaTransport) pull(req *http.Request, root string) error {
	ctx := req.Context()
	if d, err := time.ParseDuration(t.cfg.OllamaPullTimeout); err == nil && d > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, d)
		defer cancel()
	}
	kdepslog.Info("Ollama downloads the model", "model", t.cfg.Model)
	resp, err := t.postJSON(req.WithContext(ctx), root+ollamaPullPath, map[string]any{
		"model": t.cfg.Model, "stream": false,
	})
	if err != nil {
		return fmt.Errorf("ollama pull %s: %w", t.cfg.Model, err)
	}
	defer resp.Body.Close()
	text, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama pull %s: %s", t.cfg.Model, cmp.Or(nativeErrorText(text), resp.Status))
	}
	return nil
}

func (t *ollamaTransport) postJSON(req *http.Request, path string, payload any) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return t.post(req, path, body)
}

func (t *ollamaTransport) post(req *http.Request, path string, body []byte) (*http.Response, error) {
	send := req.Clone(req.Context())
	target := *req.URL
	target.Path, target.RawPath = path, ""
	send.URL = &target
	send.Body = io.NopCloser(bytes.NewReader(body))
	send.ContentLength = int64(len(body))
	send.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return t.base.RoundTrip(send)
}

// openAIChat is what kdeps sends to an OpenAI-compatible chat endpoint.
type openAIChat struct {
	Model               string            `json:"model"`
	Messages            []openAIMessage   `json:"messages"`
	Stream              bool              `json:"stream"`
	Tools               []json.RawMessage `json:"tools"`
	ToolChoice          any               `json:"tool_choice"`
	Stop                any               `json:"stop"`
	MaxTokens           int               `json:"max_tokens"`
	MaxCompletionTokens int               `json:"max_completion_tokens"`
	Temperature         *float64          `json:"temperature"`
	TopP                *float64          `json:"top_p"`
	TopK                *int              `json:"top_k"`
	RepetitionPenalty   *float64          `json:"repetition_penalty"`
	FrequencyPenalty    *float64          `json:"frequency_penalty"`
	PresencePenalty     *float64          `json:"presence_penalty"`
	Seed                *int              `json:"seed"`
	ReasoningEffort     string            `json:"reasoning_effort"`
	ResponseFormat      *struct {
		Type       string `json:"type"`
		JSONSchema *struct {
			Schema json.RawMessage `json:"schema"`
		} `json:"json_schema"`
	} `json:"response_format"`
}

type openAIMessage struct {
	Role             string           `json:"role"`
	Content          json.RawMessage  `json:"content"`
	ReasoningContent string           `json:"reasoning_content"`
	ToolCalls        []openAIToolCall `json:"tool_calls"`
	ToolCallID       string           `json:"tool_call_id"`
	Name             string           `json:"name"`
}

type openAIToolCall struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type ollamaRequest struct {
	Model    string            `json:"model"`
	Messages []ollamaMessage   `json:"messages"`
	Stream   bool              `json:"stream"`
	Tools    []json.RawMessage `json:"tools,omitempty"`
	Format   json.RawMessage   `json:"format,omitempty"`
	Options  map[string]any    `json:"options"`
	Think    any               `json:"think,omitempty"`
	// KeepAlive is a duration, or a number of seconds.
	KeepAlive any `json:"keep_alive,omitempty"`
	// Truncate false: a prompt that is too long is an error. Shift false: an
	// answer that fills the context stops there, and does not push the start
	// of the prompt out.
	Truncate bool `json:"truncate"`
	Shift    bool `json:"shift"`
}

type ollamaMessage struct {
	Role       string           `json:"role"`
	Content    string           `json:"content"`
	Thinking   string           `json:"thinking,omitempty"`
	Images     []string         `json:"images,omitempty"`
	ToolCalls  []ollamaToolCall `json:"tool_calls,omitempty"`
	ToolName   string           `json:"tool_name,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

type ollamaToolCall struct {
	ID       string `json:"id,omitempty"`
	Function struct {
		Index     int             `json:"index"`
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

// nativeRequest is the /api/chat form of an OpenAI chat request. It reports
// false for a request that has no such form (a picture by URL).
func (t *ollamaTransport) nativeRequest(body []byte) (*ollamaRequest, bool) {
	var in openAIChat
	if json.Unmarshal(body, &in) != nil || len(in.Messages) == 0 {
		return nil, false
	}
	out := &ollamaRequest{
		Model: in.Model, Stream: in.Stream, Tools: in.Tools, Options: t.options(&in), Think: t.think(&in),
		Format: nativeFormat(&in),
	}
	if in.ToolChoice == toolChoiceNone {
		out.Tools = nil
	}
	if keep := t.cfg.OllamaKeepAlive; keep != "" {
		out.KeepAlive = keep
		if seconds, err := strconv.Atoi(keep); err == nil {
			out.KeepAlive = seconds // "-1" keeps the model loaded
		}
	}
	names := map[string]string{} // tool call id -> tool name
	for _, m := range in.Messages {
		msg, ok := nativeMessage(m, names)
		if !ok {
			return nil, false
		}
		out.Messages = append(out.Messages, msg)
	}
	return out, true
}

func (t *ollamaTransport) options(in *openAIChat) map[string]any {
	out := map[string]any{}
	set := func(name string, value any, isSet bool) {
		if isSet {
			out[name] = value
		}
	}
	size := cmp.Or(AskedContextSize(backendOllama, in.Model), askedContext(t.cfg, backendOllama),
		positiveEnv("KDEPS_CTX_SIZE"))
	set("num_ctx", size, size > 0)
	limit := cmp.Or(in.MaxCompletionTokens, in.MaxTokens)
	set("num_predict", limit, limit > 0)
	set("temperature", in.Temperature, in.Temperature != nil)
	set("top_p", in.TopP, in.TopP != nil)
	set("top_k", in.TopK, in.TopK != nil)
	set("repeat_penalty", in.RepetitionPenalty, in.RepetitionPenalty != nil)
	set("frequency_penalty", in.FrequencyPenalty, in.FrequencyPenalty != nil)
	set("presence_penalty", in.PresencePenalty, in.PresencePenalty != nil)
	set("seed", in.Seed, in.Seed != nil)
	switch stop := in.Stop.(type) {
	case string:
		out["stop"] = []string{stop}
	case []any:
		set("stop", stop, len(stop) > 0)
	}
	return out
}

func (t *ollamaTransport) think(in *openAIChat) any {
	switch in.ReasoningEffort {
	case "":
		if t.cfg.OllamaThink {
			return true
		}
		return nil
	case toolChoiceNone:
		return false
	}
	return in.ReasoningEffort
}

func nativeFormat(in *openAIChat) json.RawMessage {
	switch {
	case in.ResponseFormat == nil:
		return nil
	case in.ResponseFormat.JSONSchema != nil:
		return in.ResponseFormat.JSONSchema.Schema
	case in.ResponseFormat.Type == jsonResponseFormat:
		return json.RawMessage(`"json"`)
	}
	return nil
}

func nativeMessage(m openAIMessage, names map[string]string) (ollamaMessage, bool) {
	out := ollamaMessage{Role: m.Role, Thinking: m.ReasoningContent, ToolCallID: m.ToolCallID}
	for _, c := range m.ToolCalls {
		names[c.ID] = c.Function.Name
		call := ollamaToolCall{ID: c.ID}
		call.Function.Index, call.Function.Name = c.Index, c.Function.Name
		call.Function.Arguments = json.RawMessage(cmp.Or(strings.TrimSpace(c.Function.Arguments), "{}"))
		if !json.Valid(call.Function.Arguments) {
			return out, false
		}
		out.ToolCalls = append(out.ToolCalls, call)
	}
	if m.ToolCallID != "" {
		out.ToolName = cmp.Or(m.Name, names[m.ToolCallID])
	}
	if len(m.Content) == 0 || string(m.Content) == "null" || json.Unmarshal(m.Content, &out.Content) == nil {
		return out, true
	}
	var parts []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		ImageURL struct {
			URL string `json:"url"`
		} `json:"image_url"`
	}
	if json.Unmarshal(m.Content, &parts) != nil {
		return out, false
	}
	var texts []string
	for _, p := range parts {
		if p.Type == "text" {
			texts = append(texts, p.Text)
			continue
		}
		_, image, isData := strings.Cut(p.ImageURL.URL, ";base64,")
		if !isData {
			return out, false
		}
		out.Images = append(out.Images, image)
	}
	out.Content = strings.Join(texts, "\n")
	return out, true
}

// ollamaAnswer is one line of an /api/chat stream, or the whole answer.
type ollamaAnswer struct {
	Model      string        `json:"model"`
	Message    ollamaMessage `json:"message"`
	Done       bool          `json:"done"`
	DoneReason string        `json:"done_reason"`
	PromptEval int           `json:"prompt_eval_count"`
	Eval       int           `json:"eval_count"`
	Error      string        `json:"error"`
	// Choices is set when the server answers in the OpenAI format.
	Choices json.RawMessage `json:"choices"`
}

// openAIParts is the answer as the fields of an OpenAI message (or delta).
// first is how many tool calls came before.
func (a *ollamaAnswer) openAIParts(first int) map[string]any {
	msg := map[string]any{jsonFieldRole: roleAssistant, jsonFieldContent: a.Message.Content}
	if a.Message.Thinking != "" {
		msg["reasoning_content"] = a.Message.Thinking
	}
	var calls []openAIToolCall
	for i, c := range a.Message.ToolCalls {
		call := openAIToolCall{Index: first + i, ID: cmp.Or(c.ID, "call_"+uuid.NewString()), Type: fieldFunction}
		call.Function.Name = c.Function.Name
		call.Function.Arguments = cmp.Or(string(c.Function.Arguments), "{}")
		calls = append(calls, call)
	}
	if calls != nil {
		msg[fieldToolCalls] = calls
	}
	return msg
}

func (a *ollamaAnswer) finishReason(toolCalls int) string {
	if toolCalls > 0 && cmp.Or(a.DoneReason, doneReasonStop) == doneReasonStop {
		return fieldToolCalls
	}
	return cmp.Or(a.DoneReason, doneReasonStop)
}

func (a *ollamaAnswer) usage() map[string]any {
	return map[string]any{
		"prompt_tokens": a.PromptEval, "completion_tokens": a.Eval, "total_tokens": a.PromptEval + a.Eval,
	}
}

func nativeAnswer(resp *http.Response) (*http.Response, error) {
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, err
	}
	var a ollamaAnswer
	if json.Unmarshal(body, &a) == nil && a.Choices == nil {
		body, err = json.Marshal(map[string]any{
			"object": "chat.completion", "model": a.Model, "usage": a.usage(),
			"choices": []any{map[string]any{
				"index": 0, "message": a.openAIParts(0), "finish_reason": a.finishReason(len(a.Message.ToolCalls)),
			}},
		})
	}
	return withBody(resp, body), err
}

func nativeErrorText(body []byte) string {
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(body, &e)
	return e.Error
}

func withBody(resp *http.Response, body []byte) *http.Response {
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header = resp.Header.Clone()
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return resp
}

// ollamaStream reads the JSON lines of an /api/chat stream as OpenAI
// server-sent events.
type ollamaStream struct {
	body      io.ReadCloser
	lines     *bufio.Reader
	out       bytes.Buffer
	toolCalls int
	end       error
}

func newOllamaStream(body io.ReadCloser) io.ReadCloser {
	return &ollamaStream{body: body, lines: bufio.NewReader(body)}
}

func (s *ollamaStream) Close() error { return s.body.Close() }

func (s *ollamaStream) Read(p []byte) (int, error) {
	for s.out.Len() == 0 {
		if s.end != nil {
			return 0, s.end
		}
		line, err := s.lines.ReadBytes('\n')
		s.end = err
		s.translate(line)
	}
	return s.out.Read(p)
}

func (s *ollamaStream) translate(line []byte) {
	var a ollamaAnswer
	if json.Unmarshal(line, &a) != nil {
		// Already server-sent events: a proxy that answers in the OpenAI format.
		s.out.Write(line)
		return
	}
	if a.Error != "" {
		s.event(map[string]any{fieldError: map[string]any{jsonFieldMessage: a.Error}})
		return
	}
	chunk := map[string]any{"object": "chat.completion.chunk", "model": a.Model}
	choice := map[string]any{"index": 0, "delta": a.openAIParts(s.toolCalls), "finish_reason": nil}
	s.toolCalls += len(a.Message.ToolCalls)
	chunk["choices"] = []any{choice}
	if a.Done {
		choice["finish_reason"] = a.finishReason(s.toolCalls)
		chunk["usage"] = a.usage()
	}
	s.event(chunk)
	if a.Done {
		s.out.WriteString("data: [DONE]\n\n")
	}
}

func (s *ollamaStream) event(payload map[string]any) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	s.out.WriteString("data: ")
	s.out.Write(data)
	s.out.WriteString("\n\n")
}
