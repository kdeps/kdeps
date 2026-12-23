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

package llm

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

// stepRunner is a tool executor that keeps the last step it ran.
type stepRunner struct {
	step *domain.Resource
	err  error
}

func (s *stepRunner) ExecuteResource(r *domain.Resource, _ *executor.ExecutionContext) (interface{}, error) {
	s.step = r
	return map[string]interface{}{"price": 5}, s.err
}

// A mocked call of a component tool runs the component with the arguments as
// plain with: values, and its result is the answer.
func TestExecute_MockToolCalls(t *testing.T) {
	ctx, err := executor.NewExecutionContext(t.Context(), &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "w"},
		Components: map[string]*domain.Component{"shipping": {
			Interface: &domain.ComponentInterface{Inputs: []domain.ComponentInput{
				{Name: "country", Type: "string", Required: true},
			}},
		}},
	})
	require.NoError(t, err)
	run := &stepRunner{}
	e := NewExecutor("")
	chat := &domain.ChatConfig{
		Model: "fake", ComponentTools: []string{"shipping"},
		MockCalls: []domain.MockToolCall{{Name: "shipping", Arguments: map[string]any{"country": "NL"}}},
	}
	_, err = e.Execute(ctx, chat)
	require.ErrorContains(t, err, "tool executor not available")

	e.SetToolExecutor(run)
	out, err := e.Execute(ctx, chat)
	require.NoError(t, err)
	assert.JSONEq(t, `{"price": 5}`, out.(map[string]any)["message"].(map[string]any)["content"].(string))
	assert.Equal(t, &domain.ComponentCallConfig{
		Name: "shipping", With: map[string]interface{}{"country": "NL"}, Literal: true,
	}, run.step.Component)

	run.err = errors.New("boom")
	_, err = e.Execute(ctx, chat)
	require.ErrorContains(t, err, "mock: tool call shipping: tool component execution failed: boom")

	chat.MockCalls[0].Name = "other"
	_, err = e.Execute(ctx, chat)
	require.ErrorContains(t, err, `tool "other" not found`)
}
