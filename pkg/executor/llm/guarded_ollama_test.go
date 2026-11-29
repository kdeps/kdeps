// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llm

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeOllamaOnPath puts the test binary on PATH as ollama: TestMain then
// runs it as a fake `ollama serve`.
func fakeOllamaOnPath(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("a symlink named ollama needs an .exe copy on Windows")
	}
	exe, err := os.Executable()
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.Symlink(exe, filepath.Join(dir, "ollama")))
	t.Setenv("PATH", dir)
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	return exe
}

// A kdeps that starts Ollama on a loopback host runs it under a guard: it
// answers through the guard, and stops after the last lease ends.
func TestStartOllama_RunsUnderAGuard(t *testing.T) {
	exe := fakeOllamaOnPath(t)
	origFS, origTimes := AppFS, guardTimes
	AppFS = afero.NewOsFs()
	guardTimes = func() (time.Duration, time.Duration) { return 300 * time.Millisecond, 0 }
	EnableModelGuard(exe)
	t.Cleanup(func() {
		EnableModelGuard("")
		releaseLeases()
		AppFS, guardTimes = origFS, origTimes
	})
	t.Setenv("KDEPS_LLM_TEST_HELPER", "guard")
	port, err := FindFreePort(t.Context())
	require.NoError(t, err)

	require.NoError(t, StartOllama(t.Context(), "127.0.0.1", port, 10*time.Second))
	url := "http://127.0.0.1:" + strconv.Itoa(port)
	assert.True(t, isOllamaReachable(t.Context(), url), "Ollama answers through the guard")
	guardMu.Lock()
	_, held := heldLeases[port]
	guardMu.Unlock()
	require.True(t, held, "this process holds a lease")

	time.Sleep(600 * time.Millisecond)
	assert.True(t, isOllamaReachable(t.Context(), url), "a lease keeps Ollama up past linger")
	releaseLeases()
	require.Eventually(t, func() bool { return !isOllamaReachable(t.Context(), url) },
		10*time.Second, 50*time.Millisecond, "with no lease, the guard stops Ollama")
}

func TestStartOllama_NotOnPath(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := StartOllama(t.Context(), "127.0.0.1", 1, time.Second)
	require.ErrorContains(t, err, "ollama not found in PATH")
}

func TestLeaseOllama_UserRunOllamaIsNotTouched(t *testing.T) {
	port, err := FindFreePort(t.Context())
	require.NoError(t, err)
	LeaseOllama(t.Context(), port) // nothing listens: no lease, no panic
	guardMu.Lock()
	_, held := heldLeases[port]
	guardMu.Unlock()
	assert.False(t, held)
}

func TestIsLoopbackHost(t *testing.T) {
	for host, want := range map[string]bool{
		"": true, "localhost": true, "127.0.0.1": true, "::1": true,
		"0.0.0.0": false, "10.0.0.5": false, "ollama": false,
	} {
		assert.Equal(t, want, isLoopbackHost(host), host)
	}
}

func TestProbeHost(t *testing.T) {
	assert.Equal(t, "127.0.0.1", probeHost(""))
	assert.Equal(t, "127.0.0.1", probeHost("0.0.0.0"))
	assert.Equal(t, "127.0.0.1", probeHost("::"))
	assert.Equal(t, "10.0.0.5", probeHost("10.0.0.5"))
}
