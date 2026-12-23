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

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func warningsOf(t *testing.T, yaml string) string {
	t.Helper()
	for _, name := range []string{"OPENAI_API_KEY", "GROQ_API_KEY", "ANTHROPIC_API_KEY", EnvDefaultBackend, envLLMBaseURL} {
		t.Setenv(name, "")
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(yaml), 0o600))
	t.Setenv("KDEPS_CONFIG_PATH", path)
	cfg, err := LoadStruct()
	require.NoError(t, err)
	return strings.Join(cfg.Validate(t.TempDir()), "\n")
}

func TestValidate_ModelSettings(t *testing.T) {
	for name, tc := range map[string]struct{ yaml, want string }{
		"key": {"llm: {baseurl: x}", `unknown llm key "baseurl"; did you mean "base_url"?`},
		"entry key": {"llm: {strategy: token_threshold, models: [{model: a, max_token: 5}]}",
			`unknown key "max_token" in llm.models[0]; did you mean "max_tokens"?`},
		"defaults key": {"resource_defaults: {chat: {temprature: 1}}",
			`unknown key "temprature" in resource_defaults.chat; did you mean "temperature"?`},
		"strategy":        {"llm: {strategy: fallbck, models: [a]}", `"fallbck" is not a valid strategy; did you mean "fallback"?`},
		"strategy values": {"llm: {strategy: nope, models: [a]}", "auto, cost_optimized, fallback, round_robin, token_threshold"},
		"no models":       {"llm: {strategy: fallback}", "llm.models is empty"},
		"entry backend": {"llm: {strategy: fallback, models: [{model: a, backend: opnai}]}",
			`llm.models[0] (a): there is no backend "opnai"; did you mean "openai"?`},
		"entry key missing": {"llm: {strategy: fallback, models: [{model: a, backend: groq}]}",
			"llm.models[0] (a): the groq backend needs a key: set llm.groq_api_key or GROQ_API_KEY"},
		"entry cost": {"llm: {strategy: cost_optimized, openai_api_key: k, models: [{model: a, backend: openai}]}",
			"it has no cost_per_input_token"},
		"backend with a server": {"llm: {backend: opnai, base_url: 'http://own/v1'}", "sends no key to llm.base_url; did you mean \"openai\"?"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Contains(t, warningsOf(t, tc.yaml), tc.want)
		})
	}
}

func TestValidate_GoodModelSettings(t *testing.T) {
	assert.Empty(t, warningsOf(t, `
llm:
  strategy: auto
  groq_api_key: k
  models:
    - llama3.2:1b
    - {model: a, backend: groq, default: true}
    - {model: mine, backend: openai, base_url: "http://own:8000/v1"}
resource_defaults:
  chat: {temperature: 0.2, max_tokens: 100}
  onError: {action: retry, max_retries: 2}
`))
}

func TestLoad_MistypedKeyWithAList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("llm: {modles: [a]}"), 0o600))
	t.Setenv("KDEPS_CONFIG_PATH", path)
	_, err := LoadStruct()
	require.ErrorContains(t, err, `unknown llm key "modles"; did you mean "models"?`)
}
