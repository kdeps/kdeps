// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestExecuteRequestWithRetry_PostLoopError(t *testing.T) {
	orig := forceRetryLoopExit
	t.Cleanup(func() { forceRetryLoopExit = orig })
	forceRetryLoopExit = true

	e := NewExecutor()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	require.NoError(t, err)

	_, err = e.executeRequestWithRetry(http.DefaultClient, req, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed after all retries")
}

func TestRewindBody(t *testing.T) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://x", nil)
	require.NoError(t, err)
	require.NoError(t, rewindBody(req, 2)) // no body: nothing to do

	req.Body = http.NoBody
	req.GetBody = func() (io.ReadCloser, error) { return nil, errors.New("gone") }
	err = rewindBody(req, 2)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rewind the body")
}

func TestExecuteRequestWithRetry_RewindError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL, strings.NewReader("x"))
	require.NoError(t, err)
	req.GetBody = func() (io.ReadCloser, error) { return nil, errors.New("gone") }

	retry := &domain.RetryConfig{MaxAttempts: 2, Backoff: "1ms", RetryOn: []int{503}}
	_, err = NewExecutor().executeRequestWithRetry(http.DefaultClient, req, retry)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rewind the body")
}

func TestRewindBody_NoGetBody(t *testing.T) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://x", nil)
	require.NoError(t, err)
	req.Body = io.NopCloser(strings.NewReader("x")) // a body with no GetBody: sent as it is
	require.NoError(t, rewindBody(req, 2))
}
