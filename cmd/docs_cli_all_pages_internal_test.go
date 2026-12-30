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
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDocsCLIEveryPageNamesRealCommands: each "kdeps ..." command on every
// docs page and in the README is a command that kdeps has, with flags that
// the command has. The CLI reference pages have their own, stricter tests.
func TestDocsCLIEveryPageNamesRealCommands(t *testing.T) {
	root := docsCLIRoot()
	pages := docsCLIAllPages(t)
	found := 0
	for _, page := range pages {
		data, err := os.ReadFile(page)
		require.NoError(t, err)
		rel, _ := filepath.Rel(repoRoot(t), page)
		if strings.HasSuffix(rel, "update-project.md") {
			continue // names the commands that kdeps no longer has
		}
		for line, codes := range docsCLICode(string(data)) {
			for _, code := range codes {
				if docsCLINotACommand(code) {
					continue
				}
				found += docsCLICheckCode(t, root, fmt.Sprintf("%s:%d", rel, line), code)
			}
		}
	}
	assert.Greater(t, found, 1000, "the collector found the commands")
}

// docsCLINotACommand is true for text that starts with "kdeps" and is not a
// command: a comment line of a shell block, output that kdeps prints, and
// kdeps --version, a flag that cobra adds when the command runs.
func docsCLINotACommand(code string) bool {
	trimmed := strings.TrimSpace(code)
	if strings.HasPrefix(trimmed, "#") || strings.Contains(trimmed, "--version") {
		return true
	}
	for _, output := range []string{"kdeps is stopping", "kdeps on linux/"} {
		if strings.Contains(trimmed, output) {
			return true
		}
	}
	return false
}

// docsCLIAllPages returns the README and every Markdown page of the docs.
func docsCLIAllPages(t *testing.T) []string {
	t.Helper()
	docs := filepath.Join(repoRoot(t), "docs", "v2")
	pages := []string{filepath.Join(repoRoot(t), "README.md")}
	require.NoError(t, filepath.WalkDir(docs, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == ".vitepress") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, ".md") {
			pages = append(pages, path)
		}
		return nil
	}))
	return pages
}
