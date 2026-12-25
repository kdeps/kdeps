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

package valuetext_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/valuetext"
)

func TestCutKeepsWholeCharacters(t *testing.T) {
	assert.Equal(t, "ab", valuetext.Cut("abc", 2))
	assert.Equal(t, "日", valuetext.Cut("日本", 5), "本 does not fit in 5 bytes")
	assert.Equal(t, "日本", valuetext.Cut("日本", 6))
	assert.Empty(t, valuetext.Cut("日本", 2))
	assert.Equal(t, "日本", valuetext.Cut("日本", -1), "no limit")
	assert.Equal(t, "bc", valuetext.CutTail("abc", 2))
	assert.Equal(t, "本", valuetext.CutTail("日本", 5))
	assert.Equal(t, "日本", valuetext.CutTail("日本", 9))
	assert.Equal(t, "日本", valuetext.CutTail("日本", -1))
}
