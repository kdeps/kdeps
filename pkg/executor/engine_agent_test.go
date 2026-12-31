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

package executor_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

// paramEchoAgentWorkflow is a sub-agent that reads the "greeting" param from its
// request body and echoes it back in the API response.
// Used to verify that parent params with expressions are evaluated before hand-off.
// We use "greeting" (not "name") because "name" is a reserved metadata field shorthand
// that resolves to the workflow name, which would mask query/body params.
const paramEchoAgentWorkflow = `apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: param-echo-agent
  version: "1.0.0"
  targetActionId: echo
deploy:
  runtime:
    timezone: "UTC"
resources:
  - actionId: echo
    name: Echo
    apiResponse:
      success: true
      response: "{{ get('greeting') }}"
`

// minimalAgentWorkflow is a simple workflow YAML that returns a fixed response.
const minimalAgentWorkflow = `apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: helper-agent
  version: "1.0.0"
  targetActionId: respond
deploy:
  runtime:
    timezone: "UTC"
resources:
  - actionId: respond
    name: Respond
    apiResponse:
      success: true
      response: "helper-result"
`

// TestExecuteAgent_MissingAgencyContext verifies that executeAgent returns an
// error when no AgentPaths are set on the execution context.
func TestExecuteAgent_MissingAgencyContext(t *testing.T) {
	eng := executor.NewEngine(context.Background(), slog.Default())

	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:           "caller",
			TargetActionID: "callHelper",
		},
		Settings: domain.WorkflowSettings{
			AgentSettings: domain.AgentSettings{
				Timezone: "UTC",
			},
		},
		Resources: []*domain.Resource{
			{
				APIVersion: "kdeps.io/v1",
				Kind:       "Resource",

				ActionID: "callHelper",
				Name:     "Call Helper",

				Agent: &domain.AgentCallConfig{
					Name:   "helper-agent",
					Params: map[string]interface{}{"key": "value"},
				},
			},
		},
	}

	// No AgentPaths set → should fail with a clear error.
	_, err := eng.Execute(workflow, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not run as an agent of an agency")
}

// TestExecuteAgent_AgentNotFound verifies the error when target agent name is not in AgentPaths.
func TestExecuteAgent_AgentNotFound(t *testing.T) {
	eng := executor.NewEngine(context.Background(

	// Inject empty AgentPaths (no agents registered).
	), slog.Default())

	eng.SetNewExecutionContextForAgency(map[string]string{})

	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:           "caller",
			TargetActionID: "callHelper",
		},
		Settings: domain.WorkflowSettings{
			AgentSettings: domain.AgentSettings{Timezone: "UTC"},
		},
		Resources: []*domain.Resource{
			{
				APIVersion: "kdeps.io/v1",
				Kind:       "Resource",

				ActionID: "callHelper",
				Name:     "Call Helper",

				Agent: &domain.AgentCallConfig{
					Name: "nonexistent-agent",
				},
			},
		},
	}

	_, err := eng.Execute(workflow, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nonexistent-agent")
}

// TestExecuteAgent_SubAgentExecution verifies that an agent resource call correctly
// loads and executes the target workflow.
func TestExecuteAgent_SubAgentExecution(t *testing.T) {
	// Write the helper agent's workflow to a temp file.
	dir := t.TempDir()
	helperWFPath := filepath.Join(dir, "helper-workflow.yml")
	require.NoError(t, os.WriteFile(helperWFPath, []byte(minimalAgentWorkflow), 0o600))

	eng := executor.NewEngine(context.Background(), slog.Default())
	eng.SetNewExecutionContextForAgency(map[string]string{
		"helper-agent": helperWFPath,
	})

	callerWorkflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:           "caller",
			TargetActionID: "callHelper",
		},
		Settings: domain.WorkflowSettings{
			AgentSettings: domain.AgentSettings{Timezone: "UTC"},
		},
		Resources: []*domain.Resource{
			{
				APIVersion: "kdeps.io/v1",
				Kind:       "Resource",

				ActionID: "callHelper",
				Name:     "Call Helper",

				Agent: &domain.AgentCallConfig{
					Name:   "helper-agent",
					Params: map[string]interface{}{"greeting": "hello"},
				},
			},
		},
	}

	result, err := eng.Execute(callerWorkflow, nil)
	require.NoError(t, err)
	assert.NotNil(t, result)
}

