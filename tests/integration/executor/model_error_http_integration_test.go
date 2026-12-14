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

package executor_test

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
	infrahttp "github.com/kdeps/kdeps/v3/pkg/infra/http"
)

// servedError runs a one-chat workflow against a provider that answers with
// status and body, and returns what the served API would send for the error.
func servedError(t *testing.T, status int, body string) (int, map[string]any, error) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			_, _ = w.Write([]byte(`{"data":[{"id":"fake"}]}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(executorLLM.OverrideURLEnv, srv.URL)

	retries := 0
	wf := &domain.Workflow{
		APIVersion: "kdeps.io/v1",
		Kind:       "Workflow",
		Metadata:   domain.WorkflowMetadata{Name: "model-error", Version: "1.0.0", TargetActionID: "ask"},
		Resources: []*domain.Resource{{
			ActionID: "ask",
			Chat:     &domain.ChatConfig{Model: "fake", Role: "user", Prompt: "hi", Retries: &retries},
		}},
	}
	engine := executor.NewEngine(t.Context(), slog.Default())
	registry := executor.NewRegistry()
	registry.SetLLMExecutor(executorLLM.NewAdapter(t.Context(), srv.URL))
	engine.SetRegistry(registry)

	_, err := engine.Execute(wf, nil)
	require.Error(t, err)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ask", nil)
	infrahttp.RespondWithError(rec, req, err, false)
	var out map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	return rec.Code, out, err
}

// A failed model call reaches the served API as 502 or 503 with the
// provider's status, a code and a next step, not "Internal server error".
func TestServedAPI_ModelFailure(t *testing.T) {
	for name, tc := range map[string]struct {
		status   int
		body     string
		served   int
		code     string
		provider float64
		says     string
	}{
		"rate limited": {429, `{"error":{"message":"Rate limit exceeded: free-models-per-min"}}`,
			503, "MODEL_RATE_LIMITED", 429, "Rate limit exceeded"},
		"bad key": {401, `{"error":{"message":"No auth credentials found"}}`,
			502, "MODEL_AUTH_FAILED", 401, "No auth credentials found"},
		"unknown model": {404, `{"error":{"message":"No endpoints found for fake"}}`,
			502, "MODEL_NOT_FOUND", 404, "No endpoints found"},
		"error object in a 200": {200,
			`{"error":{"code":503,"message":"Provider returned error","metadata":{"raw":"host is busy","provider_name":"Mock"}}}`,
			503, "MODEL_UNAVAILABLE", 503, "provider Mock: Provider returned error: host is busy"},
	} {
		t.Run(name, func(t *testing.T) {
			code, body, err := servedError(t, tc.status, tc.body)
			var me *executorLLM.ModelError
			assert.True(t, errors.As(err, &me), "the engine error carries the ModelError: %v", err)

			assert.Equal(t, tc.served, code)
			assert.Equal(t, false, body["success"])
			e, _ := body["error"].(map[string]any)
			require.NotNil(t, e, "body %v", body)
			assert.Equal(t, tc.code, e["code"])
			msg, _ := e["message"].(string)
			assert.Contains(t, msg, tc.says)
			assert.NotContains(t, msg, "Internal server error")
			assert.NotContains(t, strings.ToLower(msg), "reasoning only")
			details, _ := e["details"].(map[string]any)
			require.NotNil(t, details, "body %v", body)
			assert.Equal(t, tc.provider, details["providerStatus"])
			assert.Equal(t, "fake", details["model"])
			next, _ := details["nextStep"].(string)
			assert.Contains(t, next, "kdeps ")
			assert.True(t, strings.HasSuffix(msg, next))
		})
	}
}
