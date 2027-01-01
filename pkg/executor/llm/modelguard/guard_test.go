// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package modelguard_test

import (
	"context"
	"fmt"
	"io"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm/modelguard"
)

// TestMain doubles as the fake model server: GUARD_HELPER_ADDR serves
// "model" on that address until killed; GUARD_HELPER_EXIT exits at once.
func TestMain(m *testing.M) {
	if addr := os.Getenv("GUARD_HELPER_ADDR"); addr != "" {
		answer := stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "model")
		})
		_ = stdhttp.ListenAndServe(addr, answer) //nolint:gosec // test server
		os.Exit(0)
	}
	if os.Getenv("GUARD_HELPER_EXIT") != "" {
		os.Exit(3)
	}
	os.Exit(m.Run())
}

func freePort(t *testing.T) int {
	t.Helper()
	return freePorts(t, 1)[0]
}

// freePorts returns n different free ports. It holds every listener open
// until all ports are known, so two calls cannot get the same port.
func freePorts(t *testing.T, n int) []int {
	t.Helper()
	ports := make([]int, 0, n)
	for range n {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		require.NoError(t, err)
		defer ln.Close()
		ports = append(ports, ln.Addr().(*net.TCPAddr).Port)
	}
	return ports
}

type running struct {
	port   int
	target int
	done   chan modelguard.Reason
}

// start runs a guard over the helper server.
func start(t *testing.T, linger, idle time.Duration, env string) *running {
	t.Helper()
	ports := freePorts(t, 2)
	r := &running{port: ports[0], target: ports[1], done: make(chan modelguard.Reason, 1)}
	exe, err := os.Executable()
	require.NoError(t, err)
	if env == "" {
		env = "GUARD_HELPER_ADDR=127.0.0.1:" + strconv.Itoa(r.target)
	}
	key, val, _ := strings.Cut(env, "=")
	t.Setenv(key, val)
	portFile := filepath.Join(t.TempDir(), "model.port")
	require.NoError(t, os.WriteFile(portFile, []byte(strconv.Itoa(r.port)), 0o600))
	cfg := modelguard.Config{
		Listen:   "127.0.0.1:" + strconv.Itoa(r.port),
		Target:   "127.0.0.1:" + strconv.Itoa(r.target),
		Linger:   linger,
		Idle:     idle,
		PortFile: portFile,
		Command:  []string{exe},
	}
	go func() {
		reason, _ := modelguard.Run(t.Context(), cfg)
		r.done <- reason
	}()
	// A server that exits at once can stop the guard before the dial.
	require.Eventually(t, func() bool {
		if len(r.done) > 0 {
			return true
		}
		c, dialErr := net.Dial("tcp", cfg.Listen)
		if dialErr == nil {
			_ = c.Close()
		}
		return dialErr == nil
	}, 5*time.Second, 10*time.Millisecond)
	t.Cleanup(func() {
		_, statErr := os.Stat(portFile)
		assert.True(t, os.IsNotExist(statErr), "the guard removes its port file")
	})
	return r
}

func (r *running) wait(t *testing.T) modelguard.Reason {
	t.Helper()
	select {
	case reason := <-r.done:
		return reason
	case <-time.After(3 * time.Second):
		t.Fatal("the guard did not stop")
		return ""
	}
}

func get(port int) (string, error) {
	resp, err := stdhttp.Get(fmt.Sprintf("http://127.0.0.1:%d/v1/models", port)) //nolint:noctx // test
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

func TestGuard_LeaseKeepsTheServerUp(t *testing.T) {
	r := start(t, 300*time.Millisecond, 0, "")
	release, _, ok := modelguard.Lease(t.Context(), r.port, false)
	require.True(t, ok)
	require.Eventually(t, func() bool { body, _ := get(r.port); return body == "model" },
		5*time.Second, 20*time.Millisecond, "the guard sends requests to the server")
	time.Sleep(600 * time.Millisecond)
	select {
	case reason := <-r.done:
		t.Fatalf("the guard stopped with a lease: %s", reason)
	default:
	}
	release()
	assert.Equal(t, modelguard.ReasonNoLease, r.wait(t))
}

func TestGuard_NoLeaseStopsAfterLinger(t *testing.T) {
	r := start(t, 200*time.Millisecond, 0, "")
	assert.Equal(t, modelguard.ReasonNoLease, r.wait(t))
}

func TestGuard_IdleStopsWithALease(t *testing.T) {
	r := start(t, time.Hour, 300*time.Millisecond, "")
	release, _, ok := modelguard.Lease(t.Context(), r.port, false)
	require.True(t, ok)
	defer release()
	assert.Equal(t, modelguard.ReasonIdle, r.wait(t))
}

func TestGuard_StopRequest(t *testing.T) {
	r := start(t, time.Hour, 0, "")
	require.NoError(t, modelguard.Stop(t.Context(), r.port))
	assert.Equal(t, modelguard.ReasonStop, r.wait(t))
}

func TestGuard_ServerExit(t *testing.T) {
	r := start(t, time.Hour, 0, "GUARD_HELPER_EXIT=1")
	assert.Equal(t, modelguard.ReasonExited, r.wait(t))
}

func TestLease_NotAGuard(t *testing.T) {
	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		_, _ = io.WriteString(w, "any path answers")
	}))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	_, _, ok := modelguard.Lease(context.Background(), port, false)
	assert.False(t, ok, "a plain model server has no lease")
	_, _, ok = modelguard.Lease(context.Background(), freePort(t), false)
	assert.False(t, ok, "nothing listens")
}

