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
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
)

func TestParseApprovalKey(t *testing.T) {
	cases := []struct {
		name string
		key  byte
		want approvalDecision
	}{
		{"y allows once", 'y', approveOnce},
		{"Y allows once", 'Y', approveOnce},
		{"o allows once", 'o', approveOnce},
		{"O allows once", 'O', approveOnce},
		{"CR allows once", '\r', approveOnce},
		{"LF allows once", '\n', approveOnce},
		{"a allows always", 'a', approveAlways},
		{"A allows always", 'A', approveAlways},
		{"d denies", 'd', approveDeny},
		{"n denies", 'n', approveDeny},
		{"Esc denies", 0x1b, approveDeny},
		{"Ctrl-C denies", 0x03, approveDeny},
		{"space denies", ' ', approveDeny},
		{"unknown denies", 'x', approveDeny},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, parseApprovalKey(c.key))
		})
	}
}

// chdirTo points the process CWD at dir for the duration of the test.
func chdirTo(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(old) })
}

func TestCheckPathBoundary_NoPathArgIsNoop(t *testing.T) {
	l := &Loop{}
	denyReason, blocked := l.checkPathBoundary("web_search", map[string]any{"query": "hi"})
	assert.False(t, blocked)
	assert.Empty(t, denyReason)
}

func TestCheckPathBoundary_WithinCWDAllowed(t *testing.T) {
	dir := t.TempDir()
	chdirTo(t, dir)
	sub := filepath.Join(dir, "sub", "file.txt")
	// Create the file so EvalSymlinks succeeds (avoids macOS /var -> /private/var mismatch).
	require.NoError(t, os.MkdirAll(filepath.Dir(sub), 0o700))
	require.NoError(t, os.WriteFile(sub, []byte("x"), 0o600))

	l := &Loop{}
	_, blocked := l.checkPathBoundary("read_file", map[string]any{"file_path": sub})
	assert.False(t, blocked, "a path under the working directory must never need approval")
}

func TestCheckPathBoundary_CWDItselfAllowed(t *testing.T) {
	dir := t.TempDir()
	chdirTo(t, dir)

	l := &Loop{}
	_, blocked := l.checkPathBoundary("list_files", map[string]any{"path": dir})
	assert.False(t, blocked)
}

// pathOutsideApproved is not the workspace, not ~/.kdeps, and not /tmp.
func pathOutsideApproved(name string) string {
	return filepath.Join(string(filepath.Separator), "kdeps-not-approved", name)
}

// mkdirOutsideApproved creates a directory file tools must still prompt for.
// TestMain points HOME at os.MkdirTemp. On Linux that directory is under /tmp,
// and on Windows it is os.TempDir, both of which PathAutoApproved allows. A
// fixture under that home is allowed by the temp-dir rule, so it cannot stand
// in for a path outside the working directory.
func mkdirOutsideApproved(t *testing.T, pattern string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	dir, err := os.MkdirTemp(filepath.Dir(file), pattern)
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	require.False(t, api.PathAutoApproved(dir), "fixture %s is inside an auto-approved root", dir)
	return dir
}

func TestCheckPathBoundary_OutsideCWD_NonInteractiveDenied(t *testing.T) {
	dir := t.TempDir()
	chdirTo(t, dir)

	l := &Loop{}
	denyReason, blocked := l.checkPathBoundary("read_file", map[string]any{"file_path": pathOutsideApproved("x.txt")})
	assert.True(t, blocked)
	assert.Contains(t, denyReason, "outside the working directory")
	assert.Contains(t, denyReason, "no terminal available")
}

func TestBlockOnPathBoundary_NotBlockedReturnsEmpty(t *testing.T) {
	dir := t.TempDir()
	chdirTo(t, dir)

	l := &Loop{}
	result, blocked := l.blockOnPathBoundary("read_file", map[string]any{"file_path": dir})
	assert.False(t, blocked)
	assert.Empty(t, result)
}

func TestBlockOnPathBoundary_BlockedClosesOpenToolCallLine(t *testing.T) {
	dir := t.TempDir()
	chdirTo(t, dir)

	var buf bytes.Buffer
	l := &Loop{config: Config{ToolOutputWriter: &buf}}
	l.toolLineOpen.Store(true)

	result, blocked := l.blockOnPathBoundary("read_file", map[string]any{"file_path": pathOutsideApproved("x.txt")})
	assert.True(t, blocked)
	assert.Contains(t, result, "outside the working directory")
	assert.Contains(t, buf.String(), "blocked:", "the open tool-call line must be closed with the deny reason")
	assert.False(t, l.toolLineOpen.Load(), "closeToolCallLine must clear the open flag")
}

