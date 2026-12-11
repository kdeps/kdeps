// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http

import (
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

type okExecutor struct{}

func (okExecutor) Execute(*domain.Workflow, interface{}) (interface{}, error) {
	return map[string]interface{}{"ok": true}, nil
}

func devWorkflowYAML(paths ...string) string {
	var b strings.Builder
	b.WriteString("apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: dev\n  version: 1.0.0\n" +
		"  targetActionId: main\ndeploy:\n  apiServer:\n    routes:\n")
	for _, p := range paths {
		b.WriteString("      - path: " + p + "\n        methods: [POST]\n")
	}
	return b.String()
}

// devServer serves a workflow file under --dev and returns the handler that
// Start gives to the HTTP server.
func devServer(t *testing.T, path string) (*Server, stdhttp.Handler) {
	t.Helper()
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	parser := yaml.NewParser(sv, expression.NewParser())
	wf, err := parser.ParseWorkflow(path)
	require.NoError(t, err)
	s, err := NewServer(wf, okExecutor{}, slog.Default())
	require.NoError(t, err)
	s.SetWorkflowPath(path)
	s.SetParser(parser)
	h, err := s.Handler(true)
	require.NoError(t, err)
	return s, h
}

func post(h stdhttp.Handler, path string) int {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(stdhttp.MethodPost, path, strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer tok")
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	return w.Code
}

// Under --dev, a route added to workflow.yaml is served after the reload:
// the live HTTP server uses the new routes.
func TestDevReload_ServesANewRoute(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(devWorkflowYAML("/a")), 0o644))
	s, h := devServer(t, path)
	require.Equal(t, stdhttp.StatusOK, post(h, "/a"))
	require.Equal(t, stdhttp.StatusNotFound, post(h, "/b"))

	require.NoError(t, os.WriteFile(path, []byte(devWorkflowYAML("/a", "/b")), 0o644))
	require.NoError(t, s.reloadWorkflow())
	assert.Equal(t, stdhttp.StatusOK, post(h, "/b"), "the new route is served after the reload")
	assert.Equal(t, stdhttp.StatusOK, post(h, "/a"))
}

// Under --dev, a save can reload the workflow while requests run. Run with
// -race: the request path and the reload do not share unguarded state.
func TestDevReload_RequestsDuringReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(devWorkflowYAML("/a")), 0o644))
	s, h := devServer(t, path)

	// Reload in a loop until the requests are done, so the two overlap.
	done := make(chan struct{})
	reloads := make(chan error, 1)
	go func() {
		for {
			select {
			case <-done:
				close(reloads)
				return
			default:
				if err := s.reloadWorkflow(); err != nil {
					reloads <- err
					close(reloads)
					return
				}
			}
		}
	}()
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 5 {
				assert.Equal(t, stdhttp.StatusOK, post(h, "/a"))
			}
		})
	}
	wg.Wait()
	close(done)
	assert.NoError(t, <-reloads)
}
