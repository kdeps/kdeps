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

package yaml

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractKdepsPackage_MkdirTempError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("chmod tests do not work as root")
	}
	if runtime.GOOS == "windows" {
		t.Skip("chmod does not enforce POSIX permission bits on Windows")
	}

	dir := t.TempDir()

	// Create a valid package file that exists on disk.
	pkgPath := filepath.Join(dir, "test.kdeps")
	require.NoError(t, os.WriteFile(pkgPath, []byte("dummy"), 0o644))

	// Point TMPDIR at a non-writable directory so os.MkdirTemp("", ...) fails.
	noWrite := filepath.Join(dir, "nowrite")
	require.NoError(t, os.MkdirAll(noWrite, 0o755))
	require.NoError(t, os.Chmod(noWrite, 0o000))
	t.Cleanup(func() { _ = os.Chmod(noWrite, 0o755) })
	t.Setenv("TMPDIR", noWrite)

	_, _, err := extractKdepsPackage(pkgPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create temp directory")
}

func TestExtractKdepsPackage_OpenError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("chmod tests do not work as root")
	}
	if runtime.GOOS == "windows" {
		t.Skip("chmod does not enforce POSIX permission bits on Windows")
	}

	dir := t.TempDir()
	pkgPath := filepath.Join(dir, "test.kdeps")
	require.NoError(t, os.WriteFile(pkgPath, []byte("dummy"), 0o644))

	// Make the file non-readable so os.Open fails.
	require.NoError(t, os.Chmod(pkgPath, 0o000))
	t.Cleanup(func() { _ = os.Chmod(pkgPath, 0o644) })

	_, _, err := extractKdepsPackage(pkgPath)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to open package")
}

func TestIsKdepsPackage_False(t *testing.T) {
	assert.False(t, isKdepsPackage("file.txt"))
	assert.False(t, isKdepsPackage("component.yaml"))
	assert.False(t, isKdepsPackage(""))
	assert.True(t, isKdepsPackage(".kdeps")) // bare .kdeps IS a suffix match
	assert.True(t, isKdepsPackage("agent.kdeps"))
}
