// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/idempotency"
)

func TestIdempotency_RepeatedEventRunsOnce(t *testing.T) {
	dir, rec, out, opts := setup(t)
	path := filepath.Join(dir, "inbox.ndjson")
	lines := `{"id":"a","n":1}` + "\n" + `{"id":"a","n":2}` + "\n" + `{"id":"b","n":3}` + "\n" + `{"n":4}` + "\n"
	require.NoError(t, os.WriteFile(path, []byte(lines), 0o600))
	specs := []domain.ListenSpec{{
		ID:          "inbox",
		Idempotency: &domain.IdempotencyConfig{Key: "{{.event.id}}"},
		File:        &domain.ListenFileSpec{Path: path, Framing: domain.ListenFramingJSON},
	}}
	require.NoError(t, runFor(t, specs, opts, func() bool {
		return strings.Count(out.String(), "[listen inbox]") == 4
	}))
	snap := rec.snapshot()
	require.Len(t, snap, 3, "the second event with id a does not run")
	assert.InDelta(t, 1.0, snap[0]["n"], 0)
	assert.InDelta(t, 3.0, snap[1]["n"], 0)
	assert.InDelta(t, 4.0, snap[2]["n"], 0, "an event with no key runs as usual")
}

func TestIdempotentExec_StatesAndFailure(t *testing.T) {
	store, err := idempotency.Open(filepath.Join(t.TempDir(), "l.db"), time.Hour)
	require.NoError(t, err)
	defer store.Close()
	var runs atomic.Int32
	fail := true
	release := make(chan struct{})
	exec := func(_ context.Context, _ string, ev Event) (any, error) {
		runs.Add(1)
		if ev["wait"] != nil {
			<-release
		}
		if fail {
			return nil, errors.New("down")
		}
		return map[string]any{"ok": ev["id"]}, nil
	}
	run, err := idempotentExec(store, "l", &domain.IdempotencyConfig{Key: "{{.event.id}}", TTL: "1h"}, exec)
	require.NoError(t, err)

	_, err = run(t.Context(), "l", Event{"id": "x"})
	require.Error(t, err)
	fail = false
	res, err := run(t.Context(), "l", Event{"id": "x"})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"ok": "x"}, res, "a failed run freed the key")
	res, _ = run(t.Context(), "l", Event{"id": "x"})
	assert.Equal(t, map[string]any{"ok": "x"}, res, "the repeated key returns the stored result")
	assert.Equal(t, int32(2), runs.Load())

	done := make(chan struct{})
	go func() {
		_, _ = run(t.Context(), "l", Event{"id": "y", "wait": true})
		close(done)
	}()
	require.Eventually(t, func() bool { return runs.Load() == 3 }, time.Second, 5*time.Millisecond)
	res, _ = run(t.Context(), "l", Event{"id": "y"})
	assert.Equal(t, map[string]any{"duplicate": "in progress"}, res)
	close(release)
	<-done

	_, err = idempotentExec(store, "l", &domain.IdempotencyConfig{Key: "{{"}, exec)
	require.Error(t, err)
	_, err = idempotentExec(store, "l", &domain.IdempotencyConfig{Key: "k", TTL: "soon"}, exec)
	require.ErrorContains(t, err, "idempotency.ttl")
}

func TestMergeIdempotency(t *testing.T) {
	asset := &domain.IdempotencyConfig{Key: "{{.event.id}}", TTL: "1h"}
	assert.Equal(t, asset, mergeIdempotency(asset, nil))
	wf := &domain.IdempotencyConfig{TTL: "5m"}
	assert.Equal(t, wf, mergeIdempotency(nil, wf))
	got := mergeIdempotency(asset, wf)
	assert.Equal(t, "{{.event.id}}", got.Key, "the asset key stays")
	assert.Equal(t, "5m", got.TTL, "the workflow ttl wins")
	assert.Equal(t, "1h", asset.TTL, "the asset is not changed")
}

func TestListenerAssets_HaveAnIdempotencyKey(t *testing.T) {
	for _, name := range []string{"slack_events", "discord_gateway", "telegram_updates", "whatsapp_webhook"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "assets", "listeners", name+".yaml"))
		require.NoError(t, err)
		spec, err := parseListener(data, name)
		require.NoError(t, err)
		require.NotNil(t, spec.Idempotency, name)
		_, err = parse(name, spec.Idempotency.Key)
		require.NoError(t, err, name)
	}
}
