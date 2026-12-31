// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/events"
	kdhttp "github.com/kdeps/kdeps/v3/pkg/infra/http"
	"github.com/kdeps/kdeps/v3/pkg/runs"
)

// backgroundServer serves /report (token), /open (public) and /now, with a
// workflow that run answers.
func backgroundServer(
	t *testing.T, dir string, most int, run func(req *kdhttp.RequestContext) (any, error),
) (*kdhttp.Server, stdhttp.Handler) {
	t.Helper()
	t.Setenv("KDEPS_DATA_DIR", filepath.Join(dir, "data"))
	t.Setenv("KDEPS_API_AUTH_TOKEN", "main-token")
	t.Setenv("KDEPS_API_CLIENTS", "shop=shop-token-123456,web=web-token-123456")
	post := []string{stdhttp.MethodPost}
	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{
		MaxConcurrent: most,
		Routes: []domain.Route{
			{Path: "/report", Methods: post, Background: true},
			{Path: "/open", Methods: post, Background: true, Public: true},
			{Path: "/now", Methods: post},
		},
	}}}
	executor := &MockWorkflowExecutor{executeFunc: func(_ *domain.Workflow, req any) (any, error) {
		reqCtx, _ := req.(*kdhttp.RequestContext)
		return run(reqCtx)
	}}
	server, err := kdhttp.NewServer(workflow, executor, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	server.SetWorkflowPath(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, server.ConfigureRouterForTest())
	return server, server.Router
}

func call(t *testing.T, h stdhttp.Handler, method, path, token string, header ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(`{"a":1}`))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// accepted starts a run and returns its address.
func accepted(t *testing.T, h stdhttp.Handler, path, token string) string {
	t.Helper()
	w := call(t, h, stdhttp.MethodPost, path, token)
	require.Equal(t, stdhttp.StatusAccepted, w.Code, w.Body.String())
	var out map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
	assert.Equal(t, "/_kdeps/runs/"+out["run"], out["status"])
	assert.Equal(t, out["status"], w.Header().Get("Location"))
	return out["status"]
}

func record(t *testing.T, w *httptest.ResponseRecorder) runs.Record {
	t.Helper()
	require.Equal(t, stdhttp.StatusOK, w.Code, w.Body.String())
	var rec runs.Record
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &rec))
	return rec
}

