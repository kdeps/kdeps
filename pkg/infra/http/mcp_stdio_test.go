// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	httppkg "github.com/kdeps/kdeps/v3/pkg/infra/http"
)

func TestServeMCPStdio_LinesInLinesOut(t *testing.T) {
	wf := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "triage", Version: "1.0.0"},
		Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{
			Routes: []domain.Route{{Path: "/triage", Methods: []string{"POST"}}},
		}},
	}
	var got *httppkg.RequestContext
	exec := &MockWorkflowExecutor{executeFunc: func(_ *domain.Workflow, req interface{}) (interface{}, error) {
		got = req.(*httppkg.RequestContext)
		return map[string]any{"ok": true}, nil
	}}
	in := strings.NewReader(strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		``,
		`not json`,
		`{"jsonrpc":"2.0","id":"call","method":"tools/call","params":{"name":"triage","arguments":{"t":1}}}`,
	}, "\n"))
	var out bytes.Buffer
	require.NoError(t, httppkg.ServeMCPStdio(t.Context(), wf, exec, in, &out))

	byID := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &m), line)
		byID[string(mustJSON(t, m["id"]))] = m
	}
	require.Len(t, byID, 3, "initialize, the bad line and the call answer; the notification and the blank line do not")
	assert.Equal(t, "2025-06-18", byID["1"]["result"].(map[string]any)["protocolVersion"])
	assert.InDelta(t, -32600, byID["null"]["error"].(map[string]any)["code"], 0)
	assert.Equal(t, map[string]any{"ok": true}, byID[`"call"`]["result"].(map[string]any)["structuredContent"])
	require.NotNil(t, got)
	assert.Equal(t, "/triage", got.Path)
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}
