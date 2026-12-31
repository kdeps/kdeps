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

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/failbrief"

	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// InstallStagePermission makes every resource run pass the policy's resources
// table, and tells the workflow engine which component calls are read-only
// (they may run in parallel). Called once at process start, so workflow runs
// are gated too.
func InstallStagePermission() {
	executor.SetStagePermission(stageGate)
	executor.SetToolPermission(toolGate)
	executor.SetToolAsk(toolAskGate)
	executor.SetReadOnlyTool(func(name string) bool {
		return requiredPermission(name) == PermissionReadOnly
	})
}

// stageGate decides one step against the run's permission mode. The run mode
// is KDEPS_PERMISSION_MODE (default danger-full-access, so nothing changes
// unless the operator sets a stricter mode).
//
// Each workflow stage is checked before it runs, in every run.
func stageGate(ctx context.Context, stage executor.Stage) error {
	what, required := stageRequirement(loadPermissionPolicy(), stage)
	if stage.Kind == executor.ExecutorComponent && ctx != nil {
		ctx = context.WithValue(ctx, calledComponentKey{}, stage.Name)
	}
	if err := runGate(ctx, "stage", what, "stage:"+what, required); err != nil {
		return err
	}
	// A bought component in a project of the person: the step that calls it
	// asks, in the modes that would let it run without a word.
	pkg, bought := boughtComponentAsks(stage.Name)
	if !bought || stage.Kind != executor.ExecutorComponent || !asksInBoughtRun(required) {
		return nil
	}
	if _, whole := boughtAsksIn(ctx); whole {
		return nil // runGate asked
	}
	return boughtDecision(ctx, pkg, "stage", what, "stage:"+what, required)
}

// asksInBoughtRun reports whether a step or tool that needs required asks a
// person in the run of a bought package: one that can change state. A tier
// that needs a person or a token in every run is decided as in any run.
func asksInBoughtRun(required PermissionMode) bool {
	return required == PermissionWorkspaceWrite || required == PermissionDangerFullAccess
}

// boughtDecision asks a person and records the answer.
func boughtDecision(
	ctx context.Context, pkg BoughtPackage, label, what, name string, required PermissionMode,
) error {
	if err := boughtStepAllowed(ctx, pkg, label, what, name); err != nil {
		recordPermissionDecision(name, required, PermissionAsk, strings.TrimPrefix(err.Error(), deniedPrefix), true)
		return err
	}
	recordPermissionDecision(name, required, PermissionAsk, "approved by user", false)
	return nil
}

// stageRequirement is the name that the policy's resources table decides a
// stage by, and the mode that it needs.
//
// A component: step goes by the name of the component (exec, http_request,
// ...), and by component: when the table does not list the name. A step on a
// component that only reads, such as search_local, needs no more than
// read-only, as in the tools table, unless the table is stricter about
// component: than the built-in one.
func stageRequirement(policy permissionPolicy, stage executor.Stage) (string, PermissionMode) {
	if _, listed := policy.Resources[stage.Name]; listed && stage.Name != "" {
		return stage.Name, requiredIn(policy, policy.Resources, stage.Name)
	}
	required := requiredIn(policy, policy.Resources, stage.Kind)
	if stage.Name == "" {
		return stage.Kind, required
	}
	if required == PermissionWorkspaceWrite && !stage.RunsCommands &&
		requiredPermissionIn(policy, stage.Name) == PermissionReadOnly {
		return stage.Name, PermissionReadOnly
	}
	if required == PermissionToken {
		return stage.Kind, required // the token is for the kind that the table lists
	}
	return stage.Name, required
}

// toolGate decides one kdeps tool a workflow chat calls by name, against the
// policy's tools table and the run's permission mode, as the agent loop
// decides its own calls. With no one to ask, an ask-tier tool is refused;
// toolAskGate asks a person in ask mode.
func toolGate(ctx context.Context, tool string) error {
	return runGate(ctx, "tool", tool, tool, requiredPermission(tool))
}

// runGate checks one stage or tool (label, what) recorded under name.
func runGate(ctx context.Context, label, what, name string, required PermissionMode) error {
	mode := permissionModeFor(ctx)
	if mode == PermissionAsk {
		if pkg, bought := boughtAsksIn(ctx); bought && asksInBoughtRun(required) {
			return boughtDecision(ctx, pkg, label, what, name, required)
		}
		mode = PermissionDangerFullAccess // no one to ask here, as resolveStaticFallbackMode
	}
	note, denied := gateDecision(mode, label, what, name, required)
	if denied != "" {
		recordPermissionDecision(name, required, mode, strings.TrimPrefix(denied, deniedPrefix), true)
		return errors.New(denied)
	}
	recordPermissionDecision(name, required, mode, note, false)
	if required != PermissionToken {
		warnUnrestrictedDefault(required)
	}
	return nil
}

