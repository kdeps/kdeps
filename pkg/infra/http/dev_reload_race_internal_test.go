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
	// A valid workflow has a resource: add the target step when the test has none.
	resources := filepath.Join(filepath.Dir(path), "resources")
	if _, statErr := os.Stat(resources); os.IsNotExist(statErr) {
		require.NoError(t, os.MkdirAll(resources, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(resources, "main.yaml"), []byte(
			"actionId: main\nname: Main\napiResponse:\n  success: true\n  response:\n    ok: true\n"), 0o644))
	}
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

// Under --dev, a save that kdeps validate rejects is not served: the reload
// fails with the validate error and the last good workflow keeps answering.
func TestDevReload_InvalidEditKeepsTheLastGoodWorkflow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(
		"apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: dev\n  version: 1.0.0\n"+
			"  targetActionId: response\ndeploy:\n  apiServer:\n    routes:\n      - path: /a\n        methods: [POST]\n"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "resources"), 0o755))
	resource := filepath.Join(dir, "resources", "response.yaml")
	good := "actionId: response\nname: Response\napiResponse:\n  success: true\n  response:\n    ok: true\n"
	require.NoError(t, os.WriteFile(resource, []byte(good), 0o644))
	s, h := devServer(t, path)
	require.Equal(t, stdhttp.StatusOK, post(h, "/a"))
	before := s.GetWorkflowForTesting()

	for name, tc := range map[string]struct{ yaml, want string }{
		"unknown step in requires": {
			"actionId: response\nname: Response\nflow:\n  requires: [calcx]\n" + good[len("actionId: response\nname: Response\n"):],
			"depends on unknown resource 'calcx'",
		},
		"unknown key": {
			strings.Replace(good, "apiResponse:", "apiResponze:", 1),
			"unknown key resource.apiResponze",
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, os.WriteFile(resource, []byte(tc.yaml), 0o644))
			err := s.reloadWorkflow()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid workflow, the previous one is still served")
			assert.Contains(t, err.Error(), tc.want)
			assert.Same(t, before, s.GetWorkflowForTesting(), "the last good workflow is kept")
			assert.Equal(t, stdhttp.StatusOK, post(h, "/a"))
		})
	}

	require.NoError(t, os.WriteFile(resource, []byte(good), 0o644))
	require.NoError(t, s.reloadWorkflow(), "the fixed file reloads")
}

// Under --dev, a save that does not load prints a notice where kdeps run
// prints, each answer from the last good workflow carries the error in a
// header, and the save that fixes it says so and drops the header.
func TestDevReload_FailedSaveNoticeAndHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(devWorkflowYAML("/a")), 0o644))
	s, h := devServer(t, path)
	var out, logs strings.Builder
	s.noticeOut = &out
	s.logger = slog.New(slog.NewTextHandler(&logs, nil))

	resource := filepath.Join(filepath.Dir(path), "resources", "main.yaml")
	good, err := os.ReadFile(resource)
	require.NoError(t, err)
	bad := "actionId: main\nname: Main\nflow:\n  requirse: [x]\n" +
		"apiResponse:\n  success: true\n  response:\n    ok: true\n"
	require.NoError(t, os.WriteFile(resource, []byte(bad), 0o644))
	s.runHotReload("resources changed")
	assert.Contains(t, out.String(), filepath.Join("resources", "main.yaml")+":4:3: flow: ")
	assert.Contains(t, out.String(), `did you mean "requires"?`)
	assert.Contains(t, out.String(), "Still serving the last version that loaded")
	assert.NotContains(t, logs.String(), "ERROR", "the notice says it: no second report in the log")

	w := httptest.NewRecorder()
	r := httptest.NewRequest(stdhttp.MethodPost, "/a", strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer tok")
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	assert.Equal(t, stdhttp.StatusOK, w.Code, "the last good workflow answers")
	header := w.Header().Get(reloadErrorHeader)
	assert.Contains(t, header, filepath.Join("resources", "main.yaml"))
	assert.NotContains(t, header, "\n")

	require.NoError(t, os.WriteFile(resource, good, 0o644))
	out.Reset()
	s.runHotReload("resources changed")
	assert.Contains(t, out.String(), "Reloaded: the last save loads again.")
	w = httptest.NewRecorder()
	r = httptest.NewRequest(stdhttp.MethodPost, "/a", strings.NewReader(`{}`))
	r.Header.Set("Authorization", "Bearer tok")
	r.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(w, r)
	assert.Empty(t, w.Header().Get(reloadErrorHeader))
}

// Under --dev, a change in components/ reloads the workflow, also in a
// component that was added after the start.
func TestDevReload_WatchesComponents(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(devWorkflowYAML("/a")), 0o644))
	s, _ := devServer(t, path)
	watcher := &callbackFileWatcher{}
	s.SetWatcher(watcher)
	require.NoError(t, s.SetupHotReload())
	before := len(watcher.watchedPaths)

	const component = "apiVersion: kdeps.io/v1\nkind: Component\nmetadata: {name: mine, version: 1.0.0}\n"
	resources := filepath.Join(dir, "components", "mine", "resources")
	require.NoError(t, os.MkdirAll(resources, 0o755))
	file := filepath.Join(dir, "components", "mine", "component.yaml")
	require.NoError(t, os.WriteFile(file, []byte(component), 0o644))
	watcher.callbacks[0]()
	assert.Equal(t, []string{
		filepath.Join(dir, "components"), filepath.Join(dir, "components", "mine"), resources,
	}, watcher.watchedPaths[before:])
	watcher.callbacks[before]()
	assert.Len(t, watcher.watchedPaths, before+3, "each folder is watched once")
}

// Under --dev, a save that loads prints what kdeps validate warns about in
// it, and a save with no warning prints nothing.
func TestDevReload_SaveWithWarnings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(devWorkflowYAML("/a")), 0o644))
	s, _ := devServer(t, path)
	var out strings.Builder
	s.noticeOut = &out

	s.runHotReload("resources changed")
	assert.Empty(t, out.String(), "no list of warnings is set")

	var warnings []string
	s.Warnings = func(wf *domain.Workflow) []string {
		assert.Same(t, s.Workflow, wf, "the workflow that the save loaded")
		return warnings
	}
	s.runHotReload("resources changed")
	assert.Empty(t, out.String(), "the save has no warning")

	warnings = []string{"resources/main.yaml:5:3: get('mian') names no resource", "second"}
	s.runHotReload("resources changed")
	assert.Equal(t, "\n  Reloaded, with warnings:\n"+
		"    resources/main.yaml:5:3: get('mian') names no resource\n    second\n", out.String())
}
