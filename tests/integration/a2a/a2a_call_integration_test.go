// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package a2a_test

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

// testServerBin is the A2A test agent, built once for the package.
var testServerBin string //nolint:gochecknoglobals // set once in TestMain

func TestMain(m *testing.M) {
	_, thisFile, _, _ := runtime.Caller(0)
	dir, err := os.MkdirTemp("", "a2a-testserver-")
	if err != nil {
		panic(err)
	}
	testServerBin = filepath.Join(dir, "a2a-testserver")
	if runtime.GOOS == "windows" {
		testServerBin += ".exe"
	}
	build := exec.Command("go", "build", "-o", testServerBin, filepath.Join(filepath.Dir(thisFile), "testserver"))
	build.Stdout, build.Stderr = os.Stderr, os.Stderr
	if err = build.Run(); err != nil {
		panic("build the A2A test agent: " + err.Error())
	}
	agent.ReloadAssets() // registers the declared tools, a2a_call among them
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func a2aCall(t *testing.T, args map[string]any) (map[string]any, error) {
	t.Helper()
	out, err := api.CallTool(t.Context(), "a2a_call", args)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &m), out)
	return m, nil
}

func TestA2ACall_Stdio(t *testing.T) {
	got, err := a2aCall(t, map[string]any{
		"server": testServerBin, "skill": "add", "arguments": map[string]any{"a": 2, "b": 3},
	})
	require.NoError(t, err)
	assert.Equal(t, "5", got["text"])

	got, err = a2aCall(t, map[string]any{
		"server": testServerBin, "skill": "echo", "arguments": map[string]any{"text": "hi"},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"text": "hi"}, got["structured"])

	got, err = a2aCall(t, map[string]any{
		"server": testServerBin, "skill": "echo", "message": "hello",
	})
	require.NoError(t, err)
	assert.Equal(t, "hello", got["text"], "a message with no arguments is a text part")

	got, err = a2aCall(t, map[string]any{
		"server": testServerBin, "skill": "getenv", "arguments": map[string]any{"name": "A2A_IT_VALUE"},
		"env": map[string]any{"A2A_IT_VALUE": "from-env"},
	})
	require.NoError(t, err)
	assert.Equal(t, "from-env", got["text"], "env reaches the agent process")

	got, err = a2aCall(t, map[string]any{"server": testServerBin, "operation": "list"})
	require.NoError(t, err)
	skills, _ := got["skills"].([]any)
	require.Len(t, skills, 3)
	assert.Equal(t, "echo", skills[0].(map[string]any)["name"])
}

func TestA2ACall_StdioErrors(t *testing.T) {
	_, err := a2aCall(t, map[string]any{"server": testServerBin, "skill": "nope"})
	require.ErrorContains(t, err, "server error -32602")

	_, err = a2aCall(t, map[string]any{"server": testServerBin, "args": []any{"-fail"}, "skill": "echo",
		"arguments": map[string]any{"text": "x"}})
	require.ErrorContains(t, err, "skill echo failed: forced error")

	_, err = a2aCall(t, map[string]any{"skill": "echo"})
	require.ErrorContains(t, err, "exactly one of server and url")
	_, err = a2aCall(t, map[string]any{"server": testServerBin})
	require.ErrorContains(t, err, "skill is required")
	_, err = a2aCall(t, map[string]any{"server": "/no/such/a2a-agent", "skill": "echo"})
	require.ErrorContains(t, err, "start /no/such/a2a-agent")
	_, err = a2aCall(t, map[string]any{"server": testServerBin, "args": []any{"-slow"}, "skill": "echo",
		"timeout": 1})
	require.ErrorContains(t, err, "took longer than 1s")
}

// startHTTPServer runs the test agent on POST /a2a and the well-known card.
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
	return "http://" + addr + "/a2a"
}

// closingServer accepts each connection, reads the request and closes it
// with no answer.
func closingServer(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, aErr := ln.Accept()
			if aErr != nil {
				return
			}
			_, _ = c.Read(make([]byte, 4096))
			_ = c.Close()
		}
	}()
	return ln.Addr().String()
}

func TestA2ACall_HTTP(t *testing.T) {
	url := startHTTPServer(t, []string{"A2A_TEST_TOKEN=tok"})
	got, err := a2aCall(t, map[string]any{
		"url": url, "headers": map[string]any{"Authorization": "Bearer tok"},
		"skill": "echo", "arguments": map[string]any{"text": "hi"},
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"text": "hi"}, got["structured"])

	got, err = a2aCall(t, map[string]any{
		"url": url, "headers": map[string]any{"Authorization": "Bearer tok"}, "operation": "list",
	})
	require.NoError(t, err)
	assert.Len(t, got["skills"], 3)

	_, err = a2aCall(t, map[string]any{"url": url, "skill": "echo"})
	require.ErrorContains(t, err, "answered 401")

	_, err = a2aCall(t, map[string]any{"url": "http://127.0.0.1:1/a2a", "skill": "echo"})
	require.ErrorContains(t, err, "a2a_call: http://127.0.0.1:1/a2a")

	// An agent that closes the connection with no answer gives one line that
	// names the address, not a Python traceback.
	gone := "http://" + closingServer(t) + "/a2a"
	_, err = a2aCall(t, map[string]any{"url": gone, "skill": "echo"})
	require.ErrorContains(t, err, "a2a_call: "+gone)
	assert.NotContains(t, err.Error(), "Traceback")
}
