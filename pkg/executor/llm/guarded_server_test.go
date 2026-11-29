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

// A kdeps binary with no .exe runs on Windows: the guard command does no
// PATH lookup, which would reject that name.
func TestGuardCommand_UsesTheBinaryPathAsIs(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "kdeps")
	g := guardCommand(exe, exec.CommandContext(t.Context(), "server", "--flag"), 1, 2, t.TempDir())
	require.NoError(t, g.Err)
	assert.Equal(t, exe, g.Path)
	assert.Equal(t, exe, g.Args[0])
	assert.Equal(t, "model-guard", g.Args[1])
	assert.Equal(t, "--flag", g.Args[len(g.Args)-1])
}
