// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/runs"
)

func TestReplay_RunsTheSavedEventAgain(t *testing.T) {
	_, _, _, opts := setup(t)
	t.Setenv(apiAuthTokenEnv, "tok")
	var (
		mu   sync.Mutex
		seen []any
	)
	opts.Exec = func(_ context.Context, _ string, ev Event) (any, error) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, ev["order"])
		return ev["order"], nil
	}
	hook := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: freeAddr(t), Path: "/in"}}
	base := startHooks(t, opts, hook)
	post := func(url, auth, body string) (int, map[string]string) {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var m map[string]string
		_ = json.NewDecoder(resp.Body).Decode(&m)
		return resp.StatusCode, m
	}
	record := func(id string) runs.Record {
		resp, err := http.Get(base + RunsPath + id) //nolint:noctx // test
		require.NoError(t, err)
		defer resp.Body.Close()
		var rec runs.Record
		_ = json.NewDecoder(resp.Body).Decode(&rec)
		return rec
	}

	_, first := post(base+"/in", "", `{"order":"A-1"}`)
	require.Eventually(
		t,
		func() bool { return record(first["run"]).State == runs.Done },
		5*time.Second,
		10*time.Millisecond,
	)

	code, _ := post(base+RunsPath+first["run"]+"/replay", "", "")
	assert.Equal(t, http.StatusUnauthorized, code)
	code, again := post(base+RunsPath+first["run"]+"/replay", "Bearer tok", "")
	require.Equal(t, http.StatusAccepted, code)
	assert.NotEqual(t, first["run"], again["run"])
	assert.Equal(t, first["run"], again["replayOf"])
	require.Eventually(
		t,
		func() bool { return record(again["run"]).State == runs.Done },
		5*time.Second,
		10*time.Millisecond,
	)
	rec := record(again["run"])
	assert.Equal(t, first["run"], rec.ReplayOf)
	assert.JSONEq(t, `"A-1"`, string(rec.Result))
	mu.Lock()
	assert.Equal(t, []any{"A-1", "A-1"}, seen)
	mu.Unlock()

	code, _ = post(base+RunsPath+"nope/replay", "Bearer tok", "")
	assert.Equal(t, http.StatusNotFound, code)
}
