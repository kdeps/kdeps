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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
)

// runModel runs kdeps model in a project with one chat step, and returns the
// output and the file of the step.
func runModel(t *testing.T, step string, args ...string) (string, string, error) {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "resources", "llm.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
	require.NoError(t, os.WriteFile(file, []byte(step), 0o600))
	var out strings.Builder
	c := newModelCmd()
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(append(args, "--dir", dir))
	c.SilenceUsage, c.SilenceErrors = true, true
	err := c.Execute()
	data, readErr := os.ReadFile(file)
	require.NoError(t, readErr)
	return out.String(), string(data), err
}

func modelTestEnv(t *testing.T, backend, baseURL string) {
	t.Helper()
	t.Setenv("KDEPS_ASSETS_SRC", filepath.Join(repoRoot(t), "assets"))
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	t.Setenv("KDEPS_DEFAULT_BACKEND", backend)
	t.Setenv("KDEPS_LLM_BASE_URL", baseURL)
}

const pybotStep = "chat:\n  model:\n    name: pybot\n"

func TestModel_GGUFThenLlamafile(t *testing.T) {
	modelTestEnv(t, "", "")
	out, step, err := runModel(t, pybotStep, "qwen3")
	require.NoError(t, err)
	assert.Contains(t, step, "backend: gguf")
	assert.Contains(t, out, "downloads it and llama-server on the first run")

	_, step, err = runModel(t, step, "llama3.2")
	require.NoError(t, err)
	assert.Equal(t, "chat:\n  model:\n    name: llama3.2\n", step, "llama-server cannot run a llamafile")
}

func TestModel_ServerOfTheUser(t *testing.T) {
	modelTestEnv(t, "openai", "http://10.0.0.5:8000/v1")
	out, step, err := runModel(t, "chat:\n  model:\n    backend: gguf\n    name: qwen3\n", "my-finetune")
	require.NoError(t, err, "the server can have any model")
	assert.Contains(t, out, "on http://10.0.0.5:8000/v1 (llm.backend in ~/.kdeps/config.yaml)")
	assert.NotContains(t, out, "Memory:", "the model does not run on this computer")
	assert.Equal(t, "chat:\n  model:\n    name: my-finetune\n", step)

	out, step, err = runModel(t, pybotStep, "llama3.2", "--backend", "file")
	require.NoError(t, err)
	assert.Contains(t, out, "a local llamafile, 1.1 GB")
	assert.Contains(t, step, "backend: file")

	_, step, err = runModel(t, pybotStep, "claude-sonnet-5-5")
	require.NoError(t, err)
	assert.Contains(t, step, "backend: anthropic")

	modelTestEnv(t, "ollama", "")
	out, _, err = runModel(t, pybotStep, "llama3.2")
	require.NoError(t, err)
	assert.Contains(t, out, "Model: llama3.2, on Ollama")
	_, step, err = runModel(t, pybotStep, "pybot")
	require.NoError(t, err)
	assert.Contains(t, step, "backend: file", "PyBot is not in Ollama")
}

func TestModel_LocalModelWithACloudDefault(t *testing.T) {
	modelTestEnv(t, "anthropic", "")
	_, step, err := runModel(t, pybotStep, "llama3.2")
	require.NoError(t, err)
	assert.Contains(t, step, "backend: file", "without it the step goes to Anthropic")
}

func TestModel_FileAndURL(t *testing.T) {
	modelTestEnv(t, "", "")
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.WriteFile("my model.gguf", []byte("GGUF"), 0o600))
	out, step, err := runModel(t, pybotStep, "my model.gguf")
	require.NoError(t, err)
	assert.Contains(t, out, "a model file on this computer")
	assert.Contains(t, step, "backend: gguf")
	assert.Contains(t, step, "my model.gguf")
	assert.True(t, filepath.IsAbs(scalarValue(strings.Split(step, "\n")[3], "name")), step)

	_, step, err = runModel(t, pybotStep, "https://example.com/x.llamafile?download=true")
	require.NoError(t, err)
	assert.Contains(t, step, "name: https://example.com/x.llamafile?download=true")
	assert.Contains(t, step, "backend: file")

	_, _, err = runModel(t, pybotStep, "./none.gguf")
	require.ErrorContains(t, err, "model file not found: ./none.gguf")
}

func TestModel_Typo(t *testing.T) {
	modelTestEnv(t, "", "")
	_, step, err := runModel(t, pybotStep, "lama3.2")
	require.ErrorContains(t, err, `did you mean "llama3.2"`)
	assert.Equal(t, pybotStep, step)
}

func TestYamlName(t *testing.T) {
	for in, want := range map[string]string{
		"llama3.2:1b": "llama3.2:1b", "/a/b c.gguf": "/a/b c.gguf", "/a #1.gguf": `"/a #1.gguf"`, "a: b": `"a: b"`,
	} {
		assert.Equal(t, want, yamlName(in))
	}
}

// The name in the list, its size and its download are the same file, and
// qwen3 is a chat model, not the safety classifier Qwen3Guard.
func TestLocalCatalogs_OneFileForEachName(t *testing.T) {
	modelTestEnv(t, "", "")
	seen := map[string]bool{}
	for _, m := range executorLLM.ListGGUFMappings() {
		assert.False(t, seen[m.Alias], "%s is there twice", m.Alias)
		seen[m.Alias] = true
		address, ok := executorLLM.ResolveGGUFAlias(m.Alias)
		assert.True(t, ok)
		assert.Equal(t, m.URL, address, m.Alias)
	}
	assert.True(t, seen["qwen3"])
	_, guard := executorLLM.ResolveLlamafileAlias("qwen3")
	assert.False(t, guard)
	address, _ := executorLLM.ResolveGGUFAlias("qwen3")
	assert.NotRegexp(t, "(?i)guard|vl-", address)
}
