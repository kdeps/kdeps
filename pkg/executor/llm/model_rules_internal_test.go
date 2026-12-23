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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/llms"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestIsOpenAIReasoningModel(t *testing.T) {
	for model, want := range map[string]bool{
		"o1": true, "o4-mini": true, "gpt-5-mini": true, "gpt-5.6-sol": true, "GPT-6-luna": true, "gpt-10": true,
		"gpt-4o": false, "gpt-4.1": false, "openai/gpt-oss-120b": false, "omni": false,
	} {
		assert.Equal(t, want, isOpenAIReasoningModel(model), model)
	}
}

func TestReasoningModelRules(t *testing.T) {
	warm := 0.7
	high := &domain.ThinkingConfig{Mode: domain.ThinkingModeHigh}
	auto := &domain.ThinkingConfig{Mode: domain.ThinkingModeAuto}
	for name, tc := range map[string]struct {
		cfg      domain.ChatConfig
		in, want string
	}{
		"langchaingo's temperature 0 goes": {
			domain.ChatConfig{Model: "gpt-6-luna"}, `{"temperature":0}`, `{}`,
		},
		"a temperature of the chat goes too": {
			domain.ChatConfig{Model: "gpt-6-luna", Temperature: &warm}, `{"temperature":0.7,"top_p":0.5}`, `{}`,
		},
		"tools turn thinking off, which allows a temperature": {
			domain.ChatConfig{Model: "gpt-6-luna", Temperature: &warm, Thinking: auto},
			`{"temperature":0.7,"tools":[{}]}`, `{"temperature":0.7,"tools":[{}],"reasoning_effort":"none"}`,
		},
		"a model without the level none": {
			domain.ChatConfig{Model: "gpt-6.2-sol"}, `{"temperature":0,"tools":[{}]}`, `{"tools":[{}]}`,
		},
		"thinking of the chat": {
			domain.ChatConfig{Model: "gpt-6-luna", Thinking: high}, `{"tools":[{}]}`,
			`{"tools":[{}],"reasoning_effort":"high"}`,
		},
		"an effort that is there stays": {
			domain.ChatConfig{Model: "gpt-5.6-sol", Thinking: high}, `{"reasoning_effort":"low"}`,
			`{"reasoning_effort":"low"}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var payload map[string]json.RawMessage
			require.NoError(t, json.Unmarshal([]byte(tc.in), &payload))
			reasoningModelRules(&tc.cfg)(payload)
			got, err := json.Marshal(payload)
			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(got))
		})
	}
}

func TestWithBodyEdit_SendsTheChangedBody(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = string(body)
	}))
	defer server.Close()
	client := &http.Client{Transport: withBodyEdit(nil, reasoningModelRules(&domain.ChatConfig{Model: "gpt-6-luna"}))}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL,
		strings.NewReader(`{"model":"gpt-6-luna","temperature":0}`))
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	assert.JSONEq(t, `{"model":"gpt-6-luna"}`, got)
}

func TestBuildSamplingOpts_Anthropic(t *testing.T) {
	warm, topK, length := 0.7, 5, 100
	opts := func(cfg domain.ChatConfig) llms.CallOptions {
		cfg.Backend = backendAnthropic
		var out llms.CallOptions
		for _, opt := range buildSamplingOpts(&cfg) {
			opt(&out)
		}
		return out
	}
	got := opts(domain.ChatConfig{Model: "claude-sonnet-5-5", Temperature: &warm, TopP: &warm, TopK: &topK})
	assert.Zero(t, got.Temperature)
	assert.Zero(t, got.TopP)
	assert.Zero(t, got.TopK)
	assert.Equal(t, maxAnthropicDefault, got.MaxTokens)

	got = opts(domain.ChatConfig{Model: "claude-haiku-4-5-20251001", Temperature: &warm, MaxTokens: &length})
	assert.InDelta(t, warm, got.Temperature, 0)
	assert.Equal(t, length, got.MaxTokens)
}
