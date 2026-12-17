// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package http_test

import (
	"errors"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	httppkg "github.com/kdeps/kdeps/v3/pkg/infra/http"
)

// TestServerHandler_ServesWithoutListener verifies Handler wires routes and
// serves requests in-process, with no port bound.
func TestServerHandler_ServesWithoutListener(t *testing.T) {
	workflow := &domain.Workflow{}
	workflow.Metadata.Name = "handler-test"
	workflow.Metadata.Version = "1.0.0"

	server := makeTestServer(t, workflow)
	handler, err := server.Handler(false)
	require.NoError(t, err)
	require.NotNil(t, handler)

	req := httptest.NewRequest(stdhttp.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, stdhttp.StatusOK, rec.Code)
}

// TestServerHandler_RequiresAuthToken verifies Handler applies the same
// security middleware as Start: an apiServer without a token fails to wire.
func TestServerHandler_RequiresAuthToken(t *testing.T) {
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")

	workflow := &domain.Workflow{}
	workflow.Metadata.Name = "handler-auth"
	workflow.Settings.APIServer = &domain.APIServerConfig{}

	server := makeTestServer(t, workflow)
	_, err := server.Handler(false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "KDEPS_API_AUTH_TOKEN")
}

// ShowErrorDetails puts a failed run's cause in the response without --dev.
func TestServerHandler_ShowErrorDetails(t *testing.T) {
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Setenv("DEBUG", "")
	serve := func(details bool) string {
		workflow := &domain.Workflow{}
		workflow.Metadata.Name = "details"
		workflow.Settings.APIServer = &domain.APIServerConfig{
			Routes: []domain.Route{{Path: "/api/x", Methods: []string{"POST"}}},
		}
		server, err := httppkg.NewServer(workflow, &MockWorkflowExecutor{
			executeFunc: func(*domain.Workflow, interface{}) (interface{}, error) {
				return nil, errors.New("step decide failed: no key")
			},
		}, slog.Default())
		require.NoError(t, err)
		if details {
			server.ShowErrorDetails()
		}
		handler, err := server.Handler(false)
		require.NoError(t, err)
		req := httptest.NewRequest(stdhttp.MethodPost, "/api/x", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer tok")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Body.String()
	}
	assert.NotContains(t, serve(false), "no key")
	assert.Contains(t, serve(true), "step decide failed: no key")
}
