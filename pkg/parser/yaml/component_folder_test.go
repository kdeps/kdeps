package yaml_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A component's steps can be files in its resources/ folder. A call runs
// Component.Resources, so the parser must put them there, each one after the
// steps it requires and whatever the files are called.
func TestParseWorkflow_ComponentResourcesFolder(t *testing.T) {
	t.Setenv("KDEPS_COMPONENT_DIR", t.TempDir())
	dir := t.TempDir()
	write := func(name, body string) {
		p := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	}
	write("workflow.yaml", `apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: w, version: "1.0.0", targetActionId: main}
resources:
  - actionId: main
    name: Main
    component: {name: greeter, with: {who: Ann}}
`)
	write("components/greeter/component.yaml", `apiVersion: kdeps.io/v1
kind: Component
metadata: {name: greeter, version: "1.0.0"}
interface:
  inputs:
    - {name: who, type: string, required: true}
`)
	write("components/greeter/resources/a-last.yaml", `actionId: last
name: Last
flow: {requires: [first]}
apiResponse: {success: true, response: "{{ get('first') }}"}
`)
	write("components/greeter/resources/z-first.yaml", `actionId: first
name: First
apiResponse: {success: true, response: hi}
`)

	wf, err := newTestParser(t).ParseWorkflow(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)
	var ids []string
	for _, r := range wf.Components["greeter"].Resources {
		ids = append(ids, r.ActionID)
	}
	assert.Equal(t, []string{"first", "last"}, ids)
}

func TestLoadProjectComponent_ToolYAML(t *testing.T) {
	p := newTestParser(t)
	dir := filepath.Join(t.TempDir(), "crm")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	_, found, err := p.LoadProjectComponent(dir)
	require.NoError(t, err)
	assert.False(t, found, "neither file")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "tool.yaml"), []byte("exec: {command: ls}\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "component.yaml"), []byte("kind: Component\n"), 0o600))
	_, _, err = p.LoadProjectComponent(dir)
	require.ErrorContains(t, err, "has component.yaml and tool.yaml: keep one")
}
