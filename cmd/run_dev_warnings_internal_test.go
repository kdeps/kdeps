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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/infra/http"
)

// misspell changes one text of a file of the project in the current folder.
func misspell(t *testing.T, file, from, to string) {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Contains(t, string(data), from)
	require.NoError(t, os.WriteFile(file, []byte(strings.Replace(string(data), from, to, 1)), 0o644))
}

// kdeps run --dev shows what kdeps validate warns about, with the file and
// the line: when it starts, and for the workflow that a save loaded.
func TestDevWarnings(t *testing.T) {
	shipProject(t)
	response := filepath.Join("resources", "response.yaml")
	workflow, err := ParseWorkflowFile("workflow.yaml")
	require.NoError(t, err)
	assert.Empty(t, devWarnings(workflow, "workflow.yaml", false), "a new project has no warning")
	assert.Empty(t, devWarnings(nil, "workflow.yaml", false))
	var out strings.Builder
	printDevWarnings(&out, workflow, "workflow.yaml")
	assert.Empty(t, out.String())

	misspell(t, response, "get('llm').model", "get('lm').model")
	misspell(t, "workflow.yaml", "portNum:", "portNumber:")
	workflow, err = ParseWorkflowFile("workflow.yaml")
	require.NoError(t, err)

	all := strings.Join(devWarnings(workflow, "workflow.yaml", false), "\n")
	assert.Regexp(t, `resources/response\.yaml:\d+:\d+: get\('lm'\) names no resource; did you mean get\('llm'\)\?`, all)
	assert.Contains(t, all, "unknown key deploy.apiServer.portNumber")

	// The start of every kdeps run prints the unknown key: not a second time.
	printDevWarnings(&out, workflow, "workflow.yaml")
	assert.True(t, strings.HasPrefix(out.String(), "  Warnings (kdeps validate shows them too):\n    resources/response.yaml:"),
		out.String())
	assert.NotContains(t, out.String(), "portNumber")

	server, err := http.NewServer(workflow, nil, nil)
	require.NoError(t, err)
	setupDevMode(server, "workflow.yaml")
	require.NotNil(t, server.Warnings)
	assert.Equal(t, devWarnings(workflow, "workflow.yaml", false), server.Warnings(workflow))
	assert.Empty(t, server.Warnings((*domain.Workflow)(nil)))
}

// kdeps validate does not end with a plain success when it has warnings.
func TestValidate_LastLineCountsTheWarnings(t *testing.T) {
	shipProject(t)
	_, out, err := runNames(t, "validate")
	require.NoError(t, err)
	assert.Contains(t, out, "\nValidation successful!\n")

	response := filepath.Join("resources", "response.yaml")
	misspell(t, response, "get('llm').model", "get('lm').model")
	_, out, err = runNames(t, "validate")
	require.NoError(t, err)
	assert.Contains(t, out, "\nValidation successful, with 1 warning: read it above.\n")

	misspell(t, response, "get('llm').message", "gett('llm').message")
	_, out, err = runNames(t, "validate")
	require.NoError(t, err)
	assert.Contains(t, out, "\nValidation successful, with 2 warnings: read them above.\n")
}
