// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/input/listen"
)

// TestBatch_StateSurvivesARestart fans out three items, then reads the
// batch after kdeps stopped and started again.
func TestBatch_StateSurvivesARestart(t *testing.T) {
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	project := t.TempDir()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	base := "http://" + addr
	specs := []domain.ListenSpec{
		{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in", Items: "jobs"}},
	}
	var runs atomic.Int32
	var exec listen.ExecFunc = func(_ context.Context, _ string, ev listen.Event) (any, error) {
		runs.Add(1)
		return ev, nil
	}
	start := func() func() {
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() {
			done <- listen.Run(ctx, specs, listen.Options{ProjectDir: project, Exec: exec, Out: io.Discard})
		}()
		require.Eventually(t, func() bool {
			c, dErr := net.Dial("tcp", addr)
			if dErr == nil {
				_ = c.Close()
			}
			return dErr == nil
		}, 5*time.Second, 20*time.Millisecond)
		return func() { cancel(); require.NoError(t, <-done) }
	}
	batch := func(id string) map[string]any {
		resp, gErr := http.Get(base + listen.BatchesPath + id) //nolint:noctx // test
		require.NoError(t, gErr)
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		return m
	}

	stop := start()
	resp, err := http.Post(base+"/in", "application/json", //nolint:noctx // test
		strings.NewReader(`{"jobs":[{"id":1},{"id":2},{"id":3}]}`))
	require.NoError(t, err)
	var accepted map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&accepted))
	_ = resp.Body.Close()
	id := accepted["batch"].(string)
	require.Eventually(t, func() bool { return batch(id)["finished"] == true }, 5*time.Second, 20*time.Millisecond)
	stop()

	stop = start()
	defer stop()
	got := batch(id)
	assert.Equal(t, true, got["finished"])
	assert.Equal(t, map[string]any{"done": float64(3)}, got["counts"])
	assert.Equal(t, int32(3), runs.Load())
}
