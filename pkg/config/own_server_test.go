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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultBaseURL_BelongsToTheDefaultBackend(t *testing.T) {
	t.Setenv(envLLMBaseURL, "http://own:8000/v1")
	t.Setenv(EnvDefaultBackend, "openai")
	assert.Equal(t, "http://own:8000/v1", DefaultBaseURL("openai"))
	assert.Empty(t, DefaultBaseURL("groq"))
	t.Setenv(EnvDefaultBackend, "")
	assert.Equal(t, "http://own:8000/v1", DefaultBaseURL("groq"))
}

func TestServerBaseURL(t *testing.T) {
	for raw, want := range map[string]string{
		"":                                    "",
		"http://own:8000":                     "http://own:8000/v1",
		"http://own:8000/":                    "http://own:8000/v1",
		"http://own:8000/v1/":                 "http://own:8000/v1",
		"http://own/v1/chat/completions":      "http://own/v1",
		"https://gw.example/openai/deploy/v2": "https://gw.example/openai/deploy/v2",
	} {
		assert.Equal(t, want, ServerBaseURL(raw), raw)
	}
}

func TestProviderToken(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	_, err := ProviderToken("openai", "")
	require.ErrorContains(t, err, "OPENAI_API_KEY")
	_, err = ProviderToken("openai", "https://api.openai.com/v1")
	require.ErrorContains(t, err, "OPENAI_API_KEY", "the address of the provider itself")
	_, err = ProviderToken("anthropic", "https://api.anthropic.com")
	require.ErrorContains(t, err, "ANTHROPIC_API_KEY")
	key, err := ProviderToken("openai", "http://own:8000")
	require.NoError(t, err)
	assert.Equal(t, "no-key", key)
	t.Setenv("OPENAI_API_KEY", "sk-x")
	key, err = ProviderToken("openai", "http://own:8000")
	require.NoError(t, err)
	assert.Equal(t, "sk-x", key)
}

func TestOwnServerNeedsNoKey(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv(EnvDefaultBackend, "")
	t.Setenv(envLLMBaseURL, "")
	own := &Config{LLM: LLMKeys{Backend: "openai", BaseURL: "http://own:8000/v1"}}
	src, _ := LLMKeySource(own, "openai")
	assert.Equal(t, SourceConfig, src)
	src, _ = LLMKeySource(own, "groq")
	assert.Equal(t, SourceMissing, src)
	src, _ = LLMKeySource(&Config{LLM: LLMKeys{Backend: "openai"}}, "openai")
	assert.Equal(t, SourceMissing, src)
}
