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

package executor

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// The resource of a built-in component that calls the kdeps API is not named
// in the error: the step's author wrote component: python. The component is
// named once.
func TestComponentResourceError(t *testing.T) {
	boom := errors.New("boom")
	call := &domain.Resource{ActionID: "fileOperation"}
	call.HTTPClient = &domain.HTTPClientConfig{URL: "http://kdeps.api/apis/tools.kdeps.io/v1/tools/file_ops/call"}
	err := componentResourceError("python", call, boom)
	assert.Equal(t, "python component: boom", err.Error())
	require.ErrorIs(t, err, boom)

	err = componentResourceError("file", call, fmt.Errorf("file: %w", boom))
	assert.Equal(t, "file component: boom", err.Error())
	require.ErrorIs(t, err, boom)

	assert.Equal(t, `component "guarded" resource "step" failed: boom`,
		componentResourceError("guarded", &domain.Resource{ActionID: "step"}, boom).Error())
}

// The LLM configuration line names the override URL when every chat call
// goes there, not the backend whose server is not used.
func TestWithLLMEndpoint(t *testing.T) {
	t.Setenv(llmOverrideURLEnv, "")
	assert.Equal(t, []any{"model", "m", "backend", "file"}, withLLMEndpoint([]any{"model", "m"}, "file"))
	t.Setenv(llmOverrideURLEnv, "http://127.0.0.1:18999/")
	assert.Equal(t, []any{"backend", "override", "url", "http://127.0.0.1:18999"}, withLLMEndpoint(nil, "file"))
}
