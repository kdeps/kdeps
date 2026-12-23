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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

func TestMissingModel(t *testing.T) {
	for _, name := range []string{"KDEPS_DEFAULT_BACKEND", "KDEPS_LLM_MODELS", "KDEPS_LLM_ROUTER", OverrideURLEnv} {
		t.Setenv(name, "")
	}
	assert.Empty(t, MissingModel(&domain.ChatConfig{}), "the file backend has a default model")
	assert.Empty(t, MissingModel(&domain.ChatConfig{Backend: "openai", Model: "gpt-4o"}))
	why := MissingModel(&domain.ChatConfig{Backend: "openai"})
	assert.Contains(t, why, "no model configured for the openai backend")
	assert.Contains(t, MissingModel(&domain.ChatConfig{Model: "router"}), "needs llm.strategy and llm.models")
	t.Setenv("KDEPS_LLM_ROUTER", `{"strategy":"fallback","models":[{"model":"a"}]}`)
	assert.Empty(t, MissingModel(&domain.ChatConfig{Model: "router"}))
	assert.Empty(t, MissingModel(&domain.ChatConfig{Backend: "openai"}))
}

func TestChosenModel_OverrideURLNeedsNoModel(t *testing.T) {
	for _, name := range []string{"KDEPS_DEFAULT_BACKEND", "KDEPS_LLM_MODELS", "KDEPS_LLM_ROUTER"} {
		t.Setenv(name, "")
	}
	t.Setenv("PATH", t.TempDir())
	ctx := &executor.ExecutionContext{Ctx: t.Context()}
	e := NewExecutor("")
	_, err := e.chosenModel(nil, ctx, &domain.ChatConfig{Backend: "openai"})
	require.ErrorContains(t, err, "no model configured for backend openai")

	t.Setenv(OverrideURLEnv, "http://127.0.0.1:1")
	model, err := e.chosenModel(nil, ctx, &domain.ChatConfig{Backend: "openai"})
	require.NoError(t, err)
	assert.Equal(t, defaultBuiltinModel, model)

	t.Setenv("KDEPS_DEFAULT_BACKEND", "deepseek")
	_, err = e.chosenModel(nil, ctx, &domain.ChatConfig{Backend: "openai"})
	require.ErrorContains(t, err, "no model configured for backend deepseek")
}
