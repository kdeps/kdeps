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
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

// routeServer answers "from <model>", or status for a model of that name.
func routeServer(t *testing.T, status map[string]int) (*httptest.Server, *[]string) {
	t.Helper()
	var models []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		model, _ := body["model"].(string)
		models = append(models, model+" "+r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		if code := status[model]; code != 0 {
			w.WriteHeader(code)
			_, _ = fmt.Fprintf(w, `{"error":{"message":"no %s"}}`, model)
			return
		}
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":"from %s"}}]}`, model)
	}))
	t.Cleanup(s.Close)
	return s, &models
}

func fallbackEnv(t *testing.T, baseURL string, models ...kdepsconfig.ModelEntry) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("KDEPS_DEFAULT_BACKEND", "openai")
	t.Setenv("KDEPS_LLM_BASE_URL", baseURL)
	t.Setenv("OPENAI_API_KEY", "sk-o")
	raw, err := json.Marshal(kdepsconfig.UnifiedModelsConfig{Strategy: "fallback", Models: models})
	require.NoError(t, err)
	t.Setenv("KDEPS_LLM_ROUTER", string(raw))
}

func runRouter(t *testing.T, cfg *domain.ChatConfig) (any, error) {
	t.Helper()
	off := false
	cfg.Knowledge, cfg.Prompt = &off, "hi"
	if cfg.Model == "" {
		cfg.Model = "router"
	}
	wf := &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "w"}}
	ctx, err := executor.NewExecutionContext(t.Context(), wf)
	require.NoError(t, err)
	return NewExecutor("").Execute(ctx, cfg)
}

func TestFallback_NextRouteKeepsItsServer(t *testing.T) {
	first, firstModels := routeServer(t, map[string]int{"a": http.StatusInternalServerError})
	second, secondModels := routeServer(t, nil)
	fallbackEnv(t, first.URL,
		kdepsconfig.ModelEntry{Model: "a", Backend: "openai", Priority: 1},
		kdepsconfig.ModelEntry{Model: "b", Backend: "groq", BaseURL: second.URL, Priority: 2},
	)
	t.Setenv("GROQ_API_KEY", "")
	out, err := runRouter(t, &domain.ChatConfig{})
	require.NoError(t, err)
	assert.Equal(t, "from b", content(t, out))
	assert.Equal(t, []string{"a Bearer sk-o"}, *firstModels, "one try: the next route is quicker")
	assert.Equal(t, []string{"b Bearer no-key"}, *secondModels, "the key of the first route does not go there")
}

func TestFallback_SecondRouteUsesTheDefaultServer(t *testing.T) {
	s, models := routeServer(t, map[string]int{"a": http.StatusUnauthorized})
	fallbackEnv(t, s.URL, kdepsconfig.ModelEntry{Model: "a"}, kdepsconfig.ModelEntry{Model: "b", Priority: 1})
	out, err := runRouter(t, &domain.ChatConfig{})
	require.NoError(t, err)
	assert.Equal(t, "from b", content(t, out))
	assert.Equal(t, []string{"a Bearer sk-o", "b Bearer sk-o"}, *models)
}

func TestFallback_AllRoutesFail(t *testing.T) {
	s, _ := routeServer(t, map[string]int{"a": http.StatusUnauthorized, "b": http.StatusNotFound})
	fallbackEnv(t, s.URL, kdepsconfig.ModelEntry{Model: "a"}, kdepsconfig.ModelEntry{Model: "b", Priority: 1})
	_, err := runRouter(t, &domain.ChatConfig{})
	require.ErrorContains(t, err, "no route of llm.models answered, tried a (openai), b (openai):")
}

func TestFallback_LaterRequestsStayOnTheRouteThatAnswered(t *testing.T) {
	s, models := routeServer(t, map[string]int{"a": http.StatusUnauthorized})
	fallbackEnv(t, s.URL)
	m := &modelCalls{
		e: NewExecutor(""), ctx: t.Context(), cfg: &domain.ChatConfig{Model: "a"}, usage: &usageMeter{},
		timeout: chatRetryBaseDelay, routes: []kdepsconfig.ModelEntry{{Model: "a"}, {Model: "b"}},
	}
	for range 2 {
		_, err := m.call([]map[string]any{{"role": "user", "content": "x"}}, ChatRequestConfig{})
		require.NoError(t, err)
	}
	assert.Len(t, *models, 3, "a, b, b")
}

func TestModelOfTheListGetsItsServer(t *testing.T) {
	s, models := routeServer(t, nil)
	fallbackEnv(t, "http://127.0.0.1:1", kdepsconfig.ModelEntry{Model: "mine", Backend: "openai", BaseURL: s.URL})
	out, err := runRouter(t, &domain.ChatConfig{Model: "mine"})
	require.NoError(t, err)
	assert.Equal(t, "from mine", content(t, out))
	assert.Len(t, *models, 1)
}

func TestEmptyModelExpressionIsAnOmittedModel(t *testing.T) {
	s, _ := routeServer(t, nil)
	fallbackEnv(t, s.URL)
	t.Setenv("KDEPS_LLM_ROUTER", "")
	t.Setenv("KDEPS_LLM_MODELS", "first,second")
	out, err := runRouter(t, &domain.ChatConfig{Model: "{{ get('model') }}"})
	require.NoError(t, err)
	assert.Equal(t, "from first", content(t, out))
}

func TestApplyRoute_AnotherBackendDropsTheBaseURL(t *testing.T) {
	cfg := &domain.ChatConfig{Backend: "openai", BaseURL: "http://own"}
	applyRoute(cfg, &kdepsconfig.ModelEntry{Model: "m", Backend: "groq"})
	assert.Empty(t, cfg.BaseURL)
}

func TestOllamaHostURL(t *testing.T) {
	for host, want := range map[string]string{
		"":                        "",
		"0.0.0.0":                 "http://127.0.0.1:11434",
		"10.0.0.5:1234":           "http://10.0.0.5:1234",
		"https://ollama.example/": "https://ollama.example",
		"http://box":              "http://box:11434",
	} {
		t.Setenv("OLLAMA_HOST", host)
		assert.Equal(t, want, ollamaHostURL(), host)
	}
}

func TestServedElsewhere(t *testing.T) {
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv("KDEPS_LLM_BASE_URL", "")
	own := &domain.ChatConfig{BaseURL: "http://box:8000/v1"}
	assert.True(t, servedElsewhere(own, BackendFile, "box"))
	assert.False(t, servedElsewhere(&domain.ChatConfig{}, BackendFile, "localhost"))
	assert.True(t, servedElsewhere(own, backendOllama, "box"))
	assert.False(t, servedElsewhere(own, backendOllama, "localhost"))
	assert.False(t, servedElsewhere(own, "openai", "box"))
}
