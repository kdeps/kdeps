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

package validator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

func modelIssues(t *testing.T, chat domain.ChatConfig) []string {
	t.Helper()
	t.Setenv("KDEPS_DEFAULT_BACKEND", "openai")
	chat.Prompt = "hi"
	wa := validator.AnalyzeWorkflow(&domain.Workflow{
		Metadata:  domain.WorkflowMetadata{Name: "w", TargetActionID: "llm"},
		Resources: []*domain.Resource{{ActionID: "llm", Chat: &chat}},
	})
	var out []string
	for _, issue := range wa.Issues {
		out = append(out, issue.String())
	}
	return out
}

func TestDetectModelMistakes(t *testing.T) {
	for name, tc := range map[string]struct {
		chat domain.ChatConfig
		want string
	}{
		"backend":        {domain.ChatConfig{Backend: "antropic"}, `[error] llm: chat.model.backend: there is no backend "antropic"; did you mean "anthropic"?`},
		"timeout":        {domain.ChatConfig{Timeout: "60sec"}, `[error] llm: chat.model.timeout: "60sec" is not a duration`},
		"cache":          {domain.ChatConfig{Cache: "1 hour"}, `[error] llm: chat.model.cache: "1 hour" is not a duration such as 30s, 5m, 1h or 7d`},
		"parser":         {domain.ChatConfig{OutputParser: "bolean"}, `there is no parser "bolean"; did you mean "boolean"?`},
		"parser value":   {domain.ChatConfig{OutputParser: "enum"}, "enum needs a value after a colon, such as enum:red,blue"},
		"parser regex":   {domain.ChatConfig{OutputParser: "regex:("}, "missing closing )"},
		"parser labels":  {domain.ChatConfig{OutputParser: "regex_dict:city"}, "needs key=Label pairs"},
		"parser combine": {domain.ChatConfig{OutputParser: "combining:boolean,nope"}, `there is no parser "nope"`},
		"schema":         {domain.ChatConfig{JSONSchema: map[string]any{"type": "objekt"}}, "chat.harness.output.schema is not a JSON schema"},
		"embeddings": {domain.ChatConfig{FewShotEmbeddingModel: "m", FewShot: []domain.ScenarioItem{{Prompt: "a"}}},
			"[warning] llm: chat.fewShot.embeddingModel has no effect without selectK"},
	} {
		t.Run(name, func(t *testing.T) {
			issues := modelIssues(t, tc.chat)
			require.Len(t, issues, 1)
			assert.Contains(t, issues[0], tc.want)
		})
	}
}

func TestDetectModelMistakes_ValidSettings(t *testing.T) {
	for _, chat := range []domain.ChatConfig{
		{Backend: "anthropic", Timeout: "60s", Cache: "7d", OutputParser: "simple"},
		{Backend: "{{ get('b') }}", Timeout: "{{ get('t') }}", Cache: "{{ get('c') }}", OutputParser: "enum:a,b"},
		{Backend: "vllm", BaseURL: "http://own:8000/v1", OutputParser: `regex:(?P<year>\d{4})`},
		{Backend: "system", OutputParser: "combining:boolean,regex_dict:city=City"},
		{Backend: "local", JSONSchema: map[string]any{"type": "object"}},
	} {
		assert.Empty(t, modelIssues(t, chat))
	}
}
