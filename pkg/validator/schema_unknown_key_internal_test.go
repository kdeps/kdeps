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

package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A mistyped key gets the closest key the schema allows at that place.
func TestValidateResource_UnknownKeyDidYouMean(t *testing.T) {
	sv, err := NewSchemaValidator()
	require.NoError(t, err)
	err = sv.ValidateResource(map[string]interface{}{
		"actionId": "llm", "name": "LLM",
		"chat": map[string]interface{}{"context": map[string]interface{}{"promt": "hi"}},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `Additional property promt is not allowed; did you mean "prompt"?`)

	err = sv.ValidateResource(map[string]interface{}{
		"actionId": "x", "name": "X", "flow": map[string]interface{}{"requirse": []interface{}{"a"}},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), `did you mean "requires"?`)

	// Far from every key: no guess.
	err = sv.ValidateResource(map[string]interface{}{
		"actionId": "x", "name": "X", "chat": map[string]interface{}{"zzzzzzzz": 1},
	})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "did you mean")
}

func TestAllowedKeys_FollowsRefsAndItems(t *testing.T) {
	doc := map[string]interface{}{
		"definitions": map[string]interface{}{
			"step": map[string]interface{}{"properties": map[string]interface{}{"url": map[string]interface{}{}}},
		},
		"properties": map[string]interface{}{
			"steps": map[string]interface{}{"items": map[string]interface{}{"$ref": "#/definitions/step"}},
			"one": map[string]interface{}{"allOf": []interface{}{
				map[string]interface{}{"properties": map[string]interface{}{"a": map[string]interface{}{}}},
			}},
		},
	}
	assert.Equal(t, []string{"one", "steps"}, allowedKeys(doc, "(root)"))
	assert.Equal(t, []string{"url"}, allowedKeys(doc, "steps.0"))
	assert.Equal(t, []string{"a"}, allowedKeys(doc, "one"))
	assert.Nil(t, allowedKeys(doc, "missing.key"))
	assert.Nil(t, resolveRef(doc, "http://x"))
}
