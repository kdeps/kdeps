// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

//go:build unix && !linux

package modelguard

import (
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// startSleep starts a stand-in server in its own process group.
func startSleep(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "sleep", "60")
	cmd.SysProcAttr = childAttr()
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { killChild(cmd.Process); _ = cmd.Wait() })
	return cmd
}

func exitedWithin(cmd *exec.Cmd, d time.Duration) bool {
	done := make(chan struct{})
	go func() { _, _ = cmd.Process.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}

// A guard that dies (the pipe closes with no "done") takes its server with it.
func TestBindChild_TheServerStopsWhenTheGuardDies(t *testing.T) {
	cmd := startSleep(t)
	bindChild(cmd.Process)
	require.NotNil(t, watchdog)
	_ = watchdog.Close() // what the kernel does on kill -9 of the guard
	watchdog = nil
	require.True(t, exitedWithin(cmd, 5*time.Second), "the watcher kills the server group")
}

// A guard that stops on its own tells the watcher, which then kills nothing.
func TestUnbindChild_TheWatcherKillsNothing(t *testing.T) {
	cmd := startSleep(t)
	bindChild(cmd.Process)
	unbindChild()
	require.Nil(t, watchdog)
	require.False(t, exitedWithin(cmd, time.Second), "the server is not killed")
	require.NoError(t, syscall.Kill(cmd.Process.Pid, 0))
}

func TestUnbindChild_NoWatcher(_ *testing.T) {
	watchdog = nil
	unbindChild() // no panic
}
