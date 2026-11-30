// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestReserveStdoutForMCP(t *testing.T) {
	orig := os.Stdout
	restore := reserveStdoutForMCP()
	assert.Equal(t, os.Stderr, os.Stdout, "other output goes to stderr")
	assert.Equal(t, orig, mcpOut, "MCP keeps the real stdout")
	restore()
	assert.Equal(t, orig, os.Stdout)
}

func TestHasPostRoute(t *testing.T) {
	wf := func(routes ...domain.Route) *domain.Workflow {
		return &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{Routes: routes}}}
	}
	assert.True(t, hasPostRoute(wf(domain.Route{Path: "/a", Methods: []string{"GET", "post"}})))
	assert.False(t, hasPostRoute(wf(domain.Route{Path: "/a", Methods: []string{"GET"}})))
	assert.False(t, hasPostRoute(&domain.Workflow{}))
}

func TestRunMCPStdio_NoPostRoute(t *testing.T) {
	err := runMCPStdio(newRunCmd(), &domain.Workflow{}, false)
	require.ErrorIs(t, err, errNoMCPTool)
	f := newRunCmd().Flags().Lookup("mcp")
	require.NotNil(t, f, "kdeps run has --mcp")
	assert.Equal(t, "false", f.DefValue)
}
