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

package cmd_test

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
)

// rootEntryEnv runs from an empty folder with the repo's assets.
func rootEntryEnv(t *testing.T) {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("KDEPS_ASSETS_SRC", filepath.Join(filepath.Dir(file), "..", "..", "..", "assets"))
	t.Setenv("KDEPS_DEFAULT_BACKEND", "") // config.Load of an earlier test sets it
	t.Chdir(t.TempDir())
}

func TestRootEntry_NoWorkflowPrintsHelp(t *testing.T) {
	rootEntryEnv(t)
	root := cmd.NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(nil)
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), "Start here:")
	assert.NotContains(t, out.String(), "--agent-loop")
}

func TestRootEntry_AgentLoopFlagIsUnknown(t *testing.T) {
	rootEntryEnv(t)
	root := cmd.NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"--agent-loop"})
	err := root.Execute()
	require.EqualError(t, err, "unknown flag: --agent-loop\n"+
		"To chat with an agent, make a project: kdeps new my-agent --template assistant, then run kdeps run in it")
}

// A mistyped command, or a command name from another group, is named as one,
// before any asset download.
func TestRootEntry_UnknownCommandIsNamed(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"nosuchcommand"}, `"nosuchcommand" is not a kdeps command or a file` +
			". To find a key, a step or a function for it: kdeps explain nosuchcommand\nRun kdeps --help to see the commands"},
		{[]string{"package", "my-agent"}, `"package" is not a kdeps command or a file. ` +
			"To ship a project: kdeps build (a Docker image), or kdeps build --to with package, binary, iso or k8s\nRun kdeps --help to see the commands"},
		{[]string{"store", "nosuch"}, `"nosuch" is not a kdeps store command` +
			"\nRun kdeps store --help to see the commands"},
		{[]string{"llamafile", "list"}, "kdeps llamafile list is now kdeps model --list"},
		{[]string{"help", "nosuch"}, `"nosuch" is not a kdeps command or a file` +
			". To find a key, a step or a function for it: kdeps explain nosuch\nRun kdeps --help to see the commands"},
		{[]string{"doctor", "a", "b"}, "kdeps doctor does not use \"b\"" +
			"\nUsage: kdeps doctor [PROJECT] [flags]" +
			"\nRun kdeps doctor --help for more"},
		{[]string{"publish", "a", "b"}, "kdeps publish does not use \"b\"" +
			"\nUsage: kdeps publish [FOLDER | OWNER/REPO@TAG | URL | FILE] [flags]\nRun kdeps publish --help for more"},
		{[]string{"run", "--port", "abc", "workflow.yaml"}, `--port needs a whole number, not "abc"` +
			"\nRun kdeps run --help to see the flags"},
	} {
		rootEntryEnv(t)
		root := cmd.NewRootCmd()
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		root.SetArgs(tc.args)
		require.EqualError(t, root.Execute(), tc.want, tc.args)
		// No setup ran: kdeps writes config.yaml before it loads assets.
		assert.NoDirExists(t, filepath.Join(os.Getenv("HOME"), ".kdeps"), tc.args)
	}
}

// kdeps run with a missing file names the file, not a stat call.
func TestRootEntry_MissingWorkflowIsNamed(t *testing.T) {
	rootEntryEnv(t)
	root := cmd.NewRootCmd()
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"run", "nosuch.yaml"})
	require.EqualError(t, root.Execute(), "nosuch.yaml does not exist: give a workflow.yaml or its folder")
}

// Offline with no registry copy, kdeps info and kdeps upgrade --check say the
// registry cannot be downloaded, not that the formula does not exist.
func TestRootEntry_OfflineRegistryIsNamed(t *testing.T) {
	orig := formulas.ArchiveURL
	formulas.ArchiveURL = func(string) string { return "http://127.0.0.1:1/x" }
	t.Cleanup(func() { formulas.ArchiveURL = orig })
	for _, args := range [][]string{{"info", "llama3.2"}, {"upgrade", "--check"}, {"search", "llama"}} {
		rootEntryEnv(t)
		root := cmd.NewRootCmd()
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		root.SetArgs(args)
		err := root.Execute()
		require.ErrorContains(t, err, "cannot download registry kdeps/registry (", args)
		require.ErrorContains(t, err, "): connect to the internet and try again", args)
	}
}

// A command of another tool, a mistyped flag and a folder with no project each
// name the kdeps command to run.
func TestRootEntry_ErrorsNameTheCommandToRun(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"init"}, "To make a project: kdeps new my-agent"},
		{[]string{"deploy"}, "kdeps build"},
		{[]string{"run", "--prot", "3"}, "Did you mean --port?"},
		{[]string{"run"}, "To make a project: kdeps new my-agent"},
	} {
		rootEntryEnv(t)
		root := cmd.NewRootCmd()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(tt.args)
		require.ErrorContains(t, root.Execute(), tt.want, tt.args)
	}
}
