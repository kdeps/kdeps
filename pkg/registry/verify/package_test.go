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

package verify_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/registry/verify"
)

const goodProject = "apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: test\n  version: 1.0.0\n  description: Reads invoices\n"

func packageFindings(t *testing.T, files map[string]string) []string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	}
	_, result, err := verify.Package(t.Context(), dir)
	require.NoError(t, err)
	out := make([]string, 0, len(result.Findings))
	for _, f := range result.Findings {
		out = append(out, f.String())
	}
	return out
}

func TestPackage_Findings(t *testing.T) {
	const key = "sk-abcdefghij1234567890klmn"
	cases := []struct {
		name  string
		files map[string]string
		want  []string // parts of the findings, in order; none for a clean package
	}{
		{"clean", map[string]string{"workflow.yaml": goodProject}, nil},
		{"license and tags in kdeps.pkg.yaml", map[string]string{
			"workflow.yaml": goodProject, "kdeps.pkg.yaml": "license: MIT\ntags: [a]\n",
		}, nil},
		{"no project", map[string]string{"notes.yaml": "a: 1\n"}, []string{"[ERROR] . (project): no workflow.yaml"}},
		{"no metadata", map[string]string{"workflow.yaml": "kind: Workflow\n"}, []string{
			"the package has no name", "the package has no version", "[ WARN] . (metadata.description)",
		}},
		{"a name that is a path", map[string]string{
			"component.yaml": "metadata: {name: ../x, version: 1.0.0, description: d}\n",
		}, []string{`"../x" cannot name a package`}},
		{"another version in kdeps.pkg.yaml", map[string]string{
			"workflow.yaml": goodProject, "kdeps.pkg.yaml": "version: 2.0.0\n",
		}, []string{`version "2.0.0" is not the one of the project ("1.0.0")`}},
		{"a key in a script", map[string]string{
			"workflow.yaml": goodProject, "scripts/run.py": "import x\nkey = '" + key + "'\n",
		}, []string{"scripts/run.py (line 2): this looks like a key (sk-abc...)"}},
		{"a key in a credential field counts once", map[string]string{
			"workflow.yaml": goodProject, "resources/a.yaml": "chat:\n  apiKey: " + key + "\n",
		}, []string{"hardcoded LLM / service API key"}},
		{"the shape of a key", map[string]string{
			"workflow.yaml": goodProject, "README.md": "sk-xxxxxxxxxxxxxxxxxxxxxxxx1 sk-your-api-key-goes-right-here\n",
		}, nil},
		{"a fixed model", map[string]string{
			"workflow.yaml":    goodProject,
			"resources/a.yaml": "chat:\n  model:\n    name: gpt-5\n",
			"resources/b.yaml": "chat:\n  model:\n    name: pybot\n",
		}, []string{`model "gpt-5" is fixed`}},
		{"a model that an expression gives, and the model field of a response", map[string]string{
			"workflow.yaml":    goodProject,
			"resources/a.yaml": "chat:\n  model:\n    name: get('model')\n",
			"resources/b.yaml": "apiResponse:\n  response:\n" +
				"    model: get('llm').model\n    note:\n      model: fixed-text\n",
		}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := packageFindings(t, c.files)
			require.Len(t, got, len(c.want), "%v", got)
			for i, want := range c.want {
				assert.Contains(t, got[i], want)
				assert.NotContains(t, got[i], key)
			}
		})
	}
}

func TestPackage_EnvFileThatGitWouldPublish(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	require.NoError(t, exec.Command("git", "init", "-q", dir).Run())
	write("workflow.yaml", goodProject)
	write(".env", "OPENAI_API_KEY=x\n")
	_, result, err := verify.Package(t.Context(), dir)
	require.NoError(t, err)
	require.Len(t, result.Findings, 1)
	assert.True(t, result.HasErrors())
	assert.Contains(t, result.Findings[0].Message, ".gitignore")

	write(".gitignore", ".env\n")
	_, result, err = verify.Package(t.Context(), dir)
	require.NoError(t, err)
	assert.Empty(t, result.Findings)

	write(".env.staging", "OPENAI_API_KEY=x\n")
	write(".env.example", "OPENAI_API_KEY=\n")
	_, result, err = verify.Package(t.Context(), dir)
	require.NoError(t, err)
	require.Len(t, result.Findings, 1, "the example is there to be published")
	assert.Equal(t, ".env.staging", result.Findings[0].File)
	assert.Contains(t, result.Findings[0].Message, "add .env.staging to .gitignore")
}

func TestPackage_DatabaseThatGitWouldPublish(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	write := func(name, body string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	require.NoError(t, exec.Command("git", "init", "-q", dir).Run())
	write("workflow.yaml", goodProject)
	write("orders.db", "SQLite format 3\x00 and the data")
	write("notes.db", "not SQLite")
	_, result, err := verify.Package(t.Context(), dir)
	require.NoError(t, err)
	require.Len(t, result.Findings, 1)
	assert.False(t, result.HasErrors())
	assert.Equal(t, "orders.db", result.Findings[0].File)

	write(".gitignore", "*.db\n")
	_, result, err = verify.Package(t.Context(), dir)
	require.NoError(t, err)
	assert.Empty(t, result.Findings)
}

// A package whose only model is PyBot gets a warning: PyBot gives fixed
// answers, and nobody should share that by accident. It stays a warning.
func TestPackage_OnlyModelIsTheStandIn(t *testing.T) {
	onlyPybot := packageFindings(t, map[string]string{
		"workflow.yaml":    goodProject,
		"resources/a.yaml": "chat:\n  model:\n    name: pybot\n",
		"resources/b.yaml": "chat:\n  model:\n    name: PyBot\n",
	})
	require.Len(t, onlyPybot, 1)
	assert.Contains(t, onlyPybot[0], "WARN")
	assert.Contains(t, onlyPybot[0], "the only model of this package is pybot")

	for name, files := range map[string]map[string]string{
		"no model step":         {"workflow.yaml": goodProject},
		"a model of the config": {"workflow.yaml": goodProject, "resources/a.yaml": "chat:\n  prompt: hi\n"},
		"pybot and an expression": {
			"workflow.yaml":    goodProject,
			"resources/a.yaml": "chat:\n  model:\n    name: pybot\n",
			"resources/b.yaml": "chat:\n  model:\n    name: \"{{ env('MODEL') }}\"\n",
		},
	} {
		assert.Empty(t, packageFindings(t, files), name)
	}
}
