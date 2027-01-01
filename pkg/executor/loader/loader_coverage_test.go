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

package loader

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// TestLoadRTF_NeitherFound covers the error path when neither pandoc nor
// textutil is in PATH.
func TestLoadRTF_NeitherFound(t *testing.T) {
	t.Setenv("PATH", "")
	_, err := loadRTF(t.Context(), "/nonexistent/file.rtf")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "neither pandoc nor textutil found in PATH")
}

// TestLoadHTMLLynx_NoBin covers the error path when lynx is not in PATH.
func TestLoadHTMLLynx_NoBin(t *testing.T) {
	t.Setenv("PATH", "")
	_, err := loadHTMLLynx(t.Context(), "/some/file.html")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "lynx not found in PATH")
}

// TestLoadPandoc_NotFound covers the error path when pandoc is not in PATH.
func TestLoadPandoc_NotFound(t *testing.T) {
	t.Setenv("PATH", "")
	_, err := loadPandoc(t.Context(), "/nonexistent/file.md")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pandoc not found in PATH")
}

// TestSplitDocuments_WithChunkOverlap covers the ChunkOverlap > 0 branch.
func TestSplitDocuments_WithChunkOverlap(t *testing.T) {
	docs := []Document{{
		Content:  "alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron",
		Metadata: map[string]interface{}{},
	}}
	cfg := &domain.LoaderConfig{ChunkSize: 30, ChunkOverlap: 10, ChunkSplitter: "recursive"}
	result, err := splitDocuments(docs, cfg)
	require.NoError(t, err)
	assert.NotEmpty(t, result)
}

// TestLoadDirectory_UnreadableFile covers the err != nil branch in the
// WalkDir callback (when a file/directory cannot be read due to permissions).
func TestLoadDirectory_UnreadableFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod does not enforce POSIX permission bits on Windows")
	}
	if runtime.GOOS == "windows" {
		t.Skip("permission-based test not reliable on Windows")
	}
	dir := t.TempDir()
	// Create a readable file.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ok.txt"), []byte("ok"), 0o600))
	// Create a subdirectory with no read permission so WalkDir errors on it.
	sub := filepath.Join(dir, "noperm")
	require.NoError(t, os.Mkdir(sub, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(sub, "hidden.txt"), []byte("hidden"), 0o600))
	require.NoError(t, os.Chmod(sub, 0o000))
	t.Cleanup(func() { _ = os.Chmod(sub, 0o750) })

	// loadDirectory skips errors (returns nil from callback) so it still succeeds.
	docs, err := loadDirectory(t.Context(), dir)
	require.NoError(t, err)
	// Only the readable file should be returned.
	assert.Len(t, docs, 1)
}

// TestLoadNotionDirectory_UnreadableFile covers the rerr != nil path in
// loadNotionDirectory when an .md file can't be read.
func TestLoadNotionDirectory_UnreadableFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission-based test not reliable on Windows")
	}
	dir := t.TempDir()
	// Create a readable .md file.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "good.md"), []byte("# Good"), 0o600))
	// Create an unreadable .md file.
	bad := filepath.Join(dir, "bad.md")
	require.NoError(t, os.WriteFile(bad, []byte("# Bad"), 0o600))
	require.NoError(t, os.Chmod(bad, 0o000))
	t.Cleanup(func() { _ = os.Chmod(bad, 0o600) })

	// loadNotionDirectory skips unreadable files (continue after rerr != nil).
	docs, err := loadNotionDirectory(dir)
	require.NoError(t, err)
	assert.Len(t, docs, 1)
	assert.Contains(t, docs[0].Content, "Good")
}

// TestRunCLIToFile_BinNotFound covers the lookErr != nil branch in runCLIToFile.
func TestRunCLIToFile_BinNotFound(t *testing.T) {
	t.Setenv("PATH", "")
	_, err := runCLIToFile(t.Context(), "testlabel", "totally_nonexistent_bin_xyz", nil, "/file")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found in PATH")
}

// TestExecute_LoadError covers the err != nil path after loadDocuments in Execute.
func TestExecute_LoadError(t *testing.T) {
	_, err := NewExecutor().Execute(nil, &domain.LoaderConfig{
		Source: "/tmp",
		Type:   "nonexistent_type_xyz",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown type")
}

// TestRunCLIToFile_Success covers the full success path in runCLIToFile.
func TestRunCLIToFile_Success(t *testing.T) {
	requireBin(t, "sh")
	f := writeTempFile(t, "hello from sh")
	docs, err := runCLIToFile(t.Context(), "sh_test", "sh", []string{"-c", `cat "$1" > "$0"`}, f)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Contains(t, docs[0].Content, "hello from sh")
	assert.Equal(t, "sh_test", docs[0].Metadata["parser"])
}

// TestLoadPandoc_Success covers the success return in loadPandoc.
func TestLoadPandoc_Success(t *testing.T) {
	requireBin(t, "pandoc")
	f := writeTempFileExt(t, "# Hello\nThis is a test.", ".md")
	docs, err := loadPandoc(t.Context(), f)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Contains(t, docs[0].Content, "Hello")
}

// TestLoadRTF_TextutilFallback covers the textutil fallback path in loadRTF
// when pandoc is not in PATH but textutil is.
func TestLoadRTF_TextutilFallback(t *testing.T) {
	textutilPath, err := exec.LookPath("textutil")
	if err != nil {
		t.Skip("textutil not available (macOS only)")
	}
	t.Setenv("PATH", filepath.Dir(textutilPath))
	f := writeTempFileExt(t, "{\\rtf1 Hello textutil}", ".rtf")
	_, err = loadRTF(t.Context(), f)
	_ = err
}

// TestLoadHTMLLynx_CmdError covers the cmdErr != nil path in loadHTMLLynx.
func TestLoadHTMLLynx_CmdError(t *testing.T) {
	requireBin(t, "lynx")
	_, err := loadHTMLLynx(t.Context(), "/nonexistent_path_for_lynx_test.html")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "loader html_lynx")
}

// TestLoadDirectory_UnreadableFileInWalk covers the rerr != nil skip path in
// the WalkDir callback (when a file cannot be read after being discovered).
func TestLoadDirectory_UnreadableFileInWalk(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod does not enforce POSIX permission bits on Windows")
	}
	if runtime.GOOS == "windows" {
		t.Skip("permission-based test not reliable on Windows")
	}
	dir := t.TempDir()
	good := filepath.Join(dir, "good.txt")
	require.NoError(t, os.WriteFile(good, []byte("good content"), 0o600))
	bad := filepath.Join(dir, "secret.txt")
	require.NoError(t, os.WriteFile(bad, []byte("secret"), 0o600))
	require.NoError(t, os.Chmod(bad, 0o000))
	t.Cleanup(func() { _ = os.Chmod(bad, 0o600) })

	docs, err := loadDirectory(t.Context(), dir)
	require.NoError(t, err)
	assert.Len(t, docs, 1)
	assert.Contains(t, docs[0].Content, "good content")
}
