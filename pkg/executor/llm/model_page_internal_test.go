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

package llm

import (
	"context"
	"os"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const pageModelURL = "https://huggingface.co/a/b/blob/main/m.llamafile"

// An address that gives a web page or JSON is an error, and no file stays.
func TestDownloadModelFile_WebPageIsNoModel(t *testing.T) {
	fixedLedgerTime(t)
	fs := afero.NewMemMapFs()
	content := ""
	orig := downloadWithResumeFunc
	t.Cleanup(func() { downloadWithResumeFunc = orig })
	downloadWithResumeFunc = func(_ context.Context, dest, _ string) error {
		return afero.WriteFile(fs, dest, []byte(content), 0o600)
	}

	for _, content = range []string{"<!doctype html><html>", "\n  <html>", "\xef\xbb\xbf{\"error\":\"x\"}", "[]"} {
		_, err := downloadModelFile(t.Context(), pageModelURL, "m", "/models", nil, fs)
		require.ErrorContains(t, err, "the address gives a web page or JSON, not a model file: "+pageModelURL, content)
		assert.Contains(t, SetupNextStep(err), "https://huggingface.co/a/b/resolve/main/m.llamafile")
		_, statErr := fs.Stat("/models/m.llamafile")
		require.ErrorIs(t, statErr, os.ErrNotExist)
	}

	// A page that an older kdeps saved as the model is replaced.
	require.NoError(t, afero.WriteFile(fs, "/models/m.llamafile", []byte("<html>"), 0o600))
	content = "MZqFpD weights"
	got, err := downloadModelFile(t.Context(), pageModelURL, "m", "/models", nil, fs)
	require.NoError(t, err)
	data, err := afero.ReadFile(fs, got)
	require.NoError(t, err)
	assert.Equal(t, content, string(data))

	other := &DownloadError{URL: "https://x.test/blob/m.gguf", Page: true}
	assert.Contains(t, other.NextStep(), "not the link of its page")
	require.NoError(t, removePage(fs, "/models/none", pageModelURL))
}
