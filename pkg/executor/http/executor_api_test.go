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

package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

// A kdeps tool gets deploy.runtime of the workflow that calls it.
func TestCallerContext(t *testing.T) {
	ctx := &executor.ExecutionContext{Ctx: t.Context(), Workflow: &domain.Workflow{}}
	assert.NotEqual(t, t.Context(), api.WithWorkflow(ctx))
	ctx.Workflow = nil
	assert.Equal(t, t.Context(), api.WithWorkflow(ctx))
}

func TestCreateRequest_KdepsAPIHost(t *testing.T) {
	t.Setenv("KDEPS_HTTP_PROXY", "")
	// A Go-served tool, so the call needs no tool asset.
	api.RegisterTool(api.ToolSpec{
		Name: "http_test_echo",
		Call: func(_ context.Context, args map[string]any) (string, error) {
			return "echo " + args["file_path"].(string), nil
		},
	})
	path := "note.txt"
	want := "echo " + path

	payload, err := json.Marshal(map[string]string{"file_path": path})
	require.NoError(t, err)
	e := NewExecutor()
	callURL := "http://kdeps.api/apis/tools.kdeps.io/v1/tools/http_test_echo/call"
	req, client, err := e.createRequest(
		t.Context(),
		&domain.HTTPClientConfig{},
		http.MethodPost,
		callURL,
		bytes.NewReader(payload),
		map[string]string{"Content-Type": "application/json"},
		"",
	)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	require.Equal(t, want, string(body))

	_, other, err := e.createRequest(
		t.Context(),
		&domain.HTTPClientConfig{},
		http.MethodGet,
		"http://example.com/",
		nil,
		nil,
		"",
	)
	require.NoError(t, err)
	require.Nil(t, other.Transport)
}

// A failed tool call through the in-process host reports the tool's own
// message, not the POST to kdeps.api and its status JSON.
func TestExecute_KdepsAPIFailureShowsToolMessage(t *testing.T) {
	t.Setenv("KDEPS_HTTP_PROXY", "")
	api.RegisterTool(api.ToolSpec{
		Name: "http_test_fail",
		Call: func(_ context.Context, _ map[string]any) (string, error) {
			return "", errors.New("HTTP request failed: connection refused")
		},
	})
	ctx, err := executor.NewExecutionContext(
		t.Context(),
		&domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "api-fail"}},
	)
	require.NoError(t, err)
	_, err = NewExecutor().Execute(ctx, &domain.HTTPClientConfig{
		Method:      http.MethodPost,
		URL:         "http://kdeps.api/apis/tools.kdeps.io/v1/tools/http_test_fail/call",
		FailOnError: true,
	})
	require.EqualError(t, err, "HTTP request failed: connection refused")
}

// Any other host keeps the status, method, URL and body in the error.
func TestInProcessFailure_OtherHost(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "http://example.com/", nil)
	require.NoError(t, err)
	resp := &http.Response{Request: req}
	require.NoError(t, inProcessFailure(resp, []byte(`{"kind":"Status","message":"x"}`)))
	req.URL.Host = api.InProcessHost
	require.NoError(t, inProcessFailure(resp, []byte(`not json`)))
	require.EqualError(t, inProcessFailure(resp, []byte(`{"kind":"Status","message":"x"}`)), "x")
}