// TestSetNewExecutionContextForAgency verifies that AgentPaths are injected
// into execution contexts created by the engine.
func TestSetNewExecutionContextForAgency(t *testing.T) {
	agentPaths := map[string]string{
		"agent-a": "/path/to/a/workflow.yml",
		"agent-b": "/path/to/b/workflow.yml",
	}

	eng := executor.NewEngine(context.Background(), slog.Default())
	eng.SetNewExecutionContextForAgency(agentPaths)

	// The engine's newExecutionContext should now produce contexts with AgentPaths set.
	// We can verify this by running a workflow that checks AgentPaths via executeAgent
	// (the not-found error confirms AgentPaths was set).
	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:           "test",
			TargetActionID: "go",
		},
		Settings: domain.WorkflowSettings{
			AgentSettings: domain.AgentSettings{Timezone: "UTC"},
		},
		Resources: []*domain.Resource{
			{
				APIVersion: "kdeps.io/v1",
				Kind:       "Resource",
				ActionID:   "go", Name: "Go",
				Agent: &domain.AgentCallConfig{Name: "agent-a"},
			},
		},
	}

	_, err := eng.Execute(workflow, nil)
	// agent-a path doesn't actually exist, so we get a workflow parse error.
	// But it should NOT be "does not run as an agent of an agency" - that confirms AgentPaths was set.
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "does not run as an agent of an agency")
}

// TestExecuteAgent_ParamsExpressions_EvaluatedBeforeHandoff verifies the bug fix:
// params containing expressions like "{{ get('name') }}" must be resolved in the
// caller's context before being forwarded to the sub-agent as request body.
//
// Before the fix, the raw template string was passed verbatim, so the sub-agent's
// get('name') would return "{{ get('name') }}" instead of the actual value.
func TestExecuteAgent_ParamsExpressions_EvaluatedBeforeHandoff(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	echoPath := filepath.Join(dir, "echo-workflow.yml")
	require.NoError(t, os.WriteFile(echoPath, []byte(paramEchoAgentWorkflow), 0o600))

	eng := executor.NewEngine(context.Background(), slog.Default())
	eng.SetNewExecutionContextForAgency(map[string]string{
		"param-echo-agent": echoPath,
	})

	callerWorkflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:           "caller",
			TargetActionID: "callEcho",
		},
		Settings: domain.WorkflowSettings{
			AgentSettings: domain.AgentSettings{Timezone: "UTC"},
		},
		Resources: []*domain.Resource{
			{
				APIVersion: "kdeps.io/v1",
				Kind:       "Resource",

				ActionID: "callEcho",
				Name:     "Call Echo",

				// The expression "{{ get('greeting') }}" must be resolved to "Alice"
				// from the caller's query param before the sub-agent sees it.
				Agent: &domain.AgentCallConfig{
					Name:   "param-echo-agent",
					Params: map[string]interface{}{"greeting": "{{ get('greeting') }}"},
				},
			},
		},
	}

	// The caller receives "greeting=Alice" as a query parameter.
	req := &executor.RequestContext{
		Method: "GET",
		Query:  map[string]string{"greeting": "Alice"},
	}

	result, err := eng.Execute(callerWorkflow, req)
	require.NoError(t, err)
	// The engine unwraps apiResponse: {"success":true,"data":"Alice"} → "Alice".
	// Must be "Alice", not the unevaluated template "{{ get('greeting') }}".
	assert.Equal(t, "Alice", result)
}

