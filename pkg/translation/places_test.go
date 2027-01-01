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

package translation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/translation"
)

func TestFixedPlaces(t *testing.T) {
	text := "Hi {{name}}, see <b>the [page](https://example.com/a)"
	var parts []string
	for _, place := range translation.FixedPlaces(text) {
		parts = append(parts, text[place[0]:place[1]])
	}
	assert.Contains(t, parts, "{{name}}")
	assert.Contains(t, parts, "<b>")
	assert.Contains(t, parts[len(parts)-1], "https://example.com/a")
	assert.Empty(t, translation.FixedPlaces("plain words"))
}

func TestWordPlaces(t *testing.T) {
	assert.Equal(t, [][]int{{0, 5}, {16, 21}}, translation.WordPlaces("Kdeps, kdepsish kdeps.", " kdeps "))
	assert.Empty(t, translation.WordPlaces("some words", " "))
}
