// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/events"
	"github.com/kdeps/kdeps/v3/pkg/runs"
	"github.com/kdeps/kdeps/v3/pkg/runs/live"
)

func TestDecide_ApproveAndReject(t *testing.T) {
	store, err := runs.Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	defer store.Close()
	var calls []string
	old := callTool
	callTool = func(_ context.Context, name string, a map[string]any) (string, error) {
		calls = append(calls, name+" "+a["token_id"].(string))
		if a["token_id"] == "apt-gone" {
			return "", errors.New("token not found")
		}
		return "ok", nil
	}
	t.Cleanup(func() { callTool = old })
	t.Setenv(apiAuthTokenEnv, "tok")
	h := runStatus(&webhookHub{runs: store, feeds: live.NewFeeds()})
	post := func(path, auth string) int {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}

	require.NoError(t, store.Queue("r1", "hook", nil, ""))
	rec := live.Recorder{ID: "r1", Store: store}
	rec.Emit(events.ApprovalWaiting("wf", "deploy", "apt-1", "deploy-prod", "Deploy?"))
	got, _ := store.Get("r1")
	assert.Equal(t, runs.Waiting, got.State)

	assert.Equal(t, http.StatusUnauthorized, post(RunsPath+"r1/approve", ""))
	assert.Equal(t, http.StatusUnauthorized, post(RunsPath+"r1/approve", "Bearer wrong"))
	assert.Equal(t, http.StatusNotFound, post(RunsPath+"r1/maybe", "Bearer tok"))
	assert.Equal(t, http.StatusNotFound, post(RunsPath+"nope/approve", "Bearer tok"))
	assert.Equal(t, http.StatusOK, post(RunsPath+"r1/approve", "Bearer tok"))
	assert.Equal(t, []string{"approval_grant apt-1"}, calls)

	rec.Emit(events.ResourceCompleted("wf", "deploy", "exec"))
	got, _ = store.Get("r1")
	assert.Equal(t, runs.Running, got.State, "the next step event resumes the run")
	assert.Equal(t, http.StatusConflict, post(RunsPath+"r1/reject", "Bearer tok"), "it waits for nothing now")

	require.NoError(t, store.Queue("r2", "hook", nil, ""))
	live.Recorder{ID: "r2", Store: store}.Emit(events.ApprovalWaiting("wf", "deploy", "apt-gone", "x", ""))
	assert.Equal(t, http.StatusConflict, post(RunsPath+"r2/reject", "Bearer tok"), "the tool error is a conflict")
	assert.Equal(t, "approval_revoke apt-gone", calls[len(calls)-1])

	req := httptest.NewRequest(http.MethodGet, RunsPath+"r2/approve", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)

	t.Setenv(apiAuthTokenEnv, "")
	assert.Equal(t, http.StatusForbidden, post(RunsPath+"r2/approve", "Bearer tok"), "no token set: no HTTP approval")
}

// TestRunRecorder_SuspendLeavesStateToSuspend verifies that the waiting
// event of a saved run (no token) does not mark the run waiting: Suspend
// writes waiting with the checkpoint in one change.
func TestRunRecorder_SuspendLeavesStateToSuspend(t *testing.T) {
	store, err := runs.Open(filepath.Join(t.TempDir(), "r.db"), time.Hour)
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })
	require.NoError(t, store.Queue("s", "hook", nil, ""))
	require.NoError(t, store.Start("s"))
	live.Recorder{ID: "s", Store: store}.Emit(events.ApprovalWaiting("wf", "deploy", "", "deploy-prod", "Deploy?"))
	got, _ := store.Get("s")
	assert.Equal(t, runs.Running, got.State, "no waiting state before the checkpoint")
}
