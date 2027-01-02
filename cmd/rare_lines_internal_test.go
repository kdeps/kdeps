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
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestComponentInput_NoInputs(t *testing.T) {
	comp := &domain.Component{Metadata: domain.ComponentMetadata{Name: "hello"}}
	_, err := componentInput(comp, nil, "name")
	require.ErrorContains(t, err, "the hello component has no inputs, so --with name does not apply")
	require.ErrorContains(t, checkInputValue(domain.ComponentInput{Name: "a b: c", Type: ""}, "x"), "(type string)")
}

func TestComponentResult_ReadsEachKind(t *testing.T) {
	assert.Contains(t, componentResult{Parsed: true, Gives: "JSON list of rows"}.read(), "get('ID')[0].NAME")
	assert.Contains(t, componentResult{Parsed: true, Gives: "JSON"}.read(), "get('ID').NAME")
}

func TestPrintRegistrySearchResults_NoPackagesYet(t *testing.T) {
	var out bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetOut(&out)
	useFormulas(t)
	require.NoError(t, doRegistrySearch(cmd, "", "", 0, false))
	assert.Equal(t, "The registries have no such packages yet\n", out.String())
}

func TestPackageOfCurrentDir(t *testing.T) {
	for kind, want := range map[string]string{
		"workflow.yaml:Workflow": "shop-1.2.0.kdeps", "agency.yaml:Agency": "shop-1.2.0.kagency",
		"component.yaml:Component": "", "": "",
	} {
		dir := t.TempDir()
		t.Chdir(dir)
		if file, name, found := bytes.Cut([]byte(kind), []byte(":")); found {
			require.NoError(t, os.WriteFile(
				filepath.Join(dir, string(file)),
				[]byte(
					"apiVersion: kdeps.io/v1\nkind: "+string(name)+"\nmetadata: {name: shop, version: 1.2.0}\n",
				),
				0o600,
			))
		}
		assert.Equal(t, want, packageOfCurrentDir(), kind)
	}
}

func TestUpgradeVerbs_SameVersion(t *testing.T) {
	verb := upgradeVerbFor("3.0.0", "3.0.0")
	assert.Equal(t, "Reinstall", verb)
	assert.Equal(t, "Reinstalled", upgradeVerbPast(verb))
}

func TestFormatRunOutput_NoJSON(t *testing.T) {
	assert.Equal(t, "+Inf", formatRunOutput(math.Inf(1)))
}

func TestDeclaredDatabase_NoWorkflow(t *testing.T) {
	assert.False(t, declaredDatabase("a", "a/b", nil))
}

func TestAgentsHaveKey_APackageCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "agency.yaml"),
		[]byte("apiVersion: kdeps.io/v1\nkind: Agency\nmetadata: {name: a}\nagents: [one.kdeps]\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "one.kdeps"), nil, 0o600))
	assert.True(t, agentsHaveKey(dir, "chat"))
	assert.False(t, agentsHaveKey(t.TempDir(), "chat"))
}

// A recipe of the user shows where its file is.
func TestLLMShow_ARecipeOfTheUser(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".kdeps", "llm-servers")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	file := filepath.Join(dir, "mine.yaml")
	require.NoError(t, os.WriteFile(file, []byte(`id: mine
name: Mine
version: "1"
api: {port: 8080, base_path: /v1, chat_path: /v1/chat/completions, health: {method: GET, path: /health}}
engine: {kind: ollama, base_image: ollama/ollama, command: [ollama, serve], internal_port: 11434,
  openai_bridge: true, openai_bridge_upstream: http://127.0.0.1:11434}
models: {strategy: pull, default: llama3.2}
resources: {gpu: optional}
`), 0o600))
	shown := captureStdout(t, func() { require.NoError(t, runLLMShow(&cobra.Command{}, "mine")) })
	for _, want := range []string{"Path:        " + file, "Bridge:     http://127.0.0.1:11434", "Default:  llama3.2"} {
		assert.Contains(t, shown, want)
	}
}

func TestPlacePackage_PlacesThatDoNotWork(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	require.NoError(t, os.MkdirAll(src, 0o700))
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	pkg := &domain.KdepsPkg{Name: "a"}
	_, err := placePackage(pkg, src, filepath.Join(file, "a"), "1.0.0")
	require.Error(t, err, "a file in place of the folder")
	_, err = placePackage(pkg, filepath.Join(dir, "none"), filepath.Join(dir, "agents", "a"), "1.0.0")
	require.Error(t, err, "nothing to install")
	require.NoError(t, os.MkdirAll(filepath.Join(src, receiptFile), 0o700))
	_, err = placePackage(pkg, src, filepath.Join(dir, "agents", "a"), "1.0.0")
	require.Error(t, err, "a folder in place of the receipt")
	assert.NoDirExists(t, filepath.Join(dir, "agents", "a"))
}
