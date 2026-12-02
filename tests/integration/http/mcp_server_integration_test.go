// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http_integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	httppkg "github.com/kdeps/kdeps/v3/pkg/infra/http"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// engineAdapter runs the HTTP request context on the real engine.
type engineAdapter struct{ eng *executor.Engine }

func (a engineAdapter) Execute(wf *domain.Workflow, req interface{}) (interface{}, error) {
	r := req.(*httppkg.RequestContext)
	return a.eng.Execute(wf, &executor.RequestContext{
		Method: r.Method, Path: r.Path, Headers: r.Headers, Query: r.Query, Body: r.Body, RawBody: r.RawBody,
	})
}

// TestMCPServer_CallRunsAParsedWorkflow parses a workflow with apiServer.mcp
// and calls its route as an MCP tool on the real engine.
func TestMCPServer_CallRunsAParsedWorkflow(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "resources"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: triage
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    routes: [{path: /triage, methods: [POST]}]
    mcp: {}
`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "reply.yaml"), []byte(`actionId: reply
name: Reply
validations: {required: [ticket]}
apiResponse:
  success: true
  response:
    ticket: "{{ input('ticket') }}"
`), 0o600))
	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	wf, err := yaml.NewParser(sv, expression.NewParser()).ParseWorkflow(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)
	require.NotNil(t, wf.Settings.APIServer.MCP, "apiServer.mcp parses")

	srv, err := httppkg.NewServer(wf, engineAdapter{executor.NewEngine(context.Background(), slog.Default())},
		slog.Default())
	require.NoError(t, err)
	srv.SetupRoutes()
	ts := httptest.NewServer(srv.Router)
	defer ts.Close()

	resp, err := stdhttp.Post(ts.URL+"/mcp", "application/json", strings.NewReader( //nolint:noctx // test
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"triage","arguments":{"ticket":"T-7"}}}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	var m map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&m))
	res, ok := m["result"].(map[string]any)
	require.True(t, ok, "%v", m)
	assert.Equal(t, false, res["isError"])
	assert.Contains(t, res["content"].([]any)[0].(map[string]any)["text"], "T-7")
}

// triageWorkflow is a one-route workflow whose reply echoes input('ticket').
func triageWorkflow(t *testing.T) *domain.Workflow {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "resources"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: triage
  version: "1.0.0"
  targetActionId: reply
deploy:
  apiServer:
    routes: [{path: /triage, methods: [POST]}]
`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "reply.yaml"), []byte(`actionId: reply
name: Reply
apiResponse:
  success: true
  response:
    ticket: "{{ input('ticket') }}"
`), 0o600))
	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	wf, err := yaml.NewParser(sv, expression.NewParser()).ParseWorkflow(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)
	return wf
}

// TestMCPStdio_CallRunsAParsedWorkflow serves the same workflow on JSON-RPC
// lines, as kdeps run --mcp does, and calls the tool on the real engine.
func TestMCPStdio_CallRunsAParsedWorkflow(t *testing.T) {
	wf := triageWorkflow(t)
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call",` +
		`"params":{"name":"triage","arguments":{"ticket":"T-8"}}}` + "\n")
	var out bytes.Buffer
	eng := engineAdapter{executor.NewEngine(context.Background(), slog.Default())}
	require.NoError(t, httppkg.ServeMCPStdio(t.Context(), wf, eng, in, &out))
	var m map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &m), out.String())
	res, ok := m["result"].(map[string]any)
	require.True(t, ok, "%v", m)
	assert.Equal(t, map[string]any{"ticket": "T-8"}, res["structuredContent"])
}

// TestA2AStdio_SendRunsAParsedWorkflow serves the same workflow on JSON-RPC
// lines, as kdeps run --a2a does, and message/send runs it on the real engine.
func TestA2AStdio_SendRunsAParsedWorkflow(t *testing.T) {
	wf := triageWorkflow(t)
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"message/send","params":{"metadata":{"skill":"triage"},` +
		`"message":{"role":"user","messageId":"m","parts":[{"kind":"data","data":{"ticket":"T-8"}}]}}}` + "\n")
	var out bytes.Buffer
	eng := engineAdapter{executor.NewEngine(context.Background(), slog.Default())}
	require.NoError(t, httppkg.ServeA2AStdio(t.Context(), wf, eng, in, &out))
	var m map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &m), out.String())
	res, ok := m["result"].(map[string]any)
	require.True(t, ok, "%v", m)
	part := res["parts"].([]any)[0].(map[string]any)
	assert.Equal(t, "data", part["kind"])
	assert.Equal(t, map[string]any{"ticket": "T-8"}, part["data"])
}
