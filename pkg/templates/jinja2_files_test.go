package templates_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/templates"
)

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func TestPreprocessJ2Files_RendersAgain(t *testing.T) {
	dir := t.TempDir()
	page := filepath.Join(dir, "public", "index.html")
	writeFiles(t, dir, map[string]string{
		"public/index.html.j2":     "<h1>{{ env.R32_TITLE }}</h1>",
		"node_modules/x/readme.j2": "{{ env.R32_TITLE }}",
	})

	t.Setenv("R32_TITLE", "one")
	require.NoError(t, templates.PreprocessJ2Files(dir))
	assert.Equal(t, "<h1>one</h1>", readFile(t, page))
	assert.True(t, templates.IsRendered(page))
	assert.NoFileExists(t, filepath.Join(dir, "node_modules", "x", "readme"))

	// A variable has changed.
	t.Setenv("R32_TITLE", "two")
	require.NoError(t, templates.PreprocessJ2Files(dir))
	assert.Equal(t, "<h1>two</h1>", readFile(t, page))

	// The template has changed.
	writeFiles(t, dir, map[string]string{"public/index.html.j2": "<h2>{{ env.R32_TITLE }}</h2>"})
	require.NoError(t, templates.PreprocessJ2Files(dir))
	assert.Equal(t, "<h2>two</h2>", readFile(t, page))

	// An edited file stays.
	writeFiles(t, dir, map[string]string{"public/index.html": "mine"})
	assert.False(t, templates.IsRendered(page))
	require.NoError(t, templates.PreprocessJ2Files(dir))
	assert.Equal(t, "mine", readFile(t, page))
	assert.NoFileExists(t, filepath.Join(dir, "public", ".kdeps-rendered"))

	// Deleted, it comes back.
	require.NoError(t, os.Remove(page))
	require.NoError(t, templates.PreprocessJ2Files(dir))
	assert.True(t, templates.IsRendered(page))

	// Without its template it is a file like any other.
	require.NoError(t, os.Remove(page+".j2"))
	assert.False(t, templates.IsRendered(page))
}

func TestPreprocessJ2Files_LeavesProjectFilesAlone(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"workflow.yaml.j2":              "a: 1",
		"resources/one.yaml.j2":         "a: 1",
		"resources/two.j2":              "a: 1",
		"resources/prompt.txt.j2":       "hi",
		"evals/cases.yml.j2":            "a: 1",
		"components/c/component.yml.j2": "a: 1",
		"data/resources/list.yaml.j2":   "a: 1",
	})
	require.NoError(t, templates.PreprocessJ2Files(dir))
	for _, name := range []string{
		"workflow.yaml", "resources/one.yaml", "resources/two", "evals/cases.yml", "components/c/component.yml",
	} {
		assert.NoFileExists(t, filepath.Join(dir, name))
	}
	assert.FileExists(t, filepath.Join(dir, "resources", "prompt.txt"))
	assert.FileExists(t, filepath.Join(dir, "data", "resources", "list.yaml"))
	assert.False(t, templates.IsProjectTemplate(filepath.Join(dir, "workflow.yaml")))
}
