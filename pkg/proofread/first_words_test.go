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

package proofread

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A word that goes or comes at the start is shown with the word behind it.
func TestApply_ChangesAtTheStart(t *testing.T) {
	_, changes, _ := Rules{}.Apply("The shop is open.", "shop is open.")
	require.NotEmpty(t, changes)
	assert.Equal(t, "The shop", changes[0].Before)
	_, changes, _ = Rules{}.Apply("is open now.", "It is open now.")
	require.NotEmpty(t, changes)
	assert.Equal(t, "is", changes[0].Before)
	assert.Equal(t, "It is", changes[0].After)
}

func TestApply_KeepsTheLineEnds(t *testing.T) {
	text, _, _ := Rules{}.Apply("She have\nbeen here.", "She has been here.")
	assert.Equal(t, "She has\nbeen here.", text)
	text, _, _ = Rules{}.Apply("He has\nwrite it.", "He had written it.")
	assert.Equal(t, "He had\nwritten it.", text)
}
