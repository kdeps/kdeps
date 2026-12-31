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
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/llmserver/catalog"
	"github.com/kdeps/kdeps/v3/pkg/llmserver/recipe"
)

func stockRecipe(t *testing.T, id string) *recipe.Recipe {
	t.Helper()
	entry, err := catalog.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return &entry.Recipe
}

func TestLLMModelFile(t *testing.T) {
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	gguf := stockRecipe(t, "llama-server")

	file := filepath.Join(t.TempDir(), "my-model.gguf")
	if err := os.WriteFile(file, []byte("GGUF"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := llmModelFile(gguf, file)
	if err != nil || got.Name != "my-model.gguf" || got.URL != "" {
		t.Fatalf("local file: %+v, %v", got, err)
	}
	got, err = llmModelFile(gguf, "https://example.com/x.gguf")
	if err != nil || got.URL != "https://example.com/x.gguf" {
		t.Fatalf("URL: %+v, %v", got, err)
	}
	name := llm.GGUFAliasNames()[0]
	got, err = llmModelFile(gguf, name)
	if err != nil || !strings.HasPrefix(got.URL, "https://") {
		t.Fatalf("catalog name %s: %+v, %v", name, got, err)
	}
	if got, err = llmModelFile(stockRecipe(t, "ollama"), "llama3.2"); got != nil || err != nil {
		t.Fatalf("ollama downloads by itself: %+v, %v", got, err)
	}

	for model, want := range map[string]string{
		"./none.gguf":    "model file not found",
		"none.gguf":      "model file not found",
		name + "x":       "unknown model",
		"no-such-model1": "kdeps model --list --type gguf",
	} {
		if _, err = llmModelFile(gguf, model); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want an error with %q, got %v", model, want, err)
		}
	}
}

func TestLLMModelName(t *testing.T) {
	gguf, ollama := stockRecipe(t, "llama-server"), stockRecipe(t, "ollama")
	for _, tc := range []struct {
		r           *recipe.Recipe
		model, want string
	}{
		{gguf, "/data/my-model.gguf", "my-model"},
		{gguf, "https://example.com/a/x.gguf?download=true", "x"},
		{gguf, "qwen3.5:0.8b", "qwen3.5:0.8b"},
		{gguf, "", ""},
		{ollama, "library/llama3.2:1b", "library/llama3.2:1b"},
	} {
		if got := llmModelName(tc.r, tc.model); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.model, got, tc.want)
		}
	}
}

func TestLLMDockerRunArgs(t *testing.T) {
	t.Setenv("LLM_API_KEY", "secret-key")
	t.Setenv("HF_TOKEN", "secret-token")
	args := llmDockerRunArgs(&llmRunFlags{Model: "org/m", GPU: "cuda", Host: "127.0.0.1", Detach: true},
		stockRecipe(t, "vllm"), 9000, "models")
	line := strings.Join(args, " ")
	for _, want := range []string{
		"-p 127.0.0.1:9000:8000", "-d", "--gpus all", "-e LLM_MODEL=org/m",
		"-e LLM_API_KEY", "-e HF_TOKEN", "-v models:/root/.cache/huggingface",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("missing %q in %s", want, line)
		}
	}
	if strings.Contains(line, "secret") {
		t.Errorf("a secret is in the arguments: %s", line)
	}
	for gpu, device := range map[string]string{"rocm": "/dev/kfd", "Intel": "/dev/dri", "vulkan": "/dev/dri"} {
		if !slices.Contains(llmGPURunArgs(gpu), device) {
			t.Errorf("--gpu %s: %v", gpu, llmGPURunArgs(gpu))
		}
	}

	t.Setenv("LLM_API_KEY", "")
	line = strings.Join(llmDockerRunArgs(&llmRunFlags{Model: "m"}, stockRecipe(t, "gguf"), 8000, ""), " ")
	if line != "run --rm -p 8000:8000" {
		t.Errorf("a server with its model in the image needs no more: %s", line)
	}
}

