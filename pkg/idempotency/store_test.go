// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package idempotency

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func open(t *testing.T, path string) (*Store, *time.Time) {
	t.Helper()
	s, err := Open(path, time.Hour)
	require.NoError(t, err)
	now := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	return s, &now
}

func TestStore_NewBusyDoneMismatch(t *testing.T) {
	s, _ := open(t, filepath.Join(t.TempDir(), "k.db"))
	defer s.Close()
	st, _, err := s.Begin("POST /a", "k1", "h1", 0)
	require.NoError(t, err)
	assert.Equal(t, New, st)

	st, _, _ = s.Begin("POST /a", "k1", "h1", 0)
	assert.Equal(t, Busy, st, "the first run is in progress")

	require.NoError(t, s.Finish("POST /a", "k1", "h1", []byte("result"), 0))
	st, v, _ := s.Begin("POST /a", "k1", "h1", 0)
	assert.Equal(t, Done, st)
	assert.Equal(t, "result", string(v))

	st, _, _ = s.Begin("POST /a", "k1", "h2", 0)
	assert.Equal(t, Mismatch, st, "the same key with another body")

	st, _, _ = s.Begin("POST /b", "k1", "h1", 0)
	assert.Equal(t, New, st, "the scope is part of the key")
}

func TestStore_FailFreesTheKey(t *testing.T) {
	s, _ := open(t, filepath.Join(t.TempDir(), "k.db"))
	defer s.Close()
	_, _, _ = s.Begin("l", "k", "", 0)
	require.NoError(t, s.Fail("l", "k"))
	st, _, _ := s.Begin("l", "k", "", 0)
	assert.Equal(t, New, st)
}

func TestStore_ExpiryAndSweep(t *testing.T) {
	s, now := open(t, filepath.Join(t.TempDir(), "k.db"))
	defer s.Close()
	_, _, _ = s.Begin("l", "k", "", 0)
	require.NoError(t, s.Finish("l", "k", "", []byte("v"), 0))
	*now = now.Add(2 * time.Hour)
	st, _, _ := s.Begin("l", "k", "", 0)
	assert.Equal(t, New, st, "an expired key runs again")
}

func TestStore_ReopenDropsRunsInProgressKeepsDone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "k.db")
	s, err := Open(path, time.Hour)
	require.NoError(t, err)
	_, _, _ = s.Begin("l", "running", "", 0)
	_, _, _ = s.Begin("l", "done", "", 0)
	require.NoError(t, s.Finish("l", "done", "", []byte("v"), 0))
	require.NoError(t, s.Close())

	s, err = Open(path, time.Hour)
	require.NoError(t, err)
	defer s.Close()
	st, _, _ := s.Begin("l", "running", "", 0)
	assert.Equal(t, New, st, "a run that was in progress when the process stopped can run again")
	st, v, _ := s.Begin("l", "done", "", 0)
	assert.Equal(t, Done, st, "a finished key survives a restart")
	assert.Equal(t, "v", string(v))
}

func TestStore_PerKeyTTL(t *testing.T) {
	s, now := open(t, filepath.Join(t.TempDir(), "k.db"))
	defer s.Close()
	_, _, _ = s.Begin("l", "k", "", time.Minute)
	require.NoError(t, s.Finish("l", "k", "", []byte("v"), time.Minute))
	*now = now.Add(2 * time.Minute)
	st, _, _ := s.Begin("l", "k", "", 0)
	assert.Equal(t, New, st, "the key's own ttl, shorter than the store's")
}

func TestOpen_Errors(t *testing.T) {
	_, err := Open(filepath.Join(t.TempDir(), "k.db"), 0)
	require.ErrorContains(t, err, "ttl")
	assert.Len(t, Hash([]byte("x")), 64)
}

func TestOpen_AnotherKdepsHasTheFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "listen.db")
	first, err := Open(path, time.Hour)
	require.NoError(t, err)
	_, err = Open(path, time.Hour)
	require.ErrorContains(t, err, "another kdeps runs this project")
	require.NoError(t, first.Close())
}
