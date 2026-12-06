package http

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestLimitConfig_DefaultRateLimitWhenUnset(t *testing.T) {
	cfg := apiServerLimitConfig(&domain.APIServerConfig{})
	assert.True(t, hasRateLimitConfigured(cfg))
	assert.Equal(t, defaultRequestsPerMinute, cfg.rateLimit.RequestsPerMinute)
	assert.Equal(t, defaultRateLimitBurst, rateLimitBurst(cfg.rateLimit))

	web := webServerLimitConfig(&domain.WebServerConfig{})
	assert.True(t, hasRateLimitConfigured(web))
}

func TestLimitConfig_ZeroTurnsRateLimitOff(t *testing.T) {
	cfg := apiServerLimitConfig(&domain.APIServerConfig{RateLimit: &domain.RateLimitConfig{}})
	assert.False(t, hasRateLimitConfigured(cfg))
}

func TestLimitConfig_ExplicitRateLimitKept(t *testing.T) {
	cfg := apiServerLimitConfig(&domain.APIServerConfig{
		RateLimit: &domain.RateLimitConfig{RequestsPerMinute: 60, Burst: 10},
	})
	assert.Equal(t, 60, cfg.rateLimit.RequestsPerMinute)
	assert.Equal(t, 10, rateLimitBurst(cfg.rateLimit))
}
