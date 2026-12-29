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

	"github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/config"
)

// guardHome is a home folder with body as the user's tool policy.
func guardHome(t *testing.T, body string) {
	t.Helper()
	t.Cleanup(agent.ReloadAssets) // after the Setenv calls are undone
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if body != "" {
		dir := filepath.Join(home, ".kdeps", "policy")
		require.NoError(t, os.MkdirAll(dir, 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "permission.yaml"), []byte(body), 0o600))
	}
	agent.ReloadAssets()
}

func TestGuardChecks(t *testing.T) {
	guardHome(t, "")
	checks := guardChecks()
	require.Len(t, checks, 1)
	assert.Equal(t, config.HealthPass, checks[0].Status)
	assert.Equal(t, "built-in", checks[0].Message)

	guardHome(t, "tools:\n  bash_exec: T2\n")
	assert.Equal(t, config.HealthPass, guardChecks()[0].Status)
	assert.Contains(t, guardChecks()[0].Message, "permission.yaml")

	guardHome(t, "tools:\n  bash_exce: T2\n")
	assert.Equal(t, config.HealthWarn, guardChecks()[0].Status)
	assert.Contains(t, guardChecks()[0].Message, "bash_exec")

	guardHome(t, "default: maybe\n")
	assert.Equal(t, config.HealthWarn, guardChecks()[0].Status)
	assert.Contains(t, guardChecks()[0].Message, "default must be allow or deny")
}

func TestGuardChecksOnANewInstall(t *testing.T) {
	guardHome(t, "")
	assert.False(t, policyNotDownloadedFunc(), "downloads are off in tests, and the policy is in the source tree")

	old := policyNotDownloadedFunc
	t.Cleanup(func() { policyNotDownloadedFunc = old })
	policyNotDownloadedFunc = func() bool { return true }
	checks := guardChecks()
	require.Len(t, checks, 1)
	assert.Equal(t, config.HealthPass, checks[0].Status, "a policy that the first run downloads is not a fault")
	assert.Equal(t, "not downloaded yet: the first kdeps run downloads it", checks[0].Message)
}

func TestTokenCmd(t *testing.T) {
	guardHome(t, "tools:\n  bash_exec: T3\n")
	run := func(args ...string) (string, string, error) {
		var out, errOut bytes.Buffer
		cmd := newTokenCmd()
		cmd.SilenceUsage = true
		cmd.SetOut(&out)
		cmd.SetErr(&errOut)
		cmd.SetArgs(args)
		err := cmd.Execute()
		return out.String(), errOut.String(), err
	}
	out, _, err := run("list")
	require.NoError(t, err)
	assert.Contains(t, out, "No tokens")

	_, _, err = run("grant", "bash_exec", "--ttl", "soon")
	require.ErrorContains(t, err, "is not a duration such as")

	_, errOut, err := run("grant", "bash_exec", "--ttl", "7d", "--actor", "me")
	require.NoError(t, err)
	assert.Empty(t, errOut)
	_, errOut, err = run("grant", "write_file")
	require.NoError(t, err)
	assert.Contains(t, errOut, "Warning: ")

	out, _, err = run("list")
	require.NoError(t, err)
	assert.Contains(t, out, "GRANTED BY")
	assert.Contains(t, out, "bash_exec")
}
