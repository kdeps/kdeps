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

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func TestUsageLimits_InContainersAndChecks(t *testing.T) {
	t.Setenv(usage.PricesEnv, `{"m1": {"input": 1, "output": 2}}`)
	t.Setenv(usage.DirEnv, "off")
	wf := &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "shop", Version: "1.0.0"}}
	wf.Resources = []*domain.Resource{
		{ActionID: "a", Chat: &domain.ChatConfig{Model: "m1", Backend: "openai"}},
		{ActionID: "b", Chat: &domain.ChatConfig{Model: "m2", Backend: "openai"}},
		{ActionID: "c", Chat: &domain.ChatConfig{Model: "m3", Backend: "ollama"}},
		{ActionID: "d"},
	}
	assert.Empty(t, usageLimitEnv(wf))
	assert.Empty(t, usageLimitWarnings(wf))
	assert.NotContains(t, dockerComposeBody(t.TempDir(), wf), "shop-usage")
	require.NoError(t, checkUsageLimits(wf))

	wf.Settings.Limits = &domain.LimitsConfig{Cost: &domain.UsageLimit[float64]{Month: 5}}
	require.ErrorContains(t, checkUsageLimits(wf), usage.DirEnv)
	warnings := usageLimitWarnings(wf)
	require.Len(t, warnings, 1)
	assert.Equal(t, "b", warnings[0].ActionID)
	assert.Contains(t, warnings[0].Message, "llm.prices.m2.input")
	compose := dockerComposeBody(t.TempDir(), wf)
	assert.Contains(t, compose, "- 'KDEPS_USAGE_DIR=/app/usage'")
	assert.Contains(t, compose, `- 'KDEPS_LLM_PRICES={"m1"`)
	assert.Contains(t, compose, `- "shop-usage:/app/usage"`)
}
