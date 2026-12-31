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

package executor

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// The usage report counts the steps by type, and takes no name of a step.
func TestStepTypes_CountsByTypeOnly(t *testing.T) {
	wf := &domain.Workflow{Resources: []*domain.Resource{
		{ActionID: "secret-ask", Chat: &domain.ChatConfig{}},
		{ActionID: "secret-ask-again", Chat: &domain.ChatConfig{}},
		{ActionID: "secret-fetch", HTTPClient: &domain.HTTPClientConfig{}},
		{ActionID: "nothing"},
	}}
	counts := stepTypes(wf)
	assert.Equal(t, map[string]int{domain.ResourceTypeChat: 2, domain.ResourceTypeHTTPClient: 1}, counts)
	assert.Empty(t, stepTypes(&domain.Workflow{}))
}
