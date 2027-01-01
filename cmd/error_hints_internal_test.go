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
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeProjectFolder(t *testing.T, name string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(name, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(name, "workflow.yaml"), []byte("a: 1\n"), 0o600))
}

func TestCheckRunName_NamesTheProjectOrTheInstall(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Chdir(t.TempDir())
	makeProjectFolder(t, "my-agent")

	require.ErrorContains(t, checkRunName([]string{"my-agnt"}), `did you mean "my-agent"?`)
	err := checkRunName([]string{"chatgpt-clone"})
	require.ErrorContains(t, err, "install it first: kdeps install chatgpt-clone")
	assert.NotContains(t, checkRunName([]string{"my-agnt"}).Error(), "kdeps install")
}

func TestMissingPathError(t *testing.T) {
	t.Chdir(t.TempDir())
	makeProjectFolder(t, "my-agent")

	for path, near := range map[string]string{
		"my-agnt":                 "my-agent",
		"my-agnt/workflow.yaml":   "my-agent/workflow.yaml",
		"my-agent/workflw.yaml":   "my-agent/workflow.yaml",
		"my-agnt/other/file.yaml": "",
		"nothing/like/it":         "",
	} {
		err := missingPathError(path)
		require.ErrorContains(t, err, path+" does not exist")
		if near == "" {
			assert.NotContains(t, err.Error(), "did you mean")
			continue
		}
		assert.Contains(t, err.Error(), fmt.Sprintf("did you mean %q?", near))
	}
	assert.Empty(t, entriesOf("no-such-folder"))
}

func TestNeedsAdmin(t *testing.T) {
	denied := fmt.Errorf("listen: %w", fs.ErrPermission)
	assert.True(t, needsAdmin(80, denied))
	assert.False(t, needsAdmin(16395, denied))
	assert.False(t, needsAdmin(80, fs.ErrExist))
}

func TestServerExitCode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	for script, want := range map[string]int{"exit 3": 3, "kill -9 $$": 137} {
		var exitErr *exec.ExitError
		require.ErrorAs(t, exec.Command("sh", "-c", script).Run(), &exitErr)
		assert.Equal(t, want, serverExitCode(exitErr))
	}
}
