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
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

// routedMeta runs a chat with model: router after the engine has set what it
// knows before the call (router, file), and returns what the answer reports.
func routedMeta(t *testing.T, strategy string, models ...kdepsconfig.ModelEntry) *executor.LLMMetadata {
	t.Helper()
	raw, err := json.Marshal(kdepsconfig.UnifiedModelsConfig{Strategy: strategy, Models: models})
	require.NoError(t, err)
	t.Setenv("KDEPS_LLM_ROUTER", string(raw))
	off := false
	cfg := &domain.ChatConfig{Model: "router", Prompt: "hi", Knowledge: &off}
	wf := &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "w"}}
	ctx, err := executor.NewExecutionContext(t.Context(), wf)
	require.NoError(t, err)
	ctx.LLMMetadata = &executor.LLMMetadata{Model: "router", Backend: "file"}
	_, err = NewExecutor("").Execute(ctx, cfg)
	require.NoError(t, err)
	return ctx.LLMMetadata
}

func TestRouterChatReportsTheRouteItCalled(t *testing.T) {
	s, _ := routeServer(t, nil)
	fallbackEnv(t, "http://127.0.0.1:1")
	t.Setenv("GROQ_API_KEY", "")
	meta := routedMeta(t, "round_robin", kdepsconfig.ModelEntry{Model: "b", Backend: "groq", BaseURL: s.URL})
	assert.Equal(t, executor.LLMMetadata{Model: "b", Backend: "groq"}, *meta)
}

func TestRouterChatReportsTheRouteThatAnswered(t *testing.T) {
	first, _ := routeServer(t, map[string]int{"a": http.StatusInternalServerError})
	second, _ := routeServer(t, nil)
	fallbackEnv(t, first.URL)
	t.Setenv("GROQ_API_KEY", "")
	meta := routedMeta(t, "fallback",
		kdepsconfig.ModelEntry{Model: "a", Backend: "openai", Priority: 1},
		kdepsconfig.ModelEntry{Model: "b", Backend: "groq", BaseURL: second.URL, Priority: 2},
	)
	assert.Equal(t, executor.LLMMetadata{Model: "b", Backend: "groq"}, *meta, "a failed, b answered")
}

func TestRouterChatWithOverrideURLKeepsWhatTheEngineSet(t *testing.T) {
	s, _ := routeServer(t, nil)
	fallbackEnv(t, "http://127.0.0.1:1")
	t.Setenv(OverrideURLEnv, s.URL)
	route := kdepsconfig.ModelEntry{Model: "b", Backend: "groq", BaseURL: "http://127.0.0.1:1"}
	meta := routedMeta(t, "round_robin", route)
	assert.Equal(t, executor.LLMMetadata{Model: "router", Backend: "file"}, *meta)
}

func TestAnsweredByOnNoContext(t *testing.T) {
	var ctx *executor.ExecutionContext
	assert.NotPanics(t, func() { ctx.AnsweredBy("m", "b") })
	ctx = &executor.ExecutionContext{}
	ctx.AnsweredBy("", "")
	assert.Nil(t, ctx.LLMMetadata)
	ctx.AnsweredBy("m", "b")
	assert.Equal(t, executor.LLMMetadata{Model: "m", Backend: "b"}, *ctx.LLMMetadata)
}
