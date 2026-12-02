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

func discoveryServer(
	t *testing.T,
	routes []domain.Route,
	exec func(*httppkg.RequestContext) (any, error),
) *httppkg.Server {
	t.Helper()
	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "triage", Version: "1.2.0", Description: "Triage a support ticket"},
		Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{
			MCP: &domain.MCPServerConfig{}, A2A: &domain.A2AServerConfig{}, Routes: routes,
		}},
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

func getCard(t *testing.T, s *httppkg.Server, path string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(stdhttp.MethodGet, "http://agent.example:16395"+path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.Router.ServeHTTP(w, req)
	return w
}

func oneRoute() []domain.Route {
	return []domain.Route{{Path: "/triage", Methods: []string{"POST"}, Description: "Triage one ticket"}}
}

func TestMCPServerCard_PathsAndFields(t *testing.T) {
	s := discoveryServer(t, oneRoute(), func(*httppkg.RequestContext) (any, error) { return nil, nil })
	var first string
	for _, p := range []string{
		"/mcp/server-card", "/.well-known/mcp/server-card.json", "/.well-known/mcp-server-card.json", "/.well-known/mcp.json",
	} {
		w := getCard(t, s, p, nil)
		require.Equal(t, stdhttp.StatusOK, w.Code, p)
		if first == "" {
			first = w.Body.String()
		}
		assert.JSONEq(t, first, w.Body.String(), "every path serves the same card")
		assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "ETag", w.Header().Get("Access-Control-Expose-Headers"))
	}
	var card map[string]any
	require.NoError(t, json.Unmarshal([]byte(first), &card))
	assert.Equal(t, "https://static.modelcontextprotocol.io/schemas/v1/server-card.schema.json", card["$schema"])
	assert.Equal(t, "local.kdeps/triage", card["name"])
	assert.Equal(t, "1.2.0", card["version"])
	assert.Equal(t, "Triage a support ticket", card["description"])
	remote := card["remotes"].([]any)[0].(map[string]any)
	assert.Equal(t, "streamable-http", remote["type"])
	assert.Equal(t, "http://agent.example:16395/mcp", remote["url"])

	w := getCard(t, s, "/mcp/server-card", map[string]string{"Accept": "application/mcp-server-card+json"})
	assert.Equal(t, "application/mcp-server-card+json", w.Header().Get("Content-Type"))
	etag := w.Header().Get("ETag")
	require.NotEmpty(t, etag)
	assert.Equal(
		t,
		stdhttp.StatusNotModified,
		getCard(t, s, "/mcp/server-card", map[string]string{"If-None-Match": etag}).Code,
	)
}

func TestA2AAgentCard(t *testing.T) {
	s := discoveryServer(t, oneRoute(), func(*httppkg.RequestContext) (any, error) { return nil, nil })
	for _, p := range []string{"/.well-known/agent-card.json", "/.well-known/agent.json"} {
		w := getCard(t, s, p, nil)
		require.Equal(t, stdhttp.StatusOK, w.Code, p)
		var card map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &card))
		assert.Equal(t, "0.3.0", card["protocolVersion"])
		assert.Equal(t, "JSONRPC", card["preferredTransport"])
		assert.Equal(t, "http://agent.example:16395/a2a", card["url"])
		skill := card["skills"].([]any)[0].(map[string]any)
		assert.Equal(t, "triage", skill["id"])
		assert.Equal(t, "Triage one ticket", skill["description"])
		bearer := card["securitySchemes"].(map[string]any)["bearer"].(map[string]any)
		assert.Equal(t, "http", bearer["type"])
		assert.Equal(t, "Bearer", bearer["scheme"])
	}
}

func a2a(t *testing.T, s *httppkg.Server, body string) map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	s.Router.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodPost, "/a2a", strings.NewReader(body)))
	var m map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &m), w.Body.String())
	return m
}

func TestA2A_MessageSend(t *testing.T) {
	var got *httppkg.RequestContext
	s := discoveryServer(t, oneRoute(), func(req *httppkg.RequestContext) (any, error) {
		got = req
		if req.Body["fail"] != nil {
			return nil, errors.New("model offline")
		}
		return map[string]any{"priority": "high"}, nil
	})
	m := a2a(t, s, `{"jsonrpc":"2.0","id":1,"method":"message/send","params":{"message":{"role":"user","messageId":"m1",
		"contextId":"c1","kind":"message","parts":[{"kind":"text","text":"printer on fire"},{"kind":"data","data":{"ticket":"T-9"}}]}}}`)
	res := m["result"].(map[string]any)
	assert.Equal(t, "message", res["kind"])
	assert.Equal(t, "agent", res["role"])
	assert.Equal(t, "c1", res["contextId"])
	part := res["parts"].([]any)[0].(map[string]any)
	assert.Equal(t, "data", part["kind"])
	assert.Equal(t, map[string]any{"priority": "high"}, part["data"])
	assert.Equal(t, "/triage", got.Path)
	assert.Equal(t, map[string]any{"ticket": "T-9", "message": "printer on fire"}, got.Body)

	m = a2a(t, s, `{"jsonrpc":"2.0","id":2,"method":"message/send","params":{"message":{"role":"user","messageId":"m2",
		"kind":"message","parts":[{"kind":"data","data":{"fail":true}}]}}}`)
	task := m["result"].(map[string]any)
	assert.Equal(t, "task", task["kind"])
	assert.Equal(t, "failed", task["status"].(map[string]any)["state"])

	for method, code := range map[string]float64{"message/stream": -32004, "tasks/get": -32001, "nope": -32601} {
		m = a2a(t, s, `{"jsonrpc":"2.0","id":3,"method":"`+method+`","params":{}}`)
		assert.InDelta(t, code, m["error"].(map[string]any)["code"], 0, method)
	}
	m = a2a(t, s, `{"jsonrpc":"2.0","id":4,"method":"message/send","params":{}}`)
	assert.InDelta(t, -32602, m["error"].(map[string]any)["code"], 0)

	m = a2a(t, s, `{"jsonrpc":"2.0","id":5,"method":"agent/getCard"}`)
	card := m["result"].(map[string]any)
	assert.Equal(t, "0.3.0", card["protocolVersion"])
	assert.Equal(t, "triage", card["skills"].([]any)[0].(map[string]any)["id"])
}

func TestA2A_SkillChoice(t *testing.T) {
	routes := []domain.Route{
		{Path: "/triage", Methods: []string{"POST"}},
		{Path: "/summary", Methods: []string{"POST"}},
	}
	var path string
	s := discoveryServer(t, routes, func(req *httppkg.RequestContext) (any, error) {
		path = req.Path
		return "ok", nil
	})
	m := a2a(t, s, `{"jsonrpc":"2.0","id":1,"method":"message/send","params":{"message":{"role":"user","messageId":"m",
		"kind":"message","parts":[{"kind":"text","text":"hi"}]}}}`)
	assert.Contains(t, m["error"].(map[string]any)["message"], "set metadata.skill to one of: triage, summary")
	m = a2a(t, s, `{"jsonrpc":"2.0","id":2,"method":"message/send","params":{"metadata":{"skill":"summary"},
		"message":{"role":"user","messageId":"m","kind":"message","parts":[{"kind":"text","text":"hi"}]}}}`)
	assert.Equal(t, "/summary", path)
	assert.Equal(t, "ok", m["result"].(map[string]any)["parts"].([]any)[0].(map[string]any)["text"])
}
