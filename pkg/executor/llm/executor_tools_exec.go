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

package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/toolbudget"
)

func (e *Executor) executeToolCalls(
	toolCalls []map[string]interface{},
	toolDefinitions []domain.Tool,
	ctx *executor.ExecutionContext,
	guard *callGuard,
) ([]map[string]interface{}, error) {
	kdeps_debug.Log("enter: executeToolCalls")
	results := make([]map[string]interface{}, 0, len(toolCalls))

	// Create tool name to definition map
	toolMap := make(map[string]domain.Tool)
	for _, tool := range toolDefinitions {
		toolMap[tool.Name] = tool
	}

	subagents := e.startSubagents(ctx, toolCalls, toolMap, guard)
	for i, toolCall := range toolCalls {
		toolName, arguments, toolCallID, ok := parseToolCallFunction(toolCall)
		if !ok {
			continue
		}

		toolDef, exists := toolMap[toolName]
		if !exists {
			e.logToolCall(ctx, toolName, 0, errors.New("the chat has no such tool"))
			results = append(results, map[string]interface{}{
				"tool_call_id": toolCallID,
				fieldName:      toolName,
				fieldError:     fmt.Sprintf("tool %q not found", toolName),
			})
			continue
		}

		if answered := guard.answer(toolName, arguments, toolCallID); answered != nil {
			results = append(results, answered)
			continue
		}

		result, took, execErr := e.runOrWait(subagents[i], toolDef, arguments, ctx)
		e.logToolCall(ctx, toolName, took, execErr)
		if guard != nil && !toolbudget.ReadOnly(toolName) {
			guard.changed(toolName, arguments) // also after an error: it may have done a part
		}
		if execErr == nil {
			guard.remember(toolName, arguments, result)
		}
		if execErr != nil {
			results = append(results, guard.failed(toolName, arguments, toolCallID, execErr))
			continue
		}

		results = append(results, map[string]interface{}{
			"tool_call_id":   toolCallID,
			fieldName:        toolName,
			jsonFieldContent: result,
		})
	}

	if executeToolCallsErrInjector != nil {
		if injErr := executeToolCallsErrInjector(); injErr != nil {
			return nil, injErr
		}
	}
	return results, nil
}

func parseToolCallFunction(toolCall map[string]interface{}) (string, string, interface{}, bool) {
	function, okFunc := toolCall[fieldFunction].(map[string]interface{})
	if !okFunc {
		return "", "", nil, false
	}
	toolName, okName := function[fieldName].(string)
	if !okName {
		return "", "", nil, false
	}
	toolArgs, okArgs := function["arguments"].(string)
	if !okArgs {
		return "", "", nil, false
	}
	var toolCallID interface{}
	if id, hasID := toolCall["id"]; hasID {
		toolCallID = id
	}
	return toolName, toolArgs, toolCallID, true
}

// executeTool executes a single tool — either via an MCP server or a kdeps resource.
func (e *Executor) executeTool(
	tool domain.Tool,
	argumentsJSON string,
	ctx *executor.ExecutionContext,
) (interface{}, error) {
	kdeps_debug.Log("enter: executeTool")
	args, err := e.parseToolArguments(argumentsJSON)
	if err != nil {
		return nil, err
	}

	// Direct execute function (agent mode / registry tools) — takes priority
	if tool.Execute != nil {
		result, execErr := tool.Execute(args)
		if execErr != nil {
			return nil, fmt.Errorf("tool execute failed: %w", execErr)
		}
		return result, nil
	}

	if args, err = checkToolArgs(tool, args); err != nil {
		return nil, err
	}

	// MCP tool: the mcp_call kdeps API tool calls the server's tool.
	if tool.MCP != nil {
		result, mcpErr := callMCPTool(ctx.Ctx, tool.MCP, tool.Name, args)
		if mcpErr != nil {
			return nil, fmt.Errorf("MCP tool execution failed: %w", mcpErr)
		}
		return result, nil
	}

	// A2A skill: the a2a_call kdeps API tool calls the agent's skill.
	if tool.A2A != nil {
		result, a2aErr := callA2ATool(ctx.Ctx, tool.A2A, tool.Name, args)
		if a2aErr != nil {
			return nil, fmt.Errorf("A2A tool execution failed: %w", a2aErr)
		}
		return result, nil
	}

	if tool.Component != "" {
		return e.runToolComponent(tool, args, ctx)
	}

	return e.runToolResource(tool, args, ctx)
}

