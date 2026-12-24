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
	SetStagePermission(func(_ context.Context, stage Stage) error {
		kind := stage.Kind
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

// before: and after: entries pass the same check as a step, each with the name
// of the component that it calls.
func TestCheckInlinePermission(t *testing.T) {
	var seen []Stage
	SetStagePermission(func(_ context.Context, stage Stage) error {
		seen = append(seen, stage)
		if stage.Name == "exec" {
			return errors.New("denied by policy")
		}
		return nil
	})
	t.Cleanup(func() { SetStagePermission(nil) })
	ctx := &ExecutionContext{Workflow: &domain.Workflow{Components: map[string]*domain.Component{
		"file":  {},
		"setup": {Setup: &domain.ComponentSetup{Commands: []string{"true"}}},
	}}}
	call := func(name string) *domain.InlineResource {
		return &domain.InlineResource{Component: &domain.ComponentCallConfig{Name: name}}
	}
	require.NoError(t, checkInlinePermission(ctx, call("file")))
	require.NoError(t, checkInlinePermission(ctx, call("setup")))
	require.EqualError(t, checkInlinePermission(ctx, call("exec")), "denied by policy")
	assert.Equal(t, []Stage{
		{Kind: "component", Name: "file"},
		{Kind: "component", Name: "setup", RunsCommands: true},
		{Kind: "component", Name: "exec", RunsCommands: true}, // not known
	}, seen)

	_, err := (&Engine{}).executeSingleInlineResource(*call("exec"), 0, ctx)
	require.ErrorContains(t, err, "denied by policy")

	SetStagePermission(nil)
	assert.NoError(t, checkInlinePermission(nil, call("exec")))
}

func TestCalledTool(t *testing.T) {
	const base = "http://kdeps.api/apis/tools.kdeps.io/v1/tools/"
	assert.Equal(t, "exec", calledTool(base+"exec/call"))
	for _, url := range []string{"https://example.com", base + "exec", base + "{{ get('x') }}/call", base + "a/b/call"} {
		assert.Empty(t, calledTool(url), url)
	}
}
