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

package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// copyFileCreateFunc creates destination files for copyFile (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var copyFileCreateFunc = os.Create

// filepathRelCopyDirFunc resolves copyDir relative paths (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var filepathRelCopyDirFunc = filepath.Rel

// copyFileCloseFunc closes destination files for copyFile (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var copyFileCloseFunc = func(f *os.File) error { return f.Close() }

// copyFile copies src to dst, creating parent directories as needed.
func copyFile(src, dst string) error {
	kdeps_debug.Log("enter: copyFile")
	if mkErr := os.MkdirAll(filepath.Dir(dst), 0o750); mkErr != nil {
		return fmt.Errorf("mkdir: %w", mkErr)
	}
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open src: %w", err)
	}
	defer in.Close()

	out, err := copyFileCreateFunc(dst)
	if err != nil {
		return fmt.Errorf("create dst: %w", err)
	}
	_, copyErr := io.Copy(out, in)
	if closeErr := copyFileCloseFunc(out); closeErr != nil && copyErr == nil {
		return fmt.Errorf("close dst: %w", closeErr)
	}
	return copyErr
}

// copyDir recursively copies src directory to dst.
func copyDir(src, dst string) error {
	kdeps_debug.Log("enter: copyDir")
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepathRelCopyDirFunc(src, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o750)
		}
		return copyFile(path, target)
	})
}
