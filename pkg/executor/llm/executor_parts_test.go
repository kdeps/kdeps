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
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/llms"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// partsServer answers each prompt with reply, and counts how many requests it
// has at once.
type partsServer struct {
	*chatServer
	mu      sync.Mutex
	prompts []string
	most    atomic.Int64
}

func newPartsServer(t *testing.T, reply func(prompt string) (string, string)) *partsServer {
	t.Helper()
	s := &partsServer{chatServer: &chatServer{}}
	var now atomic.Int64
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.most.Store(max(s.most.Load(), now.Add(1)))
		defer now.Add(-1)
		var body struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		prompt := body.Messages[len(body.Messages)-1].Content
		s.mu.Lock()
		s.prompts = append(s.prompts, prompt)
		s.mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		text, finish := reply(prompt)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{
				"finish_reason": finish, "message": map[string]any{"role": "assistant", "content": text},
			}},
			"usage": map[string]any{"prompt_tokens": 5, "completion_tokens": 7, "total_tokens": 12},
		})
	}))
	t.Cleanup(s.Close)
	t.Setenv("OPENAI_API_KEY", "sk-test")
	return s
}

var partNumber = regexp.MustCompile(`part (\d+) of (\d+)`)

// replyByPart names the part of a prompt, or says that it combines answers.
func replyByPart(prompt string) (string, string) {
	if strings.Contains(prompt, "Answer 1 of ") {
		return fmt.Sprintf("combined %d", strings.Count(prompt, "Answer ")), "stop"
	}
	m := partNumber.FindStringSubmatch(prompt)
	if m == nil {
		return "whole", "stop"
	}
	return "answer " + m[1], "stop"
}

func TestParts_TextGoesWithThePromptAtTheSameTime(t *testing.T) {
	s := newPartsServer(t, replyByPart)
	out, err := s.run(t, &domain.ChatConfig{
		Prompt: "Summarize", ChunkText: "{{ get('q') }}", ChunkSize: 12,
	}, map[string]any{"q": "alpha beta gamma delta epsilon zeta"})
	require.NoError(t, err)
	assert.Equal(t, "answer 1\n\nanswer 2\n\nanswer 3", content(t, out), "the answers stay in order")
	assert.Contains(t, s.prompts, "Summarize\n\nThis is part 2 of 3 of the text:\n\ngamma delta")
	assert.Greater(t, s.most.Load(), int64(1))
	assert.Equal(t, int64(36), out.(map[string]any)["usage"].(map[string]any)["totalTokens"])
}

