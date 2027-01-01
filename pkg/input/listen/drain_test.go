// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// gatedExec holds each run until gate closes or the run context ends.
type gatedExec struct {
	gate      chan struct{}
	started   atomic.Int32
	finished  atomic.Int32
	cancelled atomic.Int32
}

func (g *gatedExec) exec(ctx context.Context, _ string, _ Event) (any, error) {
	g.started.Add(1)
	select {
	case <-g.gate:
		g.finished.Add(1)
		return "ok", nil
	case <-ctx.Done():
		g.cancelled.Add(1)
		return nil, ctx.Err()
	}
}

// drainRun starts a webhook listener, posts n events, stops ctx, and
// returns the channel Run reports on.
func drainRun(t *testing.T, g *gatedExec, drain time.Duration, key string, n int) <-chan error {
	t.Helper()
	addr := freeAddr(t)
	spec := domain.ListenSpec{ID: "hook", Key: key, Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in"}}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	opts := Options{Exec: g.exec, Out: &syncBuf{}, Drain: drain}
	go func() { done <- Run(ctx, []domain.ListenSpec{spec}, opts) }()
	require.Eventually(t, func() bool {
		resp, err := http.Get("http://" + addr + "/nothing-here")
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return true
	}, listenWait, 10*time.Millisecond)
	for i := range n {
		code, _ := post(t, "http://"+addr+"/in", "application/json", `{"n":`+strconv.Itoa(i)+`}`)
		require.Equal(t, http.StatusAccepted, code)
	}
	require.Eventually(t, func() bool { return g.started.Load() >= 1 }, listenWait, 5*time.Millisecond)
	cancel()
	return done
}

func TestRun_DrainFinishesQueuedEvents(t *testing.T) {
	for name, key := range map[string]string{"in order": "", "by key": "{{.event.n}}"} {
		t.Run(name, func(t *testing.T) {
			g := &gatedExec{gate: make(chan struct{})}
			done := drainRun(t, g, 10*time.Second, key, 3)
			select {
			case <-done:
				t.Fatal("Run returned before the queued events ran")
			case <-time.After(100 * time.Millisecond):
			}
			close(g.gate)
			select {
			case err := <-done:
				require.NoError(t, err)
			case <-time.After(10 * time.Second):
				t.Fatal("Run did not stop")
			}
			assert.Equal(t, int32(3), g.finished.Load(), "every event that got a 202 runs")
			assert.Zero(t, g.cancelled.Load())
		})
	}
}

func TestRun_DrainTimeoutCancelsRuns(t *testing.T) {
	g := &gatedExec{gate: make(chan struct{})}
	done := drainRun(t, g, 50*time.Millisecond, "", 2)
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not stop after the drain time")
	}
	assert.Zero(t, g.finished.Load())
	assert.Positive(t, g.cancelled.Load(), "the drain time cancels the runs that are left")
}

func TestDispatcher_RunQueueStopsOnCtxWithoutRun(t *testing.T) {
	var mu sync.Mutex
	var got []Event
	opts := Options{Out: &syncBuf{}, Exec: func(_ context.Context, _ string, ev Event) (any, error) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, ev)
		return nil, nil
	}}
	emit, err := newDispatcher(domain.ListenSpec{Key: "{{.event.k}}"}, "d", opts, false)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	require.NoError(t, emit(ctx, Event{"k": "a"}))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got) == 1
	}, listenWait, 5*time.Millisecond)
	cancel()
}

// A webhook source can read a queued event (it got a 202) after ctx ends and
// before its stop closes. The keyed queue must take it, not drop it.
func TestDispatcher_EnqueueAfterCancelKeepsEvent(t *testing.T) {
	var ran atomic.Int32
	opts := Options{Out: &syncBuf{}, Exec: func(context.Context, string, Event) (any, error) {
		ran.Add(1)
		return nil, nil
	}}
	opts.runCtx = context.WithoutCancel(t.Context()) // as Run sets them
	opts.sourcesDone = make(chan struct{})
	emit, err := newDispatcher(domain.ListenSpec{Key: "{{.event.k}}"}, "d", opts, false)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for i := range 20 {
		require.NoError(t, emit(ctx, Event{"k": strconv.Itoa(i % 2)}))
	}
	close(opts.sourcesDone)
	require.Eventually(t, func() bool { return ran.Load() == 20 }, listenWait, 5*time.Millisecond)
}

