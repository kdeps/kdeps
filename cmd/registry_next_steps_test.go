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
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestPrintAgentNextSteps(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(t.TempDir(), "config.yaml"))
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv("OPENAI_API_KEY", "")
	dir := placeTree(t, map[string]string{"workflow.yaml": `apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: bot
  version: 1.0.0
  targetActionId: chat
deploy:
  apiServer:
    routes:
      - path: /chat
        methods: [POST]
resources:
  - actionId: chat
    name: Chat
    chat:
      model:
        name: gpt-5-mini
        backend: openai
      context:
        prompt: hello
`})
	_, err := installedWorkflows(dir)
	require.NoError(t, err)
	var out bytes.Buffer
	printAgentNextSteps(&out, "bot", dir)
	assert.Contains(t, out.String(), "Set OPENAI_API_KEY in "+filepath.Join(dir, ".env"))
	assert.Contains(t, out.String(), "kdeps exec bot --dev")

	t.Setenv("OPENAI_API_KEY", "x")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "x")
	out.Reset()
	printAgentNextSteps(&out, "bot", dir)
	assert.NotContains(t, out.String(), "OPENAI_API_KEY")
	assert.NotContains(t, out.String(), "--dev")

	out.Reset()
	printAgentNextSteps(&out, "bot", t.TempDir())
	assert.Contains(t, out.String(), "kdeps exec bot")
}

func TestComponentUsage(t *testing.T) {
	got := componentUsage("greet", []domain.ComponentInput{
		{Name: "who", Type: "string", Required: true, Description: "Who to\ngreet"},
		{Name: "times", Type: "integer", Default: 2},
		{Name: "many", Type: "array", Default: []string{"a", "b"}},
	})
	assert.Equal(t, `component:
    name: greet
    with:
        who: ""  # string, required, Who to greet
        times: 2  # integer, optional
        many: ...  # array, optional
`, got)
	assert.Equal(t, "component:\n    name: x\n", componentUsage("x", nil))

	_, err := componentInputs(t.TempDir())
	require.Error(t, err)
}
