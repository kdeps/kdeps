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

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestMissingModels_LeavesOutComponents(t *testing.T) {
	for _, name := range []string{"KDEPS_LLM_MODELS", "KDEPS_LLM_ROUTER", "KDEPS_LLM_OVERRIDE_URL"} {
		t.Setenv(name, "")
	}
	t.Setenv("KDEPS_DEFAULT_BACKEND", "ollama")
	own := &domain.Resource{ActionID: "ask", Chat: &domain.ChatConfig{}}
	planned := &domain.Resource{ActionID: "plan", Chat: &domain.ChatConfig{}}
	wf := &domain.Workflow{
		Resources:  []*domain.Resource{own, planned},
		Components: map[string]*domain.Component{"autopilot": {Resources: []*domain.Resource{planned}}},
	}
	got := missingModels([]*domain.Workflow{nil, wf})
	require.Len(t, got, 1)
	assert.Equal(t, "ask", got[0].name)
	assert.Contains(t, got[0].text, "ask: no model configured for the ollama backend")
}
