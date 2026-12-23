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

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func placeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range files {
		putFile(t, dir, rel, body)
	}
	return dir
}

func putFile(t *testing.T, dir, rel, body string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

func getFile(t *testing.T, dir, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	require.NoError(t, err)
	return string(data)
}

func TestPlacePackage_KeepsTheUsersFiles(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "bot")
	pkg := &domain.KdepsPkg{Name: "bot", Source: "acme/tools/bot"}
	v1 := placeTree(t, map[string]string{
		"workflow.yaml": "one", "resources/a.yaml": "a1", "resources/same.yaml": "s", "resources/gone.yaml": "g",
	})
	_, err := placePackage(pkg, v1, dest, "1.0.0")
	require.NoError(t, err)

	putFile(t, dest, ".env", "KEY=1")
	putFile(t, dest, "data/mine.db", "rows")
	putFile(t, dest, "resources/a.yaml", "a1 edited")
	putFile(t, dest, "resources/same.yaml", "s edited")

	v2 := placeTree(t, map[string]string{"workflow.yaml": "two", "resources/a.yaml": "a2", "resources/same.yaml": "s"})
	res, err := placePackage(pkg, v2, dest, "2.0.0")
	require.NoError(t, err)

	assert.Equal(t, "1.0.0", res.previous)
	assert.Equal(t, []string{".env", "data/mine.db", "resources/same.yaml"}, res.kept)
	assert.Equal(t, []string{"resources/a.yaml.bak"}, res.saved)
	assert.Equal(t, "KEY=1", getFile(t, dest, ".env"))
	assert.Equal(t, "rows", getFile(t, dest, "data/mine.db"))
	assert.Equal(t, "two", getFile(t, dest, "workflow.yaml"))
	assert.Equal(t, "a2", getFile(t, dest, "resources/a.yaml"))
	assert.Equal(t, "a1 edited", getFile(t, dest, "resources/a.yaml.bak"))
	assert.Equal(t, "s edited", getFile(t, dest, "resources/same.yaml"))
	assert.NoFileExists(t, filepath.Join(dest, "resources", "gone.yaml"))

	entries, err := os.ReadDir(filepath.Dir(dest))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no work folder stays")
	assert.Equal(t, "2.0.0", readReceipt(dest).Version)
}

func TestPlacePackage_FailureLeavesTheInstalledVersion(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "bot")
	putFile(t, dest, "workflow.yaml", "one")
	_, err := placePackage(&domain.KdepsPkg{Name: "bot"}, filepath.Join(t.TempDir(), "missing"), dest, "2.0.0")
	require.Error(t, err)
	assert.Equal(t, "one", getFile(t, dest, "workflow.yaml"))
}

// installedAgent installs an agent as kdeps install would, from source.
func installedAgent(t *testing.T, version, source string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KDEPS_AGENTS_DIR", filepath.Join(home, "agents"))
	dest := filepath.Join(home, "agents", "bot")
	src := placeTree(t, map[string]string{"workflow.yaml": "metadata: {name: bot}\n"})
	_, err := placePackage(&domain.KdepsPkg{Name: "bot", Source: source}, src, dest, version)
	require.NoError(t, err)
	return dest
}

func TestUpgrade_FailedDownloadKeepsTheAgent(t *testing.T) {
	dest := installedAgent(t, "1.0.0", "bot")
	useFormulas(t, packageFormula("bot", "2.0.0", "workflow", "http://127.0.0.1:1/gone.tar.gz"))
	cmd := &cobra.Command{}
	cmd.SetOut(&bytes.Buffer{})
	require.Error(t, doRegistryUpdate(cmd, "bot"))
	require.ErrorContains(t, doRegistryUpdate(cmd, "bot@9.0.0"), "the registry has version 2.0.0, not 9.0.0")
	assert.FileExists(t, filepath.Join(dest, "workflow.yaml"))
}

func TestUpgrade_SameVersionAndUpdateList(t *testing.T) {
	installedAgent(t, "1.0.0", "kdeps/registry/bot")
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)

	useFormulas(t, packageFormula("bot", "1.0.0", "workflow", "http://127.0.0.1:1/x"))
	require.NoError(t, doRegistryUpdate(cmd, "bot"))
	assert.Contains(t, out.String(), "bot 1.0.0 is the newest version")

	out.Reset()
	require.NoError(t, printNewerPackages(cmd))
	assert.Empty(t, out.String())
	useFormulas(t, packageFormula("bot", "1.1.0", "workflow", "http://127.0.0.1:1/x"))
	require.NoError(t, printNewerPackages(cmd))
	assert.Equal(t, "bot 1.0.0 -> 1.1.0: kdeps upgrade bot\n", out.String())
}

func TestUpgradeRef(t *testing.T) {
	ref, err := upgradeRef(installReceipt{Source: "acme/tools/bot"}, "bot")
	require.NoError(t, err)
	assert.Equal(t, "acme/tools/bot", ref, "not the first registry with this name")
	ref, err = upgradeRef(installReceipt{}, "bot")
	require.NoError(t, err)
	assert.Equal(t, "bot", ref)
	_, err = upgradeRef(installReceipt{Source: "file:bot-1.0.0.kdeps"}, "bot")
	require.ErrorContains(t, err, "bot-1.0.0.kdeps")
}

func TestNewerVersion(t *testing.T) {
	assert.True(t, newerVersion("1.10.0", "1.9.0"))
	assert.False(t, newerVersion("1.0.0", "1.0.0"))
	assert.False(t, newerVersion("1.0.0", "v2.0.0"))
	assert.True(t, newerVersion("nightly", "1.0.0"))
}

func TestPackageNamesThatArePaths(t *testing.T) {
	dest := installedAgent(t, "1.0.0", "bot")
	cmd := &cobra.Command{}
	for _, name := range []string{".", "..", "../agents", `..\agents`, ""} {
		require.Error(t, doRegistryUninstall(cmd, name), name)
		require.Error(t, installByManifestType(cmd, &domain.KdepsPkg{Name: name}, t.TempDir(), "1"), name)
	}
	assert.DirExists(t, dest)
}
