// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// A busy agent answers its health check: a 503 there makes Kubernetes restart
// the agent in the middle of its work.
func TestLimits_HealthCheckIsExempt(t *testing.T) {
	t.Setenv(apiAuthTokenEnvVar, "tok")
	s := &Server{Router: NewRouter(), Workflow: &domain.Workflow{Settings: domain.WorkflowSettings{
		APIServer: &domain.APIServerConfig{
			MaxConcurrent: 1,
			RateLimit:     &domain.RateLimitConfig{RequestsPerMinute: 1, Burst: 1},
		},
	}}}
	require.NoError(t, s.applySecurityMiddleware())
	ask := func(method, path string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set("Authorization", "Bearer tok")
		s.Router.ServeHTTP(rec, req)
		return rec.Code
	}
	inside := 0
	s.Router.GET("/health", s.HandleHealth)
	s.Router.GET("/work", func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		inside = ask(stdhttp.MethodGet, "/health") // the one place is taken
		writeStatusOK(w)
	})
	assert.Equal(t, stdhttp.StatusOK, ask(stdhttp.MethodGet, "/work"))
	assert.Equal(t, stdhttp.StatusOK, inside)
	assert.Equal(t, stdhttp.StatusTooManyRequests, ask(stdhttp.MethodGet, "/work"))
	for range 3 {
		assert.Equal(t, stdhttp.StatusOK, ask(stdhttp.MethodGet, "/health"))
	}
	assert.Equal(t, stdhttp.StatusTooManyRequests, ask(stdhttp.MethodPost, "/health"), "only GET and HEAD")
}