func TestCheckPathBoundary_ParentOfCWDIsOutside(t *testing.T) {
	parent := mkdirOutsideApproved(t, ".kdeps-approval-parent-")
	cwd := filepath.Join(parent, "acme")
	require.NoError(t, os.MkdirAll(cwd, 0o700))
	chdirTo(t, cwd)

	l := &Loop{}
	_, blocked := l.checkPathBoundary("list_files", map[string]any{"path": parent})
	assert.True(t, blocked, "the parent of the working directory is outside it")
}

func TestCheckPathBoundary_RespectsWorkspaceRootOverride(t *testing.T) {
	root := t.TempDir()
	t.Setenv("KDEPS_WORKSPACE_ROOT", root)
	// CWD is irrelevant once KDEPS_WORKSPACE_ROOT is set explicitly.
	chdirTo(t, t.TempDir())

	// Create the file so EvalSymlinks succeeds (avoids macOS /var -> /private/var mismatch).
	inRoot := filepath.Join(root, "f.txt")
	require.NoError(t, os.WriteFile(inRoot, []byte("x"), 0o600))

	l := &Loop{}
	_, blocked := l.checkPathBoundary("read_file", map[string]any{"file_path": inRoot})
	assert.False(t, blocked, "a path under the explicit workspace root must be allowed")

	_, blocked = l.checkPathBoundary("read_file", map[string]any{"file_path": "/etc/passwd"})
	assert.True(t, blocked, "a path outside the explicit workspace root must still need approval")
}

func TestCheckPathBoundary_PriorAlwaysGrantSkipsPrompt(t *testing.T) {
	dir := t.TempDir()
	chdirTo(t, dir)
	outside := pathOutsideApproved("x.txt")
	abs, err := filepath.Abs(outside)
	require.NoError(t, err)

	tok := GlobalApprovalTokenRegistry.Request(ApprovalScope{ToolName: pathBoundaryToolName, Action: abs}, 0)
	GlobalApprovalTokenRegistry.Grant(tok.TokenID, "user", "", "test")

	// InteractiveTTY is true, but the prior grant must short-circuit before
	// ever reaching the terminal prompt (which would hang reading stdin in a
	// test process).
	l := &Loop{}
	l.config.InteractiveTTY = true
	_, blocked := l.checkPathBoundary("read_file", map[string]any{"file_path": outside})
	assert.False(t, blocked, "a previously granted always-allow must skip re-prompting")
}

func TestCheckPathBoundary_AlwaysGrantIsPathScoped(t *testing.T) {
	dir := t.TempDir()
	chdirTo(t, dir)
	grantedPath := pathOutsideApproved("granted.txt")
	grantedAbs, err := filepath.Abs(grantedPath)
	require.NoError(t, err)
	otherPath := pathOutsideApproved("other.txt")

	tok := GlobalApprovalTokenRegistry.Request(ApprovalScope{ToolName: pathBoundaryToolName, Action: grantedAbs}, 0)
	GlobalApprovalTokenRegistry.Grant(tok.TokenID, "user", "", "test")

	l := &Loop{}
	denyReason, blocked := l.checkPathBoundary("read_file", map[string]any{"file_path": otherPath})
	assert.True(t, blocked, "a grant for one path must not cover a different path")
	assert.NotEmpty(t, denyReason)
}

func TestGlobalApprovalTokenRegistry_PathBoundaryScopeIsDistinctFromToolScope(t *testing.T) {
	// pathBoundaryToolName grants and a real tool's PermissionAsk grants share
	// GlobalApprovalTokenRegistry; they must never satisfy each other.
	abs := filepath.Join(t.TempDir(), "f.txt")
	tok := GlobalApprovalTokenRegistry.Request(ApprovalScope{ToolName: "write_file"}, 0)
	GlobalApprovalTokenRegistry.Grant(tok.TokenID, "user", "", "test")

	found := GlobalApprovalTokenRegistry.FindMatchingGranted(pathBoundaryToolName, abs, time.Now())
	assert.Nil(t, found, "a write_file tool-scope grant must not satisfy a path-boundary check")
}

