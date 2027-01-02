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

package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// asPackedProgram makes this process a program of kdeps build --to binary.
func asPackedProgram(t *testing.T) string {
	t.Helper()
	program := writeEmbeddedTestBinary(t, t.TempDir())
	origExe, origArgs := osExecutable, os.Args
	t.Cleanup(func() { osExecutable, os.Args = origExe, origArgs })
	osExecutable = func() (string, error) { return program, nil }
	os.Args = []string{"./shop"}
	return program
}

// Who runs a packed program has no kdeps: no text may name a kdeps command.
func TestPackedProgram_NamesItselfNotKdeps(t *testing.T) {
	home := shipProject(t)
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(home, "config.yaml"))
	wf, err := ParseWorkflowFile("workflow.yaml")
	require.NoError(t, err)
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")

	assert.Equal(t, "kdeps config --token", tokenCommand())
	assert.Contains(t, tryAsk(wf, "127.0.0.1:1"), "kdeps ask")
	assert.Equal(t, progressOut(), packageOut())

	assert.Contains(t, missingConfigHead(), "kdeps env")

	program := asPackedProgram(t)
	assert.NotContains(t, missingConfigHead(), "kdeps")
	assert.Equal(t, "./shop --token", tokenCommand())
	assert.Empty(t, tryAsk(wf, "127.0.0.1:1"))
	assert.NotEqual(t, progressOut(), packageOut())

	os.Args = []string{"./shop", "--token"}
	code := 0
	assert.Empty(t, captureStdout(t, func() { code = RunEmbeddedPackage("1", "c", program) }))
	assert.Equal(t, 1, code, "there is no token yet")

	out := captureStdout(t, func() {
		missing, tokenErr := devAPIToken(true, true)
		require.NoError(t, tokenErr)
		assert.False(t, missing)
	})
	assert.Contains(t, out, "(print it: ./shop --token)")
	assert.NotContains(t, out, "kdeps config")
	assert.Contains(t, TryIt(wf, "127.0.0.1:1"), "./shop --token")

	token := captureStdout(t, func() { code = RunEmbeddedPackage("1", "c", program) })
	assert.Zero(t, code)
	assert.Equal(t, os.Getenv("KDEPS_API_AUTH_TOKEN")+"\n", token)
}

func TestResolvePrepackageTargets_ThisComputerOrAll(t *testing.T) {
	host, err := resolvePrepackageTargets("")
	require.NoError(t, err)
	assert.Equal(t, []archTarget{{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}}, host)
	all, err := resolvePrepackageTargets("all")
	require.NoError(t, err)
	assert.Equal(t, allArchTargets, all)
}

func TestPrintPrepackageSummary(t *testing.T) {
	out := captureStdout(t, func() {
		require.NoError(t, printPrepackageSummary(
			[]string{"a-linux-amd64", "a-linux-arm64"},
			[]skippedTarget{{arch: "darwin-arm64", err: os.ErrNotExist}},
		))
	})
	assert.Contains(t, out, "Not made for darwin-arm64: file does not exist")
	assert.Contains(t, out, "the file for their kind of computer")
	assert.Contains(t, out, "a-linux-amd64 --dev")
}

// A package that somebody sent can be looked at before it runs.
func TestInfo_PackageFile(t *testing.T) {
	shipProject(t)
	_, _, err := runNames(t, "build", "--to", "package")
	require.NoError(t, err)
	t.Setenv("KDEPS_AGENTS_DIR", t.TempDir())
	out, _, err := runNames(t, "info", "shop-1.0.0.kdeps")
	require.NoError(t, err)
	assert.Contains(t, out, "shop 1.0.0 (workflow)")
	assert.Contains(t, out, "kdeps run shop-1.0.0.kdeps --dev")
	assert.Contains(t, out, "Quick Start")

	_, _, err = runNames(t, "info", "gone.kdeps")
	require.ErrorContains(t, err, "gone.kdeps does not exist")
	require.NoError(t, os.WriteFile("bad.kdeps", []byte("x"), 0o600))
	_, _, err = runNames(t, "info", "bad.kdeps")
	require.ErrorContains(t, err, "read bad.kdeps")
	empty := buildMinimalKdepsArchive(t, "notes.txt", "x")
	require.NoError(t, os.WriteFile("empty.kdeps", empty, 0o600))
	_, _, err = runNames(t, "info", "empty.kdeps")
	require.ErrorContains(t, err, "not a kdeps package")
	require.ErrorIs(t, missingPackageFile("x", os.ErrPermission), os.ErrPermission)
}

