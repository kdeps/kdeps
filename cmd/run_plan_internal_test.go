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
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
)

// planProject writes an API workflow on port with one chat step on model.
func planProject(t *testing.T, port int, model string) string {
	t.Helper()
	assets, err := filepath.Abs(filepath.Join("..", "assets"))
	require.NoError(t, err)
	t.Setenv("KDEPS_ASSETS_SRC", assets)
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv(executorLLM.OverrideURLEnv, "")
	t.Setenv("KDEPS_BIND_PORT", "")
	t.Setenv("KDEPS_BIND_HOST", "")
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "resources"), 0o755))
	wf := fmt.Sprintf(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: plan-test
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: %d
    routes:
      - path: /api/v1/chat
        methods: [POST]
`, port)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(wf), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "llm.yaml"),
		[]byte("actionId: llm\nname: LLM\nchat:\n  model:\n    name: "+model+"\n  context:\n    prompt: hi\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "response.yaml"),
		[]byte("actionId: response\nname: Response\nflow:\n  requires: [llm]\napiResponse:\n  success: true\n"), 0o600))
	return dir
}

// snapshot is every file of dir with its content.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		require.NoError(t, err)
		if !d.IsDir() {
			raw, readErr := os.ReadFile(p)
			require.NoError(t, readErr)
			out[p] = string(raw)
		}
		return nil
	}))
	return out
}

func TestPlanWorkflow_LocalModel(t *testing.T) {
	port := mustFreePort(t)
	dir := planProject(t, port, "llama3.2")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	fakeMachine(t, machineInfo{totalRAM: 2 * gib, freeDisk: 100 * gib})
	before := snapshot(t, dir)

	var out bytes.Buffer
	require.NoError(t, planWorkflow(&out, filepath.Join(dir, "workflow.yaml"), &RunFlags{}))
	got := out.String()
	assert.Contains(t, got, "Plan for plan-test v1.0.0, nothing is started:\n")
	assert.Contains(t, got, fmt.Sprintf("  Runs: a server on 127.0.0.1:%d (free now)\n", port))
	assert.Contains(t, got, "    llm: llama3.2, a local llamafile, 1.1 GB, kdeps downloads it on the first run\n")
	assert.Contains(t, got, "      Disk: 107.4 GB free in ")
	assert.Contains(t, got, "      Memory: warning, this computer has 2.1 GB of RAM.")
	assert.Contains(t, got, "  API token: not set.")
	assert.Contains(t, got, "  Configuration: complete\n")
	assert.Equal(t, before, snapshot(t, dir), "--plan changes no project file")
}

func TestPlanWorkflow_PortInUse(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	dir := planProject(t, port, pybotModel)
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	var out bytes.Buffer
	require.NoError(t, planWorkflow(&out, filepath.Join(dir, "workflow.yaml"), &RunFlags{}))
	assert.Contains(t, out.String(), fmt.Sprintf("127.0.0.1:%d, in use now: kdeps run takes the next free port", port))
	assert.Contains(t, out.String(), "    llm: pybot, PyBot")
	assert.NotContains(t, out.String(), "Memory:", "PyBot has no model weights")
	assert.NotContains(t, out.String(), "API token")

	t.Setenv("KDEPS_BIND_PORT", "18080")
	assert.Equal(t, "127.0.0.1:18080 (KDEPS_BIND_PORT)", planAddress("127.0.0.1", port))
}

func TestPlanWorkflow_CloudModelMissingKey(t *testing.T) {
	dir := planProject(t, mustFreePort(t), "claude-sonnet-4-6")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Setenv("ANTHROPIC_API_KEY", "")
	var out bytes.Buffer
	require.NoError(t, planWorkflow(&out, filepath.Join(dir, "workflow.yaml"), &RunFlags{}))
	assert.Contains(t, out.String(), "    llm: claude-sonnet-4-6, a cloud model on anthropic\n")
	assert.Contains(t, out.String(), "  Configuration: missing runtime configuration: anthropic API key")
}

func TestPlanWorkflow_ModelLines(t *testing.T) {
	for model, want := range map[string]string{
		"system":        "    llm: system, from the machine config (kdeps config)\n",
		"no-such-model": "    llm: no-such-model, not in the catalog\n",
	} {
		dir := planProject(t, mustFreePort(t), model)
		t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
		var out bytes.Buffer
		require.NoError(t, planWorkflow(&out, filepath.Join(dir, "workflow.yaml"), &RunFlags{}))
		assert.Contains(t, out.String(), want, model)
	}

	dir := planProject(t, mustFreePort(t), "llama3.2")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Setenv(executorLLM.OverrideURLEnv, "http://127.0.0.1:9/v1")
	var out bytes.Buffer
	require.NoError(t, planWorkflow(&out, filepath.Join(dir, "workflow.yaml"), &RunFlags{}))
	assert.Contains(t, out.String(), "every chat call goes to http://127.0.0.1:9/v1")
	assert.NotContains(t, out.String(), "Memory:")
}

func TestPlanWorkflow_SingleRunAndTemplates(t *testing.T) {
	t.Setenv("KDEPS_ASSETS_SRC", filepath.Join("..", "assets"))
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(minimalWorkflowYAML()), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "extra.yaml.j2"), []byte("x: 1\n"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".hidden"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".hidden", "skip.j2"), []byte(""), 0o600))
	var out bytes.Buffer
	require.NoError(t, planWorkflow(&out, filepath.Join(dir, "workflow.yaml"), &RunFlags{}))
	assert.Contains(t, out.String(), "  Templates: kdeps run renders 1 .j2 file(s) first")
	assert.Contains(t, out.String(), "  Runs: once, then it stops\n")
	assert.Contains(t, out.String(), "  Python: 3.12 with 0 package(s), installed with uv\n")
	assert.NotContains(t, out.String(), "Models:")
	assert.NoFileExists(t, filepath.Join(dir, "extra.yaml"), "templates are not rendered")
}

func TestPlanWorkflow_Errors(t *testing.T) {
	err := planWorkflow(&bytes.Buffer{}, filepath.Join(t.TempDir(), "agency.yaml"), &RunFlags{})
	require.ErrorIs(t, err, errPlanAgency)

	err = planWorkflow(&bytes.Buffer{}, filepath.Join(t.TempDir(), "workflow.yaml"), &RunFlags{})
	require.Error(t, err, "a missing file")

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"),
		[]byte("apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: bad\n  targetActionId: none\n"), 0o600))
	err = planWorkflow(&bytes.Buffer{}, filepath.Join(dir, "workflow.yaml"), &RunFlags{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "workflow validation failed")
}

func TestPlanMode(t *testing.T) {
	wf := &domain.Workflow{}
	assert.Equal(t, "one task from --prompt or --skill, then it stops", planMode(wf, &RunFlags{Prompt: "p"}))
	assert.Equal(t, "an MCP server on stdin and stdout", planMode(wf, &RunFlags{MCP: true}))
	assert.Equal(t, "an A2A server on stdin and stdout", planMode(wf, &RunFlags{A2A: true}))
	wf.Settings.Input = &domain.InputConfig{Listen: []domain.ListenSpec{{Listener: "telegram_updates"}}}
	assert.Equal(t, "one run for each event of the listeners: telegram_updates", planMode(wf, &RunFlags{}))
}

// kdeps run --plan through the command: the Next line names the path as typed.
func TestRunCmd_Plan(t *testing.T) {
	dir := planProject(t, mustFreePort(t), pybotModel)
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Chdir(dir)
	c := &cobra.Command{}
	var out bytes.Buffer
	c.SetOut(&out)
	require.NoError(t, RunWorkflowWithFlags(c, []string{"workflow.yaml"}, &RunFlags{Plan: true}))
	assert.Contains(t, out.String(), "Next: kdeps run workflow.yaml without --plan starts it\n")
	require.Error(t, RunWorkflowWithFlags(c, []string{"no-such.yaml"}, &RunFlags{Plan: true}))
}