// runToolResource runs the kdeps resource of a tool with the model's
// arguments. A later step reads the last result with get(), as for any other
// step.
func (e *Executor) runToolResource(
	tool domain.Tool, args map[string]any, ctx *executor.ExecutionContext,
) (interface{}, error) {
	if scriptErr := e.validateToolScript(tool); scriptErr != nil {
		return nil, scriptErr
	}

	resource, err := e.lookupToolResource(tool, ctx)
	if err != nil {
		return nil, err
	}

	callCtx, err := ctx.ForTool(tool.Name, args, slices.Collect(maps.Keys(tool.Parameters)))
	if err != nil {
		return nil, err
	}

	toolExec := e.tools()
	if toolExec == nil {
		return nil, errors.New("tool executor not available (tools cannot be executed)")
	}

	result, err := toolExec.ExecuteResource(resource, callCtx)
	if err != nil {
		return nil, fmt.Errorf("tool resource execution failed: %w", err)
	}

	ctx.SetOutput(resource.ActionID, result)

	return e.normalizeToolResult(result), nil
}

// runToolComponent runs a component under tools.components as a component:
// step does. The model's arguments are its with: values, as plain data.
func (e *Executor) runToolComponent(
	tool domain.Tool, args map[string]any, ctx *executor.ExecutionContext,
) (interface{}, error) {
	toolExec := e.tools()
	if toolExec == nil {
		return nil, errors.New("tool executor not available (tools cannot be executed)")
	}
	callCtx, err := ctx.ForTool(tool.Name, args, slices.Collect(maps.Keys(tool.Parameters)))
	if err != nil {
		return nil, err
	}
	result, err := toolExec.ExecuteResource(&domain.Resource{
		ActionID:  tool.Name,
		Name:      tool.Name,
		Component: &domain.ComponentCallConfig{Name: tool.Component, With: args, Literal: true},
	}, callCtx)
	if err != nil {
		return nil, fmt.Errorf("tool component execution failed: %w", err)
	}
	return e.normalizeToolResult(result), nil
}

// remoteCallArgs is the server or url half of an mcp_call or a2a_call.
func remoteCallArgs(
	server string, args []string, env map[string]string, url string, headers map[string]string,
) map[string]any {
	call := map[string]any{}
	if server != "" {
		call["server"], call["args"] = server, args
	}
	if len(env) > 0 {
		call["env"] = env
	}
	if url != "" {
		call["url"] = url
	}
	if len(headers) > 0 {
		call["headers"] = headers
	}
	return call
}

// textField reads the text field of an mcp_call or a2a_call answer. An answer
// with no text is its structured data: an agent can reply with a data part
// alone, as kdeps run --a2a does.
func textField(out, label string) (string, error) {
	var res struct {
		Text       string          `json:"text"`
		Structured json.RawMessage `json:"structured"`
	}
	if jsonErr := json.Unmarshal([]byte(out), &res); jsonErr != nil {
		return "", fmt.Errorf("%s answer: %w", label, jsonErr)
	}
	if res.Text == "" && len(res.Structured) > 0 {
		return string(res.Structured), nil
	}
	return res.Text, nil
}

// callMCPTool calls the tool name of the MCP server cfg names through the
// mcp_call kdeps API tool, and returns the tool's text.
func callMCPTool(ctx context.Context, cfg *domain.MCPConfig, name string, args map[string]any) (string, error) {
	call := remoteCallArgs(cfg.Server, cfg.Args, cfg.Env, cfg.URL, cfg.Headers)
	call["tool"], call["arguments"] = name, args
	out, err := mcpCallTool(ctx, call)
	if err != nil {
		return "", err
	}
	return textField(out, "mcp_call")
}

// callA2ATool calls the skill name of the A2A agent cfg names through the
// a2a_call kdeps API tool, and returns the skill's text. The tool name is the
// skill name. args become the message data part.
func callA2ATool(ctx context.Context, cfg *domain.A2AConfig, name string, args map[string]any) (string, error) {
	call := remoteCallArgs(cfg.Server, cfg.Args, cfg.Env, cfg.URL, cfg.Headers)
	call["skill"], call["arguments"] = name, args
	out, err := a2aCallTool(ctx, call)
	if err != nil {
		return "", err
	}
	return textField(out, "a2a_call")
}
