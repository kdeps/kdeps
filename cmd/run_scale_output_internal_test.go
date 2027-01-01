// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A kdeps that Windows Task Scheduler starts has no output. Its worker gets
// the null device in place of it.
func TestOpenOr(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	require.NoError(t, err)
	defer null.Close()
	out, err := os.Create(filepath.Join(t.TempDir(), "out"))
	require.NoError(t, err)

	assert.Same(t, out, openOr(out, null))
	require.NoError(t, out.Close())
	assert.Same(t, null, openOr(out, null), "a closed file")
	assert.Same(t, null, openOr(nil, null), "no file")
}
