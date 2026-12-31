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

package embedding_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/executor/embedding"
)

func TestDocuments(t *testing.T) {
	db := filepath.Join(t.TempDir(), "store.db")
	run := func(operation string, keep []string, texts ...string) (map[string]any, error) {
		config := &domain.EmbeddingConfig{Operation: operation, DBPath: db, Collection: "site", Keep: keep}
		config.Text = "bike"
		for _, text := range texts {
			config.Documents = append(config.Documents, domain.VectorStoreDocument{
				Content: text, Metadata: map[string]any{"source": "page of " + text},
			})
		}
		got, err := embedding.NewExecutor().Execute(&executor.ExecutionContext{Ctx: context.Background()}, config)
		out, _ := got.(map[string]any)
		return out, err
	}

	got, err := run("upsert", nil, "red bike", "blue bike", "red bike", " ")
	require.NoError(t, err)
	assert.Equal(t, 2, got["count"], "each text one time")

	got, err = run("replace", nil, "blue bike", "green bike")
	require.NoError(t, err)
	assert.Equal(t, []any{2, 1, 1}, []any{got["count"], got["added"], got["removed"]})

	got, err = run("replace", []string{"page of green bike"}, "black bike")
	require.NoError(t, err)
	assert.Equal(t, []any{2, 1, 1}, []any{got["count"], got["added"], got["removed"]})

	_, err = run("replace", nil)
	require.ErrorContains(t, err, `the collection "site" stays as it is`)

	got, err = run("search", nil)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"green bike", "black bike"}, got["results"])
	assert.ElementsMatch(t, []string{"page of green bike", "page of black bike"}, got["sources"])

	got, err = run("index", nil, "white bike")
	require.NoError(t, err)
	assert.Equal(t, 1, got["count"])
}
