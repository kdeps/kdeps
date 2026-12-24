package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/executor"
)

func TestStageGate_DangerModeAllowsEveryKind(t *testing.T) {
	t.Setenv("KDEPS_PERMISSION_MODE", "danger-full-access")
	assert.NoError(t, stageGate(t.Context(), executor.Stage{Kind: "exec"}))
	assert.NoError(t, stageGate(t.Context(), executor.Stage{Kind: "httpClient"}))
}

func TestStageGate_ReadOnlyRunRefusesWriteKinds(t *testing.T) {
	t.Setenv("KDEPS_PERMISSION_MODE", "read-only")
	require.Error(t, stageGate(t.Context(), executor.Stage{Kind: "exec"}))
	require.Error(t, stageGate(t.Context(), executor.Stage{Kind: "httpClient"}))
	assert.NoError(t, stageGate(t.Context(), executor.Stage{Kind: "chat"}))
	assert.NoError(t, stageGate(t.Context(), executor.Stage{Kind: "searchLocal"}))
}

func TestStageGate_UnlistedKindFollowsDefault(t *testing.T) {
	t.Setenv("KDEPS_PERMISSION_MODE", "workspace-write")
	future := executor.Stage{Kind: "someFutureKind"}
	assert.NoError(t, stageGate(t.Context(), future), "default allow needs workspace-write")
	t.Setenv("KDEPS_PERMISSION_MODE", "read-only")
	assert.Error(t, stageGate(t.Context(), future), "default allow needs workspace-write, read-only has less")
}

func TestStageGate_ApprovalKindRefusedHeadless(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	writeUserPolicy(t, home, "default: allow\ntiers:\n  T2: ask\nresources:\n  exec: T2\n")
	initPermissionPolicy()
	t.Cleanup(initPermissionPolicy)
	t.Setenv("KDEPS_PERMISSION_MODE", "danger-full-access")
	err := stageGate(t.Context(), executor.Stage{Kind: "exec"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires approval")
}

func TestToolGate_ReadOnlyRunRefusesWriteTools(t *testing.T) {
	t.Setenv("KDEPS_PERMISSION_MODE", "read-only")
	err := toolGate(t.Context(), "write_file")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `tool "write_file" requires permission "workspace-write"`)
	assert.NoError(t, toolGate(t.Context(), "read_file"))
	t.Setenv("KDEPS_PERMISSION_MODE", "danger-full-access")
	assert.NoError(t, toolGate(t.Context(), "write_file"))
}

func TestToolGate_ApprovalAndTokenTiers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	policy := "default: allow\ntiers:\n  T2: ask\n  T3: token\ntools:\n  write_file: T2\n  bash_exec: T3\n"
	writeUserPolicy(t, home, policy)
	initPermissionPolicy()
	t.Cleanup(initPermissionPolicy)
	t.Setenv("KDEPS_PERMISSION_MODE", "danger-full-access")
	require.ErrorContains(t, toolGate(t.Context(), "write_file"),
		"requires approval, and a workflow run has no one to ask")
	require.ErrorContains(t, toolGate(t.Context(), "bash_exec"),
		"requires a capability token: kdeps token grant bash_exec")
}

func TestInstallStagePermission_GatesWorkflowChatTools(t *testing.T) {
	InstallStagePermission()
	t.Setenv("KDEPS_PERMISSION_MODE", "read-only")
	require.Error(t, executor.ToolPermission(t.Context(), "bash_exec"))
	require.NoError(t, executor.ToolPermission(t.Context(), "read_file"))
}
