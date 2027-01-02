// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package http

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"golang.org/x/time/rate"
)

func TestIPLimiterStore_CleanupLoop(t *testing.T) {
	store := &ipLimiterStore{
		limiters: make(map[string]*ipLimiter),
		rps:      10,
		burst:    5,
	}
	store.limiters["stale"] = &ipLimiter{
		lastSeen: time.Now().Add(-2 * limiterIdleExpiry),
	}

	done := make(chan struct{})
	go func() {
		store.cleanup(5 * time.Millisecond)
		close(done)
	}()

	// A busy Windows runner can need more than 20 ms for the first tick.
	assert.Eventually(t, func() bool {
		store.mu.Lock()
		defer store.mu.Unlock()
		_, exists := store.limiters["stale"]
		return !exists
	}, 5*time.Second, 5*time.Millisecond)
}

// TestIPLimiterStore_CleanupOnce_RemovesExpired verifies that cleanupOnce
// removes entries whose lastSeen is older than limiterIdleExpiry.
func TestIPLimiterStore_CleanupOnce_RemovesExpired(t *testing.T) {
	store := &ipLimiterStore{
		limiters: make(map[string]*ipLimiter),
		rps:      10,
		burst:    5,
	}

	// Add an entry that expired long ago
	store.limiters["10.0.0.1"] = &ipLimiter{
		limiter:  rate.NewLimiter(10, 5),
		lastSeen: time.Now().Add(-2 * limiterIdleExpiry),
	}

	// Add an entry that is still active
	store.limiters["10.0.0.2"] = &ipLimiter{
		limiter:  rate.NewLimiter(10, 5),
		lastSeen: time.Now(),
	}

	store.cleanupOnce()

	assert.Equal(t, 1, len(store.limiters))
	_, exists := store.limiters["10.0.0.1"]
	assert.False(t, exists, "expired entry should have been removed")
	_, exists = store.limiters["10.0.0.2"]
	assert.True(t, exists, "active entry should remain")
}

// TestIPLimiterStore_CleanupOnce_EmptyStore verifies cleanupOnce handles
// an empty store without panicking.
func TestIPLimiterStore_CleanupOnce_EmptyStore(t *testing.T) {
	store := &ipLimiterStore{
		limiters: make(map[string]*ipLimiter),
		rps:      10,
		burst:    5,
	}

	assert.NotPanics(t, func() {
		store.cleanupOnce()
	})
	assert.Equal(t, 0, len(store.limiters))
}

// TestIPLimiterStore_CleanupOnce_KeepsRecentEntries verifies cleanupOnce
// does not remove entries that are still within the idle expiry window.
func TestIPLimiterStore_CleanupOnce_KeepsRecentEntries(t *testing.T) {
	store := &ipLimiterStore{
		limiters: make(map[string]*ipLimiter),
		rps:      10,
		burst:    5,
	}

	// Add entries with varying recency
	store.limiters["recent"] = &ipLimiter{
		limiter:  rate.NewLimiter(10, 5),
		lastSeen: time.Now().Add(-limiterIdleExpiry / 2),
	}
	store.limiters["borderline"] = &ipLimiter{
		limiter:  rate.NewLimiter(10, 5),
		lastSeen: time.Now().Add(-limiterIdleExpiry + time.Minute),
	}

	store.cleanupOnce()

	assert.Equal(t, 2, len(store.limiters), "both entries should still be present")
	_, exists := store.limiters["recent"]
	assert.True(t, exists)
	_, exists = store.limiters["borderline"]
	assert.True(t, exists)
}