// go test's stdin is never a real terminal, so term.MakeRaw always fails here
// and both prompts must fail closed (deny) rather than block or panic.

func TestPromptToolApproval_FailsClosedWithoutTTY(t *testing.T) {
	l := &Loop{}
	var out bytes.Buffer
	decision := l.promptToolApproval(&out, "bash_exec", `{"command":"ls"}`)
	assert.Equal(t, approveDeny, decision)
	assert.Contains(t, out.String(), "Approve tool")
	assert.Contains(t, out.String(), "Can't read interactive input")
}

func TestPromptToolApproval_NoArgsSummary(t *testing.T) {
	l := &Loop{}
	var out bytes.Buffer
	decision := l.promptToolApproval(&out, "noop_tool", "")
	assert.Equal(t, approveDeny, decision)
	assert.Contains(t, out.String(), `Approve tool "noop_tool" ?`)
}

func TestCheckPathBoundary_KdepsHomeAndTmpSkipPrompt(t *testing.T) {
	home := mkdirOutsideApproved(t, "kdeps-approval-home-")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir reads this on Windows
	root, err := os.MkdirTemp(home, ".kdeps-approval-root-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	t.Setenv("KDEPS_WORKSPACE_ROOT", root)

	l := &Loop{}
	var buf bytes.Buffer
	l.config.ToolOutputWriter = &buf
	l.config.InteractiveTTY = true
	l.config.Approver = func(ApprovalRequest) ApprovalChoice {
		t.Fatal("an approved directory must not ask")
		return ApproveDeny
	}

	kdepsPath := filepath.Join(home, ".kdeps", "never-created-approval.txt")
	_, blocked := l.checkPathBoundary("read_file", map[string]any{"file_path": kdepsPath})
	assert.False(t, blocked)
	_, blocked = l.checkPathBoundary("list_files", map[string]any{"path": filepath.Join(home, ".kdeps", "sessions")})
	assert.False(t, blocked)

	tmpPath := filepath.Join(os.TempDir(), "kdeps-approval-never.txt")
	if runtime.GOOS != "windows" {
		tmpPath = "/tmp/kdeps-approval-never.txt"
	}
	_, blocked = l.checkPathBoundary("read_file", map[string]any{"file_path": tmpPath})
	assert.False(t, blocked)

	l.config.Approver = nil
	_, blocked = l.checkPathBoundary("read_file", map[string]any{"file_path": filepath.Join(home, ".notkdeps", "x")})
	assert.True(t, blocked)
	if runtime.GOOS != "windows" {
		_, blocked = l.checkPathBoundary("read_file", map[string]any{"file_path": "/tmp-evil/x"})
		assert.True(t, blocked)
	}
}

func TestPromptPathApproval_FailsClosedWithoutTTY(t *testing.T) {
	l := &Loop{}
	var out bytes.Buffer
	decision := l.promptPathApproval(&out, "/etc/passwd", "/home/user")
	assert.Equal(t, approveDeny, decision)
	assert.Contains(t, out.String(), "Approve access outside")
	assert.Contains(t, out.String(), "/etc/passwd")
	assert.Contains(t, out.String(), "Can't read interactive input")
}

func TestCheckPathBoundary_KeysAndSettingsOfKdepsAsk(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KDEPS_WORKSPACE_ROOT", home) // the project folder contains them
	config := filepath.Join(home, ".kdeps", "config.yaml")

	l := &Loop{}
	denyReason, blocked := l.checkPathBoundary("read_file", map[string]any{"file_path": config})
	assert.True(t, blocked)
	assert.Contains(t, denyReason, "holds keys or settings of kdeps")

	l.config.Approver = func(ApprovalRequest) ApprovalChoice { return ApproveOnce }
	_, blocked = l.checkPathBoundary("read_file", map[string]any{"file_path": config})
	assert.False(t, blocked, "a person can allow it")
}

func TestCheckPathBoundary_EachParameterThatNamesAFile(t *testing.T) {
	chdirTo(t, t.TempDir())
	l := &Loop{}
	for tool, args := range map[string]map[string]any{
		"load_document": {"source": pathOutsideApproved("each.txt")},
		"http_request":  {"url": "http://x", "files": map[string]any{"f": pathOutsideApproved("each.txt")}},
	} {
		_, blocked := l.checkPathBoundary(tool, args)
		assert.True(t, blocked, tool)
	}
}
