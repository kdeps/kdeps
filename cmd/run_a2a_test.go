// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestRunA2AStdio_NoPostRoute(t *testing.T) {
	err := runA2AStdio(newRunCmd(), &domain.Workflow{}, false)
	require.ErrorIs(t, err, errNoA2ASkill)
	f := newRunCmd().Flags().Lookup("a2a")
	require.NotNil(t, f, "kdeps run has --a2a")
	assert.Equal(t, "false", f.DefValue)
}

func TestRunMCPAndA2AExclusive(t *testing.T) {
	c := newRunCmd()
	c.SetOut(&bytes.Buffer{})
	c.SetErr(&bytes.Buffer{})
	c.SetArgs([]string{"--mcp", "--a2a", "workflow.yaml"})
	err := c.Execute()
	require.ErrorContains(t, err, "set one of --mcp and --a2a")
}
