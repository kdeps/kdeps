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

package http_test

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	httpexecutor "github.com/kdeps/kdeps/v3/pkg/executor/http"
)

func faultContext(t *testing.T) *executor.ExecutionContext {
	t.Helper()
	ctx, err := executor.NewExecutionContext(
		t.Context(),
		&domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "faults"}},
	)
	require.NoError(t, err)
	return ctx
}

// closedURL is the URL of a port that refuses connections.
func closedURL(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	return "http://" + addr + "/"
}

// A retried POST sends its body again: the first attempt used it up.
func TestExecute_RetryResendsBody(t *testing.T) {
	var mu sync.Mutex
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		n := len(bodies)
		mu.Unlock()
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	result, err := httpexecutor.NewExecutor().Execute(faultContext(t), &domain.HTTPClientConfig{
		Method:      http.MethodPost,
		URL:         server.URL,
		Data:        map[string]interface{}{"hello": "world"},
		FailOnError: true,
		Retry:       &domain.RetryConfig{MaxAttempts: 3, Backoff: "1ms", RetryOn: []int{503}},
	})
	require.NoError(t, err)
	m, ok := result.(map[string]interface{})
	require.True(t, ok)
	assert.EqualValues(t, 200, m["statusCode"])
	require.Len(t, bodies, 2)
	assert.JSONEq(t, `{"hello":"world"}`, bodies[0])
	assert.Equal(t, bodies[0], bodies[1])
}

// With failOnError, no response at all fails the resource, so onError runs.
func TestExecute_FailOnErrorConnectionRefused(t *testing.T) {
	_, err := httpexecutor.NewExecutor().Execute(faultContext(t), &domain.HTTPClientConfig{
		Method:      http.MethodGet,
		URL:         closedURL(t),
		FailOnError: true,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP request failed")
}

// Without failOnError, no response at all still fails the resource: there
// is no status or body to return.
func TestExecute_ConnectionRefusedFailsWithoutFailOnError(t *testing.T) {
	result, err := httpexecutor.NewExecutor().Execute(faultContext(t), &domain.HTTPClientConfig{
		Method: http.MethodGet,
		URL:    closedURL(t),
	})
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "HTTP request failed")
}
