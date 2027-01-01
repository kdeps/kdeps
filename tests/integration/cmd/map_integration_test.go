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

package cmd_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A person adds a step, sees that nothing reads it, and keeps a diagram in
// the README that a check finds old after the next change.
func TestMap_NewProject(t *testing.T) {
	planEnv(t)
	require.NoError(t, runRoot(t, "add", "http_request", "fetch", "--with", "url=https://example.com"))
	out, err := runRootOut(t, "map")
	require.NoError(t, err)
	assert.Contains(t, out, "Starts with: POST /api/v1/chat, the web page /\nSteps, in the order they run:\n")
	assert.Contains(t, out, "calls http_request    resources/fetch.yaml:2\n            no step reads its result\n")

	out, err = runRootOut(t, "map", "--output", "README.md")
	require.NoError(t, err)
	assert.Equal(t, "Wrote the steps to README.md\n", out)
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	assert.Contains(t, string(readme), `["fetch<br/>calls http_request"]`)
	_, err = runRootOut(t, "map", "--output", "README.md", "--check")
	require.NoError(t, err)

	_, err = runRootOut(t, "rename", "fetch", "page")
	require.NoError(t, err)
	_, err = runRootOut(t, "map", "--output", "README.md", "--check")
	require.ErrorContains(t, err, "README.md does not show the steps as they are now")
}
