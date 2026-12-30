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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func setRouter(t *testing.T, strategy string, models ...kdepsconfig.ModelEntry) {
	t.Helper()
	data, err := json.Marshal(kdepsconfig.UnifiedModelsConfig{Strategy: strategy, Models: models})
	require.NoError(t, err)
	t.Setenv("KDEPS_LLM_ROUTER", string(data))
	t.Setenv("KDEPS_LLM_OVERRIDE_URL", "")
}

func TestSubagentRoutes_GiveEachSubagentTheNextRoute(t *testing.T) {
	setRouter(t, "round_robin",
		kdepsconfig.ModelEntry{Model: "qwen-" + t.Name(), Backend: "openai", BaseURL: "http://10.0.0.1:8000/v1"},
		kdepsconfig.ModelEntry{Model: "qwen-" + t.Name(), Backend: "openai", BaseURL: "http://10.0.0.2:8000/v1"},
		kdepsconfig.ModelEntry{Model: "claude-" + t.Name(), Backend: "anthropic"},
	)
	next := subagentRoutes(nil, &domain.ChatConfig{Model: "router"}, "", "", "")
	require.NotNil(t, next)
	var urls []string
	for range 6 {
		model, backend, baseURL := next()
		assert.NotEmpty(t, model)
		assert.NotEmpty(t, backend)
		urls = append(urls, baseURL)
	}
	assert.Equal(t, "http://10.0.0.1:8000/v1", urls[0])
	assert.Equal(t, "http://10.0.0.2:8000/v1", urls[1])
	assert.Equal(t, kdepsconfig.DefaultBaseURL("anthropic"), urls[2], "the address of its backend")
	assert.Equal(t, urls[:3], urls[3:], "after the last route comes the first one")
}

func TestSubagentRoutes_OnlyForTheRoundRobinRouter(t *testing.T) {
	entry := kdepsconfig.ModelEntry{Model: "a-" + t.Name(), Backend: "openai"}
	t.Setenv("KDEPS_LLM_ROUTER", "")
	assert.Nil(t, subagentRoutes(nil, &domain.ChatConfig{Model: "router"}, "", "", ""))
	setRouter(t, "fallback", entry)
	assert.Nil(t, subagentRoutes(nil, &domain.ChatConfig{Model: "router"}, "", "", ""))
	setRouter(t, "round_robin")
	assert.Nil(t, subagentRoutes(nil, &domain.ChatConfig{Model: "router"}, "", "", ""))
	setRouter(t, "round_robin", entry)
	assert.Nil(t, subagentRoutes(nil, &domain.ChatConfig{Model: "gpt"}, "", "", ""), "the chat names its own model")
}

// kdeps starts only the model of the chat, so a subagent does not get another
// model that kdeps must start.
func TestSubagentRoutes_LeaveOutModelsThatKdepsMustStart(t *testing.T) {
	local := kdepsconfig.ModelEntry{Model: "local-" + t.Name(), Backend: BackendGGUF}
	served := kdepsconfig.ModelEntry{Model: "served-" + t.Name(), Backend: backendOllama}
	served.BaseURL = "http://10.0.0.3:11434"
	setRouter(t, "round_robin", local, served)
	next := subagentRoutes(nil, &domain.ChatConfig{Model: "router"}, "", "", "")
	for range 3 {
		model, _, baseURL := next()
		assert.Equal(t, served.Model, model)
		assert.Equal(t, served.BaseURL, baseURL)
	}

	setRouter(t, "round_robin", local)
	model, _, _ := subagentRoutes(nil, &domain.ChatConfig{Model: "router"}, "", "", "")()
	assert.Empty(t, model, "no route: the subagent uses the model of the chat")

	chat := &domain.ChatConfig{Model: "router"}
	route := *chat
	applyRoute(&route, &local)
	backend, baseURL := resolveBackendAndBaseURL(&route)
	model, _, _ = subagentRoutes(nil, chat, local.Model, backend, baseURL)()
	assert.Equal(t, local.Model, model, "the model of the chat runs already")
}

func TestExecuteLoop_RoundRobinSpreadsTheSubagents(t *testing.T) {
	setRouter(t, "round_robin",
		kdepsconfig.ModelEntry{Model: "a-" + t.Name(), Backend: "openai", BaseURL: "http://10.0.0.1:8000/v1"},
		kdepsconfig.ModelEntry{Model: "b-" + t.Name(), Backend: "openai", BaseURL: "http://10.0.0.2:8000/v1"},
	)
	t.Setenv("OPENAI_API_KEY", "k")
	var got LoopRequest
	withLoopRunner(t, func(req LoopRequest) (string, error) {
		got = req
		return "ok", nil
	})
	ex := NewExecutor("")
	_, err := ex.Execute(loopExecCtx(t), &domain.ChatConfig{
		Model: "router", Backend: "openai", Prompt: "p", Loop: &domain.ChatLoopConfig{},
	})
	require.NoError(t, err)
	assert.Equal(t, "a-"+t.Name(), got.Model)
	assert.Equal(t, "http://10.0.0.1:8000/v1", got.BaseURL)
	require.NotNil(t, got.NextModel)
	model, backend, baseURL := got.NextModel()
	assert.Equal(t, []string{"b-" + t.Name(), "openai", "http://10.0.0.2:8000/v1"}, []string{model, backend, baseURL},
		"the first subagent gets the route after that of the chat")

	_, err = ex.Execute(loopExecCtx(t), &domain.ChatConfig{
		Model: "a-" + t.Name(), Backend: "openai", Prompt: "p", Loop: &domain.ChatLoopConfig{},
	})
	require.NoError(t, err)
	assert.Nil(t, got.NextModel, "a chat that names its model keeps it for its subagents")
}
