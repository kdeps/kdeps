// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llm

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withModelSlots(t *testing.T, n int) {
	t.Helper()
	orig := modelSlots
	modelSlots = func() int { return n }
	t.Cleanup(func() { modelSlots = orig })
}

func TestLlamaSlotArgs_ServerDefault(t *testing.T) {
	t.Setenv("KDEPS_CTX_SIZE", "8192")
	withModelSlots(t, 0)
	assert.Equal(t, []string{"--ctx-size", "8192"}, llamaSlotArgs("/m.gguf"))
}

func TestLlamaSlotArgs_EachSlotGetsTheFullContext(t *testing.T) {
	t.Setenv("KDEPS_CTX_SIZE", "8192")
	withModelSlots(t, 4)
	assert.Equal(t, []string{"--ctx-size", "32768", "--parallel", "4"}, llamaSlotArgs("/m.gguf"))
}

func TestOllamaServeCmd_Slots(t *testing.T) {
	t.Setenv("OLLAMA_NUM_PARALLEL", "")
	require.NoError(t, os.Unsetenv("OLLAMA_NUM_PARALLEL"))
	withModelSlots(t, 3)
	cmd := ollamaServeCmd(t.Context(), "127.0.0.1:1")
	assert.Contains(t, cmd.Env, "OLLAMA_HOST=127.0.0.1:1")
	assert.Contains(t, cmd.Env, "OLLAMA_NUM_PARALLEL=3")

	withModelSlots(t, 0)
	cmd = ollamaServeCmd(context.WithoutCancel(t.Context()), "127.0.0.1:1")
	assert.False(t, slices.ContainsFunc(cmd.Env, func(e string) bool {
		return strings.HasPrefix(e, "OLLAMA_NUM_PARALLEL=")
	}), "no slot count: Ollama keeps its own default")
}
