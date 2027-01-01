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
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// Stage is one piece of work that the permission policy decides about.
type Stage struct {
	// Kind is the primary kind of the step: exec, httpClient, component, ...
	Kind string
	// Name is the component that a component: step calls, or the kdeps tool
	// that a component's own resource calls. Empty for the other kinds.
	Name string
	// RunsCommands says that the component has setup: or teardown: commands,
	// or that it is not known, so its name does not say all that it does.
	RunsCommands bool
}

// stagePermission decides whether a stage may run in this process. The agent
// package installs it at startup, so it applies to every run. Nil allows every
// stage.
//
//nolint:gochecknoglobals // set once at startup by the agent package
var stagePermission func(ctx context.Context, stage Stage) error

// SetStagePermission installs the check every resource runs through.
// ctx is the context of the run: it knows which agent of an agency runs.
func SetStagePermission(check func(ctx context.Context, stage Stage) error) {
	stagePermission = check
}

// stageDeniedError is a step that the permission policy refused.
type stageDeniedError struct {
	actionID string
	err      error
}

func (e *stageDeniedError) Error() string {
	if e.actionID == "" {
		return e.err.Error()
	}
	return fmt.Sprintf("stage %s: %v", e.actionID, e.err)
}

func (e *stageDeniedError) Unwrap() error { return e.err }

// checkStagePermission refuses a resource whose primary kind the installed
// check denies. Response blocks (apiResponse) are not primary kinds and pass.
func checkStagePermission(ctx *ExecutionContext, resource *domain.Resource) error {
	if stagePermission == nil {
		return nil
	}
	detail := stageDetail(resource.Exec, resource.Python, resource.HTTPClient, resource.Component)
	run := withStageQuestion(ctx, resource.ActionID, detail)
	for _, stage := range primaryStages(resource, componentsOf(ctx)) {
		if err := stagePermission(run, stage); err != nil {
			return &stageDeniedError{actionID: resource.ActionID, err: err}
		}
	}
	return nil
}

// checkInlinePermission is checkStagePermission for an entry of before: or
// after:.
func checkInlinePermission(ctx *ExecutionContext, inline *domain.InlineResource) error {
	if stagePermission == nil {
		return nil
	}
	run := withStageQuestion(ctx, "", stageDetail(inline.Exec, inline.Python, inline.HTTPClient, inline.Component))
	for _, stage := range inlineStages(inline, componentsOf(ctx)) {
		if err := stagePermission(run, stage); err != nil {
			return &stageDeniedError{err: err}
		}
	}
	return nil
}

// Stages lists what a step asks the permission policy about: its before:
// entries, itself, and its after: entries.
func Stages(r *domain.Resource, components map[string]*domain.Component) []Stage {
	var out []Stage
	for i := range r.Before {
		out = append(out, inlineStages(&r.Before[i], components)...)
	}
	out = append(out, primaryStages(r, components)...)
	for i := range r.After {
		out = append(out, inlineStages(&r.After[i], components)...)
	}
	return out
}

func primaryStages(r *domain.Resource, components map[string]*domain.Component) []Stage {
	var out []Stage
	for _, entry := range domain.ResourceExecCatalog() {
		if !entry.ResponseBlock && entry.PresentResource(r) {
			out = append(out, newStage(entry.Name, r.HTTPClient, r.Component, components))
		}
	}
	return out
}

func inlineStages(a *domain.InlineResource, components map[string]*domain.Component) []Stage {
	var out []Stage
	for _, entry := range domain.ResourceExecCatalog() {
		if !entry.ResponseBlock && entry.PresentAction(a) {
			out = append(out, newStage(entry.Name, a.HTTPClient, a.Component, components))
		}
	}
	return out
}

func newStage(
	kind string,
	http *domain.HTTPClientConfig,
	call *domain.ComponentCallConfig,
	components map[string]*domain.Component,
) Stage {
	stage := Stage{Kind: kind}
	switch kind {
	case domain.ResourceTypeHTTPClient:
		stage.Name = calledTool(http.URL)
	case ExecutorComponent:
		stage.Name = call.Name
		comp := components[call.Name]
		stage.RunsCommands = comp == nil ||
			(comp.Setup != nil && len(comp.Setup.Commands) > 0) ||
			(comp.Teardown != nil && len(comp.Teardown.Commands) > 0)
	}
	return stage
}

// calledTool is the kdeps tool that a request of a component goes to, or "".
func calledTool(url string) string {
	rest, ok := strings.CutPrefix(url, toolCallURL+"apis/tools.kdeps.io/v1/tools/")
	if !ok {
		return ""
	}
	name, ok := strings.CutSuffix(rest, "/call")
	if !ok || strings.ContainsAny(name, "/{") {
		return ""
	}
	return name
}

func componentsOf(ctx *ExecutionContext) map[string]*domain.Component {
	if ctx == nil || ctx.Workflow == nil {
		return nil
	}
	return ctx.Workflow.Components
}

