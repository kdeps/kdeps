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

func TestServeA2AStdio_LinesInLinesOut(t *testing.T) {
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
		`{"jsonrpc":"2.0","id":1,"method":"agent/getCard"}`,
		`{"jsonrpc":"2.0","method":"notifications/ignored"}`,
		``,
		`not json`,
		`{"jsonrpc":"2.0","id":"send","method":"message/send","params":{"metadata":{"skill":"triage"},` +
			`"message":{"role":"user","messageId":"m","parts":[{"kind":"data","data":{"t":1}}]}}}`,
	}, "\n"))
	var out bytes.Buffer
	require.NoError(t, httppkg.ServeA2AStdio(t.Context(), wf, exec, in, &out))

	byID := map[string]map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &m), line)
		byID[string(mustJSON(t, m["id"]))] = m
	}
	require.Len(t, byID, 3, "the card, the bad line and the send answer; the notification and the blank line do not")
	card := byID["1"]["result"].(map[string]any)
	assert.Equal(t, "0.3.0", card["protocolVersion"])
	assert.NotContains(t, card, "url", "stdio has no host")
	assert.Equal(t, "triage", card["skills"].([]any)[0].(map[string]any)["id"])
	assert.InDelta(t, -32600, byID["null"]["error"].(map[string]any)["code"], 0)
	part := byID[`"send"`]["result"].(map[string]any)["parts"].([]any)[0].(map[string]any)
	assert.Equal(t, map[string]any{"ok": true}, part["data"])
	require.NotNil(t, got)
	assert.Equal(t, "/triage", got.Path)
	assert.Equal(t, map[string]any{"t": float64(1)}, got.Body)
}
