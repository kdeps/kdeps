// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/runs"
)

func getRun(t *testing.T, url string) (int, runs.Record) {
	t.Helper()
	resp, err := http.Get(url) //nolint:noctx // test
	require.NoError(t, err)
	defer resp.Body.Close()
	var rec runs.Record
	if resp.StatusCode == http.StatusOK {
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&rec))
	} else {
		_, _ = io.Copy(io.Discard, resp.Body)
	}
	return resp.StatusCode, rec
}

func TestRunStatus_A202NamesTheRunAndGetAnswersIt(t *testing.T) {
	_, rec, _, opts := setup(t)
	addr := freeAddr(t)
	hook := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in"}}
	base := startHooks(t, opts, hook)

	resp, err := http.Post(base+"/in", "application/json", //nolint:noctx // test
		stringsReader(`{"n":1}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusAccepted, resp.StatusCode)
	var accepted map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&accepted))
	id := accepted["run"]
	require.Len(t, id, 32)
	assert.Equal(t, RunsPath+id, resp.Header.Get("Location"))
	assert.Equal(t, RunsPath+id, accepted["status"])

	require.Eventually(t, func() bool { return rec.count() == 1 }, 5*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool {
		code, r := getRun(t, base+RunsPath+id)
		return code == http.StatusOK && r.State == runs.Done
	}, 5*time.Second, 10*time.Millisecond)
	_, r := getRun(t, base+RunsPath+id)
	assert.JSONEq(t, `{"ok":true}`, string(r.Result))
	assert.Equal(t, "hook", r.Listener)
	require.NotNil(t, r.Started)
	require.NotNil(t, r.Finished)

	code, _ := getRun(t, base+RunsPath+"nope")
	assert.Equal(t, http.StatusNotFound, code)
}

func TestRunStatus_FailedRun(t *testing.T) {
	_, _, _, opts := setup(t)
	addr := freeAddr(t)
	hook := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in"}}
	base := startHooks(t, opts, hook)
	resp, err := http.Post(base+"/in", "application/json", stringsReader(`{"fail":true}`)) //nolint:noctx // test
	require.NoError(t, err)
	var accepted map[string]string
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&accepted))
	_ = resp.Body.Close()
	require.Eventually(t, func() bool {
		_, r := getRun(t, base+RunsPath+accepted["run"])
		return r.State == runs.Failed
	}, 5*time.Second, 10*time.Millisecond)
	_, r := getRun(t, base+RunsPath+accepted["run"])
	assert.Equal(t, "run failed", r.Error)
}

func TestRunStatus_WaitWebhookHasNoStore(t *testing.T) {
	wait := domain.ListenSpec{Webhook: &domain.ListenWebhookSpec{Path: "/in", Wait: true}}
	store, err := openRuns([]domain.ListenSpec{wait}, t.TempDir())
	require.NoError(t, err)
	assert.Nil(t, store, "a webhook that answers with the result needs no run status")
	store, err = openRuns([]domain.ListenSpec{{File: &domain.ListenFileSpec{Path: "x"}}}, t.TempDir())
	require.NoError(t, err)
	assert.Nil(t, store)
}

func stringsReader(s string) io.Reader { return strings.NewReader(s) }
