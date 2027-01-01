// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package executor_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

// BenchmarkEngineExecute runs one request through a five-step workflow of
// expressions and responses: the engine's own cost per request (graph,
// evaluator, expression evaluation, output), with no network or process.
func BenchmarkEngineExecute(b *testing.B) {
	engine := executor.NewEngine(b.Context(), nil)
	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "bench", Version: "1.0.0", TargetActionID: "reply"},
		Resources: []*domain.Resource{
			{ActionID: "a", APIResponse: &domain.APIResponseConfig{
				Success: true, Response: map[string]interface{}{"n": "{{ input('n') }}"},
			}},
			{ActionID: "b", Requires: []string{"a"}, APIResponse: &domain.APIResponseConfig{
				Success: true, Response: map[string]interface{}{"twice": "{{ input('n') + input('n') }}"},
			}},
			{ActionID: "c", Requires: []string{"a"}, APIResponse: &domain.APIResponseConfig{
				Success: true, Response: map[string]interface{}{"upper": "{{ upper(input('name')) }}"},
			}},
			{ActionID: "d", Requires: []string{"b", "c"}, APIResponse: &domain.APIResponseConfig{
				Success: true, Response: map[string]interface{}{"ok": "{{ len(input('name')) > 0 }}"},
			}},
			{ActionID: "reply", Requires: []string{"d"}, APIResponse: &domain.APIResponseConfig{
				Success: true, Response: map[string]interface{}{"name": "{{ input('name') }}", "n": "{{ input('n') }}"},
			}},
		},
	}
	req := func() *executor.RequestContext {
		return &executor.RequestContext{
			Ctx: b.Context(), Method: "POST", Path: "/api",
			Body: map[string]interface{}{"n": 21, "name": "kdeps"},
		}
	}
	out, err := engine.Execute(workflow, req())
	if err != nil {
		b.Fatal(err)
	}
	if got, _ := json.Marshal(out); !strings.Contains(string(got), `"name":"kdeps"`) {
		b.Fatalf("unexpected response %s", got)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err = engine.Execute(workflow, req()); err != nil {
			b.Fatal(err)
		}
	}
}
