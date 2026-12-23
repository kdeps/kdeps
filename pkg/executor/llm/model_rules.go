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

package llm

import (
	"encoding/json"
	"regexp"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
)

// isOpenAIReasoningModel reports whether model is an OpenAI model that thinks
// before it answers: the o series, and GPT-5 and later.
func isOpenAIReasoningModel(model string) bool {
	return openAIReasoningModel.MatchString(model)
}

var (
	openAIReasoningModel = regexp.MustCompile(`(?i)^(o\d|gpt-([5-9]|\d\d))`)

	// toolsWithoutReasoning are the models that call functions through the
	// Chat Completions API only with reasoning_effort none. GPT-6.1 and later
	// do not know that level.
	toolsWithoutReasoning = regexp.MustCompile(`(?i)^gpt-(5\.6|6-(sol|luna))(-|$)`)
)

const (
	fieldReasoningEffort = "reasoning_effort"
	reasoningEffortNone  = "none"
)

// claudeWithoutSampling are the Claude models that refuse temperature, top_p
// and top_k.
var claudeWithoutSampling = regexp.MustCompile(`(?i)^claude-(opus-4-[7-9]|(opus|sonnet|fable|mythos)-[5-9])`)

// maxAnthropicDefault is max_tokens of a chat that sets none. Anthropic
// requires the field, and its thinking counts too, so langchaingo's 2048 cuts
// longer answers.
const maxAnthropicDefault = 16000

// anthropicSampling is cfg with settings that the Claude model accepts.
func anthropicSampling(cfg *domain.ChatConfig) *domain.ChatConfig {
	call := *cfg
	if call.MaxTokens == nil && call.MaxLength == nil {
		limit := maxAnthropicDefault
		if known := ModelMaxOutputTokens(cfg.Model); known > 0 {
			limit = min(limit, known)
		}
		call.MaxTokens = &limit
	}
	if claudeWithoutSampling.MatchString(cfg.Model) && (cfg.Temperature != nil || cfg.TopP != nil || cfg.TopK != nil) {
		warnSamplingLeftOut(cfg.Model)
		call.Temperature, call.TopP, call.TopK = nil, nil, nil
	}
	return &call
}

func warnSamplingLeftOut(model string) {
	kdepslog.Warn("The model does not accept temperature, topP and topK, so kdeps leaves them out", "model", model)
}

// reasoningModelRules makes a request fit OpenAI's rules for its reasoning
// models. langchaingo knows these rules only up to GPT-5, and it sends
// temperature 0 for a chat that sets none.
func reasoningModelRules(cfg *domain.ChatConfig) func(map[string]json.RawMessage) {
	return func(payload map[string]json.RawMessage) {
		effort := ""
		if raw, ok := payload[fieldReasoningEffort]; ok {
			_ = json.Unmarshal(raw, &effort)
		}
		if effort == "" && cfg.Thinking != nil {
			effort = string(thinkingEffort(cfg.Thinking.Mode, backendOpenAI))
		}
		if effort == "" && len(payload["tools"]) > 0 && toolsWithoutReasoning.MatchString(cfg.Model) {
			effort = reasoningEffortNone
		}
		if effort != "" {
			payload[fieldReasoningEffort], _ = json.Marshal(effort)
		}
		if effort != reasoningEffortNone && cfg.Temperature != nil {
			warnSamplingLeftOut(cfg.Model)
		}
		if effort != reasoningEffortNone || cfg.Temperature == nil {
			delete(payload, "temperature")
		}
		if effort != reasoningEffortNone {
			delete(payload, "top_p")
		}
	}
}
