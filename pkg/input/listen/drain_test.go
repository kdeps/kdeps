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
	}, 5*time.Second, 10*time.Millisecond)
	for i := range n {
		code, _ := post(t, "http://"+addr+"/in", "application/json", `{"n":`+strconv.Itoa(i)+`}`)
		require.Equal(t, http.StatusAccepted, code)
	}
	require.Eventually(t, func() bool { return g.started.Load() >= 1 }, 5*time.Second, 5*time.Millisecond)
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
	emit, err := newDispatcher(domain.ListenSpec{Key: "{{.event.k}}"}, "d", opts)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	require.NoError(t, emit(ctx, Event{"k": "a"}))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got) == 1
	}, 5*time.Second, 5*time.Millisecond)
	cancel()
}

func TestBoundWebhookAddr(t *testing.T) {
	t.Setenv(WebhookAddrsEnv, "")
	assert.Equal(t, ":16396", boundWebhookAddr(":16396"))
	t.Setenv(WebhookAddrsEnv, ":1=127.0.0.1:5,:16396=127.0.0.1:7")
	assert.Equal(t, "127.0.0.1:7", boundWebhookAddr(":16396"))
	assert.Equal(t, ":9", boundWebhookAddr(":9"))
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
	}, 5*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { return len(rec.snapshot()) == 1 }, 5*time.Second, 10*time.Millisecond)
}
