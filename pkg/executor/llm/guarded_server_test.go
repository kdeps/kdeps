// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llm

import (
	"context"
	"flag"
	"io"
	stdhttp "net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm/modelguard"
)

// The test binary doubles as kdeps model-guard and as a fake model server.
// TestMain lets the test binary double as kdeps model-guard and as a fake
// model server. The server is marked by its arguments: it inherits the
// guard's env.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == "fake-model-server" {
		answer := stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "model")
		})
		_ = stdhttp.ListenAndServe(os.Args[2], answer) //nolint:gosec // test server
		os.Exit(0)
	}
	if strings.HasPrefix(filepath.Base(os.Args[0]), "ollama") && len(os.Args) > 1 && os.Args[1] == "serve" {
		// A fake `ollama serve`: it answers on OLLAMA_HOST, as Ollama does.
		answer := stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "Ollama is running")
		})
		_ = stdhttp.ListenAndServe(os.Getenv("OLLAMA_HOST"), answer) //nolint:gosec // test server
		os.Exit(0)
	}
	if os.Getenv("KDEPS_LLM_TEST_HELPER") == "guard" && len(os.Args) > 1 && os.Args[1] == "model-guard" {
		os.Exit(runTestGuard(os.Args[1:]))
	}
	os.Exit(m.Run())
}

func runTestGuard(args []string) int {
	fs := flag.NewFlagSet("model-guard", flag.ContinueOnError)
	cfg := modelguard.Config{}
	fs.StringVar(&cfg.Listen, "listen", "", "")
	fs.StringVar(&cfg.Target, "target", "", "")
	fs.DurationVar(&cfg.Linger, "linger", 0, "")
	fs.DurationVar(&cfg.Idle, "idle", 0, "")
	fs.StringVar(&cfg.PortFile, "port-file", "", "")
	if len(args) == 0 || args[0] != "model-guard" || fs.Parse(args[1:]) != nil {
		return 2
	}
	cfg.Command = fs.Args()
	// A separate process: this is its root context.
	if _, err := modelguard.Run(context.Background(), cfg); err != nil { //nolint:forbidigo // its own root
		return 1
	}
	return 0
}

func TestStartGuarded_LeaseThenLinger(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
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

	path := filepath.Join(t.TempDir(), "model.llamafile")
	port, err := FindFreePort(t.Context())
	require.NoError(t, err)
	writeServerPortFile(path, port)
	pid, err := startGuarded(t.Context(), path, port, "test server", func(serverPort int) (*exec.Cmd, error) {
		//nolint:noctx // the fake server
		return exec.Command(exe, "fake-model-server", "127.0.0.1:"+strconv.Itoa(serverPort)), nil
	})
	require.NoError(t, err)
	guarded, ok := guardPort(pid)
	require.True(t, ok)
	assert.Equal(t, port, guarded)

	t.Cleanup(func() {
		if b, e := os.ReadFile(path + ".server.log"); e == nil {
			t.Logf("server log: %s", b)
		}
	})
	require.Eventually(t, func() bool { return isHealthy(t.Context(), localServerURL(port)) },
		10*time.Second, 50*time.Millisecond, "the guard sends requests to the server")
	time.Sleep(600 * time.Millisecond)
	assert.True(t, isHealthy(t.Context(), localServerURL(port)), "a lease keeps the server up past linger")

	releaseLeases()
	require.Eventually(t, func() bool { exited, _ := processExitedNow(pid); return exited },
		10*time.Second, 50*time.Millisecond, "with no lease, the guard stops after linger")
	assert.Zero(t, readServerPortFile(path), "the guard removes the port file")
}

func TestSetBusy_TakesAndDropsBusyLeases(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	origFS, origTimes := AppFS, guardTimes
	AppFS = afero.NewOsFs()
	// A short idle: with no busy lease the model would stop at once.
	guardTimes = func() (time.Duration, time.Duration) { return time.Hour, 400 * time.Millisecond }
	EnableModelGuard(exe)
	t.Cleanup(func() {
		setBusy(false)
		EnableModelGuard("")
		releaseLeases()
		AppFS, guardTimes = origFS, origTimes
	})
	t.Setenv("KDEPS_LLM_TEST_HELPER", "guard")
	path := filepath.Join(t.TempDir(), "model.llamafile")
	port, err := FindFreePort(t.Context())
	require.NoError(t, err)
	writeServerPortFile(path, port)

	setBusy(true) // a run is in progress before the server starts
	pid, err := startGuarded(t.Context(), path, port, "test server", func(serverPort int) (*exec.Cmd, error) {
		//nolint:noctx // the fake server
		return exec.Command(exe, "fake-model-server", "127.0.0.1:"+strconv.Itoa(serverPort)), nil
	})
	require.NoError(t, err)
	guardMu.Lock()
	_, busyHeld := busyLeases[port]
	guardMu.Unlock()
	require.True(t, busyHeld, "a server leased during a run gets a busy lease too")

	time.Sleep(1200 * time.Millisecond) // three idle periods
	exited, _ := processExitedNow(pid)
	assert.False(t, exited, "a run in progress keeps the model up")

	setBusy(false)
	require.Eventually(t, func() bool { e, _ := processExitedNow(pid); return e },
		10*time.Second, 50*time.Millisecond, "after the run, idle stops the model")
}

// A guard that stopped on idle drops out of the lease record, so a new guard
// on the same port (Ollama's fixed port) gets a lease and stays up.
func TestStartGuarded_SamePortAfterAnIdleStop(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	origFS, origTimes := AppFS, guardTimes
	AppFS = afero.NewOsFs()
	idle := 400 * time.Millisecond
	guardTimes = func() (time.Duration, time.Duration) { return 300 * time.Millisecond, idle }
	EnableModelGuard(exe)
	t.Cleanup(func() {
		EnableModelGuard("")
		releaseLeases()
		AppFS, guardTimes = origFS, origTimes
	})
	t.Setenv("KDEPS_LLM_TEST_HELPER", "guard")
	path := filepath.Join(t.TempDir(), "model.llamafile")
	port, err := FindFreePort(t.Context())
	require.NoError(t, err)
	start := func() int {
		pid, startErr := startGuarded(t.Context(), path, port, "test server", func(serverPort int) (*exec.Cmd, error) {
			//nolint:noctx // the fake server
			return exec.Command(exe, "fake-model-server", "127.0.0.1:"+strconv.Itoa(serverPort)), nil
		})
		require.NoError(t, startErr)
		return pid
	}

	first := start()
	require.Eventually(t, func() bool { exited, _ := processExitedNow(first); return exited },
		10*time.Second, 50*time.Millisecond, "idle stops the first guard")
	require.Eventually(t, func() bool {
		guardMu.Lock()
		defer guardMu.Unlock()
		_, held := heldLeases[port]
		return !held
	}, 5*time.Second, 20*time.Millisecond, "the ended lease leaves the record")

	idle = time.Hour
	second := start()
	// Runs before the TempDir cleanup: Windows cannot remove a log the server keeps open.
	t.Cleanup(func() {
		releaseLeases()
		assert.Eventually(t, func() bool { exited, _ := processExitedNow(second); return exited },
			10*time.Second, 50*time.Millisecond, "the guard stops its server, then exits")
	})
	require.Eventually(t, func() bool { return isHealthy(t.Context(), localServerURL(port)) },
		10*time.Second, 50*time.Millisecond)
	time.Sleep(time.Second) // past linger: only a lease keeps it up
	exited, _ := processExitedNow(second)
	assert.False(t, exited, "the new guard has a lease")
}