func TestInfo_PackageFileNeedsValues(t *testing.T) {
	shipProject(t)
	t.Setenv("OPENAI_API_KEY", "")
	file := filepath.Join("resources", "llm.yaml")
	step, err := os.ReadFile(file)
	require.NoError(t, err)
	cloud := bytes.Replace(step, []byte("name: pybot"), []byte("name: gpt-4o\n    backend: openai"), 1)
	require.NoError(t, os.WriteFile(file, cloud, 0o600))
	_, _, err = runNames(t, "build", "--to", "package")
	require.NoError(t, err)
	out, _, err := runNames(t, "info", "shop-1.0.0.kdeps")
	require.NoError(t, err)
	assert.Contains(t, out, "It needs these values, in the shell or in .env: OPENAI_API_KEY")
}

const sendComponent = `apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: greetz
  version: 1.0.0
  description: Says hello
  targetActionId: say
interface:
  inputs:
    - name: who
      type: string
      required: true
resources:
  - actionId: say
    apiResponse:
      success: true
`

// kdeps search says "kdeps install NAME, then kdeps add NAME".
func TestInstalledComponent_IsAddedToAProject(t *testing.T) {
	home := shipProject(t)
	installed := filepath.Join(home, ".kdeps", "components")
	t.Setenv("KDEPS_COMPONENT_DIR", installed)
	project, err := os.Getwd()
	require.NoError(t, err)

	t.Chdir(t.TempDir())
	var out bytes.Buffer
	c := &cobra.Command{}
	c.SetOut(&out)
	tree := placeTree(t, map[string]string{"component.yaml": sendComponent})
	pkg := &domain.KdepsPkg{Name: "greetz", Type: pkgTypeComponent}
	require.NoError(t, installRegistryComponent(c, pkg, tree, "1.0.0"))
	assert.Contains(t, out.String(), "kdeps add greetz")
	require.ErrorContains(t, checkRunName([]string{"greetz"}), "is a step for a project")

	t.Chdir(project)
	text, _, err := runNames(t, "add", "greetz")
	require.NoError(t, err, text)
	assert.FileExists(t, filepath.Join("components", "greetz", "component.yaml"))
	assert.Empty(t, installedComponent(".", "greetz"), "the project has its own")
	assert.Empty(t, installedComponent(".", "../x"))

	_, _, err = runNames(t, "build", "--to", "package", filepath.Join("components", "greetz"))
	require.NoError(t, err)
	text, _, err = runNames(t, "info", "greetz-1.0.0.komponent")
	require.NoError(t, err)
	assert.Contains(t, text, "kdeps install greetz-1.0.0.komponent")
	assert.Contains(t, text, "kdeps add greetz")

	// A component of kdeps itself wins over an installed one of that name.
	require.NoError(t, os.MkdirAll(filepath.Join(installed, "http_request"), 0o700))
	require.NoError(t, os.WriteFile(
		filepath.Join(installed, "http_request", "component.yaml"), []byte(sendComponent), 0o600))
	assert.Empty(t, installedComponent(".", "http_request"))
}

func TestCopyName(t *testing.T) {
	assert.Equal(t, "my-shop", copyName("shop"))
	assert.Equal(t, "my-shop-2", copyName("my-shop"))
}

// What kdeps build writes never goes to git: a program has more than the
// 100 MB that GitHub takes.
func TestGitignore_NamesEachProgram(t *testing.T) {
	shipProject(t)
	data, err := os.ReadFile(".gitignore")
	require.NoError(t, err)
	for _, target := range allArchTargets {
		assert.Contains(t, string(data), "\n*"+prepackageOutputName("", target)+"\n")
	}
}

func TestAllow_RefusesAMistypedName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	_, _, err := runNames(t, "allow", "bash_exe")
	require.ErrorContains(t, err, `did you mean "bash_exec"?`)
	out, _, err := runNames(t, "allow")
	require.NoError(t, err)
	assert.Contains(t, out, "Nothing is allowed")
}
