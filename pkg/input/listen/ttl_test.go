// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/runs"
)

func TestTTL_QueuedRunExpires(t *testing.T) {
	_, _, _, opts := setup(t)
	var started atomic.Int32
	release := make(chan struct{})
	opts.Exec = func(_ context.Context, _ string, ev Event) (any, error) {
		started.Add(1)
		if ev["slow"] != nil {
			<-release
		}
		return "ok", nil
	}
	hook := domain.ListenSpec{
		ID: "hook", TTL: "1s", Webhook: &domain.ListenWebhookSpec{Addr: freeAddr(t), Path: "/in"},
	}
	base := startHooks(t, opts, hook)
	run := func(body string) string {
		resp, err := http.Post(base+"/in", "application/json", strings.NewReader(body)) //nolint:noctx // test
		require.NoError(t, err)
		defer resp.Body.Close()
		var m map[string]string
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&m))
		return m["run"]
	}
	state := func(id string) string {
		resp, err := http.Get(base + RunsPath + id) //nolint:noctx // test
		require.NoError(t, err)
		defer resp.Body.Close()
		var rec runs.Record
		_ = json.NewDecoder(resp.Body).Decode(&rec)
		return rec.State
	}

	slow := run(`{"slow":true}`)
	late := run(`{"n":2}`) // waits behind the slow run longer than the ttl
	time.Sleep(1500 * time.Millisecond)
	close(release)
	require.Eventually(t, func() bool { return state(late) == runs.Expired }, listenWait, 10*time.Millisecond)
	assert.Equal(t, runs.Done, state(slow), "the slow run started in time")
	assert.Equal(t, int32(1), started.Load(), "the expired run never started")

	fresh := run(`{"n":3}`)
	require.Eventually(t, func() bool { return state(fresh) == runs.Done }, listenWait, 10*time.Millisecond)
}

// The wait counts from the 202 answer. The time a slow disk took to record
// the run before that answer does not expire it.
func TestTTL_CountsFromAccepted(t *testing.T) {
	d := &dispatcher{ttl: time.Second}
	assert.False(t, d.expired(queued{at: acceptedFrom(context.Background())}))
	old := withAccepted(context.Background(), time.Now().Add(-2*time.Second))
	assert.True(t, d.expired(queued{at: acceptedFrom(old)}), "the wait in the webhook queue counts")

	store, err := runs.Open(filepath.Join(t.TempDir(), "runs.db"), time.Hour)
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })
	require.NoError(t, store.Queue("r", "hook", nil, ""))
	time.Sleep(20 * time.Millisecond) // the disk is slower than the ttl
	d = &dispatcher{ttl: 15 * time.Millisecond, opts: Options{runs: store}}
	assert.False(t, d.expired(queued{run: "r", at: time.Now()}))
}

func TestTTL_BadValue(t *testing.T) {
	_, err := newDispatcher(domain.ListenSpec{TTL: "soon"}, "x", Options{}, false)
	require.ErrorContains(t, err, `ttl "soon"`)
}
