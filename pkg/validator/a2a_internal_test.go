// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package validator

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestValidateAPIA2A(t *testing.T) {
	post := []domain.Route{{Path: "/run", Methods: []string{"POST"}}}
	require.NoError(t, validateAPIA2A(&domain.APIServerConfig{A2A: &domain.A2AServerConfig{}, Routes: post}))
	require.ErrorContains(t, validateAPIA2A(&domain.APIServerConfig{
		A2A: &domain.A2AServerConfig{Path: "a2a"}, Routes: post}), "must start with /")
	require.ErrorContains(t, validateAPIA2A(&domain.APIServerConfig{
		A2A: &domain.A2AServerConfig{Path: "/run"}, Routes: post}), "is also a route")
	require.ErrorContains(t, validateAPIA2A(&domain.APIServerConfig{
		A2A: &domain.A2AServerConfig{
			Path: "/mcp",
		},
		MCP:    &domain.MCPServerConfig{},
		Routes: post,
	}), "is also the MCP path")
	require.ErrorContains(t, validateAPIA2A(&domain.APIServerConfig{
		A2A:    &domain.A2AServerConfig{},
		Routes: []domain.Route{{Path: "/x", Methods: []string{"GET"}}},
	}), "no route takes POST")
}
