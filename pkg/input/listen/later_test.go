// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/runs"
)

// laterHooks starts a webhook listener with spec and records the events it runs.
func laterHooks(t *testing.T, spec domain.ListenSpec) (func(string) string, func(string) runs.Record, func() []any) {
	t.Helper()
	_, _, _, opts := setup(t)
	var (
		mu   sync.Mutex
		seen []any
	)
	opts.Exec = func(_ context.Context, _ string, ev Event) (any, error) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, ev["n"])
		return ev["n"], nil
	}
	spec.ID = "hook"
	spec.Webhook = &domain.ListenWebhookSpec{Addr: freeAddr(t), Path: "/in"}
	base := startHooks(t, opts, spec)
	post := func(body string) string {
		resp, err := http.Post(base+"/in", "application/json", strings.NewReader(body)) //nolint:noctx // test
		require.NoError(t, err)
		defer resp.Body.Close()
		var m map[string]string
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&m))
		return m["run"]
	}
	record := func(id string) runs.Record {
		resp, err := http.Get(base + RunsPath + id) //nolint:noctx // test
		require.NoError(t, err)
		defer resp.Body.Close()
		var rec runs.Record
		_ = json.NewDecoder(resp.Body).Decode(&rec)
		return rec
	}
	got := func() []any {
		mu.Lock()
		defer mu.Unlock()
		return append([]any(nil), seen...)
	}
	return post, record, got
}

func TestLater_DelayHoldsEachEvent(t *testing.T) {
	// Long enough that a busy runner still reads the state within the delay:
	// with 600 ms, Windows runners were sometimes too late.
	const delay = 3 * time.Second
	post, record, got := laterHooks(t, domain.ListenSpec{Delay: delay.String()})
	start := time.Now()
	a := post(`{"n":1}`)
	b := post(`{"n":2}`)
	time.Sleep(200 * time.Millisecond)
	assert.Equal(t, runs.Queued, record(a).State, "held: still queued")
	require.Eventually(t, func() bool {
		return record(a).State == runs.Done && record(b).State == runs.Done
	}, 10*time.Second, 20*time.Millisecond)
	assert.GreaterOrEqual(t, time.Since(start), delay)
	assert.Equal(t, []any{1.0, 2.0}, got(), "both run, in order")
}

func TestLater_DelayRunsInArrivalOrder(t *testing.T) {
	var mu sync.Mutex
	var seen []any
	l := &later{
		delay: time.Hour,
		emit: func(_ context.Context, ev Event) error {
			mu.Lock()
			seen = append(seen, ev["n"])
			mu.Unlock()
			return nil
		},
		pending: map[string]*pendingEvent{},
	}
	ctx := context.Background()
	require.NoError(t, l.schedule(ctx, Event{"n": 1}))
	require.NoError(t, l.schedule(ctx, Event{"n": 2}))
	items := stopWaiting(t, l)
	l.markDue(items[1])
	assert.Empty(t, seen, "a later arrival waits for the earlier one")
	l.markDue(items[0])
	assert.Equal(t, []any{1, 2}, seen)
}

func TestLater_DelaySkipsACanceledHead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var seen []any
	l := &later{
		delay: time.Hour,
		emit: func(_ context.Context, ev Event) error {
			seen = append(seen, ev["n"])
			return nil
		},
		pending: map[string]*pendingEvent{},
	}
	require.NoError(t, l.schedule(ctx, Event{"n": 1}))
	require.NoError(t, l.schedule(context.Background(), Event{"n": 2}))
	items := stopWaiting(t, l)
	l.markDue(items[0])
	l.markDue(items[1])
	assert.Equal(t, []any{2}, seen)
}

func stopWaiting(t *testing.T, l *later) []*heldEvent {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	items := append([]*heldEvent(nil), l.waiting...)
	for _, item := range items {
		require.True(t, item.timer.Stop())
	}
	return items
}

func TestLater_DebounceRunsTheLastEventPerKey(t *testing.T) {
	// The four posts must all arrive inside the window, also on a slow runner.
	post, record, got := laterHooks(t, domain.ListenSpec{Key: "{{.event.k}}", Debounce: "4s"})
	a1 := post(`{"k":"a","n":1}`)
	b1 := post(`{"k":"b","n":10}`)
	a2 := post(`{"k":"a","n":2}`)
	a3 := post(`{"k":"a","n":3}`)
	require.Eventually(t, func() bool { return record(a3).State == runs.Done }, 10*time.Second, 20*time.Millisecond)
	require.Eventually(t, func() bool { return record(b1).State == runs.Done }, 10*time.Second, 20*time.Millisecond)
	for id, by := range map[string]string{a1: a2, a2: a3} {
		rec := record(id)
		assert.Equal(t, runs.Cancelled, rec.State)
		assert.Equal(t, "replaced by run "+by, rec.Error)
	}
	assert.ElementsMatch(t, []any{3.0, 10.0}, got(), "one run per key: the last event")
}

func TestLater_BadValues(t *testing.T) {
	_, err := newDispatcher(domain.ListenSpec{Delay: "-1s"}, "x", Options{}, false)
	require.ErrorContains(t, err, `delay "-1s"`)
	_, err = newDispatcher(domain.ListenSpec{Debounce: "soon"}, "x", Options{}, false)
	require.ErrorContains(t, err, `debounce "soon"`)
}
