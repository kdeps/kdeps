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
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package file

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestReadFileInput_RawContent(t *testing.T) {
	inp, err := readFileInput(t.Context(), strings.NewReader("hello world"), nil, "")
	require.NoError(t, err)
	assert.Equal(t, "hello world", inp.Content)
	assert.Empty(t, inp.Path)
}

func TestReadFileInput_JSONWithContent(t *testing.T) {
	json := `{"path":"/tmp/doc.txt","content":"file body"}`
	inp, err := readFileInput(t.Context(), strings.NewReader(json), nil, "")
	require.NoError(t, err)
	assert.Equal(t, "/tmp/doc.txt", inp.Path)
	assert.Equal(t, "file body", inp.Content)
}

func TestReadFileInput_JSONPathOnly_ReadsFile(t *testing.T) {
	// Write a temp file.
	tmp, err := os.CreateTemp("", "kdeps-file-input-*.txt")
	require.NoError(t, err)
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString("file content from disk")
	require.NoError(t, err)
	tmp.Close()

	// Marshal to JSON rather than hand-building the string: on Windows tmp.Name()
	// contains backslashes, which must be escaped to form valid JSON.
	payload, err := json.Marshal(map[string]string{"path": tmp.Name()})
	require.NoError(t, err)
	inp, err := readFileInput(t.Context(), strings.NewReader(string(payload)), nil, "")
	require.NoError(t, err)
	assert.Equal(t, tmp.Name(), inp.Path)
	assert.Equal(t, "file content from disk", inp.Content)
}

func TestReadFileInput_EnvVarPath(t *testing.T) {
	// Write a temp file.
	tmp, err := os.CreateTemp("", "kdeps-file-env-*.txt")
	require.NoError(t, err)
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString("env var content")
	require.NoError(t, err)
	tmp.Close()

	t.Setenv("KDEPS_FILE_PATH", tmp.Name())

	inp, err := readFileInput(t.Context(), strings.NewReader(""), nil, "")
	require.NoError(t, err)
	assert.Equal(t, tmp.Name(), inp.Path)
	assert.Equal(t, "env var content", inp.Content)
}

func TestReadFileInput_ConfigPath(t *testing.T) {
	// Write a temp file.
	tmp, err := os.CreateTemp("", "kdeps-file-cfg-*.txt")
	require.NoError(t, err)
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString("config path content")
	require.NoError(t, err)
	tmp.Close()

	cfg := &domain.InputConfig{
		Sources: []string{domain.InputSourceFile},
		File:    &domain.FileConfig{Path: tmp.Name()},
	}

	inp, err := readFileInput(t.Context(), strings.NewReader(""), cfg, "")
	require.NoError(t, err)
	assert.Equal(t, tmp.Name(), inp.Path)
	assert.Equal(t, "config path content", inp.Content)
}

