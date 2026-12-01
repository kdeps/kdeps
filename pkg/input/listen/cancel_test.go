// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/runs"
)

func TestCancel_RunningAndQueuedRuns(t *testing.T) {
	_, _, _, opts := setup(t)
	t.Setenv(apiAuthTokenEnv, "tok")
	var started atomic.Int32
	opts.Exec = func(ctx context.Context, _ string, ev Event) (any, error) {
		started.Add(1)
		if ev["slow"] != nil {
			<-ctx.Done() // runs until cancelled
			return nil, ctx.Err()
		}
		return "ok", nil
	}
	addr := freeAddr(t)
	hook := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in"}}
	base := startHooks(t, opts, hook)
	run := func(body string) string {
		resp, err := http.Post(base+"/in", "application/json", strings.NewReader(body)) //nolint:noctx // test
		require.NoError(t, err)
		defer resp.Body.Close()
		var m map[string]string
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&m))
		return m["run"]
	}
	cancel := func(id, auth string) int {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, base+RunsPath+id+"/cancel", nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		_ = resp.Body.Close()
		return resp.StatusCode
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
	queued := run(`{"n":2}`) // waits behind the slow run: no key, one queue
	require.Eventually(t, func() bool { return state(slow) == runs.Running }, 5*time.Second, 10*time.Millisecond)

	assert.Equal(t, http.StatusUnauthorized, cancel(slow, ""))
	assert.Equal(t, http.StatusOK, cancel(queued, "Bearer tok"), "a queued run is cancelled before it starts")
	assert.Equal(t, http.StatusOK, cancel(slow, "Bearer tok"), "a running run stops")
	require.Eventually(t, func() bool { return state(slow) == runs.Cancelled }, 5*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool { return state(queued) == runs.Cancelled }, 5*time.Second, 10*time.Millisecond)
	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, int32(1), started.Load(), "the cancelled queued run never started")
	assert.Equal(t, http.StatusConflict, cancel(slow, "Bearer tok"), "a finished run cannot be cancelled")
}
