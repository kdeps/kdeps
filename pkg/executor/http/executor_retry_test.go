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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	require.NoError(t, rewindBody(req)) // no body: nothing to do

	req.Body = http.NoBody
	req.GetBody = func() (io.ReadCloser, error) { return nil, errors.New("gone") }
	err = rewindBody(req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rewind the body")
}