func TestReadFileInput_EmptyStdin_NoEnv_NoConfig_Error(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")

	_, err := readFileInput(t.Context(), strings.NewReader(""), nil, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no file input provided")
}

func TestReadFileInput_PathNotFound_Error(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")

	json := `{"path":"/nonexistent/path/file.txt"}`
	_, err := readFileInput(t.Context(), strings.NewReader(json), nil, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read file")
}

func TestReadFileInput_ConfigPathNotFound_Error(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")

	cfg := &domain.InputConfig{
		Sources: []string{domain.InputSourceFile},
		File:    &domain.FileConfig{Path: filepath.Join(os.TempDir(), "does-not-exist-kdeps.txt")},
	}

	_, err := readFileInput(t.Context(), strings.NewReader(""), cfg, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read file")
}

func TestReadFileInput_ContentPriority(t *testing.T) {
	// JSON with both path and content: content should be used directly without reading the file.
	json := `{"path":"/nonexistent.txt","content":"inline content wins"}`
	inp, err := readFileInput(t.Context(), strings.NewReader(json), nil, "")
	require.NoError(t, err)
	assert.Equal(t, "inline content wins", inp.Content)
	assert.Equal(t, "/nonexistent.txt", inp.Path)
}

func TestReadFileInput_ArgPath(t *testing.T) {
	// Write a real temp file.
	tmp, err := os.CreateTemp("", "kdeps-file-arg-*.txt")
	require.NoError(t, err)
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString("content from arg")
	require.NoError(t, err)
	tmp.Close()

	// argPath must override empty stdin.
	inp, readErr := readFileInput(t.Context(), strings.NewReader(""), nil, tmp.Name())
	require.NoError(t, readErr)
	assert.Equal(t, tmp.Name(), inp.Path)
	assert.Equal(t, "content from arg", inp.Content)
}

func TestReadFileInput_ArgPath_OverridesEnv(t *testing.T) {
	// Write two temp files.
	argFile, err := os.CreateTemp("", "kdeps-file-arg2-*.txt")
	require.NoError(t, err)
	defer os.Remove(argFile.Name())
	_, err = argFile.WriteString("arg content")
	require.NoError(t, err)
	argFile.Close()

	envFile, err := os.CreateTemp("", "kdeps-file-env2-*.txt")
	require.NoError(t, err)
	defer os.Remove(envFile.Name())
	_, err = envFile.WriteString("env content")
	require.NoError(t, err)
	envFile.Close()

	t.Setenv("KDEPS_FILE_PATH", envFile.Name())

	// argPath must win over KDEPS_FILE_PATH.
	inp, readErr := readFileInput(t.Context(), strings.NewReader(""), nil, argFile.Name())
	require.NoError(t, readErr)
	assert.Equal(t, argFile.Name(), inp.Path)
	assert.Equal(t, "arg content", inp.Content)
}

func TestReadFileInput_ArgPath_NotFound_Error(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")

	_, err := readFileInput(t.Context(), strings.NewReader(""), nil, "/nonexistent/arg/file.txt")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read file")
}

// --- input size guard ---

func writeTempFileOfSize(t *testing.T, n int) string {
	t.Helper()
	tmp, err := os.CreateTemp("", "kdeps-file-size-*.bin")
	require.NoError(t, err)
	defer tmp.Close()
	require.NoError(t, tmp.Truncate(int64(n)))
	t.Cleanup(func() { os.Remove(tmp.Name()) })
	return tmp.Name()
}

func TestReadFileInput_PathOverLimit_Rejected(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")
	t.Setenv("KDEPS_FILE_INPUT_MAX_BYTES", "1024")
	path := writeTempFileOfSize(t, 2048)

	_, err := readFileInput(t.Context(), strings.NewReader(""), nil, path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "over the")
	assert.Contains(t, err.Error(), "KDEPS_FILE_INPUT_MAX_BYTES")
}

func TestReadFileInput_PathAtLimit_Allowed(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")
	t.Setenv("KDEPS_FILE_INPUT_MAX_BYTES", "1024")
	path := writeTempFileOfSize(t, 1024)

	inp, err := readFileInput(t.Context(), strings.NewReader(""), nil, path)
	require.NoError(t, err)
	assert.Len(t, inp.Content, 1024)
}

func TestReadFileInput_PathOverLimit_DisabledByZero(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")
	t.Setenv("KDEPS_FILE_INPUT_MAX_BYTES", "0")
	path := writeTempFileOfSize(t, 2048)

	inp, err := readFileInput(t.Context(), strings.NewReader(""), nil, path)
	require.NoError(t, err)
	assert.Len(t, inp.Content, 2048)
}

func TestReadFileInput_PathOverLimit_InvalidEnvFallsBackToDefault(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")
	t.Setenv("KDEPS_FILE_INPUT_MAX_BYTES", "not-a-number")
	// Small enough to stay well under the 256 MiB default.
	path := writeTempFileOfSize(t, 1024)

	inp, err := readFileInput(t.Context(), strings.NewReader(""), nil, path)
	require.NoError(t, err)
	assert.Len(t, inp.Content, 1024)
}

func TestReadStdinAsFileInput_OverLimit_Rejected(t *testing.T) {
	t.Setenv("KDEPS_FILE_INPUT_MAX_BYTES", "8")

	_, err := readFileInput(t.Context(), strings.NewReader("this is more than eight bytes"), nil, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stdin input exceeds")
}

func TestReadStdinAsFileInput_AtLimit_Allowed(t *testing.T) {
	t.Setenv("KDEPS_FILE_INPUT_MAX_BYTES", "8")

	inp, err := readFileInput(t.Context(), strings.NewReader("12345678"), nil, "")
	require.NoError(t, err)
	assert.Equal(t, "12345678", inp.Content)
}

func TestFormatByteSize(t *testing.T) {
	cases := map[int64]string{
		500:             "500 B",
		2048:            "2.0 KiB",
		5 * 1024 * 1024: "5.0 MiB",
		2 << 30:         "2.0 GiB",
	}
	for n, want := range cases {
		assert.Equal(t, want, formatByteSize(n), "formatByteSize(%d)", n)
	}
}

func TestReadFileInput_OfficeFiles(t *testing.T) {
	t.Setenv("KDEPS_FILE_PATH", "")
	read := func(name string) string {
		inp, err := readFileInput(
			t.Context(),
			strings.NewReader(""),
			nil,
			filepath.Join("..", "..", "office", "testdata", name),
		)
		require.NoError(t, err)
		switch name {
		case "orders.xlsx":
			assert.Contains(t, inp.notice, "3 formulas have no result yet")
			assert.Contains(t, inp.notice, "Not in it: Cities, Old")
		case "orders.xls":
			assert.Contains(t, inp.notice, "kdeps cannot read the text of orders.xls: this is an old Office file")
		default:
			assert.Empty(t, inp.notice)
		}
		return inp.Content
	}
	assert.Contains(t, read("orders.xlsx"), "customer,city,total,date")
	assert.NotContains(t, read("orders.xlsx"), "people", "a sheet with other columns would break the CSV")
	assert.Contains(t, read("contract.docx"), "# Contract")
	assert.NotEmpty(t, read("orders.xls"), "the workflow can use the path")
}
