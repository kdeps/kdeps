// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// onShell picks the shell as a user on goos would get it: shellEnv is the
// SHELL variable ("" when the terminal sets none).
func onShell(t *testing.T, goos, shellEnv string) {
	t.Helper()
	src, err := filepath.Abs(filepath.Join("..", "assets"))
	require.NoError(t, err)
	t.Setenv("KDEPS_ASSETS_SRC", src)
	t.Setenv("SHELL", shellEnv)
	t.Setenv("MSYSTEM", "")
	orig := shellGOOS
	shellGOOS = goos
	t.Cleanup(func() { shellGOOS = orig })
}

func chatAPI() *domain.Workflow {
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/api/v1/chat", Methods: []string{"POST"}}}}
	return tryItWorkflow(api, &domain.Resource{Validations: &domain.ValidationsConfig{Required: []string{"q"}}})
}

// In PowerShell, the Windows default, the printed command runs as pasted:
// curl.exe (not the alias), backtick line ends, $env: for the token, and
// the JSON body on stdin (Windows PowerShell 5.1 drops its double quotes
// in an argument).
func TestTryIt_PowerShell(t *testing.T) {
	tryItHome(t, "")
	onShell(t, "windows", "")
	assert.Equal(t, "\nTry it:\n"+
		"  '{\"q\":\"Hello!\"}' | curl.exe -X POST http://localhost:16395/api/v1/chat `\n"+
		"    -H \"Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN\" `\n"+
		"    -H \"Content-Type: application/json\" --data-binary '@-'\n",
		TryIt(chatAPI(), "0.0.0.0:16395"))

	get := tryItWorkflow(&domain.APIServerConfig{Routes: []domain.Route{{Path: "/status", Methods: []string{"GET"}}}})
	assert.Equal(t, "\nTry it:\n"+
		"  curl.exe -X GET http://127.0.0.1:9/status `\n"+
		"    -H \"Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN\"\n",
		TryIt(get, "127.0.0.1:9"))
}

// bash and zsh, also Git Bash on Windows (it sets SHELL), get the POSIX form.
func TestTryIt_Posix(t *testing.T) {
	tryItHome(t, "")
	want := "\nTry it:\n" +
		"  curl -X POST http://localhost:16395/api/v1/chat \\\n" +
		"    -H \"Authorization: Bearer $KDEPS_API_AUTH_TOKEN\" \\\n" +
		"    -H \"Content-Type: application/json\" -d '{\"q\":\"Hello!\"}'\n"
	for _, c := range []struct{ goos, shell string }{
		{"darwin", "/bin/zsh"}, {"linux", "/bin/bash"}, {"linux", ""}, {"windows", "/usr/bin/bash"},
	} {
		onShell(t, c.goos, c.shell)
		assert.Equal(t, want, TryIt(chatAPI(), "0.0.0.0:16395"), c)
	}
	// Git Bash exports MSYSTEM even when SHELL is not in the environment.
	onShell(t, "windows", "")
	t.Setenv("MSYSTEM", "MINGW64")
	assert.Equal(t, want, TryIt(chatAPI(), "0.0.0.0:16395"))
}

func TestShellSetAndVar(t *testing.T) {
	onShell(t, "windows", "")
	assert.Equal(t, `$env:KDEPS_API_AUTH_TOKEN = "<token>"`, shellSet("KDEPS_API_AUTH_TOKEN", "<token>"))
	assert.Equal(t, "$env:X", shellVar("X"))
	onShell(t, "linux", "/bin/bash")
	assert.Equal(t, `export KDEPS_API_AUTH_TOKEN="<token>"`, shellSet("KDEPS_API_AUTH_TOKEN", "<token>"))
	assert.Equal(t, "$X", shellVar("X"))
}

// With no readable asset, the hints stay plain and Try it prints nothing.
func TestShellText_NoAsset(t *testing.T) {
	tryItHome(t, "")
	orig := readShellAsset
	t.Cleanup(func() { readShellAsset = orig })
	for _, read := range []func() ([]byte, error){
		func() ([]byte, error) { return nil, errors.New("offline") },
		func() ([]byte, error) { return []byte("pick: [oops"), nil },
		func() ([]byte, error) { return []byte("pick: [{shell: fish}]"), nil },
		func() ([]byte, error) { return []byte("pick: []"), nil },
	} {
		readShellAsset = read
		assert.Equal(t, "X=v", shellSet("X", "v"))
		assert.Equal(t, "X", shellVar("X"))
		assert.Empty(t, TryIt(chatAPI(), "127.0.0.1:9"))
	}
}

func TestRenderShell_BadForm(t *testing.T) {
	assert.Empty(t, renderShell("", nil))
	assert.Empty(t, renderShell("{{ .Name", nil))
	assert.Empty(t, renderShell("{{ .Name.X }}", map[string]string{"Name": "a"}))
}

func TestShellPath(t *testing.T) {
	for path, want := range map[string]string{
		"my-agent/workflow.yaml":   "my-agent/workflow.yaml",
		"Générateur/workflow.yaml": "Générateur/workflow.yaml",
		"東京":                       "東京",
		"my agent":                 `"my agent"`,
		"it's":                     `"it's"`,
	} {
		assert.Equal(t, want, shellPath(path))
	}
	onShell(t, "linux", "/bin/bash")
	assert.Equal(t, `'a $b'`, shellPath("a $b"))
	onShell(t, goosWindows, "")
	assert.Equal(t, `"a $b"`, shellPath("a $b"))
}
