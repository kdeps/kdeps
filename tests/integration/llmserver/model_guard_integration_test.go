// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llmserver_test

import (
	"context"
	"io"
	"net"
	stdhttp "net/http"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	case len(os.Args) > 2 && os.Args[1] == "guard-lease-holder":
		port, _ := strconv.Atoi(os.Args[2])
		// A separate process: this is its root context.
		if _, ok := modelguard.Lease(context.Background(), port, false); ok { //nolint:forbidigo // its own root
			_, _ = os.Stdout.WriteString("leased\n")
			time.Sleep(time.Hour) // until killed
		}
		return true
	}
	return false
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

	holder := exec.CommandContext(t.Context(), exe, "guard-lease-holder", strconv.Itoa(port))
	out, err := holder.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, holder.Start())
	buf := make([]byte, len("leased\n"))
	_, err = io.ReadFull(out, buf)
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

func TestMain(m *testing.M) {
	if guardHelper() {
		os.Exit(0)
	}
	os.Exit(m.Run())
}
