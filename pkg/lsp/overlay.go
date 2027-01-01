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

package lsp

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// maxOverlayFiles is the most files of a project that the server links for a
// check of text that is not saved. A larger project is checked as saved.
const maxOverlayFiles = 5000

// notInOverlay are folders that no check reads.
//
//nolint:gochecknoglobals // fixed list
var notInOverlay = []string{".git", "node_modules", ".venv", "__pycache__"}

var errTooLarge = errors.New("the project has too many files to check before a save")

// overlay returns a folder that holds the project of root with the text of
// unsaved (by path from root) in place of those files, and the function that
// removes it. With nothing unsaved it is root itself. The other files are
// links, so a large file costs nothing.
func overlay(root string, unsaved map[string]string) (string, func(), error) {
	if len(unsaved) == 0 {
		return root, func() {}, nil
	}
	tmp, err := os.MkdirTemp("", "kdeps-lsp-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	// The folder keeps its name: a check can show it.
	dir := filepath.Join(tmp, filepath.Base(root))
	files := 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dir, rel)
		if entry.IsDir() {
			if rel != "." && slices.Contains(notInOverlay, entry.Name()) {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o700)
		}
		if _, changed := unsaved[rel]; changed {
			return nil
		}
		if files++; files > maxOverlayFiles {
			return errTooLarge
		}
		return link(path, target)
	})
	if err == nil {
		err = writeTexts(dir, unsaved)
	}
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("copy of the project for a check: %w", err)
	}
	return dir, cleanup, nil
}

// writeTexts writes each text to its path below dir.
func writeTexts(dir string, texts map[string]string) error {
	for rel, text := range texts {
		target := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(target, []byte(text), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// link makes target the same file as path: a hard link, a symbolic link where
// the folders are on two disks, or else a copy.
func link(path, target string) error {
	if os.Link(path, target) == nil {
		return nil
	}
	if abs, err := filepath.Abs(path); err == nil && os.Symlink(abs, target) == nil {
		return nil
	}
	return copyFile(path, target)
}

func copyFile(path, target string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