// StageQuestion is what the permission check needs to ask a person about a
// step: which step it is, what it does, and who answers.
type StageQuestion struct {
	// ActionID is the step, "" for an entry of before: or after:.
	ActionID string
	// Detail is what the step runs, in a few words: the command of an exec:
	// step, the address of a request. It is empty for other kinds.
	Detail string
	// Components are the components that the step runs inside, the outermost
	// first. It is empty for a step of the workflow itself.
	Components []string
	// Approve answers for the request (the y/N of a chat, the approver of a
	// test). It is nil when the request has no one to answer.
	Approve func(name, message string) (bool, error)
}

type stageQuestionKey struct{}

// stageDetailMax bounds the text of a step in a question.
const stageDetailMax = 300

// withStageQuestion is the context of the run, with the StageQuestion of the
// step. It is nil outside a run.
func withStageQuestion(ctx *ExecutionContext, actionID, detail string) context.Context {
	run := runContext(ctx)
	if run == nil {
		return nil
	}
	q := StageQuestion{ActionID: actionID, Detail: detail}
	q.Components, _ = run.Value(componentCallsKey{}).([]string)
	if ctx.Request != nil {
		q.Approve = ctx.Request.Approve
	}
	return WithStageQuestion(run, q)
}

// WithStageQuestion returns ctx carrying q.
func WithStageQuestion(ctx context.Context, q StageQuestion) context.Context {
	return context.WithValue(ctx, stageQuestionKey{}, q)
}

// StageQuestionFrom is the StageQuestion of the step that ctx runs.
func StageQuestionFrom(ctx context.Context) (StageQuestion, bool) {
	if ctx == nil {
		return StageQuestion{}, false
	}
	q, ok := ctx.Value(stageQuestionKey{}).(StageQuestion)
	return q, ok
}

// stageDetail says what a step runs, as its file has it: expressions are not
// evaluated.
func stageDetail(
	exec *domain.ExecConfig, python *domain.PythonConfig, http *domain.HTTPClientConfig,
	call *domain.ComponentCallConfig,
) string {
	var detail string
	switch {
	case exec != nil:
		detail = exec.Command + " " + strings.Join(exec.Args, " ")
	case python != nil && python.ScriptFile != "":
		detail = "python " + python.ScriptFile
	case python != nil:
		detail = "python: " + python.Script
	case http != nil:
		detail = http.Method + " " + http.URL
	case call != nil:
		detail = inputsText(call.With)
	}
	detail = strings.Join(strings.Fields(detail), " ")
	if len(detail) > stageDetailMax {
		detail = strings.ToValidUTF8(detail[:stageDetailMax], "") + "..." // not half a letter
	}
	return detail
}

// inputsText is the inputs of a component call on one line, in the order of
// their names.
func inputsText(with map[string]any) string {
	names := make([]string, 0, len(with))
	for name := range with {
		names = append(names, name)
	}
	slices.Sort(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, fmt.Sprintf("%s: %v", name, with[name]))
	}
	return strings.Join(parts, ", ")
}

// runContext is the context of the run, nil outside a run.
func runContext(ctx *ExecutionContext) context.Context {
	if ctx == nil {
		return nil
	}
	return ctx.Ctx
}

// readOnlyTool reports whether the permission policy puts a tool (a component
// name) in the read-only tier. Read-only component calls may run in parallel;
// the rest run alone. The agent package installs it at startup with the stage
// check. Nil treats every component as not read-only.
//
//nolint:gochecknoglobals // set once at startup by the agent package
var readOnlyTool func(name string) bool

// SetReadOnlyTool installs the read-only check for component calls.
func SetReadOnlyTool(check func(name string) bool) { readOnlyTool = check }

// toolPermission decides whether a workflow chat may call a kdeps tool by
// name (write_file, bash_exec, ...). The agent package installs it with the
// stage check, from the same policy and run mode. Nil allows every tool.
//
//nolint:gochecknoglobals // set once at startup by the agent package
var toolPermission func(ctx context.Context, name string) error

// SetToolPermission installs the check every workflow chat tool call passes.
func SetToolPermission(check func(ctx context.Context, name string) error) { toolPermission = check }

// ToolPermission is the installed check's verdict on tool, or nil.
func ToolPermission(ctx context.Context, tool string) error {
	if toolPermission == nil {
		return nil
	}
	return toolPermission(ctx, tool)
}

// toolAsk decides a workflow chat's kdeps tool call in ask mode
// (KDEPS_PERMISSION_MODE=ask): a judge may let it run, else ask asks a person.
// In any other mode it is the tool check. The agent package installs it.
//
//nolint:gochecknoglobals // set once at startup by the agent package
var toolAsk func(ctx context.Context, tool string, args map[string]any, conversation any,
	ask func(name, message string) (bool, error)) error

// SetToolAsk installs the ask-mode check for workflow chat tool calls.
func SetToolAsk(check func(ctx context.Context, tool string, args map[string]any, conversation any,
	ask func(name, message string) (bool, error)) error) {
	toolAsk = check
}

// ToolAsk decides one workflow chat tool call: in ask mode the installed
// check asks a person (through ask), with the call's arguments and the chat's
// conversation for the judge; otherwise, or with no check installed, it is
// ToolPermission's verdict.
func ToolAsk(ctx context.Context, tool string, args map[string]any, conversation any,
	ask func(name, message string) (bool, error)) error {
	if toolAsk == nil {
		return ToolPermission(ctx, tool)
	}
	return toolAsk(ctx, tool, args, conversation, ask)
}
