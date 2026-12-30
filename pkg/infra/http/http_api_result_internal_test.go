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

package http

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestParseAPIResultMap: only the result of an apiResponse step is an
// envelope. The result of an exec or file step has success and no data, and
// is the data of the reply.
func TestParseAPIResultMap(t *testing.T) {
	_, isEnvelope := parseAPIResultMap(map[string]interface{}{"success": true, "data": "x"})
	assert.True(t, isEnvelope)

	_, isEnvelope = parseAPIResultMap(map[string]interface{}{"success": false, "data": nil})
	assert.True(t, isEnvelope, "an apiResponse with success: false and no value")

	_, isEnvelope = parseAPIResultMap(map[string]interface{}{"success": true, "stdout": "hello\n", "exitCode": 0})
	assert.False(t, isEnvelope, "the result of an exec step")

	_, isEnvelope = parseAPIResultMap(map[string]interface{}{"stdout": "hello\n"})
	assert.False(t, isEnvelope)

	_, isEnvelope = parseAPIResultMap("text")
	assert.False(t, isEnvelope)
}