// TestExecuteAgent_ParamsExpressions_StaticValueUnchanged verifies that a static
// (non-expression) param value is forwarded to the sub-agent unchanged.
func TestExecuteAgent_ParamsExpressions_StaticValueUnchanged(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	echoPath := filepath.Join(dir, "echo-workflow.yml")
	require.NoError(t, os.WriteFile(echoPath, []byte(paramEchoAgentWorkflow), 0o600))

	eng := executor.NewEngine(context.Background(), slog.Default())
	eng.SetNewExecutionContextForAgency(map[string]string{
		"param-echo-agent": echoPath,
	})

	callerWorkflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:           "caller",
			TargetActionID: "callEcho",
		},
		Settings: domain.WorkflowSettings{
			AgentSettings: domain.AgentSettings{Timezone: "UTC"},
		},
		Resources: []*domain.Resource{
			{
				APIVersion: "kdeps.io/v1",
				Kind:       "Resource",

				ActionID: "callEcho",
				Name:     "Call Echo",

				Agent: &domain.AgentCallConfig{
					Name:   "param-echo-agent",
					Params: map[string]interface{}{"greeting": "Bob"},
				},
			},
		},
	}

	result, err := eng.Execute(callerWorkflow, nil)
	require.NoError(t, err)
	assert.Equal(t, "Bob", result)
}

// TestExecuteAgent_ParamsExpressions_DefaultValue verifies that get() default values
// in params work: if the caller has no "name" param, the default kicks in.
func TestExecuteAgent_ParamsExpressions_DefaultValue(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := t.TempDir()
	echoPath := filepath.Join(dir, "echo-workflow.yml")
	require.NoError(t, os.WriteFile(echoPath, []byte(paramEchoAgentWorkflow), 0o600))

	eng := executor.NewEngine(context.Background(), slog.Default())
	eng.SetNewExecutionContextForAgency(map[string]string{
		"param-echo-agent": echoPath,
	})

	callerWorkflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:           "caller",
			TargetActionID: "callEcho",
		},
		Settings: domain.WorkflowSettings{
			AgentSettings: domain.AgentSettings{Timezone: "UTC"},
		},
		Resources: []*domain.Resource{
			{
				APIVersion: "kdeps.io/v1",
				Kind:       "Resource",

				ActionID: "callEcho",
				Name:     "Call Echo",

				// "World" is the default — no "greeting" param in the request.
				Agent: &domain.AgentCallConfig{
					Name: "param-echo-agent",
					Params: map[string]interface{}{
						"greeting": "{{ get('greeting', 'World') }}",
					},
				},
			},
		},
	}

	// No "greeting" in query params → default "World" should be used.
	req := &executor.RequestContext{
		Method: "GET",
		Query:  map[string]string{},
	}

	result, err := eng.Execute(callerWorkflow, req)
	require.NoError(t, err)
	assert.Equal(t, "World", result)
}

// The permission check of a step sees which agents called the agent of the
// step, so a bought agent that another agent calls can ask.
func TestExecuteAgent_StagePermissionSeesTheCalls(t *testing.T) {
	dir := t.TempDir()
	helper := filepath.Join(dir, "helper.yml")
	require.NoError(t, os.WriteFile(helper, []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: helper-agent, version: "1.0.0", targetActionId: run}
resources:
  - actionId: run
    agent: {name: inner}
`), 0o600))
	inner := filepath.Join(dir, "inner.yml")
	require.NoError(t, os.WriteFile(inner, []byte(minimalAgentWorkflow), 0o600))

	var seen [][]string
	executor.SetStagePermission(func(ctx context.Context, stage executor.Stage) error {
		seen = append(seen, append([]string{stage.Kind}, executor.AgentCallsFrom(ctx)...))
		return nil
	})
	t.Cleanup(func() { executor.SetStagePermission(nil) })

	eng := executor.NewEngine(context.Background(), slog.Default())
	eng.SetNewExecutionContextForAgency(map[string]string{"helper-agent": helper, "inner": inner})
	_, err := eng.Execute(&domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "caller", TargetActionID: "call"},
		Resources: []*domain.Resource{{
			ActionID: "call", Agent: &domain.AgentCallConfig{Name: "helper-agent"},
		}},
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"agent"}, {"agent", "caller", "helper-agent"}}, seen)
	var none context.Context
	assert.Empty(t, executor.AgentCallsFrom(none), "a caller with no run")
}
