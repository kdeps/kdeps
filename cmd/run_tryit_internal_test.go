// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func tryItHome(t *testing.T, cfg string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".kdeps", "config.yaml")
	t.Setenv("KDEPS_CONFIG_PATH", path)
	if cfg != "" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(cfg), 0o600))
	}
}

func TestPrintTryIt(t *testing.T) {
	tryItHome(t, "")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "from-shell")
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/api/v1/chat", Methods: []string{"post"}}}}

	out := captureStdout(t, func() { printTryIt(api, "[::]:16395") })
	assert.Contains(t, out, "Try it:")
	assert.Contains(t, out, "curl -X POST http://localhost:16395/api/v1/chat")
	assert.Contains(t, out, `-H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"`)
	assert.Contains(t, out, `-d '{}'`)
	assert.NotContains(t, out, "from-shell")

	out = captureStdout(t, func() { printTryIt(api, "0.0.0.0:8080") })
	assert.Contains(t, out, "http://localhost:8080/api/v1/chat")

	out = captureStdout(t, func() { printTryIt(api, "10.0.0.5:8080") })
	assert.Contains(t, out, "http://10.0.0.5:8080/api/v1/chat")

	get := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/status", Methods: []string{"GET"}}}}
	out = captureStdout(t, func() { printTryIt(get, "127.0.0.1:9") })
	assert.Contains(t, out, "curl -X GET http://127.0.0.1:9/status")
	assert.NotContains(t, out, "-d '{}'")

	noMethods := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/x"}}}
	out = captureStdout(t, func() { printTryIt(noMethods, "127.0.0.1:9") })
	assert.Contains(t, out, "curl -X POST http://127.0.0.1:9/x")
}

func TestPrintTryIt_NothingToPrint(t *testing.T) {
	assert.Empty(t, captureStdout(t, func() { printTryIt(nil, "127.0.0.1:9") }))
	assert.Empty(t, captureStdout(t, func() { printTryIt(&domain.APIServerConfig{}, "127.0.0.1:9") }))
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/x"}}}
	assert.Empty(t, captureStdout(t, func() { printTryIt(api, "no-port") }))
}

// A token saved in config.yaml is not in the user's shell: the command names
// the file and never prints the token.
func TestTryItToken_FromConfig(t *testing.T) {
	tryItHome(t, "api_auth_token: saved-secret\n")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "saved-secret") // config.yaml values are exported at load
	got := tryItToken()
	assert.Equal(t, "<api_auth_token in ~/.kdeps/config.yaml>", got)
	assert.NotContains(t, got, "saved-secret")
}

func TestTryItToken_ShellOverridesConfig(t *testing.T) {
	tryItHome(t, "api_auth_token: saved-secret\n")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "other")
	assert.Equal(t, "$KDEPS_API_AUTH_TOKEN", tryItToken())
}

// With no token, kdeps run stops with the token error before the
// scale-to-zero front holds the port and starts a worker.
func TestExecuteWorkflowSteps_NoTokenStopsBeforeFront(t *testing.T) {
	tryItHome(t, "")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv(scaleDirectEnv, "")
	tmp := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "resources"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "workflow.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: front
  version: "1.0.0"
  targetActionId: a
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 18998
    routes:
      - path: /a
        methods: [GET]
`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "resources", "a.yaml"),
		[]byte("actionId: a\nname: A\napiResponse:\n  success: true\n"), 0o644))
	orig := runScaleFrontFn
	t.Cleanup(func() { runScaleFrontFn = orig })
	called := false
	runScaleFrontFn = func(_ *cobra.Command, _ *domain.Workflow, _ string, _ []frontPort) error {
		called = true
		return nil
	}
	c := &cobra.Command{}
	c.SetContext(t.Context())
	c.Flags().Bool("debug", false, "")
	err := ExecuteWorkflowStepsWithFlags(c, filepath.Join(tmp, "workflow.yaml"), &RunFlags{})
	require.ErrorContains(t, err, "KDEPS_API_AUTH_TOKEN")
	assert.False(t, called, "the front must not start without a token")
}
