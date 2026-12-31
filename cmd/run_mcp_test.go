// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/infra/http"
)

func TestReserveStdoutForMCP(t *testing.T) {
	orig := os.Stdout
	restore := reserveStdout()
	assert.Equal(t, os.Stderr, os.Stdout, "other output goes to stderr")
	assert.Equal(t, orig, reservedOut, "MCP keeps the real stdout")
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
	err := runMCPStdio(&domain.Workflow{}, false)
	require.ErrorIs(t, err, errNoMCPTool)
	f := newRunCmd().Flags().Lookup("mcp")
	require.NotNil(t, f, "kdeps run has --mcp")
	assert.Equal(t, "false", f.DefValue)
}

func TestReadyExecutor(t *testing.T) {
	waiting := &readyExecutor{done: make(chan struct{})}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := waiting.Execute(&domain.Workflow{}, &http.RequestContext{Caller: ctx})
	require.ErrorIs(t, err, domain.ErrCallerGone, "a cancelled call does not wait for the workflow")

	failed := &readyExecutor{done: make(chan struct{}), err: errors.New("no python3")}
	close(failed.done)
	_, err = failed.Execute(&domain.Workflow{}, &http.RequestContext{Caller: t.Context()})
	require.EqualError(t, err, "the agent did not start: no python3")
}

func TestRunFlags_StdioNeedsNoToken(t *testing.T) {
	assert.True(t, (&RunFlags{MCP: true}).stdio())
	assert.True(t, (&RunFlags{A2A: true}).stdio())
	assert.False(t, (&RunFlags{}).stdio())

	t.Setenv("HOME", t.TempDir())
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(t.TempDir(), "config.yaml"))
	t.Setenv("DEEPSEEK_API_KEY", "")
	wf := &domain.Workflow{
		Settings:  domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}},
		Resources: []*domain.Resource{{ActionID: "c", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}}},
	}
	missing := func(opensPort bool) string {
		return stderrOf(t, func() { require.NoError(t, ensureWorkflowRuntimeConfig(false, opensPort, wf)) })
	}
	assert.Contains(t, missing(true), "KDEPS_API_AUTH_TOKEN")
	assert.Contains(t, missing(false), "DEEPSEEK_API_KEY")
	assert.NotContains(t, missing(false), "KDEPS_API_AUTH_TOKEN")
}

func TestEnterProject(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(t.TempDir())
	path, err := enterProject(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "workflow.yaml"), path)
	wd, err := os.Getwd()
	require.NoError(t, err)
	assert.Equal(t, dir, wd)
	_, err = enterProject(filepath.Join(dir, "none", "workflow.yaml"))
	require.Error(t, err)
}
