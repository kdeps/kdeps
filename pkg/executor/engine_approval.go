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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"

	"github.com/kdeps/kdeps/v3/pkg/approvalmail"
	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/events"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/valuetext"
)

// StepApprover waits for a person to approve one step. It calls waiting with
// the approval token id once the token exists, and returns nil when the step
// may run.
type StepApprover func(
	ctx context.Context, name, message string, timeout time.Duration, waiting func(tokenID string),
) error

//nolint:gochecknoglobals // installed once by the package that owns the approval registry
var stepApprover StepApprover

// SetStepApprover installs the approver of steps with approval:.
func SetStepApprover(a StepApprover) { stepApprover = a }

// SuspendedError ends a run whose step waits for an approval, when the run
// can be saved (WithSuspend). Outputs are the outputs of the finished steps;
// a resumed run gets them back (WithResume) and goes on from ActionID.
type SuspendedError struct {
	ActionID string
	Name     string
	Message  string
	Timeout  time.Duration
	Outputs  map[string]any
	// Workflow is the hash of the workflow the run started on: a resume on
	// another workflow fails (WorkflowHash).
	Workflow string
}

func (e *SuspendedError) Error() string {
	return fmt.Sprintf("approval %s: the run waits for a person", e.Name)
}

type suspendKey struct{}

type resumeKey struct{}

// resumeState is a saved run that goes on after its approval.
type resumeState struct {
	outputs  map[string]any
	approved string
	workflow string
	// items are the values of flow.items of the steps, and set the values that
	// they saved with set().
	items map[string][]any
	set   map[string]json.RawMessage
}

// WithSuspend lets a step with approval: end the run with a SuspendedError
// instead of waiting in the process. The caller saves the run.
func WithSuspend(ctx context.Context) context.Context {
	return context.WithValue(ctx, suspendKey{}, true)
}

// WithResume makes a run go on from a SuspendedError: the steps in outputs
// do not run again, and the step approved runs with no wait.
// workflow is the WorkflowHash the run started on; a resume on a workflow
// with another hash fails.
func WithResume(ctx context.Context, outputs map[string]any, approved, workflow string) context.Context {
	return context.WithValue(ctx, resumeKey{}, resumeState{outputs: outputs, approved: approved, workflow: workflow})
}

// ErrWorkflowChanged is the error of a saved run whose workflow changed
// while it waited: its saved outputs came from steps that are not the same.
var ErrWorkflowChanged = errors.New("the workflow changed while the run waited; the run cannot resume")

// WorkflowHash identifies one version of a workflow: its resources,
// settings and metadata, not the components a run loads on the way. A
// workflow that does not marshal has no hash.
func WorkflowHash(workflow *domain.Workflow) string {
	stable := *workflow
	stable.Components = nil
	raw, err := json.Marshal(&stable) //nolint:musttag // only hashed: the field names are stable
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}

func resumeFrom(ctx context.Context) (resumeState, bool) {
	if ctx == nil {
		return resumeState{}, false
	}
	r, ok := ctx.Value(resumeKey{}).(resumeState)
	return r, ok
}

// RequestApproval waits in the process for a person to approve name, through
// the installed approver. The listener uses it for a saved run.
func RequestApproval(
	ctx context.Context, name, message string, timeout time.Duration, waiting func(tokenID string),
) error {
	if stepApprover == nil {
		return errNoApprover
	}
	return stepApprover(ctx, name, message, timeout, func(tokenID string) {
		waiting(tokenID)
		// Opt-in: with approval email set, the person gets the question
		// and a link to answer it. A mail that fails leaves kdeps approve.
		approvalmail.Notify(ctx, approvalmail.Notice{
			TokenID: tokenID, Name: name, Message: message, Timeout: timeout,
		}, func(err error) {
			kdepslog.Warn("Approval email not sent: kdeps approve still answers it; kdeps doctor checks the settings",
				"approval", name, "error", err)
		})
	})
}

// ErrApprovalRejected is the error of a step whose approval was answered no.
var ErrApprovalRejected = domain.ErrApprovalRejected

// errNoApprover is the error of a step with approval: when no approver is installed.
var errNoApprover = errors.New("approval: no approval registry in this process")

