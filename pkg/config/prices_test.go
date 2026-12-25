// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func pricesConfig(t *testing.T, text string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte(text), 0o600))
	t.Setenv("KDEPS_CONFIG_PATH", file)
	t.Setenv(usage.PricesEnv, "")
	require.NoError(t, os.Unsetenv(usage.PricesEnv))
	return file
}

func TestSetSettings_Prices(t *testing.T) {
	file := pricesConfig(t, "llm:\n  backend: openai # mine\n")
	_, err := config.SetSettings("", []string{"llm.prices.gpt-5.2.input=1.5", "llm.prices.gpt-5.2.output=6"})
	require.NoError(t, err)
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(data), "backend: openai # mine")
	cfg, err := config.LoadStruct()
	require.NoError(t, err)
	assert.Equal(t, map[string]usage.Price{"gpt-5.2": {Input: 1.5, Output: 6}}, cfg.LLM.Prices)

	settings, err := config.SettingsInUse("")
	require.NoError(t, err)
	assert.Contains(t, settings, config.SettingInUse{Path: "llm.prices", Value: "gpt-5.2", Source: "config.yaml"})

	_, err = config.SetSettings("", []string{"llm.prices.gpt-5.2.input="})
	require.NoError(t, err)
	_, err = config.SetSettings("", []string{"llm.prices.gpt-5.2.output=", "llm.prices.none.output="})
	require.NoError(t, err)
	cfg, err = config.LoadStruct()
	require.NoError(t, err)
	assert.Empty(t, cfg.LLM.Prices, "a model with no price is not free")

	for _, bad := range []string{
		"llm.prices=1", "llm.prices.m=1", "llm.prices.m.in=1", "llm.prices.m.input=-1", "llm.prices.m.input=x",
		"llm.prices.m.input=NaN", "llm.prices.m.input=Inf",
	} {
		_, err = config.SetSettings("", []string{bad})
		assert.Error(t, err, bad)
	}
}

func TestPrices_InTheProfileOfAnAgent(t *testing.T) {
	pricesConfig(t, `llm:
  prices:
    m1: {input: 1, output: 2}
    m2: {input: 1, output: 2}
agents:
  shop:
    llm:
      prices:
        m2: {input: 5, output: 6}
`)
	cfg, err := config.LoadStructWithAgent("shop")
	require.NoError(t, err)
	assert.Equal(t, map[string]usage.Price{"m1": {Input: 1, Output: 2}, "m2": {Input: 5, Output: 6}}, cfg.LLM.Prices)
	profile := cfg.Agents["shop"]
	assert.False(t, profile.IsEmptyAgentProfile())
}

func TestValidate_Prices(t *testing.T) {
	pricesConfig(t, "llm:\n")
	cfg := &config.Config{LLM: config.LLMKeys{Prices: map[string]usage.Price{
		"a": {Input: 1, Output: 2}, "b": {Input: 1}, "c": {Output: 1}, "d": {Input: -1, Output: 1}, "free": {},
	}}}
	assert.Equal(t, []string{
		"llm.prices.b has no price for output, so the cost is too low",
		"llm.prices.c has no price for input, so the cost is too low",
		"llm.prices.d is below 0: use USD for 1M tokens",
	}, cfg.Validate(t.TempDir()))
}
