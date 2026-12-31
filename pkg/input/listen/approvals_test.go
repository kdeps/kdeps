// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/runs"
	"github.com/kdeps/kdeps/v3/pkg/runs/live"
)

func savedRun(t *testing.T, deadline time.Duration) (*runs.Store, *approvals, *[]Event, *sync.Mutex) {
	t.Helper()
	store, err := runs.Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })
	require.NoError(t, store.Queue("r", "hook", nil, ""))
	require.NoError(t, store.Suspend("r", runs.Approval{Name: "deploy"}, runs.Checkpoint{
		Listener: "hook", Event: Event{"v": "1"}, Outputs: map[string]any{"prep": "x"}, ActionID: "deploy",
		Deadline: time.Now().Add(deadline),
	}))
	a := newApprovals(t.Context(), store, func(string, ...any) {})
	var mu sync.Mutex
	var got []Event
	a.register("hook", func(ctx context.Context, ev Event) error {
		mu.Lock()
		defer mu.Unlock()
		cp := resumeFrom(ctx)
		require.NotNil(t, cp, "a resume carries the checkpoint")
		assert.Equal(t, "r", runIDFrom(ctx))
		got = append(got, ev)
		return nil
	})
	return store, a, &got, &mu
}

func TestApprovals_ApproveResumes(t *testing.T) {
	store, a, got, mu := savedRun(t, time.Hour)
	require.NoError(t, a.decide("r", true, ""))
	require.Eventually(
		t,
		func() bool { mu.Lock(); defer mu.Unlock(); return len(*got) == 1 },
		time.Second,
		10*time.Millisecond,
	)
	r, _ := store.Get("r")
	assert.Equal(t, runs.Queued, r.State)
	require.ErrorIs(t, a.decide("r", true, ""), errNotWaiting, "a run is decided once")
}

func TestApprovals_RejectFails(t *testing.T) {
	store, a, got, _ := savedRun(t, time.Hour)
	require.NoError(t, a.decide("r", false, "rejected"))
	r, _ := store.Get("r")
	assert.Equal(t, runs.Failed, r.State)
	assert.Equal(t, "approval deploy: rejected", r.Error)
	assert.Empty(t, *got)
}

func TestApprovals_PassedDeadlineFailsAtStart(t *testing.T) {
	store, a, _, _ := savedRun(t, -time.Second)
	a.watchSaved()
	require.Eventually(t, func() bool { r, _ := store.Get("r"); return r.State == runs.Failed },
		2*time.Second, 10*time.Millisecond)
	r, _ := store.Get("r")
	assert.Contains(t, r.Error, "timed out")
}

func TestApprovals_GoneListenerFails(t *testing.T) {
	store, err := runs.Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	defer store.Close()
	require.NoError(t, store.Queue("r", "old", nil, ""))
	require.NoError(t, store.Suspend("r", runs.Approval{Name: "deploy"}, runs.Checkpoint{
		Listener: "old", ActionID: "deploy", Deadline: time.Now().Add(time.Hour),
	}))
	a := newApprovals(t.Context(), store, func(string, ...any) {})
	require.NoError(t, a.decide("r", true, ""))
	r, _ := store.Get("r")
	assert.Contains(t, r.Error, "listener old is gone")
}

func TestApprovals_CancelSavedRun(t *testing.T) {
	store, a, got, _ := savedRun(t, time.Hour)
	rec, _ := store.Get("r")
	require.NoError(t, cancelRun(store, a, live.NewRunning(), rec))
	r, _ := store.Get("r")
	assert.Equal(t, runs.Cancelled, r.State)
	_, saved := store.Checkpoint("r")
	assert.False(t, saved, "a cancelled run has no checkpoint")
	assert.Empty(t, *got, "it does not resume")
	require.ErrorIs(t, a.cancel("r"), errNotWaiting)
	r, _ = store.Get("r")
	require.ErrorContains(t, cancelRun(store, a, live.NewRunning(), r), "already cancelled")
}
