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

package executor_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/executor"
)

func TestResponseText(t *testing.T) {
	answer := func(data any, headers any) map[string]interface{} {
		return map[string]interface{}{
			"success": true, "data": data, "_meta": map[string]interface{}{"headers": headers},
		}
	}
	text, isText := executor.ResponseText(
		answer("<h1>Hi</h1>", map[string]interface{}{"content-type": "Text/HTML; charset=utf-8"}),
	)
	assert.True(t, isText)
	assert.Equal(t, "<h1>Hi</h1>", text)

	_, isText = executor.ResponseText(answer("a,b\n", map[string]string{"Content-Type": "text/csv"}))
	assert.True(t, isText)

	failed := answer("<h1>No</h1>", map[string]string{"Content-Type": "text/html"})
	failed["success"] = false
	for name, result := range map[string]any{
		"JSON":                  answer("{}", map[string]string{"Content-Type": "application/json; charset=utf-8"}),
		"an object":             answer(map[string]any{"a": 1}, map[string]string{"Content-Type": "text/html"}),
		"no content type":       answer("text", map[string]interface{}{"X-Other": "1", "Content-Type": 7}),
		"an empty type":         answer("text", map[string]string{"Content-Type": " "}),
		"no headers":            answer("text", nil),
		"no meta":               map[string]interface{}{"data": "text"},
		"a text":                "text",
		"nothing":               nil,
		"an answer that failed": failed,
	} {
		_, isText = executor.ResponseText(result)
		assert.False(t, isText, name)
	}
}
