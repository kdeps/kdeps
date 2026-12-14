// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package mcp_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
)

// writeMCPProject writes a workflow whose chat step calls tools on the MCP
// server that mcpYAML describes (the lines under mcp:).
func writeMCPProject(t *testing.T, mcpYAML string, tools ...string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "resources"), 0o755))
	wf := `apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: doctor-mcp
  version: "1.0.0"
  targetActionId: chat
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(wf), 0o600))
	var b strings.Builder
	b.WriteString(`actionId: chat
name: Chat
chat:
  model:
    name: llama3.2:1b
  context:
    role: user
    prompt: hi
  tools:
    list:
`)
	for _, name := range tools {
		fmt.Fprintf(&b, "      - name: %s\n        description: a tool\n        mcp:\n", name)
		for _, line := range strings.Split(strings.TrimSpace(mcpYAML), "\n") {
			b.WriteString("          " + line + "\n")
		}
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "chat.yaml"), []byte(b.String()), 0o600))
	return dir
}

// doctor runs kdeps doctor on path and returns its report and error.
func doctor(t *testing.T, path string) (string, error) {
	t.Helper()
	root := cmd.NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"doctor", path})
	err := root.Execute()
	return out.String(), err
}

func TestDoctor_MCPStdioServer(t *testing.T) {
	dir := writeMCPProject(t, "server: "+testServerBin, "echo", "add")
	out, _ := doctor(t, dir) // other checks depend on this computer
	assert.Contains(t, out, "[PASS] MCP server "+testServerBin+": connected, has echo, add (3 tool(s) in all)")

	dir = writeMCPProject(t, "server: "+testServerBin, "echo", "multiply")
	out, err := doctor(t, filepath.Join(dir, "workflow.yaml"))
	require.Error(t, err)
	assert.Contains(t, out, "[FAIL] MCP server "+testServerBin+": connected, but it has no tool multiply")

	missing := filepath.Join(t.TempDir(), "no-such-server")
	dir = writeMCPProject(t, "server: "+missing, "echo")
	out, err = doctor(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "[FAIL] MCP server "+missing+": cannot connect:")
}

func TestDoctor_MCPHTTPServer(t *testing.T) {
	url := startHTTPServer(t, []string{"MCP_TEST_TOKEN=tok"})
	dir := writeMCPProject(t, "url: "+url+"\nheaders:\n  Authorization: Bearer tok", "getenv")
	out, _ := doctor(t, dir)
	assert.Contains(t, out, "[PASS] MCP server "+url+": connected, has getenv")

	dir = writeMCPProject(t, "url: "+url, "getenv")
	out, err := doctor(t, dir)
	require.Error(t, err)
	assert.Contains(t, out, "[FAIL] MCP server "+url+": cannot connect:")
	assert.Contains(t, out, "answered 401", "a missing token shows the server's answer")
}
