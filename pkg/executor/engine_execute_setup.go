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
	"errors"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/events"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
)

// taskExpander rewrites a request body when it names a prompt or a skill.
// Nil leaves every body unchanged. cmd installs agent.ExpandTaskBody.
//
//nolint:gochecknoglobals // installed once at startup by the command that owns the engine
var taskExpander func(map[string]any) error

// SetTaskExpander installs the prompt and skill expander for Engine.Execute.
// API, MCP, and A2A all reach Execute, so one hook covers those transports.
func SetTaskExpander(fn func(map[string]any) error) {
	taskExpander = fn
}

// resolveExecuteRequest extracts the request context and session ID from the Execute argument.
func (e *Engine) resolveExecuteRequest(req interface{}) (*RequestContext, string, error) {
	if req == nil {
		return nil, "", nil
	}
	reqCtx, ok := req.(*RequestContext)
	if !ok {
		return nil, "", errors.New("invalid request context type")
	}
	if taskExpander != nil && reqCtx.Body != nil {
		if err := taskExpander(reqCtx.Body); err != nil {
			return nil, "", err
		}
	}
	sessionID := ""
	if reqCtx.SessionID != "" {
		sessionID = reqCtx.SessionID
	}
	return reqCtx, sessionID, nil
}

// ensureNewExecutionContextFactory installs the default context factory when unset.
func (e *Engine) ensureNewExecutionContextFactory() {
	if e.newExecutionContext != nil {
		return
	}
	e.newExecutionContext = defaultExecutionContext
}

// setupExecutionContext wires request data, resources, file input, and agent
// memory store into the execution context.
func (e *Engine) setupExecutionContext(
	ctx *ExecutionContext,
	workflow *domain.Workflow,
	reqCtx *RequestContext,
) {
	ctx.Request = reqCtx
	if reqCtx != nil && ctx.Session != nil {
		reqCtx.SessionID = ctx.Session.SessionID
	}
	for _, resource := range workflow.Resources {
		ctx.Resources[resource.ActionID] = resource
	}
	e.propagateFileInput(ctx, workflow, reqCtx)
	e.propagatePrefixedInputs(ctx, workflow)
	ctx.AgentMemoryStore = e.agentMemoryStore
}

// propagatePrefixedInputs records github: and skill: input sources on the context.
func (e *Engine) propagatePrefixedInputs(ctx *ExecutionContext, workflow *domain.Workflow) {
	if workflow == nil || workflow.Settings.Input == nil {
		return
	}
	for _, s := range workflow.Settings.Input.Sources {
		if strings.HasPrefix(s, domain.InputSourceGitHub+":") {
			ctx.InputGitHubRefs = append(ctx.InputGitHubRefs, strings.TrimPrefix(s, domain.InputSourceGitHub+":"))
		}
		if strings.HasPrefix(s, domain.InputSourceSkill+":") {
			name := strings.TrimPrefix(s, domain.InputSourceSkill+":")
			ctx.InputSkillNames = append(ctx.InputSkillNames, name)
		}
	}
	if e.loadSkillBody != nil {
		for _, name := range ctx.InputSkillNames {
			if body := e.loadSkillBody(name); body != "" {
				if ctx.InputSkillBodies == nil {
					ctx.InputSkillBodies = map[string]string{}
				}
				ctx.InputSkillBodies[name] = body
			}
		}
	}
}

// propagateFileInput copies file content and path from the request body into context fields.
func (e *Engine) propagateFileInput(
	ctx *ExecutionContext,
	workflow *domain.Workflow,
	reqCtx *RequestContext,
) {
	if reqCtx == nil || workflow.Settings.Input == nil || !workflow.Settings.Input.HasFileSource() {
		return
	}
	body := reqCtx.Body
	if body == nil {
		return
	}
	if content, ok := body["content"].(string); ok {
		ctx.InputFileContent = content
	}
	if path, ok := body["path"].(string); ok {
		ctx.InputFilePath = path
	}
}

// initWorkflowEvaluator creates the expression evaluator for the workflow run.
func (e *Engine) initWorkflowEvaluator(ctx *ExecutionContext) error {
	if ctx.API == nil {
		return errors.New("execution context API is nil")
	}
	e.evaluator = expression.NewEvaluator(ctx.API)
	if e.afterEvaluatorInit != nil {
		e.afterEvaluatorInit(e, ctx)
	}
	if e.evaluator != nil {
		e.evaluator.SetDebugMode(e.debugMode)
	}
	return nil
}

// prepareWorkflowExecution builds the graph, emits workflow.started, and resolves execution order.
func (e *Engine) prepareWorkflowExecution(
	workflow *domain.Workflow,
	ctx *ExecutionContext,
) ([]*domain.Resource, string, error) {
	if buildErr := e.BuildGraph(workflow); buildErr != nil {
		return nil, "", domain.NewError(
			domain.ErrCodeExecutionFailed,
			"failed to build dependency graph",
			buildErr,
		)
	}

	e.emitWorkflow(ctx, events.WorkflowStarted(workflow.Metadata.Name))
	targetActionID := workflow.Metadata.TargetActionID

	for _, res := range workflow.Resources {
		e.logger.Debug("Resource in workflow",
			"action_id", res.ActionID,
			"name", res.Name)
	}

	resources, err := e.graph.GetExecutionOrder(targetActionID)
	if err != nil {
		e.logger.Error("Failed to get execution order",
			"target_action_id", targetActionID,
			"error", err)
		return nil, "", domain.NewError(
			domain.ErrCodeExecutionFailed,
			"failed to determine execution order",
			err,
		)
	}

	e.logger.Info("Building execution graph", withRequestID(ctx,
		"total_resources", len(workflow.Resources),
		"target_action_id", targetActionID,
		"resources_to_execute", len(resources))...)
	return resources, targetActionID, nil
}
