// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/events"
)

// sseEvents reads a text/event-stream until it ends and returns the
// (event, data) pairs.
func sseEvents(t *testing.T, url string) [][2]string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
	var out [][2]string
	name := ""
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			out = append(out, [2]string{name, strings.TrimPrefix(line, "data: ")})
		}
	}
	return out
}

func TestStreamRun_StepsThenState(t *testing.T) {
	_, _, _, opts := setup(t)
	release := make(chan struct{})
	opts.Exec = func(ctx context.Context, _ string, _ Event) (any, error) {
		em := events.RunEmitter(ctx)
		require.NotNil(t, em, "the dispatcher gives the run its feed")
		em.Emit(events.ResourceStarted("wf", "fetch", "httpClient"))
		<-release
		em.Emit(events.ResourceCompleted("wf", "fetch", "httpClient"))
		return map[string]any{"ok": true}, nil
	}
	addr := freeAddr(t)
	hook := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in"}}
	base := startHooks(t, opts, hook)
	resp, err := http.Post(base+"/in", "application/json", strings.NewReader(`{}`)) //nolint:noctx // test
	require.NoError(t, err)
	var accepted map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&accepted))
	_ = resp.Body.Close()

	go func() {
		time.Sleep(200 * time.Millisecond) // the stream is open and has the first step
		close(release)
	}()
	got := sseEvents(t, base+RunsPath+accepted["run"])
	require.Len(t, got, 3, "two steps, then the state: %v", got)
	assert.Equal(t, "step", got[0][0])
	assert.Contains(t, got[0][1], `"event":"resource.started"`)
	assert.Contains(t, got[1][1], `"event":"resource.completed"`)
	assert.Equal(t, "state", got[2][0])
	assert.Contains(t, got[2][1], `"state":"done"`)

	// A finished run streams its state at once.
	again := sseEvents(t, base+RunsPath+accepted["run"])
	require.Len(t, again, 1)
	assert.Equal(t, "state", again[0][0])

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, base+RunsPath+"nope", nil)
	req.Header.Set("Accept", "text/event-stream")
	r404, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	_ = r404.Body.Close()
	assert.Equal(t, http.StatusNotFound, r404.StatusCode)
}

func TestFeed_SlowSubscriberDoesNotBlock(t *testing.T) {
	f := newFeed()
	_, ch, unsubscribe := f.subscribe()
	defer unsubscribe()
	for range feedHistory + 10 {
		f.Emit(events.ResourceStarted("wf", "a", "exec"))
	}
	assert.Len(t, ch, feedHistory, "the channel is full; the rest were dropped, not blocked")
	assert.Len(t, f.hist, feedHistory)
	var b *feeds
	assert.Nil(t, b.get("x"), "a nil feed set has no feeds")
}