// fakeDocker puts a docker in PATH that writes its arguments to a file.
func fakeDocker(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for docker is a shell script")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	text := "#!/bin/sh\necho \"$*\" >> " + log + "\n" + script + "\n"
	//nolint:gosec // a stand-in command must be executable
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(text), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func runLLM(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	c := newModelServerCmd()
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	c.SilenceUsage, c.SilenceErrors = true, true
	err := c.ExecuteContext(t.Context())
	return out.String(), err
}

func TestLLMRunWithDocker(t *testing.T) {
	log := fakeDocker(t, `case "$1" in run) echo 0123456789abcdef ;; esac`)
	t.Setenv("LLM_API_KEY", "")
	out, err := runLLM(t, "run", "--engine", "ollama", "--model", "llama3.2", "-d", "-p", "9001")
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, want := range []string{
		"Everyone who can reach", "kdeps-llm-ollama-models", "base_url: \"http://127.0.0.1:9001/v1\"",
		"docker logs -f 0123456789ab ",
	} {
		if !strings.Contains(strings.ToLower(out), strings.ToLower(want)) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	calls, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(calls), "build -t kdeps-llm-ollama:latest") ||
		!strings.Contains(string(calls), "run --rm -p 9001:8000 -d -e LLM_MODEL=llama3.2") {
		t.Errorf("docker calls:\n%s", calls)
	}
}

func TestLLMRunErrorsBeforeDocker(t *testing.T) {
	log := fakeDocker(t, "")
	for want, args := range map[string][]string{
		"the engine llama-server needs --model": {"run", "--engine", "llama-server"},
		"the engine vllm needs --model":         {"run", "--engine", "vllm", "--gpu", "cuda"},
		"requires GPU: pass --gpu cuda|rocm":    {"run", "--engine", "vllm", "--model", "m"},
	} {
		if out, err := runLLM(t, args...); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error with %q, got %v: %s", want, err, out)
		}
	}
	if _, err := os.Stat(log); err == nil {
		t.Error("docker was called for a wrong command")
	}
	t.Setenv("LLM_API_KEY", "k")
	if _, err := runLLM(t, "run", "--engine", "openai-compat"); err == nil ||
		!strings.Contains(err.Error(), "does not check an API key") {
		t.Errorf("a key that nobody checks: %v", err)
	}
}

func TestLLMDockerIsNotRunning(t *testing.T) {
	fakeDocker(t, "exit 1")
	_, err := runLLM(t, "run", "--engine", "ollama", "--model", "m")
	if err == nil || !strings.Contains(err.Error(), "docker is not running") {
		t.Errorf("docker stopped: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	_, err = runLLM(t, "build", "--engine", "ollama", "--model", "m")
	if err == nil || !strings.Contains(err.Error(), "docker is not installed") {
		t.Errorf("no docker: %v", err)
	}
}

func TestLLMExportISOKey(t *testing.T) {
	t.Setenv("LLM_API_KEY", "")
	args := []string{"export", "iso", "--engine", "ollama", "--model", "m", "--show-config", "--require-auth"}
	if _, err := runLLM(t, args...); err == nil || !strings.Contains(err.Error(), "--require-auth needs LLM_API_KEY") {
		t.Errorf("no key: %v", err)
	}
	t.Setenv("LLM_API_KEY", "k1")
	out, err := runLLM(t, args...)
	if err != nil || !strings.Contains(out, "LLM_API_KEY=k1") {
		t.Errorf("%v: %s", err, out)
	}
	// A file where a folder must be: the write error is reported.
	file := filepath.Join(t.TempDir(), "file")
	if err = os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = runLLM(
		t,
		"export",
		"iso",
		"--engine",
		"ollama",
		"--config-only",
		"-o",
		filepath.Join(file, "x.yml"),
	); err == nil {
		t.Error("--config-only that cannot write must fail")
	}
}
