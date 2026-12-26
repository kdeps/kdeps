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

package yamlutil_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/yamlutil"
)

func TestMappingHelpers(t *testing.T) {
	t.Parallel()

	var node yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte("a:\n  x: 1\nb: 2\nc: 3"), &node))
	root := node.Content[0]

	known := map[string]bool{"a": true, "b": true}
	assert.Equal(t, []string{"c"}, yamlutil.UnknownKeys(root, known))

	child := yamlutil.ChildValue(root, "b")
	require.NotNil(t, child)
	assert.Equal(t, "2", child.Value)

	mapping := yamlutil.MappingChild(root, "a")
	require.NotNil(t, mapping)
	assert.Equal(t, yaml.MappingNode, mapping.Kind)
	assert.Nil(t, yamlutil.MappingChild(root, "b"))
	assert.Nil(t, yamlutil.MappingChild(root, "missing"))

	assert.Equal(t, []string{"a", "b", "c"}, yamlutil.MappingKeys(root))
}

func TestMappingHelpers_NilAndNonMapping(t *testing.T) {
	t.Parallel()

	assert.Nil(t, yamlutil.ChildValue(nil, "a"))
	assert.Nil(t, yamlutil.MappingKeys(nil))
	assert.Nil(t, yamlutil.MappingKeys(&yaml.Node{Kind: yaml.ScalarNode}))
}

func TestKeepDates(t *testing.T) {
	var doc yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(
		"day: 2026-12-26\nlist: [2026-12-26T10:00:00Z]\nn: 5\ntagged: !!timestamp 2026-12-26\n"), &doc))
	yamlutil.KeepDates(&doc)
	var out map[string]any
	require.NoError(t, doc.Decode(&out))
	assert.Equal(t, "2026-12-26", out["day"])
	assert.Equal(t, []any{"2026-12-26T10:00:00Z"}, out["list"])
	assert.Equal(t, 5, out["n"])
	assert.IsType(t, time.Time{}, out["tagged"])
}
