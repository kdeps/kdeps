// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestSessionConfig_TTLDuration(t *testing.T) {
	var none *domain.SessionConfig
	got, err := none.TTLDuration()
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultSessionTTL, got)
	require.NoError(t, none.Check())

	for text, want := range map[string]time.Duration{
		"":      30 * time.Minute,
		"30s":   30 * time.Second,
		"24h":   24 * time.Hour,
		"7d":    7 * 24 * time.Hour,
		"1d12h": 36 * time.Hour,
		"0":     0,
	} {
		got, err = (&domain.SessionConfig{TTL: text}).TTLDuration()
		require.NoError(t, err, text)
		assert.Equal(t, want, got, text)
	}
	for _, text := range []string{"7 days", "d", "-1d", "-5m", "week", "1dx", "30"} {
		_, err = (&domain.SessionConfig{TTL: text}).TTLDuration()
		require.ErrorContains(t, err, "session.ttl", text)
	}
}

func TestSessionConfig_CheckCleanupInterval(t *testing.T) {
	require.NoError(t, (&domain.SessionConfig{CleanupInterval: "1d"}).Check())
	require.ErrorContains(t, (&domain.SessionConfig{CleanupInterval: "0s"}).Check(), "session.cleanupInterval")
	require.ErrorContains(t, (&domain.SessionConfig{CleanupInterval: "often"}).Check(), "session.cleanupInterval")
}
