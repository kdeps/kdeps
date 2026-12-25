// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http_test

import (
	"encoding/json"
	"errors"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	httppkg "github.com/kdeps/kdeps/v3/pkg/infra/http"
)

func mcpServer(t *testing.T, exec func(req *httppkg.RequestContext) (any, error)) *httppkg.Server {
	t.Helper()
	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "triage", Version: "1.0.0", Description: "Triage a ticket"},
		Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{
			MCP: &domain.MCPServerConfig{},
			Routes: []domain.Route{
				{Path: "/triage", Methods: []string{"POST"}, Description: "Triage one ticket"},
				{Path: "/v1/summary/run", Methods: []string{"POST"}},
				{Path: "/health-ish", Methods: []string{"GET"}},
			},
		}},
		Resources: []*domain.Resource{
			{ActionID: "a", Validations: &domain.ValidationsConfig{
				Routes:   []string{"/triage"},
				Required: []string{"ticket"},
				Rules: []domain.FieldRule{
					{Field: "ticket", Type: domain.FieldTypeString},
					{Field: "level", Type: domain.FieldTypeInteger},
				},
			}},
			{ActionID: "b", Validations: &domain.ValidationsConfig{
				Routes: []string{"/other"}, Required: []string{"x"},
			}},
		},
	}
	server, err := httppkg.NewServer(workflow, &MockWorkflowExecutor{
		executeFunc: func(_ *domain.Workflow, req interface{}) (interface{}, error) {
			return exec(req.(*httppkg.RequestContext))
		},
	}, slog.Default())
	require.NoError(t, err)
	server.SetupRoutes()
	return server
}

func rpc(t *testing.T, s *httppkg.Server, body string) (int, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	s.Router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodPost, "/mcp", strings.NewReader(body)))
	var m map[string]any
	if w.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &m), w.Body.String())
	}
	return w.Code, m
}

func TestMCPServer_InitializeAndList(t *testing.T) {
	s := mcpServer(t, func(*httppkg.RequestContext) (any, error) { return nil, nil })
	_, m := rpc(t, s, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	res := m["result"].(map[string]any)
	assert.Equal(t, "2025-03-26", res["protocolVersion"], "a version kdeps speaks is echoed")
	assert.Equal(t, "triage", res["serverInfo"].(map[string]any)["name"])
	_, m = rpc(t, s, `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`)
	assert.Equal(t, "2025-06-18", m["result"].(map[string]any)["protocolVersion"])

	code, _ := rpc(t, s, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	assert.Equal(t, stdhttp.StatusAccepted, code, "a notification gets no answer")

	_, m = rpc(t, s, `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`)
	tools := m["result"].(map[string]any)["tools"].([]any)
	require.Len(t, tools, 2, "one tool per POST route")
	first := tools[0].(map[string]any)
	assert.Equal(t, "triage", first["name"])
	assert.Equal(t, "Triage one ticket", first["description"])
	schema := first["inputSchema"].(map[string]any)
	assert.Equal(t, []any{"ticket"}, schema["required"])
	assert.Equal(t, map[string]any{"type": "integer"}, schema["properties"].(map[string]any)["level"])
	second := tools[1].(map[string]any)
	assert.Equal(t, "v1_summary_run", second["name"])
	assert.Equal(t, "Triage a ticket", second["description"], "the workflow description")
	assert.NotContains(t, second["inputSchema"].(map[string]any), "required")

	_, m = rpc(t, s, `{"jsonrpc":"2.0","id":4,"method":"ping"}`)
	assert.Equal(t, map[string]any{}, m["result"])
	_, m = rpc(t, s, `{"jsonrpc":"2.0","id":5,"method":"resources/list"}`)
	assert.InDelta(t, -32601, m["error"].(map[string]any)["code"], 0)
}

func TestMCPServer_CallRunsTheRoute(t *testing.T) {
	var got *httppkg.RequestContext
	s := mcpServer(t, func(req *httppkg.RequestContext) (any, error) {
		got = req
		if req.Body["fail"] != nil {
			return nil, errors.New("boom")
		}
		return map[string]any{"priority": "high"}, nil
	})
	_, m := rpc(
		t,
		s,
		`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"triage","arguments":{"ticket":"T-1"}}}`,
	)
	require.NotNil(t, got)
	assert.Equal(t, "POST", got.Method)
	assert.Equal(t, "/triage", got.Path)
	assert.Equal(t, map[string]any{"ticket": "T-1"}, got.Body)
	assert.JSONEq(t, `{"ticket":"T-1"}`, got.RawBody)
	res := m["result"].(map[string]any)
	assert.Equal(t, false, res["isError"])
	assert.Equal(t, map[string]any{"priority": "high"}, res["structuredContent"])
	assert.JSONEq(t, `{"priority":"high"}`, res["content"].([]any)[0].(map[string]any)["text"].(string))
	assert.InDelta(t, 7, m["id"], 0)

	_, m = rpc(t, s, `{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"triage","arguments":{"fail":1}}}`)
	res = m["result"].(map[string]any)
	assert.Equal(t, true, res["isError"], "a failed run is a tool error")
	text := res["content"].([]any)[0].(map[string]any)["text"]
	assert.Equal(t, "Internal server error", text, "over HTTP the cause is in the log, as for the route")

	_, m = rpc(t, s, `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"nope"}}`)
	assert.InDelta(t, -32602, m["error"].(map[string]any)["code"], 0)
	_, m = rpc(t, s, `{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{}}`)
	assert.InDelta(t, -32602, m["error"].(map[string]any)["code"], 0)
}

func TestMCPServer_BadRequestsAndMethods(t *testing.T) {
	s := mcpServer(t, func(*httppkg.RequestContext) (any, error) { return nil, nil })
	_, m := rpc(t, s, `not json`)
	assert.InDelta(t, -32600, m["error"].(map[string]any)["code"], 0)
	_, m = rpc(t, s, `{"id":1,"method":"ping"}`)
	assert.InDelta(t, -32600, m["error"].(map[string]any)["code"], 0, "jsonrpc 2.0 is required")

	w := httptest.NewRecorder()
	s.Router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodGet, "/mcp", nil))
	assert.Equal(t, stdhttp.StatusMethodNotAllowed, w.Code, "no server stream")
	w = httptest.NewRecorder()
	s.Router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodDelete, "/mcp", nil))
	assert.Equal(t, stdhttp.StatusOK, w.Code)
}
