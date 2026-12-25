// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package mcp_test

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/api"
)

// testServerBin is the MCP test server, built once for the package.
var testServerBin string //nolint:gochecknoglobals // set once in TestMain

func TestMain(m *testing.M) {
	_, thisFile, _, _ := runtime.Caller(0)
	dir, err := os.MkdirTemp("", "mcp-testserver-")
	if err != nil {
		panic(err)
	}
	testServerBin = filepath.Join(dir, "mcp-testserver")
	if runtime.GOOS == "windows" {
		testServerBin += ".exe"
	}
	build := exec.Command("go", "build", "-o", testServerBin, filepath.Join(filepath.Dir(thisFile), "testserver"))
	build.Stdout, build.Stderr = os.Stderr, os.Stderr
	if err = build.Run(); err != nil {
		panic("build the MCP test server: " + err.Error())
	}
	agent.ReloadAssets() // registers the declared tools, mcp_call among them
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func mcpCall(t *testing.T, args map[string]any) (map[string]any, error) {
	t.Helper()
	out, err := api.CallTool(t.Context(), "mcp_call", args)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &m), out)
	return m, nil
}

func TestMCPCall_Stdio(t *testing.T) {
	got, err := mcpCall(t, map[string]any{
		"server": testServerBin, "tool": "add", "arguments": map[string]any{"a": 2, "b": 3},
	})
	require.NoError(t, err)
	assert.Equal(t, "5", got["text"])

	got, err = mcpCall(t, map[string]any{
		"server": testServerBin, "tool": "getenv", "arguments": map[string]any{"name": "MCP_IT_VALUE"},
		"env": map[string]any{"MCP_IT_VALUE": "from-env"},
	})
	require.NoError(t, err)
	assert.Equal(t, "from-env", got["text"], "env reaches the server process")

	got, err = mcpCall(t, map[string]any{"server": testServerBin, "operation": "list"})
	require.NoError(t, err)
	tools, _ := got["tools"].([]any)
	require.Len(t, tools, 3)
	assert.Equal(t, "echo", tools[0].(map[string]any)["name"])
}

func TestMCPCall_StdioErrors(t *testing.T) {
	_, err := mcpCall(t, map[string]any{"server": testServerBin, "tool": "nope"})
	require.ErrorContains(t, err, "server error -32601")

	_, err = mcpCall(t, map[string]any{"server": testServerBin, "args": []any{"-error-mode"}, "tool": "echo",
		"arguments": map[string]any{"text": "x"}})
	require.ErrorContains(t, err, "tool echo failed: forced error")

	_, err = mcpCall(t, map[string]any{"tool": "echo"})
	require.ErrorContains(t, err, "exactly one of server and url")
	_, err = mcpCall(t, map[string]any{"server": testServerBin})
	require.ErrorContains(t, err, "tool is required")
	_, err = mcpCall(t, map[string]any{"server": "/no/such/mcp-server", "tool": "echo"})
	require.ErrorContains(t, err, "start /no/such/mcp-server")
	_, err = mcpCall(t, map[string]any{"server": testServerBin, "args": []any{"-slow"}, "tool": "echo",
		"timeout": 1})
	require.ErrorContains(t, err, "took longer than 1s")
}

// startHTTPServer runs the test server in its Streamable HTTP mode.
func startHTTPServer(t *testing.T, env []string, flags ...string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	cmd := exec.CommandContext(t.Context(), testServerBin, append([]string{"-http", addr}, flags...)...)
	cmd.Env = append(cmd.Environ(), env...)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	require.Eventually(t, func() bool {
		c, dErr := net.Dial("tcp", addr)
		if dErr == nil {
			_ = c.Close()
		}
		return dErr == nil
	}, 5*time.Second, 20*time.Millisecond)
	return "http://" + addr + "/mcp"
}

func TestMCPCall_HTTP(t *testing.T) {
	for name, flags := range map[string][]string{"json": nil, "sse": {"-sse"}} {
		t.Run(name, func(t *testing.T) {
			url := startHTTPServer(t, []string{"MCP_TEST_TOKEN=tok"}, flags...)
			got, err := mcpCall(t, map[string]any{
				"url": url, "headers": map[string]any{"Authorization": "Bearer tok"},
				"tool": "echo", "arguments": map[string]any{"text": "hi " + name},
			})
			require.NoError(t, err)
			assert.Equal(t, "hi "+name, got["text"], "the session id is sent after initialize")

			got, err = mcpCall(t, map[string]any{
				"url": url, "headers": map[string]any{"Authorization": "Bearer tok"}, "operation": "list",
			})
			require.NoError(t, err)
			assert.Len(t, got["tools"], 3)

			_, err = mcpCall(t, map[string]any{"url": url, "tool": "echo"})
			require.ErrorContains(t, err, "answered 401")
		})
	}
	_, err := mcpCall(t, map[string]any{"url": "http://127.0.0.1:1/mcp", "tool": "echo"})
	require.ErrorContains(t, err, "mcp_call: http://127.0.0.1:1/mcp")
}

// A server that knows only the version without an initialize handshake.
func TestMCPCall_StatelessServer(t *testing.T) {
	call := func(where map[string]any) {
		args := map[string]any{"tool": "echo", "arguments": map[string]any{"text": "hi"}}
		list := map[string]any{"operation": "list"}
		for k, v := range where {
			args[k], list[k] = v, v
		}
		got, err := mcpCall(t, args)
		require.NoError(t, err)
		assert.Equal(t, "hi", got["text"])
		got, err = mcpCall(t, list)
		require.NoError(t, err)
		assert.Len(t, got["tools"], 3)
	}
	call(map[string]any{"server": testServerBin, "args": []any{"-stateless"}})
	call(map[string]any{"url": startHTTPServer(t, nil, "-stateless")})
}