func TestBoundWebhookAddr(t *testing.T) {
	t.Setenv(WebhookAddrsEnv, "")
	t.Setenv(BindHostEnv, "")
	assert.Equal(t, ":16396", boundWebhookAddr(":16396"))
	t.Setenv(WebhookAddrsEnv, ":1=127.0.0.1:5,:16396=127.0.0.1:7")
	assert.Equal(t, "127.0.0.1:7", boundWebhookAddr(":16396"))
	assert.Equal(t, ":9", boundWebhookAddr(":9"))

	// The server is for this computer only, so the webhook is too.
	t.Setenv(BindHostEnv, "127.0.0.1")
	assert.Equal(t, "127.0.0.1:9", boundWebhookAddr(":9"))
	assert.Equal(t, "127.0.0.1:7", boundWebhookAddr(":16396"), "the map of the front wins")
	assert.Equal(t, "0.0.0.0:9", boundWebhookAddr("0.0.0.0:9"), "the workflow names a host")
}

func TestWakeAddrs(t *testing.T) {
	addrs, err := WakeAddrs([]domain.ListenSpec{
		{Webhook: &domain.ListenWebhookSpec{Path: "/a"}},
		{Webhook: &domain.ListenWebhookSpec{Path: "/b"}},
		{Webhook: &domain.ListenWebhookSpec{Addr: "127.0.0.1:9", Path: "/c"}},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{DefaultWebhookAddr, "127.0.0.1:9"}, addrs)

	_, err = WakeAddrs([]domain.ListenSpec{{ID: "tg", Poll: &domain.ListenPollSpec{Tool: "x"}}})
	require.ErrorContains(t, err, "listener tg cannot wake kdeps from zero")

	sched := domain.ListenSpec{ID: "weekly", Schedule: &domain.ListenScheduleSpec{Every: "1h"}}
	addrs, err = WakeAddrs([]domain.ListenSpec{sched})
	require.NoError(t, err, "a schedule wakes kdeps by its timer")
	assert.Empty(t, addrs)
	ticks, err := WakeSchedules([]domain.ListenSpec{{Webhook: &domain.ListenWebhookSpec{Path: "/a"}}, sched}, "shop")
	require.NoError(t, err)
	require.Len(t, ticks, 1)
	assert.Equal(t, "weekly", ticks[0].ID)
	assert.Equal(t, "1h", ticks[0].Spec.Every)
}

func TestTickWebhook(t *testing.T) {
	sched := domain.ListenSpec{Schedule: &domain.ListenScheduleSpec{Every: "1h"}}
	t.Setenv(ScheduleAddrsEnv, "")
	assert.Equal(t, sched, tickWebhook(sched, "weekly"), "no front: the listener keeps its own timer")
	t.Setenv(ScheduleAddrsEnv, "other=127.0.0.1:1,weekly=127.0.0.1:7")
	got := tickWebhook(sched, "weekly")
	assert.Nil(t, got.Schedule)
	assert.Equal(t, &domain.ListenWebhookSpec{Addr: "127.0.0.1:7", Path: TickPath}, got.Webhook)
	file := domain.ListenSpec{File: &domain.ListenFileSpec{Path: "x"}}
	assert.Equal(t, file, tickWebhook(file, "weekly"))
}

func TestFrontTicks_ReachTheWorkerWebhook(t *testing.T) {
	addr := freeAddr(t)
	t.Setenv(ScheduleAddrsEnv, "weekly="+addr)
	_, rec, _, opts := setup(t)
	specs := []domain.ListenSpec{{ID: "weekly", Schedule: &domain.ListenScheduleSpec{Cron: "0 9 * * 1"}}}
	posted := false
	require.NoError(t, runFor(t, specs, opts, func() bool {
		if !posted { // one tick, once the worker webhook answers
			resp, err := http.Post("http://"+addr+TickPath, "application/json", //nolint:noctx // test
				strings.NewReader(`{"time":"2026-11-30T09:00:00Z","task":"scan"}`))
			if err != nil {
				return false
			}
			_ = resp.Body.Close()
			posted = true
		}
		return rec.count() == 1
	}))
	assert.Equal(t, "scan", rec.snapshot()[0]["task"])
}

func TestWebhook_BindsMappedAddr(t *testing.T) {
	to := freeAddr(t)
	t.Setenv(WebhookAddrsEnv, ":16396="+to)
	_, rec, out, opts := setup(t)
	_ = out
	spec := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Path: "/in"}}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() { _ = Run(ctx, []domain.ListenSpec{spec}, opts) }()
	require.Eventually(t, func() bool {
		resp, err := http.Post("http://"+to+"/in", "application/json", strings.NewReader(`{"a":1}`))
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
		return resp.StatusCode == http.StatusAccepted
	}, listenWait, 10*time.Millisecond)
	require.Eventually(t, func() bool { return len(rec.snapshot()) == 1 }, listenWait, 10*time.Millisecond)
}
