// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llmserver_test

import (
	"context"
	"flag"
	"io"
	"net"
	stdhttp "net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm/modelguard"
)

// guardHelper runs this test binary as a fake model server or as a lease
// holder. It reports true when it ran a helper (the test does not run).
func guardHelper() bool {
	switch {
	case len(os.Args) > 2 && os.Args[1] == "guard-fake-server":
		answer := stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "model")
		})
		_ = stdhttp.ListenAndServe(os.Args[2], answer) //nolint:gosec // test server
		return true
	case len(os.Args) > 1 && os.Args[1] == "model-guard":
		os.Exit(runGuard(os.Args[2:]))
	case len(os.Args) > 1 && os.Args[1] == "serve" && strings.HasPrefix(filepath.Base(os.Args[0]), "ollama"):
		// A fake `ollama serve`: it answers on OLLAMA_HOST, as Ollama does.
		answer := stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "Ollama is running")
		})
		_ = stdhttp.ListenAndServe(os.Getenv("OLLAMA_HOST"), answer) //nolint:gosec // test server
		return true
	case len(os.Args) > 2 && os.Args[1] == "guard-lease-holder":
		port, _ := strconv.Atoi(os.Args[2])
		// A separate process: this is its root context.
		if _, _, ok := modelguard.Lease(context.Background(), port, false); ok { //nolint:forbidigo // its own root
			_, _ = os.Stdout.WriteString("leased\n")
			time.Sleep(time.Hour) // until killed
		}
		return true
	}
	return false
}

// runGuard is kdeps model-guard for this test binary.
func runGuard(args []string) int {
	fs := flag.NewFlagSet("model-guard", flag.ContinueOnError)
	cfg := modelguard.Config{}
	fs.StringVar(&cfg.Listen, "listen", "", "")
	fs.StringVar(&cfg.Target, "target", "", "")
	fs.DurationVar(&cfg.Linger, "linger", 0, "")
	fs.DurationVar(&cfg.Idle, "idle", 0, "")
	fs.StringVar(&cfg.PortFile, "port-file", "", "")
	if fs.Parse(args) != nil {
		return 2
	}
	cfg.Command = fs.Args()
	// A separate process: this is its root context.
	if _, err := modelguard.Run(context.Background(), cfg); err != nil { //nolint:forbidigo // its own root
		return 1
	}
	return 0
}

func freeTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	require.NoError(t, ln.Close())
	return port
}

// A kdeps process killed with -9 cannot stop anything. The OS still closes
// its lease, so the guard stops the model server after linger.
func TestModelGuard_KilledLeaseHolderStopsTheServer(t *testing.T) {
	exe, err := os.Executable()
	require.NoError(t, err)
	port, target := freeTCPPort(t), freeTCPPort(t)
	done := make(chan modelguard.Reason, 1)
	go func() {
		reason, _ := modelguard.Run(t.Context(), modelguard.Config{
			Listen:  "127.0.0.1:" + strconv.Itoa(port),
			Target:  "127.0.0.1:" + strconv.Itoa(target),
			Linger:  500 * time.Millisecond,
			Command: []string{exe, "guard-fake-server", "127.0.0.1:" + strconv.Itoa(target)},
		})
		done <- reason
	}()
	require.Eventually(t, func() bool {
		c, dialErr := net.Dial("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if dialErr == nil {
			_ = c.Close()
		}
		return dialErr == nil
	}, 5*time.Second, 10*time.Millisecond)

	// The guard stops when it has had no lease for linger (500ms). Starting the
	// holder process can take longer than that on a loaded Windows runner, and
	// the holder then finds no guard. Hold a lease here until the holder has one.
	release, _, ok := modelguard.Lease(t.Context(), port, false)
	require.True(t, ok, "the test takes a lease")

	holder := exec.CommandContext(t.Context(), exe, "guard-lease-holder", strconv.Itoa(port))
	out, err := holder.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, holder.Start())
	buf := make([]byte, len("leased\n"))
	_, err = io.ReadFull(out, buf)
	release()
	require.NoError(t, err, "the holder takes a lease")

	time.Sleep(time.Second)
	select {
	case reason := <-done:
		t.Fatalf("the guard stopped while a lease was held: %s", reason)
	default:
	}

	require.NoError(t, holder.Process.Kill()) // SIGKILL: no cleanup runs
	_ = holder.Wait()
	select {
	case reason := <-done:
		assert.Equal(t, modelguard.ReasonNoLease, reason)
	case <-time.After(5 * time.Second):
		t.Fatal("the guard did not stop after the lease holder was killed")
	}
}

// An Ollama that kdeps starts runs under a model guard: it answers, and it
// stops after the last lease ends.
func TestStartOllama_UnderAGuard(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a symlink named ollama needs an .exe copy on Windows")
	}
	exe, err := os.Executable()
	require.NoError(t, err)
	bin := t.TempDir()
	require.NoError(t, os.Symlink(exe, filepath.Join(bin, "ollama")))
	t.Setenv("PATH", bin)
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	llm.EnableModelGuard(exe)
	t.Cleanup(func() { llm.EnableModelGuard("") })
	port := freeTCPPort(t)
	url := "http://127.0.0.1:" + strconv.Itoa(port) + "/"

	require.NoError(t, llm.StartOllama(t.Context(), "127.0.0.1", port, 10*time.Second))
	resp, err := stdhttp.Get(url) //nolint:noctx // test
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, stdhttp.StatusOK, resp.StatusCode, "Ollama answers through the guard")

	llm.ShutdownLocalServers() // drops the lease: the guard stops after models.linger
	assert.Eventually(t, func() bool {
		r, getErr := stdhttp.Get(url) //nolint:noctx // test
		if getErr == nil {
			_ = r.Body.Close()
		}
		return getErr != nil
	}, 30*time.Second, 200*time.Millisecond, "the guard stops Ollama")
}

func TestMain(m *testing.M) {
	if guardHelper() {
		os.Exit(0)
	}
	os.Exit(m.Run())
}
