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
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

func (m *LlamafileManager) Resolve(ctx context.Context, model string) (string, error) {
	kdeps_debug.Log("enter: LlamafileManager.Resolve")
	path, err := m.resolve(ctx, model)
	if err == nil {
		setFileContextSize(path, ContextSizeFor(BackendFile, model))
	}
	return path, err
}

func (m *LlamafileManager) resolve(ctx context.Context, model string) (string, error) {
	if IsRemoteModel(model) {
		return m.download(ctx, model)
	}
	// Check the alias table before falling through to local resolution.
	// Known aliases are converted to their download URL and fetched/cached.
	if url, ok := ResolveLlamafileAlias(model); ok {
		return m.download(ctx, url)
	}
	return m.resolveLocalModel(model)
}

func (m *LlamafileManager) resolveLocalModel(model string) (string, error) {
	if filepath.IsAbs(model) {
		return m.resolveExistingPath(model, "llamafile not found at %s: %w")
	}
	if strings.HasPrefix(model, "./") || strings.HasPrefix(model, "../") {
		return m.resolveRelativeModel(model)
	}
	return m.resolveCachedModel(model)
}

func (m *LlamafileManager) resolveRelativeModel(model string) (string, error) {
	abs, err := filepathAbsFunc(model)
	if err != nil {
		return "", fmt.Errorf("cannot resolve relative path %s: %w", model, err)
	}
	return m.resolveExistingPath(abs, "llamafile not found at %s: %w")
}

func (m *LlamafileManager) resolveCachedModel(model string) (string, error) {
	if model == "" {
		return "", errors.New("model name is empty")
	}
	cached := filepath.Join(m.modelsDir, model)
	if info, err := AppFS.Stat(cached); err != nil || info.IsDir() {
		known := LlamafileAliasNames()
		return "", fmt.Errorf(
			"llamafile %q not found in cache (%s); set model to a URL, full path, or one of: %v",
			model, m.modelsDir, known,
		)
	}
	if isPartialDownload(AppFS, cached) || fileTooSmall(cached, model) {
		return "", fmt.Errorf(
			"llamafile %q is an incomplete download (%s); re-run the download to resume it",
			model, cached,
		)
	}
	return cached, nil
}

func (m *LlamafileManager) resolveExistingPath(path, notFoundFmt string) (string, error) {
	if _, err := AppFS.Stat(path); err != nil {
		return "", fmt.Errorf(notFoundFmt, path, err)
	}
	return path, nil
}

func (m *LlamafileManager) download(ctx context.Context, rawURL string) (string, error) {
	kdeps_debug.Log("enter: LlamafileManager.download")
	return downloadModelFile(ctx, rawURL, "model.llamafile", m.modelsDir, m.logger, AppFS)
}

func writeDownloadToFile(dest string, body io.Reader) error {
	tmp := dest + ".tmp"
	f, err := AppFS.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, llamafileDownloadPerm)
	if err != nil {
		return fmt.Errorf("cannot create temp file %s: %w", tmp, err)
	}

	if _, copyErr := io.Copy(f, body); copyErr != nil {
		_ = f.Close()
		_ = AppFS.Remove(tmp)
		return fmt.Errorf("download write failed: %w", copyErr)
	}
	if closeErr := closeDownloadFile(f); closeErr != nil {
		_ = AppFS.Remove(tmp)
		return fmt.Errorf("failed to close downloaded file: %w", closeErr)
	}

	// A stopped aria2c download leaves a partial file at dest. fileflow.Move
	// does not replace a different file: it picks a new name (dest-1). Remove
	// the partial file first, and fail if the move still names another path.
	_ = AppFS.Remove(dest)
	moved, renameErr := fileflowMoveFunc(tmp, dest)
	if renameErr != nil {
		_ = AppFS.Remove(tmp)
		return fmt.Errorf("failed to move downloaded file: %w", renameErr)
	}
	if moved != dest {
		_ = AppFS.Remove(moved)
		return fmt.Errorf("failed to move downloaded file: %s exists", dest)
	}
	return nil
}

func (m *LlamafileManager) MakeExecutable(path string) error {
	kdeps_debug.Log("enter: LlamafileManager.MakeExecutable")
	info, err := AppFS.Stat(path)
	if err != nil {
		return fmt.Errorf("cannot stat llamafile %s: %w", path, err)
	}
	if info.Mode()&0111 != 0 {
		return nil
	}
	return chmodLlamafile(path, llamafileExecutablePerm)
}
