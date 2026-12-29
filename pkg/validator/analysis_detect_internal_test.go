package validator

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/netenv"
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

// A component of kdeps that did not download is not a wrong name.
func TestUnknownComponentMessage_SaysWhyTheDownloadFailed(t *testing.T) {
	t.Cleanup(func() { assets.SetOnDemand(nil) })
	for _, name := range netenv.ProxyVars() {
		t.Setenv(name, "http://proxy.example.com:8080")
	}
	assets.SetOnDemand(func(string) error { return errors.New("Proxy Authentication Required") })
	assert.False(t, assets.InstallOnDemand("components/offline_probe"))
	got := unknownComponentMessage("offline_probe", nil)
	assert.Contains(t, got, `component "offline_probe" could not be downloaded: Proxy Authentication Required`)
	assert.Contains(t, got, "The proxy proxy.example.com:8080 needs a login")

	assets.SetOnDemand(func(string) error { return assets.ErrNoSuchItem })
	assert.False(t, assets.InstallOnDemand("components/no_such_probe"))
	assert.Contains(t, unknownComponentMessage("no_such_probe", nil), `component "no_such_probe" not found`)
}

func TestUnknownComponent_SuggestsAPublishedComponent(t *testing.T) {
	t.Cleanup(func() { assets.SetPublished(nil) })
	assets.SetPublished(func() []string {
		return []string{"components/zz_parcel_send", "components/zz_parcel_read", "tools/zz_parcel_tool"}
	})
	candidates := componentCandidates(&domain.Workflow{})
	assert.Contains(t, candidates, "zz_parcel_send", "not on this computer: kdeps downloads it on first use")
	assert.NotContains(t, candidates, "zz_parcel_tool", "a tool is not a component")

	assert.Equal(t, `component "zz_parcl_send" not found; did you mean "zz_parcel_send"?`,
		unknownComponentMessage("zz_parcl_send", candidates))
	assert.Equal(t, `component "zz_parcel" not found. With "zz_parcel" in the name: `+
		`zz_parcel_read, zz_parcel_send. List them: kdeps info components`,
		unknownComponentMessage("zz_parcel", candidates))
	assert.Contains(t, unknownComponentMessage("qq_nothing_like_it", candidates),
		"it is not in components/ and not a kdeps component")
}