func TestBackground_AnswersAtOnceAndKeepsTheResult(t *testing.T) {
	release := make(chan struct{})
	server, h := backgroundServer(t, t.TempDir(), 0, func(req *kdhttp.RequestContext) (any, error) {
		assert.Nil(t, req.Caller, "a caller that goes away does not end the run")
		em := events.RunEmitter(req.Ctx)
		em.Emit(events.ResourceStarted("wf", "work", "exec"))
		<-release
		em.Emit(events.ResourceFailed("wf", "work", "exec", errors.New("secret cause")))
		return map[string]any{"success": true, "data": map[string]any{"n": 7}}, nil
	})
	t.Cleanup(func() { _ = server.Shutdown(context.Background()) })
	status := accepted(t, h, "/report", "shop-token-123456")

	assert.Eventually(t, func() bool {
		return record(t, call(t, h, stdhttp.MethodGet, status, "main-token")).State == runs.Running
	}, 5*time.Second, 10*time.Millisecond)
	w := call(t, h, stdhttp.MethodGet, status+"/result", "main-token")
	assert.Equal(t, stdhttp.StatusAccepted, w.Code)
	assert.Contains(t, w.Body.String(), `"state":"running"`)

	// Who can read it.
	assert.Equal(t, stdhttp.StatusUnauthorized, call(t, h, stdhttp.MethodGet, status, "").Code)
	assert.Equal(t, stdhttp.StatusUnauthorized, call(t, h, stdhttp.MethodGet, status, "wrong").Code)
	assert.Equal(t, stdhttp.StatusNotFound, call(t, h, stdhttp.MethodGet, status, "web-token-123456").Code)

	time.AfterFunc(100*time.Millisecond, func() { close(release) })
	stream := call(t, h, stdhttp.MethodGet, status, "shop-token-123456", "Accept", "text/event-stream").Body.String()
	assert.Contains(t, stream, `"event":"resource.started"`)
	assert.Contains(t, stream, "event: state")
	assert.NotContains(t, stream, "secret cause", "the log has the cause, a caller does not")

	rec := record(t, call(t, h, stdhttp.MethodGet, status+"?wait=5s", "shop-token-123456"))
	assert.Equal(t, runs.Done, rec.State)
	assert.JSONEq(t, `{"n":7}`, string(rec.Result))
	w = call(t, h, stdhttp.MethodGet, status+"/result?wait=5", "shop-token-123456")
	assert.Equal(t, stdhttp.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"success":true`)

	// What is not an address of a run.
	w = call(t, h, stdhttp.MethodGet, status+"/result?wait=soon", "main-token")
	assert.Equal(t, stdhttp.StatusBadRequest, w.Code)
	assert.Equal(t, stdhttp.StatusNotFound, call(t, h, stdhttp.MethodGet, status+"/replay", "main-token").Code)
	assert.Equal(t, stdhttp.StatusNotFound, call(t, h, stdhttp.MethodGet, "/_kdeps/runs/nope", "main-token").Code)
	assert.Equal(t, stdhttp.StatusMethodNotAllowed, call(t, h, stdhttp.MethodPost, status, "main-token").Code)
	assert.Equal(t, stdhttp.StatusConflict, call(t, h, stdhttp.MethodPost, status+"/cancel", "main-token").Code)
}

func TestBackground_FailedCancelledAndPublicRuns(t *testing.T) {
	server, h := backgroundServer(t, t.TempDir(), 0, func(req *kdhttp.RequestContext) (any, error) {
		switch req.Path {
		case "/open":
			panic("out of paper")
		case "/now":
			return "now", nil
		}
		<-req.Ctx.Done()
		return nil, context.Cause(req.Ctx)
	})
	t.Cleanup(func() { _ = server.Shutdown(context.Background()) })

	status := accepted(t, h, "/open", "")
	rec := record(t, call(t, h, stdhttp.MethodGet, status+"?wait=5s", ""))
	assert.Equal(t, runs.Failed, rec.State, "a panic fails the run, not the server")
	assert.NotContains(t, rec.Error, "out of paper")
	assert.Equal(t, stdhttp.StatusInternalServerError, call(t, h, stdhttp.MethodGet, status+"/result", "").Code)

	status = accepted(t, h, "/report", "main-token")
	assert.Equal(t, stdhttp.StatusOK, call(t, h, stdhttp.MethodPost, status+"/cancel", "main-token").Code,
		"also just after the 202")
	rec = record(t, call(t, h, stdhttp.MethodGet, status+"?wait=5s", "main-token"))
	assert.Equal(t, runs.Cancelled, rec.State)
	assert.Equal(t, stdhttp.StatusConflict, call(t, h, stdhttp.MethodGet, status+"/result", "main-token").Code)

	assert.Equal(t, stdhttp.StatusOK, call(t, h, stdhttp.MethodPost, "/now", "main-token").Code)
}

func TestBackground_LimitAndStop(t *testing.T) {
	dir := t.TempDir()
	server, h := backgroundServer(t, dir, 1, func(req *kdhttp.RequestContext) (any, error) {
		<-req.Ctx.Done()
		return nil, fmt.Errorf("step: %w", context.Cause(req.Ctx))
	})
	status := accepted(t, h, "/report", "main-token")
	w := call(t, h, stdhttp.MethodPost, "/report", "main-token")
	assert.Equal(t, stdhttp.StatusServiceUnavailable, w.Code)
	assert.NotEmpty(t, w.Header().Get("Retry-After"))

	over, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	require.NoError(t, server.Shutdown(over), "the run ends when the time of the stop is over")
	assert.Equal(t, stdhttp.StatusServiceUnavailable, call(t, h, stdhttp.MethodPost, "/report", "main-token").Code)
	assert.Equal(t, stdhttp.StatusServiceUnavailable, call(t, h, stdhttp.MethodGet, status, "main-token").Code)

	next, h2 := backgroundServer(t, dir, 1, nil)
	t.Cleanup(func() { _ = next.Shutdown(context.Background()) })
	rec := record(t, call(t, h2, stdhttp.MethodGet, status, "main-token"))
	assert.Equal(t, runs.Failed, rec.State)
	assert.Contains(t, rec.Error, "kdeps is stopping")
}

func TestBackground_TheStoreCannotOpen(t *testing.T) {
	server, h := backgroundServer(t, t.TempDir(), 0, nil)
	// A folder below a file: no system can make it.
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	t.Setenv("KDEPS_DATA_DIR", filepath.Join(file, "data"))
	assert.Equal(t, stdhttp.StatusServiceUnavailable, call(t, h, stdhttp.MethodPost, "/report", "main-token").Code)
	w := call(t, h, stdhttp.MethodGet, "/_kdeps/runs/x", "main-token")
	assert.Equal(t, stdhttp.StatusServiceUnavailable, w.Code)
	require.NoError(t, server.Shutdown(context.Background()))
}