// awaitApproval makes a step with approval: wait for a person. It returns an
// error when the approval is rejected, times out, or the run ends.
func (e *Engine) awaitApproval(workflow *domain.Workflow, resource *domain.Resource, ctx *ExecutionContext) error {
	a := resource.Approval
	if a == nil {
		return nil
	}
	timeout, err := a.TimeoutDuration()
	if err != nil {
		return err
	}
	if timeout == 0 {
		defaults, _ := kdepsconfig.GetDefaults()
		timeout = defaults.Approval.TimeoutDuration()
	}
	ask, err := e.approvalNeeded(a.When, ctx)
	if err != nil {
		return fmt.Errorf("approval %s: when: %w", a.Name, err)
	}
	if !ask {
		e.logger.Info("No approval needed: when: is false", "actionID", resource.ActionID, "approval", a.Name)
		return nil
	}
	message := e.approvalMessage(a.Message, ctx)
	if r, ok := resumeFrom(ctx.Ctx); ok && r.approved == resource.ActionID {
		return nil // the saved run was approved
	}
	if ctx.Request != nil && ctx.Request.Approve != nil {
		ok, aErr := ctx.Request.Approve(a.Name, message)
		if aErr != nil {
			return fmt.Errorf("approval %s: %w", a.Name, aErr)
		}
		if !ok {
			return fmt.Errorf("approval %s: %w", a.Name, ErrApprovalRejected)
		}
		return nil
	}
	if suspend, _ := ctx.Ctx.Value(suspendKey{}).(bool); suspend {
		e.logger.Info("Saving the run: it waits for approval", "actionID", resource.ActionID, "approval", a.Name)
		return &SuspendedError{ActionID: resource.ActionID, Name: a.Name, Message: message, Timeout: timeout}
	}
	err = RequestApproval(ctx.Ctx, a.Name, message, timeout, func(tokenID string) {
		// Warn: a person has to act, also when info lines are quiet. The
		// message can hold request data, so the log leaves it to kdeps approve.
		e.logger.Warn("Waiting for approval", "actionID", resource.ActionID, "approval", a.Name,
			"see", "kdeps approve", "approve", "kdeps approve "+tokenID, "reject", "kdeps reject "+tokenID,
			"timeout", timeout.String())
		e.emitRun(ctx, events.ApprovalWaiting(workflow.Metadata.Name, resource.ActionID, tokenID, a.Name, message))
	})
	if err != nil {
		return fmt.Errorf("approval %s: %w", a.Name, err)
	}
	return nil
}

// AskPerson asks a person to approve name outside a step (an agent loop's
// tool call in ask mode): the request's own approver when it has one (the
// chat prompt's y/N), else a token that kdeps approve answers, with the
// default approval timeout. A rejected or timed-out question is false.
func AskPerson(ctx *ExecutionContext, name, message string, waiting func(tokenID string)) (bool, error) {
	if ctx == nil {
		return false, errNoApprover
	}
	if ctx.Request != nil && ctx.Request.Approve != nil {
		return ctx.Request.Approve(name, message)
	}
	defaults, _ := kdepsconfig.GetDefaults()
	err := RequestApproval(ctx.Ctx, name, message, defaults.Approval.TimeoutDuration(), waiting)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, domain.ErrApprovalRejected), errors.Is(err, domain.ErrApprovalTimedOut):
		return false, nil
	default:
		return false, err
	}
}

// approvalNeeded evaluates when:. Empty is true: the step always asks. An
// expression that does not evaluate is an error, so a typo cannot let a step
// run without the person it was meant to ask.
func (e *Engine) approvalNeeded(when string, ctx *ExecutionContext) (bool, error) {
	cond := strings.TrimSpace(when)
	if cond == "" {
		return true, nil
	}
	if strings.HasPrefix(cond, "{{") && strings.HasSuffix(cond, "}}") {
		cond = strings.TrimSpace(cond[2 : len(cond)-2])
	}
	if e.evaluator == nil {
		e.evaluator = expression.NewEvaluator(ctx.API)
	}
	return e.evaluator.EvaluateCondition(cond, e.buildEvaluationEnvironment(ctx))
}

// approvalMessage evaluates the message expression; a message that does not
// evaluate stays as written.
func (e *Engine) approvalMessage(message string, ctx *ExecutionContext) string {
	if message == "" {
		return ""
	}
	expr, err := expression.NewParser().ParseValue(message)
	if err != nil {
		return message
	}
	if e.evaluator == nil {
		e.evaluator = expression.NewEvaluator(ctx.API)
	}
	v, err := e.evaluator.Evaluate(expr, e.buildEvaluationEnvironment(ctx))
	if err != nil {
		return message
	}
	return valuetext.Of(v)
}

// resumeRun gives a resumed run the outputs of its finished steps. It fails
// when the workflow is not the one the run started on.
func resumeRun(ctx *ExecutionContext, hash string) error {
	r, ok := resumeFrom(ctx.Ctx)
	if !ok {
		return nil
	}
	if r.workflow != "" && r.workflow != hash {
		return ErrWorkflowChanged
	}
	for id, out := range r.outputs {
		ctx.SetOutput(id, out)
	}
	maps.Copy(ctx.ItemValues, r.items)
	ctx.Memory.Restore(r.set)
	return nil
}

// finishedBeforeResume reports whether a resumed run already has the output
// of actionID: the step ran before the run was saved.
func finishedBeforeResume(ctx *ExecutionContext, actionID string) bool {
	r, ok := resumeFrom(ctx.Ctx)
	if !ok {
		return false
	}
	_, done := r.outputs[actionID]
	return done
}

// suspendedRun completes a SuspendedError with the outputs of the steps
// that finished, or returns err as it is.
func suspendedRun(err error, ctx *ExecutionContext, hash string) error {
	var s *SuspendedError
	if !errors.As(err, &s) {
		return err
	}
	s.Workflow = hash
	s.Outputs = map[string]any{}
	for id, out := range ctx.Outputs {
		s.Outputs[id] = out
	}
	return s
}

// workflowHash is the WorkflowHash of workflow from the first run of this
// engine on it, before any run changed it. A fresh process gets the same hash
// for the same files.
func (e *Engine) workflowHash(workflow *domain.Workflow) string {
	hashes := &e.setupEngine().workflowHashes // a run engine uses its owner's
	if h, ok := hashes.Load(workflow); ok {
		hash, _ := h.(string)
		return hash
	}
	h, _ := hashes.LoadOrStore(workflow, WorkflowHash(workflow))
	hash, _ := h.(string)
	return hash
}