func TestParts_CombineGivesOneAnswer(t *testing.T) {
	s := newPartsServer(t, replyByPart)
	out, err := s.run(t, &domain.ChatConfig{
		Prompt: "Summarize", ChunkText: "alpha beta gamma delta", ChunkSize: 12,
		ChunkCombine: "true",
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, "combined 2", content(t, out))
	assert.Equal(t, int64(36), out.(map[string]any)["usage"].(map[string]any)["totalTokens"])
	last := s.prompts[len(s.prompts)-1]
	assert.True(t, strings.HasPrefix(last, "Summarize\n\n"+combineInstruction), last)
	assert.True(t, strings.HasSuffix(last, "Answer 1 of 2:\nanswer 1\n\nAnswer 2 of 2:\nanswer 2"), last)

	out, err = s.run(t, &domain.ChatConfig{
		Prompt: "Summarize", ChunkText: "short", ChunkCombine: "true",
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, "whole", content(t, out), "one part needs nothing to combine")
	assert.Equal(t, "Summarize\n\nshort", s.prompts[len(s.prompts)-1])
}

func TestParts_CombineJSONGivesOneObject(t *testing.T) {
	s := newPartsServer(t, func(prompt string) (string, string) {
		text, _ := replyByPart(prompt)
		return `{"title":"` + text + `"}`, "stop"
	})
	out, err := s.run(t, &domain.ChatConfig{
		Prompt: "Summarize", ChunkText: "alpha beta gamma delta", ChunkSize: 12, JSONResponse: true,
		ChunkCombine: "Pick the best title",
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"title": "combined 2"}, out)
	assert.Contains(t, s.prompts[len(s.prompts)-1], `{"title":"answer 1"}`)
}

// With no size, kdeps learns the context of the model and makes the parts fit.
func TestParts_FitTheContextOfTheModel(t *testing.T) {
	s := newChatServer(t)
	s.Config.Handler = tooLongOver(8000, s.Config.Handler)
	text := strings.Repeat("some words here. ", 6000)
	out, err := s.run(t, &domain.ChatConfig{Model: "own-model", Prompt: "Summarize", ChunkText: text}, nil)
	require.NoError(t, err)
	assert.Equal(t, 9, strings.Count(content(t, out), "ok"))

	_, err = s.run(t, &domain.ChatConfig{Model: "own-2", Prompt: "Summarize", ChunkText: text, ChunkSize: 60000}, nil)
	require.ErrorContains(t, err, "part 1 of 2")
	assert.ErrorContains(t, err, "a smaller rag.chunk.size")
}

// tooLongOver refuses requests over limit tokens of 4 characters.
func tooLongOver(limit int64, next http.Handler) http.Handler {
	var one sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		one.Lock()
		defer one.Unlock()
		if r.ContentLength > limit*4 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"error":{"message":"This model's maximum context length is %d tokens."}}`, limit)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func TestGroupAnswers_FewerEachRound(t *testing.T) {
	answers := []any{"aaaa", "bbbb", "cccc", "dddd", "eeee"}
	assert.Len(t, groupAnswers(answers, 1), 3, "two answers or more in a group")
	assert.Len(t, groupAnswers(answers, 1000), 1)
	assert.Equal(t, "Answer 3 of 5:\ncccc", groupAnswers(answers, 1)[1][0])
}

func TestPartSize(t *testing.T) {
	withNoAskedContext(t)
	assert.Equal(t, 12288, partSize(&domain.ChatConfig{Backend: BackendGGUF, Model: "m"}))
	assert.Equal(t, 6144, partSize(&domain.ChatConfig{Backend: BackendGGUF, Model: "m", ContextLength: 4096}))
	assert.Equal(t, maxPartChars, partSize(&domain.ChatConfig{Backend: "openai", Model: "not-known"}))
}

func TestTruncated_IsInTheOutput(t *testing.T) {
	s := newPartsServer(t, func(string) (string, string) { return "half an ans", "length" })
	out, err := s.run(t, &domain.ChatConfig{Prompt: "hi"}, nil)
	require.NoError(t, err)
	assert.Equal(t, true, out.(map[string]any)["truncated"])

	out, err = s.run(t, &domain.ChatConfig{Prompt: "hi", ChunkText: "alpha beta gamma", ChunkSize: 12}, nil)
	require.NoError(t, err)
	assert.Equal(t, true, out.(map[string]any)["truncated"])

	for reason, want := range map[string]bool{
		"length": true, "max_tokens": true, "MAX_TOKENS": true, "FinishReasonMaxTokens": true,
		"stop": false, "end_turn": false, "": false,
	} {
		got := cutOff(&llms.ContentResponse{Choices: []*llms.ContentChoice{{StopReason: reason}}})
		assert.Equal(t, want, got, reason)
	}
	assert.False(t, cutOff(nil))
}

func TestTooLong_HasItsOwnCodeAndNextStep(t *testing.T) {
	err := asModelError(fmt.Errorf("API returned unexpected status code: 400: "+
		"This model's maximum context length is %d tokens", 4096), "openai", "m")
	var failed *ModelError
	require.ErrorAs(t, err, &failed)
	status, code, message, _ := failed.ModelFailure()
	assert.Equal(t, http.StatusBadGateway, status)
	assert.Equal(t, "MODEL_CONTEXT_TOO_LONG", code)
	assert.Contains(t, message, "rag.chunk")
	assert.ErrorContains(t, llmCallFailed(err.Error(), err), "context.contextLength")
}

// A local model that is too slow gets the fix for that: more time, less text
// or a smaller model. A hosted model keeps its own advice.
func TestTimeout_LocalModelNamesTheFix(t *testing.T) {
	for backend, want := range map[string]string{
		BackendFile: "chat.model.timeout", BackendGGUF: "send less text", "openai": "Retry, raise the chat timeout",
	} {
		err := asModelError(errors.New("request timeout: API call exceeded deadline"), backend, "m")
		var failed *ModelError
		require.ErrorAs(t, err, &failed)
		status, code, message, details := failed.ModelFailure()
		assert.Equal(t, http.StatusGatewayTimeout, status, backend)
		assert.Equal(t, "MODEL_TIMEOUT", code, backend)
		assert.Contains(t, message, want, backend)
		assert.Contains(t, details["nextStep"], want, backend)
	}
}

func TestChunkCombine_YAML(t *testing.T) {
	for in, want := range map[string]struct {
		on     bool
		prompt string
	}{
		"true": {on: true}, "false": {}, "Pick one": {on: true, prompt: "Pick one"},
	} {
		var got domain.ChunkCombine
		require.NoError(t, yaml.Unmarshal([]byte(in), &got))
		assert.Equal(t, want.on, got.On(), in)
		assert.Equal(t, want.prompt, got.Prompt(), in)
	}
	assert.False(t, domain.ChunkCombine("").On())
}
