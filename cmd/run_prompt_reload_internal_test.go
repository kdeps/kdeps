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
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

const promptWorkflow = `apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: p, version: "1.0.0", targetActionId: echo}
deploy: {input: {sources: [interactive]}}
resources:
  - actionId: echo
    name: NAME
    apiResponse: {success: true, response: {a: "1"}}
`

func TestPromptReload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "workflow.yaml")
	save := func(name string) {
		text := bytes.ReplaceAll([]byte(promptWorkflow), []byte("NAME"), []byte(name))
		require.NoError(t, os.WriteFile(path, text, 0o600))
	}
	save("One")
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o700))
	var out bytes.Buffer
	r := newPromptReload(path, &out)
	assert.Nil(t, r.next(), "nothing changed")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".git", "x.yaml"), nil, 0o600))
	assert.Nil(t, r.next(), "not a file of the workflow")

	save("Second")
	wf := r.next()
	require.NotNil(t, wf)
	assert.Equal(t, "Second", wf.Resources[0].Name)
	assert.Contains(t, out.String(), "Reloaded the workflow.")
	assert.Nil(t, r.next())

	require.NoError(t, os.WriteFile(path, []byte("kind: ["), 0o600))
	assert.Nil(t, r.next())
	assert.Contains(t, out.String(), "Reload failed:")
	failed := out.String()
	assert.Nil(t, r.next())
	assert.Equal(t, failed, out.String(), "one save, one message")

	save("Third name")
	require.NotNil(t, r.next())
	assert.Contains(t, out.String(), "the last save loads again")
}

func TestPlanMode_Prompt(t *testing.T) {
	wf := &domain.Workflow{}
	assert.Equal(t, planPrompt, planMode(wf, &RunFlags{Interactive: true}))
	wf.Settings.Input = &domain.InputConfig{Sources: []string{"interactive"}}
	assert.Equal(t, planPrompt, planMode(wf, &RunFlags{}))
	wf.Settings.APIServer = &domain.APIServerConfig{PortNum: 16395}
	assert.Regexp(t, "^a server on .*, and "+planPrompt+"$", planMode(wf, &RunFlags{}))
}

// A prompt that reads a pipe keeps stdout for the answers.
func TestRunsOnce_PromptInAPipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(promptWorkflow), 0o600))
	orig := promptAtTerminalFunc
	t.Cleanup(func() { promptAtTerminalFunc = orig })
	for _, atTerminal := range []bool{true, false} {
		promptAtTerminalFunc = func() bool { return atTerminal }
		assert.Equal(t, !atTerminal, runsOnce(path, &RunFlags{}))
		assert.Equal(t, !atTerminal, runsOnce(path, &RunFlags{Interactive: true}))
	}
}
