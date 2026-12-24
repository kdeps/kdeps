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

package executor_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/agent"
)

// TestMemoryComponents: the memory components read and write the memory of the
// project, with no flag and no agent loop.
func TestMemoryComponents(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("KDEPS_COMPONENT_DIR", t.TempDir())
	agent.UseTemporaryMemory(t.TempDir())

	call := func(name, with string) string {
		out, err := runComponentValue(t, name, with)
		require.NoError(t, err, name)
		return fmt.Sprint(out)
	}
	require.Contains(t, call("memory_save", "    key: \"project\"\n    value: \"kdeps\"\n"), "Saved memory entry")
	require.Contains(t, call("memory_search", "    query: \"project\"\n"), "project: kdeps")
	require.Contains(t, call("memory_query", "    query: \"map(memory, .value)\"\n"), "kdeps")
	require.Contains(t, call("memory_delete", "    key: \"project\"\n"), "Deleted memory entry")
	require.NotContains(t, call("memory_query", "    query: \"map(memory, .value)\"\n"), "kdeps")
}
