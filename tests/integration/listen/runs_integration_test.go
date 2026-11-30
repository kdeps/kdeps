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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/input/listen"
)

// TestRunStatus_SurvivesARestart posts to a webhook, then asks for the run
// after kdeps stopped and started again: the state comes from disk.
func TestRunStatus_SurvivesARestart(t *testing.T) {
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	project := t.TempDir()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	base := "http://" + addr
	specs := []domain.ListenSpec{{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in"}}}
	var exec listen.ExecFunc = func(_ context.Context, _ string, ev listen.Event) (any, error) {
		return map[string]any{"echo": ev["n"]}, nil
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
	state := func(id string) map[string]any {
		resp, gErr := http.Get(base + listen.RunsPath + id) //nolint:noctx // test
		require.NoError(t, gErr)
		defer resp.Body.Close()
		var m map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&m)
		return m
	}

	stop := start()
	resp, err := http.Post(base+"/in", "application/json", strings.NewReader(`{"n":7}`)) //nolint:noctx // test
	require.NoError(t, err)
	var accepted map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&accepted))
	_ = resp.Body.Close()
	require.Eventually(t, func() bool {
		return state(accepted["run"])["state"] == "done"
	}, 5*time.Second, 20*time.Millisecond)
	stop()

	stop = start()
	defer stop()
	got := state(accepted["run"])
	assert.Equal(t, "done", got["state"])
	assert.Equal(t, map[string]any{"echo": float64(7)}, got["result"])
}
