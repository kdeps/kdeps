// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package upgrade

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"

	"github.com/minio/selfupdate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain makes the test binary a program that only waits when
// UPGRADE_HELPER_WAIT is set: a stand-in for a kdeps agent or model guard
// that keeps its binary in use.
func TestMain(m *testing.M) {
	if os.Getenv("UPGRADE_HELPER_WAIT") != "" {
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func stubRename(t *testing.T, fn func(string, string) error) {
	t.Helper()
	orig := renameFunc
	renameFunc = fn
	t.Cleanup(func() { renameFunc = orig })
}

// runCopy starts the program at path and returns a func that ends it.
func runCopy(t *testing.T, path string) func() {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), path)
	cmd.Env = append(os.Environ(), "UPGRADE_HELPER_WAIT=1")
	require.NoError(t, cmd.Start())
	stop := func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}
	t.Cleanup(stop)
	return stop
}

// Three updates in a row while a process of each replaced version still
// runs: what a Windows user does who updates twice while an agent, or the
// model guard it left, is up. On Windows a binary in use cannot be removed.
func TestUpdateWhileOldVersionsRun(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)
	program, err := os.ReadFile(self)
	require.NoError(t, err)
	dir := t.TempDir()
	name := "kdeps"
	if runtime.GOOS == "windows" {
		name = "kdeps.exe"
	}
	target := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(target, program, 0o755)) //nolint:gosec // a program
	opts := selfupdate.Options{TargetPath: target}
	update := func() error {
		moveOldAside(target)
		return selfupdate.Apply(bytes.NewReader(program), opts)
	}

	stopFirst := runCopy(t, target)
	require.NoError(t, update(), "first update")
	stopSecond := runCopy(t, target)
	if runtime.GOOS == "windows" {
		// What kdeps 3.47 did: the old binary of the first update is in use.
		err = selfupdate.Apply(bytes.NewReader(program), opts)
		require.Error(t, err, "without moveOldAside the second update fails on Windows")
		require.NoError(t, selfupdate.RollbackError(err))
	}
	require.NoError(t, update(), "second update, the first version still runs")
	stopThird := runCopy(t, target)
	require.NoError(t, update(), "third update, two versions still run")

	if runtime.GOOS == "windows" {
		for _, kept := range []string{".old", ".old.1", ".old.2"} {
			assert.FileExists(t, filepath.Join(dir, "."+name+kept))
		}
	}
	stopFirst()
	stopSecond()
	stopThird()
	stubExecutable(t, target, nil)
	// Windows frees a binary a moment after its process ended.
	require.Eventually(t, func() bool {
		CleanupOldBinary()
		left, _ := filepath.Glob(filepath.Join(dir, ".*"))
		return len(left) == 0
	}, 10*time.Second, 100*time.Millisecond, "old binaries are removed at the next start")
	assert.FileExists(t, target)
}

func TestMoveOldAside_NoOldFile(t *testing.T) {
	assert.True(t, moveOldAside(filepath.Join(t.TempDir(), "kdeps")))
}

func TestMoveOldAside_RemovesAFreeOldFile(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, ".kdeps.old")
	require.NoError(t, os.WriteFile(old, []byte("v1"), 0o600))
	assert.True(t, moveOldAside(filepath.Join(dir, "kdeps")))
	assert.NoFileExists(t, old)
}

func TestMoveOldAside_RenamesAnOldFileInUse(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, ".kdeps.old")
	require.NoError(t, os.WriteFile(old, []byte("v2"), 0o600))
	require.NoError(t, os.WriteFile(old+".1", []byte("v1"), 0o600)) // in use too
	require.NoError(t, os.WriteFile(old+".2", []byte("v0"), 0o600)) // free
	stubRemove(t, func(path string) error {
		if path == old+".2" {
			return os.Remove(path)
		}
		return errors.New("Access is denied")
	})
	assert.True(t, moveOldAside(filepath.Join(dir, "kdeps")))
	assert.NoFileExists(t, old)
	data, err := os.ReadFile(old + ".2")
	require.NoError(t, err)
	assert.Equal(t, "v2", string(data))
	data, err = os.ReadFile(old + ".1")
	require.NoError(t, err)
	assert.Equal(t, "v1", string(data))
}

func TestMoveOldAside_GivesUp(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, ".kdeps.old")
	require.NoError(t, os.WriteFile(old, []byte("v"), 0o600))
	stubRemove(t, func(string) error { return errors.New("Access is denied") })
	stubRename(t, func(string, string) error { return errors.New("Access is denied") })
	assert.False(t, moveOldAside(filepath.Join(dir, "kdeps")), "the rename failed")

	stubRename(t, os.Rename)
	for n := 1; n <= maxOldBinaries; n++ {
		require.NoError(t, os.WriteFile(old+"."+strconv.Itoa(n), []byte("v"), 0o600))
	}
	assert.False(t, moveOldAside(filepath.Join(dir, "kdeps")), "every number is taken")
}

func TestCleanupOldBinary_RemovesTheFilesMovedAside(t *testing.T) {
	dir := t.TempDir()
	for _, file := range []string{".kdeps.old", ".kdeps.old.1", ".kdeps.old.7"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, file), []byte("v"), 0o600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".kdeps.other"), []byte("v"), 0o600))
	stubExecutable(t, filepath.Join(dir, "kdeps"), nil)
	CleanupOldBinary()
	left, err := filepath.Glob(filepath.Join(dir, ".*"))
	require.NoError(t, err)
	assert.Equal(t, []string{filepath.Join(dir, ".kdeps.other")}, left)
}
