// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http_test

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/idempotency"
	kdhttp "github.com/kdeps/kdeps/v3/pkg/infra/http"
)

func idemHandler(t *testing.T, maxBody int64, h stdhttp.HandlerFunc) stdhttp.HandlerFunc {
	t.Helper()
	path := filepath.Join(t.TempDir(), "api.db")
	var store *idempotency.Store
	t.Cleanup(func() {
		if store != nil {
			_ = store.Close()
		}
	})
	mw := kdhttp.IdempotencyMiddleware("Idempotency-Key", maxBody, func() (*idempotency.Store, error) {
		s, err := idempotency.Open(path, time.Hour)
		store = s
		return s, err
	}, slog.New(slog.DiscardHandler))
	return mw(h)
}

func post(h stdhttp.HandlerFunc, key, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(stdhttp.MethodPost, "/run", strings.NewReader(body))
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	h(w, r)
	return w
}

func TestIdempotency_ReplayReturnsTheFirstAnswer(t *testing.T) {
	var runs atomic.Int32
	h := idemHandler(t, 1<<20, func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		n := runs.Add(1)
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(stdhttp.StatusCreated)
		_, _ = fmt.Fprintf(w, `{"run":%d,"got":"%s"}`, n, b)
	})
	first := post(h, "k1", "hello")
	second := post(h, "k1", "hello")
	assert.Equal(t, int32(1), runs.Load(), "the repeated key does not run again")
	assert.Equal(t, stdhttp.StatusCreated, second.Code)
	assert.Equal(t, first.Body.String(), second.Body.String())
	assert.Equal(t, `{"run":1,"got":"hello"}`, second.Body.String(), "the handler read the body")
	assert.Equal(t, "application/json", second.Header().Get("Content-Type"))
	assert.Equal(t, "true", second.Header().Get("Idempotent-Replayed"))
	assert.Empty(t, first.Header().Get("Idempotent-Replayed"))

	post(h, "", "hello")
	post(h, "", "hello")
	assert.Equal(t, int32(3), runs.Load(), "a request with no key always runs")
}

func TestIdempotency_OtherBodyGets422(t *testing.T) {
	h := idemHandler(t, 1<<20, func(w stdhttp.ResponseWriter, _ *stdhttp.Request) { w.WriteHeader(stdhttp.StatusOK) })
	post(h, "k", "a")
	assert.Equal(t, stdhttp.StatusUnprocessableEntity, post(h, "k", "b").Code)
}

func TestIdempotency_InProgressGets409(t *testing.T) {
	release := make(chan struct{})
	started := make(chan struct{})
	h := idemHandler(t, 1<<20, func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		close(started)
		<-release
		w.WriteHeader(stdhttp.StatusOK)
	})
	done := make(chan *httptest.ResponseRecorder)
	go func() { done <- post(h, "k", "x") }()
	<-started
	assert.Equal(t, stdhttp.StatusConflict, post(h, "k", "x").Code)
	close(release)
	assert.Equal(t, stdhttp.StatusOK, (<-done).Code)
}

func TestIdempotency_FailedOrLargeAnswerRunsAgain(t *testing.T) {
	var runs atomic.Int32
	h := idemHandler(t, 8, func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		runs.Add(1)
		if r.URL.Query().Get("big") != "" {
			_, _ = w.Write([]byte("more than eight bytes"))
			return
		}
		w.WriteHeader(stdhttp.StatusInternalServerError)
	})
	post(h, "k", "x")
	post(h, "k", "x")
	assert.Equal(t, int32(2), runs.Load(), "a 5xx answer frees the key")

	big := func() {
		r := httptest.NewRequest(stdhttp.MethodPost, "/run?big=1", strings.NewReader("x"))
		r.Header.Set("Idempotency-Key", "b")
		h(httptest.NewRecorder(), r)
	}
	big()
	big()
	assert.Equal(t, int32(4), runs.Load(), "an answer over the limit is not stored")
}

func TestIdempotency_StoreNotOpenGets503(t *testing.T) {
	mw := kdhttp.IdempotencyMiddleware("Idempotency-Key", 1, func() (*idempotency.Store, error) {
		return nil, errors.New("locked")
	}, slog.New(slog.DiscardHandler))
	h := mw(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) { w.WriteHeader(stdhttp.StatusOK) })
	assert.Equal(t, stdhttp.StatusServiceUnavailable, post(h, "k", "x").Code)
	assert.Equal(t, stdhttp.StatusOK, post(h, "", "x").Code, "no key: no store needed")
}

func TestIdempotency_FlushPassesThrough(t *testing.T) {
	h := idemHandler(t, 1<<20, func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		_, _ = w.Write([]byte("a"))
		f, ok := w.(stdhttp.Flusher)
		require.True(t, ok)
		f.Flush()
	})
	w := post(h, "k", "x")
	assert.True(t, w.Flushed)
}
