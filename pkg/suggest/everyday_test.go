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

package suggest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

func TestEveryday(t *testing.T) {
	for text, want := range map[string]struct{ word, step string }{
		"weather":          {"weather", "http_request"},
		"Spreadsheets":     {"spreadsheet", "sheet_read"},
		"Google Sheets":    {"google sheet", "google_sheet_read"},
		"currencies":       {"currency", "http_request"},
		"inboxes":          {"inbox", "email_send"},
		"send-an-email":    {"email", "email_send"},
		"read_pdf":         {"pdf", "load_document"},
		"pull request":     {"pull request", "github_read"},
		"emial":            {"email", "email_send"},
		"postgrse":         {"postgres", "sql"},
		"Summarise my day": {"summarize", "chat"},
	} {
		task, word, ok := suggest.Everyday(text)
		require.True(t, ok, text)
		assert.Equal(t, want.word, word, text)
		assert.Equal(t, want.step, task.Steps[0], text)
	}
	for _, text := range []string{"", "banana", "zz", "emal", "xweather", "nosuch"} {
		_, _, ok := suggest.Everyday(text)
		assert.False(t, ok, text)
	}
}

// Every step that the table names is a component of kdeps, and every word is
// there one time: the second task with it would never be found.
func TestTasks_NameComponentsThatExist(t *testing.T) {
	seen := map[string]bool{}
	for _, task := range suggest.Tasks() {
		require.NotEmpty(t, task.Words)
		assert.NotEmpty(t, append(task.Steps, task.Explain)[0], task.Words)
		for _, word := range task.Words {
			assert.False(t, seen[word], "%s is in two tasks", word)
			seen[word] = true
		}
		for _, step := range task.Steps {
			if step == "chat" {
				continue
			}
			_, err := os.Stat(filepath.Join("..", "..", "assets", "components", step))
			require.NoError(t, err)
		}
	}
}