func TestRun_Errors(t *testing.T) {
	_, err := modelguard.Run(t.Context(), modelguard.Config{Listen: "127.0.0.1:0"})
	require.Error(t, err, "no command")
	_, err = modelguard.Run(t.Context(), modelguard.Config{Listen: "127.0.0.1:0", Command: []string{"/no/such/server"}})
	require.Error(t, err, "the command does not start")
}

func TestGuard_ARequestWithNoLeaseDoesNotKeepItUp(t *testing.T) {
	r := start(t, 500*time.Millisecond, 0, "")
	stop := time.After(5 * time.Second)
	for {
		select {
		case reason := <-r.done:
			assert.Equal(t, modelguard.ReasonNoLease, reason)
			return
		case <-stop:
			t.Fatal("probes kept the guard up")
		default:
			_, _ = get(r.port)
			time.Sleep(50 * time.Millisecond)
		}
	}
}

// An agent loop runs a long tool step (a scan) between two model calls. The
// busy lease keeps the model up for the whole job; idle counts from its end.
func TestGuard_BusyLeaseBlocksIdle(t *testing.T) {
	r := start(t, time.Hour, 300*time.Millisecond, "")
	release, _, ok := modelguard.Lease(t.Context(), r.port, false)
	require.True(t, ok)
	defer release()
	busy, _, ok := modelguard.Lease(t.Context(), r.port, true)
	require.True(t, ok)
	time.Sleep(time.Second) // three idle periods with no request
	select {
	case reason := <-r.done:
		t.Fatalf("the guard stopped during a job: %s", reason)
	default:
	}
	ended := time.Now()
	busy()
	assert.Equal(t, modelguard.ReasonIdle, r.wait(t))
	assert.GreaterOrEqual(t, time.Since(ended), 250*time.Millisecond, "idle counts from the end of the job")
}

func TestLease_DoneClosesWhenTheGuardStops(t *testing.T) {
	r := start(t, time.Hour, 0, "")
	release, done, ok := modelguard.Lease(t.Context(), r.port, false)
	require.True(t, ok)
	defer release()
	select {
	case <-done:
		t.Fatal("the lease ended while the guard runs")
	case <-time.After(200 * time.Millisecond):
	}
	require.NoError(t, modelguard.Stop(t.Context(), r.port))
	assert.Equal(t, modelguard.ReasonStop, r.wait(t))
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("done did not close after the guard stopped")
	}
}

// A port that accepts and never answers (a hung server) is not a guard:
// Lease gives up after the header timeout.
func TestLease_SilentPortIsNotAGuard(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	go func() {
		c, acceptErr := ln.Accept()
		if acceptErr != nil {
			return
		}
		<-t.Context().Done() // hold it open, say nothing
		_ = c.Close()
	}()
	start := time.Now()
	_, _, ok := modelguard.Lease(t.Context(), ln.Addr().(*net.TCPAddr).Port, false)
	assert.False(t, ok)
	assert.Less(t, time.Since(start), 15*time.Second)
}

func TestGuard_StopUnused_StopsAGuardWithNoLease(t *testing.T) {
	r := start(t, time.Hour, 0, "")
	assert.Equal(t, modelguard.UnusedStopped, modelguard.StopUnused(t.Context(), r.port))
	assert.Equal(t, modelguard.ReasonStop, r.wait(t))
}

func TestGuard_StopUnused_LeavesAGuardThatAProcessUses(t *testing.T) {
	r := start(t, time.Hour, 0, "")
	release, _, ok := modelguard.Lease(t.Context(), r.port, false)
	require.True(t, ok)
	assert.Equal(t, modelguard.UnusedInUse, modelguard.StopUnused(t.Context(), r.port))
	select {
	case reason := <-r.done:
		t.Fatalf("the guard stopped with a lease: %s", reason)
	case <-time.After(300 * time.Millisecond):
	}
	release()
	// The lease ends a moment after release returns.
	require.Eventually(t, func() bool {
		return modelguard.StopUnused(t.Context(), r.port) == modelguard.UnusedStopped
	}, 5*time.Second, 20*time.Millisecond)
	assert.Equal(t, modelguard.ReasonStop, r.wait(t))
}

func TestStopUnused_NotAGuardThatKnowsIt(t *testing.T) {
	// A guard of kdeps 3.47 sends the path to its model server.
	old := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.WriteHeader(stdhttp.StatusNotFound)
	}))
	defer old.Close()
	_, port, _ := net.SplitHostPort(old.Listener.Addr().String())
	n, _ := strconv.Atoi(port)
	assert.Equal(t, modelguard.UnusedOldGuard, modelguard.StopUnused(t.Context(), n))
	assert.Equal(t, modelguard.UnusedNone, modelguard.StopUnused(t.Context(), freePort(t)))
}
