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

package executor_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
)

// A chat that names no model runs on PyBot: kdeps serves it from the models
// folder and the chat gets its reply. A fake bot package stands in for PyBot.
func TestPybot_ChatWithoutModel_Integration(t *testing.T) {
	requirePython(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv("KDEPS_LLM_MODELS", "")
	t.Setenv("KDEPS_LLM_ROUTER", "")
	models := t.TempDir()
	t.Setenv("KDEPS_MODELS_DIR", models)
	_, _, dir, ok := executorLLM.PybotArchive()
	require.True(t, ok)
	bot := filepath.Join(models, dir, "bot")
	require.NoError(t, os.MkdirAll(bot, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(models, dir, executorLLM.PybotComplete), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(bot, "__init__.py"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(bot, "runtime.py"),
		[]byte("def turn(text, memory):\n    return {'reply': 'PYBOT ' + text}\n"), 0o600))
	t.Cleanup(executorLLM.ShutdownLocalServers)

	engine := executor.NewEngine(t.Context(), slog.Default())
	registry := executor.NewRegistry()
	registry.SetLLMExecutor(executorLLM.NewAdapter(t.Context(), ""))
	engine.SetRegistry(registry)

	wf := &domain.Workflow{
		APIVersion: "kdeps.io/v1", Kind: "Workflow",
		Metadata: domain.WorkflowMetadata{Name: "pybot-default", Version: "1.0.0", TargetActionID: "llm"},
		Resources: []*domain.Resource{{
			ActionID: "llm", Name: "Chat",
			Chat: &domain.ChatConfig{Prompt: "hello", Role: "user"},
		}},
	}
	out, err := engine.Execute(wf, nil)
	require.NoError(t, err)
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	assert.Contains(t, string(raw), "PYBOT hello")
}

// On a computer with no Python on PATH, PyBot runs on the Python that kdeps
// downloaded for it. A link to the real Python stands in for the download.
func TestPybot_RunsOnItsOwnPython_Integration(t *testing.T) {
	requirePython(t)
	if musl, _ := filepath.Glob("/lib/ld-musl-*"); runtime.GOOS == "windows" || len(musl) > 0 {
		t.Skip("needs a symbolic link, and a system with a Python build")
	}
	python, err := exec.Command("python3", "-c", "import sys; print(sys.executable)").Output()
	require.NoError(t, err)
	spec, err := os.ReadFile("../../../pkg/executor/llm/pybot_python.yaml")
	require.NoError(t, err)
	version := regexp.MustCompile(`(?m)^version: ((\d+\.\d+)\.\d+)$`).FindSubmatch(spec)
	require.NotNil(t, version)

	t.Setenv("HOME", t.TempDir())
	models := t.TempDir()
	t.Setenv("KDEPS_MODELS_DIR", models)
	t.Setenv("KDEPS_OFFLINE_MODE", "true")
	_, _, dir, ok := executorLLM.PybotArchive()
	require.True(t, ok)
	bot := filepath.Join(models, dir, "bot")
	require.NoError(t, os.MkdirAll(bot, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(models, dir, executorLLM.PybotComplete), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(bot, "__init__.py"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(bot, "runtime.py"),
		[]byte("def turn(text, memory):\n    return {'reply': 'PYBOT ' + text}\n"), 0o600))
	t.Cleanup(executorLLM.ShutdownLocalServers)
	t.Setenv("PATH", t.TempDir())

	err = executorLLM.WarmModel(t.Context(), executorLLM.PybotModel)
	require.ErrorContains(t, err, "no Python 3 on PATH starts")

	bin := filepath.Join(models, "pybot-python-"+string(version[1]), "python", "bin")
	require.NoError(t, os.MkdirAll(bin, 0o750))
	require.NoError(t, os.Symlink(strings.TrimSpace(string(python)), filepath.Join(bin, "python"+string(version[2]))))
	require.NoError(t, executorLLM.WarmModel(t.Context(), executorLLM.PybotModel))
}

// WarmModel starts PyBot the way kdeps run does before "Server ready!". It
// writes the serve script and starts the server; a second warm-up reuses it.
func TestPybot_WarmModelStartsTheServer_Integration(t *testing.T) {
	requirePython(t)
	t.Setenv("HOME", t.TempDir())
	models := t.TempDir()
	t.Setenv("KDEPS_MODELS_DIR", models)
	_, _, dir, ok := executorLLM.PybotArchive()
	require.True(t, ok)
	bot := filepath.Join(models, dir, "bot")
	require.NoError(t, os.MkdirAll(bot, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(models, dir, executorLLM.PybotComplete), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(bot, "__init__.py"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(bot, "runtime.py"),
		[]byte("def turn(text, memory):\n    return {'reply': 'PYBOT ' + text}\n"), 0o600))
	t.Cleanup(executorLLM.ShutdownLocalServers)

	require.NoError(t, executorLLM.WarmModel(t.Context(), executorLLM.PybotModel))
	_, err := os.Stat(filepath.Join(models, dir, "kdeps_serve.py"))
	require.NoError(t, err, "the warm-up wrote the serve script")
	require.NoError(t, executorLLM.WarmModel(t.Context(), executorLLM.PybotModel), "a second warm-up reuses the server")

	require.Error(t, executorLLM.WarmModel(t.Context(), ""), "no model: nothing to start")
}

// A model download that stops halfway fails the chat step with that cause,
// not with a later "failed to reach API server" from a server that never
// started.
func TestModelDownload_StoppedDownloadFailsTheChat_Integration(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv("KDEPS_LLM_BASE_URL", "")
	t.Setenv("KDEPS_LLM_MODELS", "")
	t.Setenv("KDEPS_LLM_ROUTER", "")
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "4096")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("#!/bin/sh\n"))
		if hj, ok := w.(http.Hijacker); ok {
			conn, _, _ := hj.Hijack()
			_ = conn.Close()
		}
	}))
	defer srv.Close()

	engine := executor.NewEngine(t.Context(), slog.Default())
	registry := executor.NewRegistry()
	registry.SetLLMExecutor(executorLLM.NewAdapter(t.Context(), ""))
	engine.SetRegistry(registry)
	model := srv.URL + "/m.llamafile"
	wf := &domain.Workflow{
		APIVersion: "kdeps.io/v1", Kind: "Workflow",
		Metadata: domain.WorkflowMetadata{Name: "download-stops", Version: "1.0.0", TargetActionID: "llm"},
		Resources: []*domain.Resource{{
			ActionID: "llm", Name: "Chat",
			Chat: &domain.ChatConfig{Model: model, Prompt: "hello", Role: "user"},
		}},
	}
	_, err := engine.Execute(wf, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "model "+model+": the download stopped")
	assert.NotContains(t, err.Error(), "failed to reach API server")
}
