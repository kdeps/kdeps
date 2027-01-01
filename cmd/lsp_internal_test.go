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

package cmd

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/lsp"
)

// lspScript writes a shell program, for a test that runs one.
func lspScript(t *testing.T, name, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the test program is a shell script")
	}
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755)) //nolint:gosec // a program
	return path
}

func lspFrame(method string, id int) string {
	body := fmt.Sprintf(`{"jsonrpc":"2.0","method":%q,"params":{}}`, method)
	if id > 0 {
		body = fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":%q,"params":{}}`, id, method)
	}
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body)
}

func TestLsp_NotInTheLists(t *testing.T) {
	root := NewRootCmd()
	command, _, err := root.Find([]string{"lsp"})
	require.NoError(t, err)
	assert.Equal(t, "lsp", command.Name())
	assert.True(t, command.Hidden, "a newcomer has nothing more to remember")
	assert.Contains(t, assetFreeCommands, "lsp")
}

func TestLsp_AnswersAnEditor(t *testing.T) {
	root := NewRootCmd()
	var out bytes.Buffer
	root.SetIn(strings.NewReader(lspFrame("initialize", 1) + lspFrame("shutdown", 2) + lspFrame("exit", 0)))
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"lsp"})
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), `"serverInfo":{"name":"kdeps"`)
	assert.Contains(t, out.String(), `"id":2,"result":null`)

	orig := lspProgramFunc
	t.Cleanup(func() { lspProgramFunc = orig })
	lspProgramFunc = func() (string, error) { return "", errors.New("no program") }
	root = NewRootCmd()
	root.SetErr(io.Discard)
	root.SetArgs([]string{"lsp"})
	require.EqualError(t, root.Execute(), "no program")
}

func TestEditorProject(t *testing.T) {
	base := t.TempDir()
	write := func(name string) string {
		path := filepath.Join(base, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))
		return path
	}
	workflow := write("shop/workflow.yaml")
	step := write("shop/resources/step.yaml")
	component := write("shop/components/greeter/component.yaml")
	inComponent := write("shop/components/greeter/resources/hello.yaml")
	alone := write("parts/tool/component.yaml")
	agency := write("team/agency.yaml")
	agent := write("team/agents/one/workflow.yaml")
	write("repo/workflow.yaml")
	write("repo/inner/.git/HEAD")
	inner := write("repo/inner/notes.yaml")
	deep := write("shop/a/b/c/d/e/f/g/h/i/deep.yaml")

	assert.Equal(t, workflow, editorProject(workflow))
	assert.Equal(t, workflow, editorProject(step))
	assert.Equal(t, workflow, editorProject(component), "the project that uses the component")
	assert.Equal(t, workflow, editorProject(inComponent))
	assert.Equal(t, alone, editorProject(alone))
	assert.Equal(t, agency, editorProject(agent), "the agency of the agent")
	assert.Equal(t, agency, editorProject(agency))
	assert.Empty(t, editorProject(inner), "no higher than the git repository")
	assert.Empty(t, editorProject(deep), "too far below the project")
	assert.Empty(t, editorProject(filepath.Join(string(filepath.Separator), "notes.yaml")))
}

func TestValidateForEditor(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	kdeps := lspScript(t, "kdeps", `echo "$@ in $(pwd) track=$DO_NOT_TRACK" > args.txt
echo '{"valid": false, "problems": [{"file": "resources/a.yaml", "line": 3, "column": 5, "severity": "error", "step": "a", "message": "wrong"}]}'
exit 1`)
	problems, err := validateForEditor(ctx, kdeps, dir)
	require.NoError(t, err, "a project with a mistake ends with a code")
	want := []lsp.Problem{{File: "resources/a.yaml", Line: 3, Column: 5, Severity: "error", Message: "wrong"}}
	assert.Equal(t, want, problems)
	args, err := os.ReadFile(filepath.Join(dir, "args.txt"))
	require.NoError(t, err)
	assert.Contains(t, string(args), "validate --format json --skip-env in ")
	assert.Contains(t, string(args), filepath.Base(dir)+" track=1")

	broken := lspScript(t, "kdeps", `echo "some line" >&2; echo "Error: config.yaml cannot be read" >&2; exit 1`)
	_, err = validateForEditor(ctx, broken, dir)
	require.ErrorContains(t, err, "kdeps validate: exit status 1: config.yaml cannot be read")

	stopped, stop := context.WithCancel(ctx)
	stop()
	_, err = validateForEditor(stopped, kdeps, dir)
	require.ErrorIs(t, err, context.Canceled)
}

