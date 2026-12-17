package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestBuildActionIDIndex(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{
		Resources: []*domain.Resource{
			{ActionID: "step1"},
			{ActionID: "step2"},
		},
	}
	idx := buildActionIDIndex(wf)
	assert.True(t, idx["step1"])
	assert.True(t, idx["step2"])
	assert.False(t, idx["step3"])
}

func TestBuildComponentNameIndex(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{
		Components: map[string]*domain.Component{
			"myComp": {},
			"other":  {},
		},
	}
	idx := buildComponentNameIndex(wf)
	assert.True(t, idx["myComp"])
	assert.True(t, idx["other"])
	assert.False(t, idx["missing"])
}

func TestDetectUnreachable_NoTarget(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{
		Resources: []*domain.Resource{{ActionID: "a"}},
	}
	issues := detectUnreachable(wf)
	assert.Empty(t, issues)
}

func TestDetectUnreachable_AllReachable(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{TargetActionID: "b"},
		Resources: []*domain.Resource{
			{ActionID: "b", Requires: []string{"a"}},
			{ActionID: "a"},
		},
	}
	issues := detectUnreachable(wf)
	assert.Empty(t, issues)
}

func TestDetectUnreachable_HasUnreachable(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{TargetActionID: "a"},
		Resources: []*domain.Resource{
			{ActionID: "a"},
			{ActionID: "orphan"},
		},
	}
	issues := detectUnreachable(wf)
	assert.Len(t, issues, 1)
	assert.Equal(t, "orphan", issues[0].ActionID)
}

func TestIsKnownActionOrComponent(t *testing.T) {
	t.Parallel()
	actions := map[string]bool{"step1": true}
	comps := map[string]bool{"comp1": true}
	assert.True(t, isKnownActionOrComponent("step1", actions, comps))
	assert.True(t, isKnownActionOrComponent("comp1", actions, comps))
	assert.False(t, isKnownActionOrComponent("unknown", actions, comps))
}

func TestRequiredInputProblem(t *testing.T) {
	t.Parallel()
	cc := &domain.ComponentCallConfig{Name: "http_request", With: map[string]any{"url": "", "n": 0, "ok": "x"}}
	assert.Contains(t, requiredInputProblem(cc, "missing"), "not provided")
	assert.Equal(t, `component "http_request" requires input "url" but it is empty: set it under with`,
		requiredInputProblem(cc, "url"))
	assert.Empty(t, requiredInputProblem(cc, "n"))
	assert.Empty(t, requiredInputProblem(cc, "ok"))
}

func TestDetectMissingComponentInputs_None(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{}
	issues := detectMissingComponentInputs(wf)
	assert.Empty(t, issues)
}

func TestDetectMissingComponentInputs_RequireOneOf(t *testing.T) {
	t.Parallel()
	py := &domain.Component{Interface: &domain.ComponentInterface{
		Inputs: []domain.ComponentInput{
			{Name: "script", Type: "string"},
			{Name: "scriptFile", Type: "string"},
		},
		RequireOneOf: [][]string{{"script", "scriptFile"}},
	}}
	call := func(with map[string]interface{}) *domain.Workflow {
		return &domain.Workflow{
			Components: map[string]*domain.Component{"python": py},
			Resources: []*domain.Resource{{ActionID: "run",
				Component: &domain.ComponentCallConfig{Name: "python", With: with}}},
		}
	}
	issues := detectMissingComponentInputs(call(map[string]interface{}{"script": ""}))
	require.Len(t, issues, 1)
	assert.Equal(t, severityError, issues[0].Severity)
	assert.Equal(t, `component "python" needs script or scriptFile: set one under with`, issues[0].Message)
	assert.Empty(t, detectMissingComponentInputs(call(map[string]interface{}{"scriptFile": "a.py"})))
}
