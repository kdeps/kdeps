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

package config

import (
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const textEditSample = `# header
llm:
  # -- keys --
  # openai_api_key: ""
  # anthropic_api_key: ""

# reference
# agents:
#   bot:
#     llm:
#       anthropic_api_key: sk-ant-agent
`

func TestSetScalarInText_UncommentsExample(t *testing.T) {
	out, ok := setScalarInText(textEditSample, "llm", "anthropic_api_key", "k1")
	require.True(t, ok)
	assert.Contains(t, out, "  # openai_api_key: \"\"\n  anthropic_api_key: \"k1\"\n")
	assert.Contains(t, out, "#       anthropic_api_key: sk-ant-agent", "the reference example stays")
	assert.True(t, scalarReadsBack(out, "llm", "anthropic_api_key", "k1"))

	again, ok := setScalarInText(out, "llm", "anthropic_api_key", "k2")
	require.True(t, ok)
	assert.Contains(t, again, "  anthropic_api_key: \"k2\"\n")
	assert.NotContains(t, again, "k1")
}

func TestSetScalarInText_TopLevelKeepsComments(t *testing.T) {
	out, ok := setScalarInText(textEditSample, "", "api_auth_token", "tok")
	require.True(t, ok)
	assert.Contains(t, out, "  # anthropic_api_key: \"\"\n", "indented comments stay indented")
	assert.Contains(t, out, "api_auth_token: \"tok\"\n")
	assert.True(t, scalarReadsBack(out, "", "api_auth_token", "tok"))
}

func TestSetScalarInText_NoParentAndInline(t *testing.T) {
	out, ok := setScalarInText("a: 1\n", "llm", "backend", "openai")
	require.True(t, ok)
	assert.Equal(t, "a: 1\nllm:\n  backend: \"openai\"\n", out)

	_, ok = setScalarInText("llm: {backend: x}\n", "llm", "backend", "y")
	assert.False(t, ok)

	out, ok = setScalarInText("llm:\n  backend: \"x\"\n  models_dir: d\n", "llm", "models_dir", "e")
	require.True(t, ok)
	assert.Equal(t, "llm:\n  backend: \"x\"\n  models_dir: \"e\"\n", out)
}

func TestEditScalar_FallsBackOnInline(t *testing.T) {
	saved := AppFS
	t.Cleanup(func() { AppFS = saved })
	AppFS = afero.NewMemMapFs()
	path := filepath.Join("/h", "config.yaml")
	require.NoError(t, afero.WriteFile(AppFS, path, []byte("llm: {backend: x}\n"), 0o600))
	require.NoError(t, injectNestedScalar(path, "llm", "backend", "y"))
	data, err := afero.ReadFile(AppFS, path)
	require.NoError(t, err)
	assert.True(t, scalarReadsBack(string(data), "llm", "backend", "y"))
}

func TestSetScalarInText_TopLevelLeavesReferenceExample(t *testing.T) {
	in := "llm:\n  backend: x\n\n# api_auth_token: \"${API_AUTH_TOKEN}\"\n"
	out, ok := setScalarInText(in, "", "api_auth_token", "tok")
	require.True(t, ok)
	assert.Equal(t, in[:len(in)-1]+"\napi_auth_token: \"tok\"\n", out)
}
