package codegraph

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	kdepstools "github.com/kdeps/kdeps/v3/pkg/tools"
)

func TestExposedToolsAreKartographerTools(t *testing.T) {
	names, err := exposedNames()
	require.NoError(t, err)
	assert.Contains(t, names, "find_symbol")
	assert.NotContains(t, names, "remember", "memory tools stay with kdeps")
}

func TestRegisterOffersEachExposedToolWithPrefix(t *testing.T) {
	names, err := exposedNames()
	require.NoError(t, err)

	reg := kdepstools.NewRegistry()
	require.NoError(t, Register(reg, t.TempDir()))
	for _, name := range names {
		tool := reg.Get(ToolPrefix + name)
		require.NotNil(t, tool, name)
		assert.Equal(t, "code", tool.Category)
		assert.NotEmpty(t, tool.Description)
	}
}

func TestToolParamsReadsTypesRequiredAndDefaults(t *testing.T) {
	params := toolParams(map[string]any{
		"properties": map[string]any{
			"term":  map[string]any{"type": "string", "description": "Substring of the symbol name."},
			"limit": map[string]any{"type": "integer", "default": 30},
		},
		"required": []string{"term"},
	})
	assert.Equal(t, "string", params["term"].Type)
	assert.True(t, params["term"].Required)
	assert.Equal(t, "integer", params["limit"].Type)
	assert.False(t, params["limit"].Required)
	assert.EqualValues(t, 30, params["limit"].Default)
}

func TestCodeGraphToolRunsOnTheWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	require.NoError(
		t,
		os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/hello\n\ngo 1.21\n"), 0o600),
	)
	require.NoError(
		t,
		os.WriteFile(
			filepath.Join(dir, "hello.go"),
			[]byte("package hello\n\nfunc Greet() string { return \"hi\" }\n"),
			0o600,
		),
	)

	reg := kdepstools.NewRegistry()
	require.NoError(t, Register(reg, dir))
	out, err := reg.Get(ToolPrefix + "find_symbol").Execute(map[string]any{"term": "Greet"})
	require.NoError(t, err)
	assert.True(t, strings.Contains(out, "Greet"), out)
}

func TestRegisterOffersTheChangeImpactTools(t *testing.T) {
	reg := kdepstools.NewRegistry()
	require.NoError(t, Register(reg, t.TempDir()))
	for _, name := range []string{"impact_and_risk", "impact_of_diff"} {
		tool := reg.Get(ToolPrefix + name)
		require.NotNil(t, tool, name)
		assert.NotEmpty(t, tool.Parameters, name)
	}
}

func TestRegisteredToolIgnoresTheLoopsOwnArguments(t *testing.T) {
	reg := kdepstools.NewRegistry()
	require.NoError(t, Register(reg, t.TempDir()))
	tool := reg.Get(ToolPrefix + "search")
	require.NotNil(t, tool)
	bg := make(chan struct{})
	_, err := tool.Execute(map[string]any{"query": "x", "_ctx": t.Context(), "_bg_ch": (<-chan struct{})(bg)})
	if err != nil {
		assert.NotContains(t, err.Error(), "unsupported type", "the loop's _ctx and _bg_ch are not sent to the tool")
	}
}

// A first run installs what it reads. The rules were read once at start-up,
// before anything could install them, so every code tool failed until
// `kdeps install codegraph`.
func TestFirstToolCallInstallsTheRules(t *testing.T) {
	reg := kdepstools.NewRegistry()
	dir := t.TempDir()
	require.NoError(t, Register(reg, dir))

	src := t.TempDir()
	t.Setenv(assets.SourceEnv, "")
	t.Setenv("KDEPS_ASSETS_DIR", src)
	assets.SetOnDemand(nil)
	require.Error(t, Configure(), "the start-up read finds nothing")

	var asked []string
	assets.SetOnDemand(func(id string) error {
		asked = append(asked, id)
		return assets.ErrNoSuchItem
	})
	t.Cleanup(func() { assets.SetOnDemand(nil) })
	_, err := reg.Get(ToolPrefix + "stats").Execute(map[string]any{})
	require.ErrorContains(t, err, "kdeps install codegraph")
	assert.Equal(t, []string{"codegraph/rules"}, asked)
}
