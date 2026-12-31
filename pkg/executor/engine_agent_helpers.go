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

package executor

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	parseryaml "github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

func resolveAgentPath(cfg *domain.AgentCallConfig, ctx *ExecutionContext) (string, error) {
	kdeps_debug.Log("enter: resolveAgentPath")
	if ctx.AgentPaths == nil {
		return "", fmt.Errorf(
			"cannot call agent %q: this workflow does not run as an agent of an agency. "+
				"Run the agency: kdeps run FOLDER, where FOLDER has the agency.yaml",
			cfg.Name,
		)
	}

	agentPath, ok := ctx.AgentPaths[cfg.Name]
	if !ok {
		return "", fmt.Errorf(
			"agent %q not found in the agency%s (agents: %s)",
			cfg.Name,
			suggest.Hint(cfg.Name, agentPathKeys(ctx.AgentPaths)),
			strings.Join(agentPathKeys(ctx.AgentPaths), ", "),
		)
	}
	return agentPath, nil
}

func parseAgentWorkflow(agentPath, agentName string) (*domain.Workflow, error) {
	kdeps_debug.Log("enter: parseAgentWorkflow")
	schemaValidator, err := newSchemaValidatorFunc()
	if err != nil {
		return nil, fmt.Errorf("failed to create schema validator for agent %q: %w", agentName, err)
	}
	exprParser := expression.NewParser()
	yamlParser := parseryaml.NewParser(schemaValidator, exprParser)

	workflow, err := yamlParser.ParseWorkflow(agentPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse agent %q workflow: %w", agentName, err)
	}
	return workflow, nil
}

func evaluateAgentParams(
	e *Engine,
	cfg *domain.AgentCallConfig,
	ctx *ExecutionContext,
) (map[string]interface{}, error) {
	kdeps_debug.Log("enter: evaluateAgentParams")
	rawParams := cfg.Params
	if rawParams == nil {
		rawParams = make(map[string]interface{})
	}
	var evaluatedParams interface{}
	var evalErr error
	if agentParamsEvaluateFunc != nil {
		evaluatedParams, evalErr = agentParamsEvaluateFunc(e, rawParams, ctx)
	} else {
		evaluatedParams, evalErr = e.evaluateFallback(rawParams, ctx)
	}
	if evalErr != nil {
		return nil, fmt.Errorf("failed to evaluate params for agent %q: %w", cfg.Name, evalErr)
	}
	params, _ := evaluatedParams.(map[string]interface{})
	if params == nil {
		params = make(map[string]interface{})
	}
	return params, nil
}

func buildAgentRequestContext(params map[string]interface{}) *RequestContext {
	kdeps_debug.Log("enter: buildAgentRequestContext")
	return &RequestContext{
		Method: httpMethodPost,
		Body:   params,

		agentCall: true,
	}
}

// evaluateAgentName returns cfg with the name evaluated, so an agent can pick
// the next one: name: "{{ get('agent') }}".
func (e *Engine) evaluateAgentName(
	cfg *domain.AgentCallConfig,
	ctx *ExecutionContext,
) (*domain.AgentCallConfig, error) {
	if !strings.Contains(cfg.Name, "{{") {
		return cfg, nil
	}
	value, err := e.evaluateFallback(cfg.Name, ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate agent.name %s: %w", cfg.Name, err)
	}
	name := ""
	if value != nil {
		name = strings.TrimSpace(fmt.Sprint(value))
	}
	if name == "" {
		return nil, fmt.Errorf("agent.name %s is empty (agents: %s)",
			cfg.Name, strings.Join(agentPathKeys(ctx.AgentPaths), ", "))
	}
	return &domain.AgentCallConfig{Name: name, Params: cfg.Params}, nil
}

// maxAgentCalls is how deep agents can call each other. A longer chain is
// taken as agents that call each other with no end.
const maxAgentCalls = 16

type agentCallsKey struct{}

// AgentCallsFrom lists the agents that wait for each other in ctx, the entry
// agent first and the agent whose steps run now last. It is empty for the
// steps of the agent that kdeps runs itself.
func AgentCallsFrom(ctx context.Context) []string {
	if ctx == nil {
		return nil
	}
	calls, _ := ctx.Value(agentCallsKey{}).([]string)
	return calls
}

