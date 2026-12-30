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

package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// docsPagePath is a docs page that a file names by its path in the repository.
var docsPagePath = regexp.MustCompile(`docs/v2/[A-Za-z0-9_./-]+\.md`)

// docsPagesNamedIn returns the docs pages that the files below dir name, each
// with the first file that names it.
func docsPagesNamedIn(t *testing.T, root, dir string) map[string]string {
	t.Helper()
	found := map[string]string{}
	err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch filepath.Ext(path) {
		case ".go", ".sh", ".py", ".yml", ".yaml":
		default:
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, _ := filepath.Rel(root, path)
		for _, page := range docsPagePath.FindAllString(string(data), -1) {
			if _, ok := found[page]; !ok {
				found[page] = filepath.ToSlash(rel)
			}
		}
		return nil
	})
	require.NoError(t, err)
	return found
}

// TestDocsPagesReadByTestsExist: a docs page that a test, a script, a
// workflow or the code names by its path is there. A change to docs only
// does not run the full suites, so a page that moves must not break a test
// that reads it without a check that says so.
func TestDocsPagesReadByTestsExist(t *testing.T) {
	root := repoRoot(t)
	total := 0
	for _, dir := range []string{"tests", "scripts", "cmd", "pkg", "tools", ".github"} {
		for page, file := range docsPagesNamedIn(t, root, dir) {
			total++
			_, err := os.Stat(filepath.Join(root, filepath.FromSlash(page)))
			assert.NoErrorf(t, err, "%s names %s, which is not there: did the page move?", file, page)
		}
	}
	require.Positive(t, total, "the collector found the pages")
}

// TestDocsPagesReadByTestsChatWebApp: tests/e2e/test_workflow_chat_web_app.sh
// builds a project from the code blocks of the chat web app page. Each block
// that it takes is on the page, after the sentence that the script looks for.
func TestDocsPagesReadByTestsChatWebApp(t *testing.T) {
	root := repoRoot(t)
	script, err := os.ReadFile(filepath.Join(root, "tests", "e2e", "test_workflow_chat_web_app.sh"))
	require.NoError(t, err)
	path := docsPagePath.FindString(string(script))
	require.NotEmpty(t, path, "the script names its docs page")
	page, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	require.NoError(t, err)
	for _, name := range []string{"workflow.yaml", "resources/chat.yaml", "public/index.html"} {
		require.Containsf(t, string(script), `"`+name+`"`, "the script takes %s from the page", name)
		block := regexp.MustCompile("(?s)Create `" + regexp.QuoteMeta(name) + "`:.*?```\\w+\n(.*?)```")
		m := block.FindStringSubmatch(string(page))
		if assert.NotNilf(t, m, "%s: no code block after \"Create `%s`:\"", path, name) {
			assert.NotEmptyf(t, strings.TrimSpace(m[1]), "%s: the code block of %s is empty", path, name)
		}
	}
}
