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

// Package fileerr says in plain words what a person can do when a file cannot
// be written or read: the disk is full, or the account has no permission.
package fileerr

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// DiskFull reports whether err comes from a disk with no space left, or from a
// quota that is used up.
func DiskFull(err error) bool {
	for _, full := range diskFullErrors() {
		if errors.Is(err, full) {
			return true
		}
	}
	return false
}

// Denied is the full path of what the account may not use, or "": the file or
// folder itself, or for one that is not there, the folder that it goes in.
// A refused port or program is not one: its error has no path of a file.
func Denied(err error) string {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) && errors.Is(pathErr, fs.ErrPermission) {
		return existing(pathErr.Path)
	}
	return ""
}

// existing is path as a full path, or the nearest folder above it that exists.
func existing(path string) string {
	full, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	for {
		if _, err = os.Lstat(full); !errors.Is(err, fs.ErrNotExist) || filepath.Dir(full) == full {
			return full
		}
		full = filepath.Dir(full)
	}
}

// Advice is what a person can do about err, or "" when neither a full disk nor
// a missing permission causes it.
func Advice(err error) string {
	if DiskFull(err) {
		return notices.Text("file.disk_full")
	}
	if path := Denied(err); path != "" {
		return notices.Text("file.denied", "path", path)
	}
	return ""
}
