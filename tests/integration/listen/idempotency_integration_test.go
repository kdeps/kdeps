// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/input/listen"
)

// TestIdempotency_KeySurvivesARestart runs a file listener two times. Before
// the second run, a sender appends an event again; the key saved by the
// first run stops it.
func TestIdempotency_KeySurvivesARestart(t *testing.T) {
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	project := t.TempDir()
	path := filepath.Join(project, "in.ndjson")
	var runs atomic.Int32
	var exec listen.ExecFunc = func(_ context.Context, _ string, _ listen.Event) (any, error) {
		runs.Add(1)
		return "ok", nil
	}
	specs := []domain.ListenSpec{{
		ID:          "in",
		Idempotency: &domain.IdempotencyConfig{Key: "{{.event.id}}"},
		File:        &domain.ListenFileSpec{Path: path, Framing: domain.ListenFramingJSON},
	}}
	run := func(want int32) {
		t.Helper()
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() {
			done <- listen.Run(ctx, specs, listen.Options{ProjectDir: project, Exec: exec, Out: io.Discard})
		}()
		require.Eventually(t, func() bool { return runs.Load() >= want }, 5*time.Second, 20*time.Millisecond)
		time.Sleep(300 * time.Millisecond) // a repeated event would run in this time
		cancel()
		require.NoError(t, <-done)
	}

	require.NoError(t, os.WriteFile(path, []byte(`{"id":"a"}`+"\n"+`{"id":"b"}`+"\n"), 0o600))
	run(2)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString(`{"id":"a"}` + "\n" + `{"id":"c"}` + "\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	run(3)
	assert.Equal(t, int32(3), runs.Load(), "a, b and c ran once each; a did not run again after the restart")
}
