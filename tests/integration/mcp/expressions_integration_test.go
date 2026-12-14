// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package mcp_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
)

// fakeToolModel is an OpenAI-compatible model that calls the tool name with
// args, then answers "TOOL SAID <the tool's result>".
func fakeToolModel(t *testing.T, name string, args map[string]any) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			_, _ = w.Write([]byte(`{"data":[{"id":"fake"}]}`))
			return
		}
		var body struct {
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		call, _ := json.Marshal(map[string]any{"name": name, "arguments": args})
		reply := string(call)
		if last := body.Messages[len(body.Messages)-1]; last.Role == "tool" {
			reply = "TOOL SAID " + toText(last.Content)
		}
		raw, _ := json.Marshal(map[string]any{
			"id": "x", "object": "chat.completion", "model": "fake",
			"choices": []any{map[string]any{"index": 0, "finish_reason": "stop",
				"message": map[string]any{"role": "assistant", "content": reply}}},
		})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func toText(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	raw, _ := json.Marshal(v)
	return string(raw)
}

// runChatTool runs a workflow whose chat step has the one tool, with the fake
// model, and returns the workflow output as JSON.
func runChatTool(t *testing.T, tool domain.Tool, args map[string]any) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	model := fakeToolModel(t, tool.Name, args)
	t.Setenv(executorLLM.OverrideURLEnv, model)
	wf := &domain.Workflow{
		APIVersion: "kdeps.io/v1",
		Kind:       "Workflow",
		Metadata:   domain.WorkflowMetadata{Name: "expr", Version: "1.0.0", TargetActionID: "ask"},
		Resources: []*domain.Resource{{
			ActionID: "ask",
			Chat:     &domain.ChatConfig{Model: "fake", Role: "user", Prompt: "go", Tools: []domain.Tool{tool}},
		}},
	}
	engine := executor.NewEngine(t.Context(), slog.Default())
	registry := executor.NewRegistry()
	registry.SetLLMExecutor(executorLLM.NewAdapter(t.Context(), model))
	engine.SetRegistry(registry)
	out, err := engine.Execute(wf, nil)
	require.NoError(t, err)
	raw, _ := json.Marshal(out)
	return string(raw)
}

// A chat tool's mcp: values are evaluated before the call: the server gets
// the token, not the {{ }} text.
func TestChatMCPTool_Expressions(t *testing.T) {
	t.Run("headers", func(t *testing.T) {
		url := startHTTPServer(t, []string{"MCP_TEST_TOKEN=tok"})
		t.Setenv("MCP_IT_TOKEN", "tok")
		out := runChatTool(t, domain.Tool{Name: "echo", Description: "Echo", MCP: &domain.MCPConfig{
			URL: url, Headers: map[string]string{"Authorization": "Bearer {{ env('MCP_IT_TOKEN') }}"},
		}}, map[string]any{"text": "through"})
		assert.Contains(t, out, "TOOL SAID through", "the server took the token")
	})
	t.Run("env", func(t *testing.T) {
		t.Setenv("MCP_IT_SOURCE", "from-expression")
		out := runChatTool(t, domain.Tool{Name: "getenv", Description: "Read a variable", MCP: &domain.MCPConfig{
			Server: testServerBin, Env: map[string]string{"MCP_IT_VALUE": "{{ env('MCP_IT_SOURCE') }}"},
		}}, map[string]any{"name": "MCP_IT_VALUE"})
		assert.Contains(t, out, "TOOL SAID from-expression")
		assert.NotContains(t, out, "env(")
	})
}

// kdeps doctor evaluates env() in mcp: values as the chat step does.
func TestDoctor_MCPHeaderExpression(t *testing.T) {
	url := startHTTPServer(t, []string{"MCP_TEST_TOKEN=tok"})
	mcpYAML := "url: " + url + "\nheaders:\n  Authorization: \"Bearer {{ env('MCP_IT_DOCTOR_TOKEN') }}\""
	dir := writeMCPProject(t, mcpYAML, "echo")

	t.Setenv("MCP_IT_DOCTOR_TOKEN", "tok")
	out, _ := doctor(t, dir)
	assert.Contains(t, out, "[PASS] MCP server "+url+": connected, has echo")

	t.Setenv("MCP_IT_DOCTOR_TOKEN", "wrong")
	out, err := doctor(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "answered 401", "a wrong token fails")
	assert.NotContains(t, out, "wrong", "the report does not show the value")
}
