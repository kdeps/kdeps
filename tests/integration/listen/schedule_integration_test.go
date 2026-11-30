// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen_test

import (
	"context"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/input/listen"
)

// TestSchedule_RealClockStartsRunsInOrder runs a schedule on the real clock:
// every: 1s starts one run per tick, and the ticks run one after the other.
func TestSchedule_RealClockStartsRunsInOrder(t *testing.T) {
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	var (
		mu    sync.Mutex
		ticks []string
		busy  bool
		both  bool
	)
	var exec listen.ExecFunc = func(_ context.Context, id string, ev listen.Event) (any, error) {
		mu.Lock()
		both = both || busy
		busy = true
		ticks = append(ticks, ev["time"].(string))
		mu.Unlock()
		assert.Equal(t, "tick", id)
		time.Sleep(50 * time.Millisecond)
		mu.Lock()
		busy = false
		mu.Unlock()
		return "ok", nil
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- listen.Run(ctx, []domain.ListenSpec{{ID: "tick", Schedule: &domain.ListenScheduleSpec{Every: "1s"}}},
			listen.Options{ProjectDir: t.TempDir(), Exec: exec, Out: io.Discard})
	}()
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(ticks) >= 2
	}, 10*time.Second, 50*time.Millisecond)
	cancel()
	require.NoError(t, <-done)

	mu.Lock()
	defer mu.Unlock()
	assert.False(t, both, "two ticks never run at once")
	first, err := time.Parse(time.RFC3339, ticks[0])
	require.NoError(t, err)
	second, err := time.Parse(time.RFC3339, ticks[1])
	require.NoError(t, err)
	assert.Equal(t, time.Second, second.Sub(first))
}
