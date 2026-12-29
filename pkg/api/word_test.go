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

package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/office"
)

func writeWord(t *testing.T, args map[string]any) (map[string]any, string) {
	t.Helper()
	out, err := WordWrite(t.Context(), args)
	require.NoError(t, err)
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	data, err := os.ReadFile(got["file_path"].(string))
	require.NoError(t, err)
	text, err := office.Text(data)
	require.NoError(t, err)
	return got, text
}

func TestWordWrite(t *testing.T) {
	template := sheetFixture(t, "invoice.docx")
	path := filepath.Join(t.TempDir(), "new.docx")

	got, text := writeWord(
		t,
		map[string]any{"file_path": path, "content": "# Hi\n\n{{name}}", "template": "", "values": ""},
	)
	assert.Equal(t, map[string]any{"file_path": path}, got)
	assert.Equal(t, "# Hi\n\n{{name}}", text)

	got, text = writeWord(t, map[string]any{
		"file_path": path, "template": template,
		"values": `{"client": {"name": "Ann", "city": "Ede"}, "date": "today", "total": 3, "more": 1,
			"items": [{"name": "Bike", "price": 3}]}`,
	})
	assert.Equal(t, []any{"more"}, got["unused"])
	assert.Contains(t, text, "Dear Ann in Ede")
	assert.Contains(t, text, "| Bike | 3 |")
	before, err := os.ReadFile(path)
	require.NoError(t, err)

	for want, args := range map[string]map[string]any{
		"file_path is required":           {},
		"ends with .docx":                 {"file_path": "a.doc", "content": "x"},
		"give content or template":        {"file_path": path},
		"and not both":                    {"file_path": path, "content": "x", "template": template},
		"values is an object":             {"file_path": path, "template": template, "values": []any{1}},
		"values is not a list or an obje": {"file_path": path, "template": template, "values": "{"},
		"there is no value for it":        {"file_path": path, "template": template},
		"is the template":                 {"file_path": template, "template": template},
		"is not a Word (.docx) file":      {"file_path": path, "template": sheetFixture(t, "orders.xlsx")},
		"none.docx: ":                     {"file_path": path, "template": "none.docx"},
	} {
		_, err = WordWrite(t.Context(), args)
		require.ErrorContains(t, err, want)
	}
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, before, after, "a call that fails leaves the file as it is")

	inNewFolder := filepath.Join(t.TempDir(), "data", "a.docx")
	_, err = WordWrite(t.Context(), map[string]any{"file_path": inNewFolder, "content": "x"})
	require.NoError(t, err, "the folder is made")
	assert.FileExists(t, inNewFolder)
	assert.Equal(t, []string{path, template},
		FilePaths("word_write", map[string]any{"file_path": path, "template": template}))
}

func TestWordWrite_Workspace(t *testing.T) {
	root := t.TempDir()
	t.Setenv(envWorkspaceRoot, root)
	outside := filepath.Join(string(filepath.Separator), "kdeps-not-approved", "offer.docx")
	_, err := WordWrite(t.Context(), map[string]any{
		"file_path": filepath.Join(root, "a.docx"), "template": outside,
	})
	require.ErrorContains(t, err, outside)
	assert.NoFileExists(t, filepath.Join(root, "a.docx"))
}
