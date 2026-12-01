// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package executor

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestNextRetryDelay(t *testing.T) {
	fixed := &domain.OnErrorConfig{}
	assert.Equal(t, time.Second, nextRetryDelay(time.Second, fixed), "no backoff: the same delay")
	grow := &domain.OnErrorConfig{Backoff: 2}
	d := time.Second
	var got []time.Duration
	for range 4 {
		d = nextRetryDelay(d, grow)
		got = append(got, d)
	}
	assert.Equal(t, []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}, got)
	capped := &domain.OnErrorConfig{Backoff: 3, MaxDelay: "5s"}
	assert.Equal(t, 3*time.Second, nextRetryDelay(time.Second, capped))
	assert.Equal(t, 5*time.Second, nextRetryDelay(3*time.Second, capped), "maxDelay caps the growth")
}

func TestJitterDelay(t *testing.T) {
	assert.Equal(t, time.Second, jitterDelay(time.Second, false))
	for range 100 {
		j := jitterDelay(time.Second, true)
		assert.GreaterOrEqual(t, j, 500*time.Millisecond)
		assert.LessOrEqual(t, j, time.Second)
	}
	assert.Equal(t, time.Duration(1), jitterDelay(1, true))
}

func TestWaitRetry_RunEnds(t *testing.T) {
	assert.True(t, waitRetry(&ExecutionContext{Ctx: t.Context()}, time.Millisecond))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	start := time.Now()
	assert.False(t, waitRetry(&ExecutionContext{Ctx: ctx}, time.Hour), "a cancelled run does not sit out the wait")
	assert.Less(t, time.Since(start), time.Second)
	assert.True(t, waitRetry(nil, time.Millisecond))
}
