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

package agent

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kdepstools "github.com/kdeps/kdeps/v3/pkg/tools"
)

// The go toolchain is on PATH on every platform the tests run on, so
// `go env <VAR>` stands in for a real tool program.

func TestValidateToolDefinition_ExecBlock(t *testing.T) {
	require.NoError(t, validateToolDefinition([]byte("version: 1.0.0\ndescription: d\nexec:\n  command: go\n"), "t"))
	require.ErrorContains(t, validateToolDefinition(
		[]byte("version: 1.0.0\ndescription: d\nexec:\n  args: [x]\n"), "t"), "command is required")
	require.ErrorContains(t, validateToolDefinition(
		[]byte("version: 1.0.0\ndescription: d\nexec:\n  command: go\nhttp:\n  method: GET\n  url: https://x\n"), "t"),
		"at most one of")
}

func fakeWhisper(t *testing.T) {
	t.Helper()
	whisperSays(t, `echo "args: $*"`)
}

// whisperSays puts a whisper-cli that runs a shell script first on PATH.
func whisperSays(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stand-in")
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "whisper-cli"),
		[]byte("#!/bin/sh\n"+script+"\n"), 0o700)) //nolint:gosec // test stand-in must be executable
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func TestTranscribeAudioOffline_Declared(t *testing.T) {
	fakeWhisper(t)
	models := t.TempDir()
	t.Setenv("KDEPS_MODELS_DIR", models)
	reg := kdepstools.NewRegistry()
	registerDeclaredTools(context.Background(), reg)
	tool := reg.Get("transcribe_audio_offline")
	require.NotNil(t, tool)
	audio := filepath.Join(t.TempDir(), "a.wav")
	require.NoError(t, os.WriteFile(audio, []byte("RIFF"), 0o600))

	out, err := tool.Execute(map[string]any{"file": audio})
	require.NoError(t, err)
	assert.Equal(t, "args: -m "+models+"/ggml-base.en.bin -f "+audio+" -l en -nt -np", out)

	out, err = tool.Execute(map[string]any{"file": audio, "modelPath": "/m/x.bin", "language": "fr"})
	require.NoError(t, err)
	assert.Equal(t, "args: -m /m/x.bin -f "+audio+" -l fr -nt -np", out)

	t.Setenv("KDEPS_MODELS_DIR", "")
	t.Setenv("HOME", "/home/u")
	reg = kdepstools.NewRegistry()
	registerDeclaredTools(context.Background(), reg)
	out, err = reg.Get("transcribe_audio_offline").Execute(map[string]any{"file": audio})
	require.NoError(t, err)
	assert.Contains(t, out, "-m /home/u/.kdeps/models/ggml-base.en.bin")
}

// The model follows the language, and what whisper-cli says without an exit
// code is an error too.
func TestTranscribeAudioOffline_ModelTimesAndErrors(t *testing.T) {
	fakeWhisper(t)
	models := t.TempDir()
	t.Setenv("KDEPS_MODELS_DIR", models)
	reg := kdepstools.NewRegistry()
	registerDeclaredTools(context.Background(), reg)
	tool := reg.Get("transcribe_audio_offline")
	audio := filepath.Join(t.TempDir(), "a.wav")
	require.NoError(t, os.WriteFile(audio, []byte("RIFF"), 0o600))
	call := func(args map[string]any) (string, error) {
		args["file"] = audio
		return tool.Execute(args)
	}

	out, err := call(map[string]any{"language": "nl", "prompt": "Utrecht"})
	require.NoError(t, err)
	assert.Equal(t, "args: -m "+models+"/ggml-base.bin -f "+audio+" -l nl --prompt Utrecht -nt -np", out)
	require.NoError(t, os.WriteFile(filepath.Join(models, "ggml-small.bin"), []byte("x"), 0o600))
	out, err = call(map[string]any{"model": "small"})
	require.NoError(t, err)
	assert.Contains(t, out, "/ggml-small.bin", "the model for all languages also knows English")
	_, err = call(map[string]any{"responseFormat": "srt"})
	require.ErrorContains(t, err, "the answer has no times")

	whisperSays(t, `echo "[00:00:00.000 --> 00:00:01.000]   Hello"; echo "[00:00:01.000 --> 00:00:02.000]   there."`)
	out, err = call(map[string]any{"responseFormat": "segments"})
	require.NoError(t, err)
	assert.JSONEq(t, `[{"start":0,"end":2,"text":"Hello there."}]`, out)
	for script, want := range map[string]string{
		`echo "error: failed to read audio file 'x'" >&2`:                               "the sound of the file cannot be read",
		`echo "main: WARNING: model is not multilingual, ignoring" >&2; echo Guten Tag`: "knows only English, and language is de",
		`echo "error: failed to initialize whisper context" >&2; exit 3`:                "the model ggml-large-v3-turbo.bin is not on this computer. Download it one time: curl -L",
	} {
		whisperSays(t, script)
		_, err = call(map[string]any{"language": "de", "model": "large-v3-turbo"})
		require.ErrorContains(t, err, want)
	}
}

func TestTranscribeAudioOffline_RealWhisper(t *testing.T) {
	if _, err := exec.LookPath("whisper-cli"); err != nil {
		t.Skip("whisper-cli not installed")
	}
	home, _ := os.UserHomeDir()
	model := filepath.Join(home, ".kdeps", "models", "ggml-base.en.bin")
	if _, err := os.Stat(model); err != nil {
		t.Skip("ggml-base.en.bin not cached")
	}
	say, err := exec.LookPath("say")
	if err != nil {
		t.Skip("no speech synthesizer to make a sample")
	}
	wav := filepath.Join(t.TempDir(), "h.wav")
	require.NoError(t, exec.Command(say, "hello world", "-o", wav, "--data-format=LEI16@16000").Run())
	reg := kdepstools.NewRegistry()
	registerDeclaredTools(context.Background(), reg)
	out, err := reg.Get("transcribe_audio_offline").Execute(map[string]any{"file": wav, "modelPath": model})
	require.NoError(t, err)
	assert.Contains(t, strings.ToLower(out), "hello world")
}
