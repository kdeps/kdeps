// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package runs

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bolt "go.etcd.io/bbolt"
)

func TestStore_Lifecycle(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	defer s.Close()
	id := NewID()
	assert.Len(t, id, 32)
	assert.NotEqual(t, id, NewID())

	require.NoError(t, s.Queue(id, "hook", nil, ""))
	r, ok := s.Get(id)
	require.True(t, ok)
	assert.Equal(t, Queued, r.State)
	assert.Equal(t, "hook", r.Listener)

	require.NoError(t, s.Start(id))
	r, _ = s.Get(id)
	assert.Equal(t, Running, r.State)
	require.NotNil(t, r.Started)

	require.NoError(t, s.Finish(id, map[string]any{"ok": true}, nil))
	r, _ = s.Get(id)
	assert.Equal(t, Done, r.State)
	assert.JSONEq(t, `{"ok":true}`, string(r.Result))
	require.NotNil(t, r.Finished)

	other := NewID()
	require.NoError(t, s.Queue(other, "hook", nil, ""))
	require.NoError(t, s.Finish(other, nil, errors.New("boom")))
	r, _ = s.Get(other)
	assert.Equal(t, Failed, r.State)
	assert.Equal(t, "boom", r.Error)

	_, ok = s.Get("nope")
	assert.False(t, ok)
	require.ErrorContains(t, s.Start("nope"), "no run nope")
}

func TestStore_ExpiryAndRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.db")
	s, err := Open(path, time.Hour)
	require.NoError(t, err)
	require.NoError(t, s.Queue("q", "hook", map[string]any{"n": 1.0}, ""))
	require.NoError(t, s.Queue("d", "hook", nil, ""))
	require.NoError(t, s.Finish("d", "ok", nil))
	require.NoError(t, s.Close())

	s, err = Open(path, time.Hour)
	require.NoError(t, err)
	r, ok := s.Get("q")
	require.True(t, ok)
	assert.Equal(t, Failed, r.State, "a run a stopped process left is failed")
	assert.Contains(t, r.Error, "stopped")
	ev, ok := s.Event("q")
	require.True(t, ok, "a run a stopped process left keeps its event for a replay")
	assert.InDelta(t, 1.0, ev["n"], 0)
	r, _ = s.Get("d")
	assert.Equal(t, Done, r.State, "a finished run keeps its result")

	s.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	_, ok = s.Get("d")
	assert.False(t, ok, "an expired run is gone")
	require.NoError(t, s.Close())

	_, err = Open(path, 0)
	require.ErrorContains(t, err, "ttl")
}

func TestStore_WaitAndResume(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.db")
	s, err := Open(path, time.Hour)
	require.NoError(t, err)
	require.NoError(t, s.Queue("w", "hook", nil, ""))
	require.NoError(t, s.Start("w"))
	require.NoError(t, s.Wait("w", Approval{Token: "apt-1", Name: "deploy", Message: "Deploy?"}))
	r, _ := s.Get("w")
	assert.Equal(t, Waiting, r.State)
	require.NotNil(t, r.Approval)
	assert.Equal(t, "apt-1", r.Approval.Token)

	require.NoError(t, s.Resume("w"))
	r, _ = s.Get("w")
	assert.Equal(t, Running, r.State)
	assert.Equal(t, "deploy", r.Approval.Name, "the approval stays recorded")
	require.NoError(t, s.Resume("w"), "resume of a running run changes nothing")

	require.NoError(t, s.Wait("w", Approval{Token: "apt-2", Name: "again"}))
	require.NoError(t, s.Close())
	s, err = Open(path, time.Hour)
	require.NoError(t, err)
	defer s.Close()
	r, _ = s.Get("w")
	assert.Equal(t, Failed, r.State, "a run that waited when kdeps stopped is failed")
}

