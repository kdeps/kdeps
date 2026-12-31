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

package assets_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

// Every set in assets/ is published once per version, so the CI check must ask
// for a new version in each of them.
func TestCheckAssetVersions_CoversEverySet(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the check is a bash script that runs in CI on Linux")
	}
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	script := filepath.Join(root, "scripts", "check-asset-versions.sh")

	sets, err := os.ReadDir(filepath.Join(root, "assets"))
	require.NoError(t, err)

	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{
			"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
		}, args...)...)
		cmd.Dir = repo
		out, runErr := cmd.CombinedOutput()
		require.NoError(t, runErr, string(out))
	}
	check := func() (string, error) {
		cmd := exec.Command("bash", script, "base", "HEAD")
		cmd.Dir = repo
		out, runErr := cmd.CombinedOutput()
		return string(out), runErr
	}
	write := func(path, text string) {
		t.Helper()
		full := filepath.Join(repo, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
	}

	git("init", "-q")
	for _, set := range sets {
		if set.IsDir() {
			write("assets/"+set.Name()+"/item.yaml", "version: 1.0.0\nname: item\n")
		}
	}
	git("add", ".")
	git("commit", "-q", "-m", "base")
	git("branch", "base")

	for _, set := range sets {
		if !set.IsDir() {
			continue
		}
		t.Run(set.Name(), func(t *testing.T) {
			file := "assets/" + set.Name() + "/item.yaml"

			write(file, "version: 1.0.0\nname: changed\n")
			git("commit", "-q", "-a", "-m", "no bump")
			out, runErr := check()
			require.Error(t, runErr, "a change without a new version must fail")
			require.Contains(t, out, file)

			write(file, "version: 1.1.0\nname: changed\n")
			git("commit", "-q", "-a", "-m", "bump")
			out, runErr = check()
			require.NoError(t, runErr, out)
		})
	}
}

// A published example needs a new version for each change; an example that
// the registry does not have needs none.
func TestCheckAssetVersions_Examples(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the check is a bash script that runs in CI on Linux")
	}
	script, err := filepath.Abs("../../../scripts/check-asset-versions.sh")
	require.NoError(t, err)
	repo := t.TempDir()
	run := func(name string, args ...string) (string, error) {
		cmd := exec.Command(name, args...)
		cmd.Dir = repo
		out, runErr := cmd.CombinedOutput()
		return string(out), runErr
	}
	commit := func(files map[string]string) {
		t.Helper()
		for path, text := range files {
			full := filepath.Join(repo, path)
			require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
			require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
		}
		out, runErr := run("bash", "-c", "git add . && git -c user.name=test -c user.email=test@example.com "+
			"-c commit.gpgsign=false commit -q -m change")
		require.NoError(t, runErr, out)
	}
	const list, readme = "pkg/registry/publish/examples.go", "examples/hello/README.md"
	workflow := func(version string) string { return "metadata:\n  name: hello\n  version: \"" + version + "\"\n" }
	_, err = run("git", "init", "-q")
	require.NoError(t, err)
	commit(map[string]string{
		"examples/hello/workflow.yaml": workflow("1.0.0"), "examples/other/workflow.yaml": workflow("1.0.0"),
	})
	_, err = run("git", "tag", "unpublished")
	require.NoError(t, err)
	commit(map[string]string{list: "return []string{\n\t\t\"hello\",\n\t}\n", readme: "a\n"})
	out, err := run("bash", script, "unpublished", "HEAD")
	require.NoError(t, err, "the first publish needs no new version: %s", out)

	_, err = run("git", "tag", "base")
	require.NoError(t, err)
	commit(map[string]string{"examples/other/README.md": "b\n"})
	out, err = run("bash", script, "base", "HEAD")
	require.NoError(t, err, out)

	commit(map[string]string{readme: "b\n"})
	out, err = run("bash", script, "base", "HEAD")
	require.Error(t, err)
	require.Contains(t, out, "example hello changed but its version stayed 1.0.0")

	commit(map[string]string{"examples/hello/workflow.yaml": workflow("1.0.1")})
	out, err = run("bash", script, "base", "HEAD")
	require.NoError(t, err, out)

	// An agency has its version in agency.yaml.
	commit(map[string]string{
		list:                          "return []string{\n\t\t\"hello\",\n\t\t\"team\",\n\t}\n",
		"examples/team/agency.yaml":   workflow("1.0.0"),
		"examples/team/agents/a.yaml": "a\n",
	})
	_, err = run("git", "tag", "agency")
	require.NoError(t, err)
	commit(map[string]string{"examples/team/agents/a.yaml": "b\n"})
	out, err = run("bash", script, "agency", "HEAD")
	require.Error(t, err)
	require.Contains(t, out, "example team changed but its version stayed 1.0.0")
	commit(map[string]string{"examples/team/agency.yaml": workflow("1.0.1")})
	out, err = run("bash", script, "agency", "HEAD")
	require.NoError(t, err, out)
}
