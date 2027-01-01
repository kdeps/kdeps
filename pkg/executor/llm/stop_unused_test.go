// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llm

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm/modelguard"
)

// fakeGuard answers StopUnusedPath with status, and as a guard of this kdeps
// when guard is set. It writes its port file name.port in dir, and removes it
// when it "stops" (204), as a guard does.
func fakeGuard(t *testing.T, dir, name string, status int, guard bool) {
	t.Helper()
	portFile := filepath.Join(dir, name+".port")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, modelguard.StopUnusedPath, r.URL.Path)
		if guard {
			w.Header().Set(modelguard.GuardHeader, "1")
		}
		w.WriteHeader(status)
		if status == http.StatusNoContent {
			_ = os.Remove(portFile)
		}
	}))
	t.Cleanup(srv.Close)
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(portFile, []byte(port+"\n"), 0o600))
}

func TestStopUnusedLocalServers(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KDEPS_MODELS_DIR", dir)
	fakeGuard(t, dir, "pybot-7d63c7fbebb44c7e466e5c8b5c1f341ab767929e", http.StatusNoContent, true)
	fakeGuard(t, dir, "llama3.2.llamafile.ctx8192", http.StatusConflict, true)
	fakeGuard(t, dir, "qwen3.gguf", http.StatusNotFound, false)
	// A port file of a server that is gone, and one that is no number.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "gone.port"), []byte("1"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bad.port"), []byte("x"), 0o600))

	found, err := StopUnusedLocalServers(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{"pybot"}, found.Stopped)
	assert.Equal(t, []string{"llama3.2"}, found.InUse)
	assert.Equal(t, []string{"qwen3"}, found.Old)
}

func TestStopUnusedLocalServers_NoModelsFolder(t *testing.T) {
	t.Setenv("KDEPS_MODELS_DIR", filepath.Join(t.TempDir(), "none"))
	found, err := StopUnusedLocalServers(t.Context())
	require.NoError(t, err)
	assert.Empty(t, found.Stopped)
	assert.Empty(t, found.InUse)
	assert.Empty(t, found.Old)
}

func TestWaitForGuardsToEnd_StopsWithTheContext(t *testing.T) {
	file := filepath.Join(t.TempDir(), "stays.port")
	require.NoError(t, os.WriteFile(file, []byte("1"), 0o600))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	waitForGuardsToEnd(ctx, []string{file}) // returns at once
}