func TestStore_SuspendCheckpointResume(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.db")
	s, err := Open(path, time.Hour)
	require.NoError(t, err)
	require.NoError(t, s.Queue("s", "hook", nil, ""))
	cp := Checkpoint{Listener: "hook", Event: map[string]any{"v": "1"}, Outputs: map[string]any{"prep": "x"},
		ActionID: "deploy", Deadline: time.Now().Add(48 * time.Hour)}
	require.NoError(t, s.Suspend("s", Approval{Name: "deploy"}, cp))
	got, ok := s.Checkpoint("s")
	require.True(t, ok)
	assert.Equal(t, "deploy", got.ActionID)
	assert.Equal(t, []string{"s"}, s.Saved())
	require.NoError(t, s.SetToken("s", "apt-9"))
	r, _ := s.Get("s")
	assert.Equal(t, "apt-9", r.Approval.Token)

	require.NoError(t, s.Close())
	s, err = Open(path, time.Hour)
	require.NoError(t, err)
	defer s.Close()
	r, _ = s.Get("s")
	assert.Equal(t, Waiting, r.State, "a saved run survives a restart")
	s.now = func() time.Time { return time.Now().Add(30 * time.Hour) }
	_, ok = s.Get("s")
	assert.True(t, ok, "a saved run is kept until its deadline, past the ttl")

	s.now = time.Now
	require.NoError(t, s.Resumed("s"))
	_, ok = s.Checkpoint("s")
	assert.False(t, ok, "a resumed run has no checkpoint")
	r, _ = s.Get("s")
	assert.Equal(t, Queued, r.State)
	assert.Empty(t, s.Saved())
}

func TestStore_Cancel(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	defer s.Close()
	require.NoError(t, s.Queue("c", "hook", nil, ""))
	require.NoError(t, s.Cancel("c"))
	r, _ := s.Get("c")
	assert.Equal(t, Cancelled, r.State)
	require.NotNil(t, r.Finished)
	assert.True(t, Finished(Cancelled))
	assert.True(t, Finished(Done))
	assert.False(t, Finished(Waiting))
}

func TestStore_EventIsSavedButNotInGet(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	defer s.Close()
	require.NoError(t, s.Queue("a", "hook", map[string]any{"order": "A-1"}, ""))
	require.NoError(t, s.Queue("b", "hook", map[string]any{"order": "A-1"}, "a"))
	ev, ok := s.Event("a")
	require.True(t, ok)
	assert.Equal(t, "A-1", ev["order"])
	r, _ := s.Get("b")
	assert.Equal(t, "a", r.ReplayOf)
	raw, _ := json.Marshal(r)
	assert.NotContains(t, string(raw), "A-1", "GET does not show the event")
	require.NoError(t, s.Queue("c", "hook", nil, ""))
	_, ok = s.Event("c")
	assert.False(t, ok)
}

func TestStore_Expire(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	defer s.Close()
	require.NoError(t, s.Queue("e", "hook", nil, ""))
	require.NoError(t, s.Expire("e"))
	r, _ := s.Get("e")
	assert.Equal(t, Expired, r.State)
	assert.True(t, Finished(Expired))
}

func TestStore_Replace(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	defer s.Close()
	require.NoError(t, s.Queue("old", "hook", nil, ""))
	require.NoError(t, s.Replace("old", "new"))
	r, _ := s.Get("old")
	assert.Equal(t, Cancelled, r.State)
	assert.Equal(t, "replaced by run new", r.Error)
}

// A server that is up for months drops the answers that expired.
func TestAccept_DropsExpiredRuns(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "runs.db"), time.Hour)
	require.NoError(t, err)
	defer s.Close()
	now := time.Now()
	s.now = func() time.Time { return now }
	require.NoError(t, s.Accept("old", "public"))
	require.NoError(t, s.Answered("old", Answer{Status: 200, Body: []byte("x")}, []byte(`"x"`), ""))
	require.Equal(t, 200, s.Answer("old").Status)
	caller, ok := s.Caller("old")
	require.True(t, ok)
	require.Equal(t, "public", caller)

	now = now.Add(3 * time.Hour)
	require.NoError(t, s.Accept("new", "token"))
	require.Nil(t, s.Answer("old"))
	require.NoError(t, s.db.View(func(tx *bolt.Tx) error {
		require.Equal(t, 1, tx.Bucket(bucket).Stats().KeyN)
		return nil
	}))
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