func TestVsix(t *testing.T) {
	data, err := vsix("3.48.1-nightly202701010923 (commit: abc)")
	require.NoError(t, err)
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	files := map[string]string{}
	for _, file := range archive.File {
		r, openErr := file.Open()
		require.NoError(t, openErr)
		text, readErr := io.ReadAll(r)
		require.NoError(t, readErr)
		files[file.Name] = string(text)
	}
	assert.Len(t, files, 4)
	assert.Contains(t, files["extension.vsixmanifest"], `Id="kdeps" Version="3.48.1" Publisher="kdeps"`)
	assert.Contains(t, files["extension.vsixmanifest"], `Value="^1.75.0"`)
	assert.Contains(t, files["[Content_Types].xml"], `Extension=".vsixmanifest"`)
	var pkg struct {
		Version string `json:"version"`
		Main    string `json:"main"`
	}
	require.NoError(t, json.Unmarshal([]byte(files["extension/package.json"]), &pkg))
	assert.Equal(t, "3.48.1", pkg.Version)
	assert.Equal(t, "./extension.js", pkg.Main)
	assert.Contains(t, files["extension/extension.js"], "spawn(program, ['lsp']")

	data, err = vsix("dev (commit: dev)")
	require.NoError(t, err)
	assert.NotEmpty(t, data, "a build that is no release has the version of the file")
}

func TestLsp_VSCode(t *testing.T) {
	run := func(args ...string) (string, error) {
		root := NewRootCmd()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(append([]string{"lsp"}, args...))
		err := root.Execute()
		return out.String(), err
	}

	t.Run("the editor is no command: the file and how to install it", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		out, err := run("--vscode")
		require.NoError(t, err)
		assert.Contains(t, out, "code is not a command on this computer. The extension is in the file:")
		assert.Contains(t, out, `"Extensions: Install from VSIX..."`)
		file := ""
		for _, line := range strings.Split(out, "\n") {
			if strings.HasSuffix(line, "kdeps.vsix") {
				file = strings.TrimSpace(line)
			}
		}
		require.FileExists(t, file)
		require.NoError(t, os.RemoveAll(filepath.Dir(file)))
	})

	t.Run("the editor installs the file", func(t *testing.T) {
		editor := lspScript(t, "cursor",
			`echo "$1 $3" > "$(dirname "$0")/args.txt"; cp "$2" "$(dirname "$0")/got.vsix"`)
		t.Setenv("PATH", filepath.Dir(editor)+string(os.PathListSeparator)+os.Getenv("PATH"))
		out, err := run("--vscode=cursor")
		require.NoError(t, err)
		assert.Contains(t, out, "cursor now marks the mistakes of kdeps validate while you type.")
		args, err := os.ReadFile(filepath.Join(filepath.Dir(editor), "args.txt"))
		require.NoError(t, err)
		assert.Equal(t, "--install-extension --force\n", string(args))
		got, err := os.ReadFile(filepath.Join(filepath.Dir(editor), "got.vsix"))
		require.NoError(t, err)
		_, err = zip.NewReader(bytes.NewReader(got), int64(len(got)))
		require.NoError(t, err)
	})

	t.Run("the editor fails: its words", func(t *testing.T) {
		editor := lspScript(t, "code", `echo "no room on the disk"; exit 3`)
		t.Setenv("PATH", filepath.Dir(editor)+string(os.PathListSeparator)+os.Getenv("PATH"))
		_, err := run("--vscode")
		require.ErrorContains(t, err, "code --install-extension: exit status 3\nno room on the disk")
	})
}
