package executor

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestCheckStagePermission_DeniedKindBlocksTheResource(t *testing.T) {
	SetStagePermission(func(_ context.Context, kind string) error {
		if kind == "exec" {
			return errors.New("denied by policy")
		}
		return nil
	})
	t.Cleanup(func() { SetStagePermission(nil) })

	denied := &domain.Resource{ActionID: "run", Exec: &domain.ExecConfig{}}
	err := checkStagePermission(nil, denied)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stage run")
	assert.Contains(t, err.Error(), "denied by policy")

	allowed := &domain.Resource{ActionID: "chat", Python: &domain.PythonConfig{}}
	assert.NoError(t, checkStagePermission(nil, allowed))
}

func TestCheckStagePermission_NoCheckAllowsEverything(t *testing.T) {
	SetStagePermission(nil)
	assert.NoError(t, checkStagePermission(nil, &domain.Resource{ActionID: "run", Exec: &domain.ExecConfig{}}))
}

func TestToolPermission(t *testing.T) {
	SetToolPermission(nil)
	assert.NoError(t, ToolPermission(t.Context(), "write_file"), "nothing installed: every tool")
	SetToolPermission(func(_ context.Context, name string) error {
		if name == "write_file" {
			return errors.New("denied")
		}
		return nil
	})
	t.Cleanup(func() { SetToolPermission(nil) })
	assert.Error(t, ToolPermission(t.Context(), "write_file"))
	assert.NoError(t, ToolPermission(t.Context(), "read_file"))
}
