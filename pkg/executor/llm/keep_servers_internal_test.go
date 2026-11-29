// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llm

import (
	"sync"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// keepTestState gives the test an in-memory FS, empty server registries and
// a kill hook that records pids.
func keepTestState(t *testing.T) *[]int {
	t.Helper()
	origFS, origKill := AppFS, killLocalProcess
	AppFS = afero.NewMemMapFs()
	var mu sync.Mutex
	var killed []int
	killLocalProcess = func(pid int) {
		mu.Lock()
		defer mu.Unlock()
		killed = append(killed, pid)
	}
	servedLlamafilesMu.Lock()
	origLF, origLFP := servedLlamafiles, servedLlamafilePIDs
	servedLlamafiles, servedLlamafilePIDs = map[string]int{}, map[string]int{}
	servedLlamafilesMu.Unlock()
	servedGGUFsMu.Lock()
	origG, origGP := servedGGUFs, servedGGUFPIDs
	servedGGUFs, servedGGUFPIDs = map[string]int{}, map[string]int{}
	servedGGUFsMu.Unlock()
	t.Cleanup(func() {
		AppFS, killLocalProcess = origFS, origKill
		keepLocalServers.Store(false)
		servedLlamafilesMu.Lock()
		servedLlamafiles, servedLlamafilePIDs = origLF, origLFP
		servedLlamafilesMu.Unlock()
		servedGGUFsMu.Lock()
		servedGGUFs, servedGGUFPIDs = origG, origGP
		servedGGUFsMu.Unlock()
	})
	return &killed
}

func TestKeepLocalServers_RecordsAndLeavesThemUp(t *testing.T) {
	killed := keepTestState(t)
	servedLlamafiles["/m/a.llamafile"] = 4001
	servedLlamafilePIDs["/m/a.llamafile"] = 101
	servedGGUFs["/m/b.gguf"] = 4002
	servedGGUFPIDs["/m/b.gguf"] = 102
	writeServerPortFile("/m/a.llamafile", 4001)
	writeServerPortFile("/m/b.gguf", 4002)

	require.NoError(t, KeepLocalServers("/run/models"))
	ShutdownLocalServers()
	assert.Empty(t, *killed, "a kept server stays up when the process stops")
	assert.Equal(t, 4001, readServerPortFile("/m/a.llamafile"), "the next process reuses it")

	data, err := afero.ReadFile(AppFS, "/run/models")
	require.NoError(t, err)
	assert.Contains(t, string(data), "101\t4001\t/m/a.llamafile\n")
	assert.Contains(t, string(data), "102\t4002\t/m/b.gguf\n")

	StopKeptServers(t.Context(), "/run/models")
	assert.ElementsMatch(t, []int{101, 102}, *killed)
	assert.Zero(t, readServerPortFile("/m/a.llamafile"))
	exists, _ := afero.Exists(AppFS, "/run/models")
	assert.False(t, exists, "the record file is removed")
}

func TestKeepLocalServers_NothingStarted(t *testing.T) {
	keepTestState(t)
	require.NoError(t, KeepLocalServers("/run/models"))
	exists, _ := afero.Exists(AppFS, "/run/models")
	assert.False(t, exists, "no server: no record file")
	StopKeptServers(t.Context(), "/run/models") // no file: nothing happens
}

func TestStopKeptServers_SkipsAReplacedServer(t *testing.T) {
	killed := keepTestState(t)
	// The first server stopped, and another process started a new one on
	// another port: the old pid can belong to any process now.
	writeServerPortFile("/m/a.llamafile", 5000)
	require.NoError(t, afero.WriteFile(AppFS, "/run/models",
		[]byte("101\t4001\t/m/a.llamafile\nbad line\nx\t1\t/m/c\n201\t5000\t/m/a.llamafile\n"), 0o600))
	StopKeptServers(t.Context(), "/run/models")
	assert.Equal(t, []int{201}, *killed, "only the server that still owns the port file stops")
}