const deniedPrefix = "permission denied: "

// gateDecision is why a stage or a tool may not run in mode ("" when it may),
// and for one that runs on a capability token, which token.
func gateDecision(mode PermissionMode, label, what, name string, required PermissionMode) (string, string) {
	if required == PermissionAsk {
		return "", fmt.Sprintf("%s %q requires approval, and a workflow run has no one to ask%s",
			label, what, ownPolicyNote())
	}
	if required == PermissionToken {
		if tok, ok := capabilityTokenFor(name, time.Now()); ok {
			return "capability token " + tok.ID, ""
		}
		return "", fmt.Sprintf("%s %q requires a capability token: kdeps token grant %s%s",
			label, what, name, ownPolicyNote())
	}
	if permissionLevel(mode) >= permissionLevel(required) {
		return "", ""
	}
	where := "set " + PermissionModeEnv
	if mode != resolvePermissionMode() {
		where = "set by defaults.permission_mode under agents: in config.yaml"
	}
	return "", fmt.Sprintf("%s%s %q requires permission %q but run mode is %q (%s)%s",
		deniedPrefix, label, what, required, mode, where, ownPolicyNote())
}

//nolint:gochecknoglobals // one warning per process
var (
	unrestrictedDefaultWarning sync.Once
	// holdUnrestrictedWarning is set by a command that prints the warning itself.
	holdUnrestrictedWarning atomic.Pointer[atomic.Bool]
)

// warnUnrestrictedDefault warns once per process, the first time a stage or
// tool that can change state runs only because no permission mode was set.
// The default stays danger-full-access; this makes it visible (ISO/IEC 25010
// safety: hazard warning). A mode set on purpose, danger-full-access too,
// prints nothing.
func warnUnrestrictedDefault(required PermissionMode) {
	if required == PermissionReadOnly || os.Getenv("KDEPS_PERMISSION_MODE") != "" {
		return
	}
	if _, bought := boughtAsks(); bought {
		return // not full access: a person answers
	}
	unrestrictedDefaultWarning.Do(func() {
		if hold := holdUnrestrictedWarning.Load(); hold != nil {
			hold.Store(true)
			return
		}
		slog.Warn(notices.Text("permission.unrestricted_default"))
	})
}

// HoldUnrestrictedWarning keeps the full-access warning out of the output of
// a command. The returned func reports whether it was due, for the command to
// print after its results.
func HoldUnrestrictedWarning() func() bool {
	due := &atomic.Bool{}
	holdUnrestrictedWarning.Store(due)
	return func() bool {
		holdUnrestrictedWarning.Store(nil)
		return due.Load()
	}
}

// toolAskGate decides a workflow chat's kdeps tool call (a chat: with tools:
// and no loop:) as the agent loop decides its own in ask mode: a read-only
// tool runs, a granted token lets it run, the judge (KDEPS_ASK_JUDGE) may
// spare the question for a tool below the ask tier, and otherwise ask asks a
// person (the chat prompt's y/N, or kdeps approve on a server). Outside ask
// mode it is toolGate.
func toolAskGate(ctx context.Context, tool string, args map[string]any, conversation any,
	ask func(name, message string) (bool, error)) error {
	if permissionModeFor(ctx) != PermissionAsk || ask == nil {
		return toolGate(ctx, tool)
	}
	required := requiredPermission(tool)
	if required == PermissionReadOnly {
		recordPermissionDecision(tool, required, PermissionAsk, "", false)
		return nil
	}
	if required == PermissionToken {
		return toolGate(ctx, tool)
	}
	if tok := GlobalApprovalTokenRegistry.FindMatchingGranted(tool, "", time.Now()); tok != nil {
		recordPermissionDecision(tool, required, PermissionAsk, "approval token "+tok.TokenID, false)
		return nil
	}
	if required != PermissionAsk {
		allowed, note := askJudgeDecide(ctx, tool, args, conversation)
		if note != "" {
			fmt.Fprintln(os.Stderr, "kdeps: "+note)
		}
		if allowed {
			recordPermissionDecision(tool, required, PermissionAsk, note, false)
			return nil
		}
	}
	message := "Run " + tool
	if raw, err := json.Marshal(args); err == nil {
		if summary := summarizeToolArgs(string(raw)); summary != "" {
			message += " " + summary
		}
	}
	ok, err := ask(tool, message+"?")
	if err != nil {
		reason := fmt.Sprintf("tool %q needs a person's approval in ask mode: %v", tool, err)
		recordPermissionDecision(tool, required, PermissionAsk, reason, true)
		return fmt.Errorf("%s", reason)
	}
	if !ok {
		recordPermissionDecision(tool, required, PermissionAsk, failbrief.RefusedMessage, true)
		return failbrief.ErrRefused
	}
	recordPermissionDecision(tool, required, PermissionAsk, "approved by user", false)
	return nil
}
