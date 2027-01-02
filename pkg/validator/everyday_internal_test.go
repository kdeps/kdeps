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

package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnknownComponentMessage_EverydayWord(t *testing.T) {
	t.Setenv("KDEPS_ASSETS_OFFLINE", "1")
	assert.Contains(t, unknownComponentMessage("weather", nil), ". Components for weather: http_request, web_search")
	assert.NotContains(t, unknownComponentMessage("translate", nil), "Components for", "the chat step is no component")
	assert.NotContains(t, unknownComponentMessage("banana", nil), "Components for")
}
