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
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
)

// runRootOut runs the kdeps root command and returns what it printed.
func runRootOut(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := cmd.NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// planEnv is a new project in a temp folder, with no token, no cloud key and
// an empty models folder.
func planEnv(t *testing.T) {
	t.Helper()
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("KDEPS_LLM_OVERRIDE_URL", "")
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	require.NoError(t, runRoot(t, "new", "my-agent"))
	t.Chdir("my-agent")
}

// kdeps model --dry-run: the disk and RAM check for a local model, none for a
// cloud model, and no file changes or downloads.
func TestPlan_ModelPlan(t *testing.T) {
	planEnv(t)
	before := projectFiles(t)
	out, err := runRootOut(t, "model", "llama3.2", "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "Model: llama3.2, a local llamafile, 1.1 GB, kdeps downloads it on the first run")
	assert.Regexp(t, `(?m)^Disk: `, out)
	assert.Regexp(t, `(?m)^Memory: `, out)
	assert.Contains(t, out, "Plan, nothing is written:\n  resources/llm.yaml: pybot -> llama3.2")

	out, err = runRootOut(t, "model", "claude-sonnet-4-6", "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "a cloud model on anthropic")
	assert.NotRegexp(t, `(?m)^(Disk|Memory): `, out)

	assert.Equal(t, before, projectFiles(t), "--dry-run changes no project file")
	entries, err := os.ReadDir(os.Getenv("KDEPS_MODELS_DIR"))
	require.NoError(t, err)
	assert.Empty(t, entries, "--dry-run downloads nothing")
}

// kdeps run --plan with a cloud model and no key names the key; the run
// would stop on it, the plan does not.
func TestPlan_RunPlanMissingKey(t *testing.T) {
	planEnv(t)
	require.NoError(t, runRoot(t, "model", "claude-sonnet-4-6"))
	out, err := runRootOut(t, "run", "workflow.yaml", "--plan")
	require.NoError(t, err)
	assert.Contains(t, out, "    llm: claude-sonnet-4-6, a cloud model on anthropic")
	assert.Contains(t, out, "  Configuration: missing runtime configuration: anthropic API key")
}

// kdeps run --plan says a busy port is in use, and does not take it.
func TestPlan_RunPlanPortInUse(t *testing.T) {
	planEnv(t)
	t.Setenv("KDEPS_BIND_HOST", "127.0.0.1")
	t.Setenv("KDEPS_BIND_PORT", "")
	ln, err := net.Listen("tcp4", "127.0.0.1:16395")
	if err != nil {
		t.Skipf("port 16395 is taken here: %v", err)
	}
	defer ln.Close()
	out, err := runRootOut(t, "run", "workflow.yaml", "--plan")
	require.NoError(t, err)
	assert.Contains(t, out, "  Runs: a server on 127.0.0.1:16395, in use now: kdeps run takes the next free port")
}

// kdeps run --plan --port shows the port of the flag, not the port in
// workflow.yaml, and refuses a port out of range.
func TestPlan_RunPlanPortFlag(t *testing.T) {
	planEnv(t)
	t.Setenv("KDEPS_BIND_HOST", "127.0.0.1")
	t.Setenv("KDEPS_BIND_PORT", "")
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	require.NoError(t, ln.Close())
	out, err := runRootOut(t, "run", "workflow.yaml", "--plan", "--port", strconv.Itoa(port))
	require.NoError(t, err)
	assert.Contains(t, out, fmt.Sprintf("  Runs: a server on 127.0.0.1:%d (free now)", port))

	_, err = runRootOut(t, "run", "workflow.yaml", "--plan", "--port", "0")
	require.NoError(t, err, "0 means the port in workflow.yaml")
	_, err = runRootOut(t, "run", "workflow.yaml", "--plan", "--port", "65536")
	require.EqualError(t, err, "--port must be from 1 to 65535, not 65536")
}

// kdeps run --plan reads a package from kdeps build --to package, an agency,
// and refuses an invalid workflow.
func TestPlan_RunPlanPackageAgencyInvalid(t *testing.T) {
	planEnv(t)
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	require.NoError(t, runRoot(t, "build", "--to", "package", ".", "--output", "dist"))
	pkg := filepath.Join("dist", "my-agent-1.0.0.kdeps")
	out, err := runRootOut(t, "run", pkg, "--plan")
	require.NoError(t, err)
	assert.Contains(t, out, "Plan for my-agent v1.0.0, nothing is started:")
	assert.Contains(t, out, "Next: kdeps run "+pkg+" without --plan starts it")

	raw, err := os.ReadFile("workflow.yaml")
	require.NoError(t, err)
	bad := bytes.Replace(raw, []byte("targetActionId: response"), []byte("targetActionId: no-such-step"), 1)
	require.NoError(t, os.WriteFile("workflow.yaml", bad, 0o600))
	_, err = runRootOut(t, "run", "workflow.yaml", "--plan")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "workflow.yaml:9:19: target action 'no-such-step' not found in resources")
	require.NoError(t, os.WriteFile("workflow.yaml", raw, 0o600))

	t.Chdir("..")
	require.NoError(t, runRoot(t, "new", "my-agency", "--template", "agency"))
	out, err = runRootOut(t, "run", filepath.Join("my-agency", "agency.yaml"), "--plan")
	require.NoError(t, err)
	assert.Contains(t, out, "nothing is started:")
}
