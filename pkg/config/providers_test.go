package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCloudLLMProviders_MatchesRegistry(t *testing.T) {
	providers := CloudLLMProviders()
	require.Len(t, providers, len(cloudProviderList()))
	for i, p := range providers {
		assert.Equal(t, cloudProviderList()[i].name, p.Name)
		assert.Equal(t, cloudProviderList()[i].yamlKey, p.YAMLKey)
		assert.Equal(t, cloudProviderList()[i].envVar, p.EnvVar)
		assert.Equal(t, cloudProviderList()[i].defaultModel, p.DefaultModel)
	}
}

func TestCloudLLMProviders_DefaultModel(t *testing.T) {
	byName := make(map[string]LLMProvider)
	for _, p := range CloudLLMProviders() {
		byName[p.Name] = p
	}

	// Populated for providers pkg/agent's KnownCloudModels also represents.
	populated := map[string]string{
		"openai":     "gpt-6-luna",
		"anthropic":  "claude-sonnet-5-5",
		"google":     "gemini-3.8-flash",
		"xai":        "grok-4.7",
		"deepseek":   "deepseek-flash",
		"groq":       "openai/gpt-oss-120b",
		"mistral":    "mistral-large-latest",
		"cohere":     "command-a-plus-05-2026",
		"together":   "deepseek-ai/DeepSeek-V4.1-Flash",
		"perplexity": "sonar",
	}
	for name, want := range populated {
		p, ok := byName[name]
		require.True(t, ok, "provider %q missing from registry", name)
		assert.Equal(t, want, p.DefaultModel, "provider %q", name)
	}

	// Left empty: platforms hosting many models with no single canonical
	// default, none of which pkg/agent's own catalog picks either.
	empty := []string{"openrouter", "huggingface", "cloudflare", "maritaca", "ernie", "bedrock", "watsonx"}
	for _, name := range empty {
		p, ok := byName[name]
		require.True(t, ok, "provider %q missing from registry", name)
		assert.Empty(t, p.DefaultModel, "provider %q", name)
	}
}
