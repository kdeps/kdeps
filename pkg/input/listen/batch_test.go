// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func postJSON(t *testing.T, url, body string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body)) //nolint:noctx // test
	require.NoError(t, err)
	defer resp.Body.Close()
	var m map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&m)
	return resp.StatusCode, m
}

func getBatch(t *testing.T, url string) batchView {
	t.Helper()
	resp, err := http.Get(url) //nolint:noctx // test
	require.NoError(t, err)
	defer resp.Body.Close()
	var v batchView
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&v))
	return v
}

func TestBatch_OneRunPerItem(t *testing.T) {
	_, rec, _, opts := setup(t)
	addr := freeAddr(t)
	hook := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in", Items: "orders"}}
	base := startHooks(t, opts, hook)

	code, m := postJSON(t, base+"/in", `{"orders":[{"n":1},{"n":2},{"fail":true}]}`)
	require.Equal(t, http.StatusAccepted, code)
	runIDs, _ := m["runs"].([]any)
	require.Len(t, runIDs, 3)
	batch, _ := m["batch"].(string)
	require.NotEmpty(t, batch)
	assert.Equal(t, BatchesPath+batch, m["status"])

	require.Eventually(t, func() bool { return getBatch(t, base+BatchesPath+batch).Finished },
		listenWait, 20*time.Millisecond)
	v := getBatch(t, base+BatchesPath+batch)
	assert.Equal(t, 3, v.Total)
	assert.Equal(t, map[string]int{"done": 2, "failed": 1}, v.Counts)
	assert.Equal(t, 3, rec.count())
	assert.InDelta(t, 1.0, rec.snapshot()[0]["n"], 0, "the items run in order")
	assert.Equal(t, runIDs[0], v.Runs[0].ID)

	code, m = postJSON(t, base+"/in", `{"orders":{"n":9}}`)
	require.Equal(t, http.StatusAccepted, code)
	assert.Len(t, m["runs"], 1, "one object is one item")
	code, m = postJSON(t, base+"/in", `{"orders":[]}`)
	require.Equal(t, http.StatusAccepted, code)
	assert.Equal(t, []any{}, m["runs"], "an empty list: no run")
	code, text := post(t, base+"/in", "application/json", `{"other":1}`)
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Contains(t, text, "the body has no list at orders (webhook.items)")

	resp, err := http.Get(base + BatchesPath + "nope") //nolint:noctx // test
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestBatch_ListBodyAndLimit(t *testing.T) {
	_, rec, _, opts := setup(t)
	addr := freeAddr(t)
	hook := domain.ListenSpec{ID: "hook", Webhook: &domain.ListenWebhookSpec{Addr: addr, Path: "/in", Items: "value"}}
	base := startHooks(t, opts, hook)
	items := make([]string, webhookQueue+20)
	for i := range items {
		items[i] = `{"i":1}`
	}
	code, m := postJSON(t, base+"/in", "["+strings.Join(items, ",")+"]")
	require.Equal(t, http.StatusAccepted, code, "a body that is a list is the value item")
	assert.Len(t, m["runs"], webhookQueue+20, "a batch can be larger than the queue")
	require.Eventually(t, func() bool { return rec.count() == webhookQueue+20 }, 60*time.Second, 20*time.Millisecond)

	big := make([]string, 1001)
	for i := range big {
		big[i] = "1"
	}
	code, _ = postJSON(t, base+"/in", "["+strings.Join(big, ",")+"]")
	assert.Equal(t, http.StatusRequestEntityTooLarge, code, "over listen.batch_max")
}