// WithAgentCalls is ctx for the steps of the last agent of calls, which the
// agents before it called.
func WithAgentCalls(ctx context.Context, calls ...string) context.Context {
	return context.WithValue(ctx, agentCallsKey{}, calls)
}

// withAgentCall adds name to the agents that wait for each other in ctx. It
// fails when the chain is too long.
func withAgentCall(ctx *ExecutionContext, name string) (context.Context, error) {
	calls, _ := ctx.Ctx.Value(agentCallsKey{}).([]string)
	if len(calls) == 0 && ctx.Workflow != nil {
		calls = []string{ctx.Workflow.Metadata.Name}
	}
	calls = append(slices.Clone(calls), name)
	if len(calls) > maxAgentCalls {
		return nil, fmt.Errorf(
			"agents call each other with no end: %s, ... (%d calls deep). "+
				"Give an agent: step in the circle a validations.skip condition",
			strings.Join(calls[:4], " -> "), maxAgentCalls)
	}
	return WithAgentCalls(ctx.Ctx, calls...), nil
}

// agentAnswer is what an agent answered: its response:, or an error with its
// message and statusCode when it answered with success: false.
func agentAnswer(workflow *domain.Workflow, result interface{}) (interface{}, error) {
	answer, ok := result.(map[string]interface{})
	data, hasData := answer[contextFieldData]
	if !ok || !hasData || !answersWithAPIResponse(workflow) {
		return unwrapStepAnswer(answer, result), nil
	}
	if failure := failedAnswer(result); failure != nil {
		name := workflow.Metadata.Name
		return nil, fmt.Errorf("agent %s: %w", name, failure.WithDetails("agent", name))
	}
	if hasResponseHeaders(answer) {
		return result, nil
	}
	return data, nil
}

// failedAnswer is the error of an apiResponse that answered with success:
// false, with its message, statusCode and response:. It is nil for any other
// result.
func failedAnswer(result interface{}) *domain.AppError {
	answer, _ := result.(map[string]interface{})
	data, hasData := answer[contextFieldData]
	if success, isBool := answer["success"].(bool); !hasData || !isBool || success {
		return nil
	}
	meta, _ := answer["_meta"].(map[string]interface{})
	status, _ := meta[responseStatusKey].(int)
	return domain.NewAPIFailure(data, status).WithDetails("response", data)
}

// unwrapStepAnswer is the data of a target step that is no apiResponse but
// answers in the same form, such as a component.
func unwrapStepAnswer(answer map[string]interface{}, result interface{}) interface{} {
	_, hasSuccess := answer["success"]
	data, hasData := answer[contextFieldData]
	if hasSuccess && hasData && !hasResponseHeaders(answer) {
		return data
	}
	return result
}

// answersWithAPIResponse reports whether the target step of the workflow is
// an apiResponse.
func answersWithAPIResponse(workflow *domain.Workflow) bool {
	for _, r := range workflow.Resources {
		if r != nil && r.ActionID == workflow.Metadata.TargetActionID && r.APIResponse != nil {
			return true
		}
	}
	return false
}

func createAgentSubEngine(callCtx context.Context, e *Engine, ctx *ExecutionContext) *Engine {
	kdeps_debug.Log("enter: createAgentSubEngine")
	subEngine := NewEngine(callCtx, e.logger)
	subEngine.SetRegistry(e.registry)
	subEngine.SetDebugMode(e.debugMode)
	subEngine.SetQuietSteps(e.quietSteps)
	subEngine.SetNewExecutionContextForAgency(ctx.AgentPaths)
	// kdeps run --events and --memory cover the whole agency.
	subEngine.emitter = e.emitter
	subEngine.agentMemoryStore = e.agentMemoryStore
	subEngine.skillText = e.skillText
	return subEngine
}

// agentPathKeys returns the sorted map keys for error messages.
func agentPathKeys(m map[string]string) []string {
	kdeps_debug.Log("enter: agentPathKeys")
	return slices.Sorted(maps.Keys(m))
}
