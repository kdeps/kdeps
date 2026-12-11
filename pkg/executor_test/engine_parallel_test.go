// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package executor_test

import (
	"encoding/json"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

// TestEngine_ExecuteParallelRequests runs many requests at once on one
// engine, as the HTTP server does. Each run builds its own graph and
// evaluator: no run crashes, and each answer has its own input (#1891).
func TestEngine_ExecuteParallelRequests(t *testing.T) {
	engine := executor.NewEngine(t.Context(), nil)
	// Hold each run after its evaluator is made, so the runs overlap.
	engine.SetAfterEvaluatorInitForTesting(func(*executor.Engine, *executor.ExecutionContext) {
		time.Sleep(300 * time.Millisecond)
	})
	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "par", Version: "1.0.0", TargetActionID: "echo"},
		Resources: []*domain.Resource{
			{ActionID: "first", APIResponse: &domain.APIResponseConfig{
				Success: true, Response: map[string]interface{}{"n": "{{ input('n') }}"},
			}},
			{ActionID: "echo", Requires: []string{"first"}, APIResponse: &domain.APIResponseConfig{
				Success: true, Response: map[string]interface{}{"got": "{{ input('n') }}"},
			}},
		},
	}
	const n = 10
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			want := strconv.Itoa(i)
			out, err := engine.Execute(workflow, &executor.RequestContext{
				Ctx: t.Context(), Method: "POST", Path: "/api", Body: map[string]interface{}{"n": want},
			})
			if !assert.NoError(t, err) {
				return
			}
			b, err := json.Marshal(out)
			require.NoError(t, err)
			assert.Contains(t, string(b), `"got":"`+want+`"`)
		})
	}
	wg.Wait()
}
