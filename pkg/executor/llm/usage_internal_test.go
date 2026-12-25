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
package llm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/llms"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func answered(info map[string]any) *llms.ContentResponse {
	return &llms.ContentResponse{Choices: []*llms.ContentChoice{{Content: "a b c", GenerationInfo: info}}}
}

func TestReportedUsage_OfEachProvider(t *testing.T) {
	for name, tc := range map[string]struct {
		info map[string]any
		want usage.Call
	}{
		"openai": {
			map[string]any{"PromptTokens": 100, "CompletionTokens": 20, "TotalTokens": 120, "PromptCachedTokens": 60},
			usage.Call{Input: 100, Cached: 60, Output: 20},
		},
		"anthropic counts its prompt cache beside the input": {
			map[string]any{
				"InputTokens": 10, "OutputTokens": 20, "CacheReadInputTokens": 60, "CacheCreationInputTokens": 30,
			},
			usage.Call{Input: 100, Cached: 60, Output: 20},
		},
		"gemini leaves the thinking out of the answer": {
			map[string]any{
				"PromptTokens": int32(100), "CompletionTokens": int32(20), "TotalTokens": int32(170),
				"CacheReadInputTokens": int32(40),
			},
			usage.Call{Input: 100, Cached: 40, Output: 70},
		},
		"none": {nil, usage.Call{}},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, tc.want, reportedUsage(answered(tc.info))) })
	}
	assert.Zero(t, reportedUsage(nil))
}

func TestGenerateAccounted_CountsForTheStep(t *testing.T) {
	ctx, meter := usage.WithMeter(t.Context())
	cfg := &domain.ChatConfig{Model: "m", Backend: "openai", Step: "ask"}
	_, err := generateAccounted(ctx, cfg, nil, func(context.Context) (*llms.ContentResponse, error) {
		return answered(map[string]any{"PromptTokens": 7, "CompletionTokens": 3}), nil
	})
	require.NoError(t, err)
	assert.Equal(t, usage.Totals{Calls: 1, Input: 7, Output: 3, Model: "m", NoPrice: true}, meter.Step("ask"))

	_, err = generateAccounted(
		ctx,
		cfg,
		nil,
		func(context.Context) (*llms.ContentResponse, error) { return answered(nil), nil },
	)
	require.NoError(t, err)
	assert.True(t, meter.Step("ask").Estimated, "a provider that reports nothing gets an estimate")
}
