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

package validator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

func TestAnalyze_LaterNeedsItsListener(t *testing.T) {
	step := &domain.Resource{ActionID: "plan", Component: &domain.ComponentCallConfig{
		Name: "later_add", With: map[string]any{"at": "tomorrow 9:00", "text": "x"},
	}}
	chat := &domain.Resource{ActionID: "llm", Chat: &domain.ChatConfig{
		Prompt: "hi", Loop: &domain.ChatLoopConfig{Tools: []string{"later_list"}},
	}}
	for _, r := range []*domain.Resource{step, chat} {
		w := &domain.Workflow{
			Metadata:  domain.WorkflowMetadata{TargetActionID: r.ActionID},
			Resources: []*domain.Resource{r},
		}
		found := func() string {
			for _, issue := range validator.AnalyzeWorkflow(w).Issues {
				if issue.ActionID == r.ActionID && issue.Severity == "error" {
					return issue.Message
				}
			}
			return ""
		}
		assert.Contains(t, found(), "later: {}")
		w.Settings.Input = &domain.InputConfig{Listen: []domain.ListenSpec{{Later: &domain.ListenLaterSpec{}}}}
		assert.NotContains(t, found(), "later: {}")
	}
}

func TestValidateInputConfig_Later(t *testing.T) {
	v := validator.NewWorkflowValidator(nil)
	require.NoError(t, v.ValidateInputConfig(&domain.InputConfig{Listen: []domain.ListenSpec{
		{ID: "r", TTL: "1h", Later: &domain.ListenLaterSpec{Tries: 5}},
	}}))
	require.Error(t, v.ValidateInputConfig(&domain.InputConfig{Listen: []domain.ListenSpec{
		{ID: "r", Later: &domain.ListenLaterSpec{Tries: -1}},
	}}))
}
