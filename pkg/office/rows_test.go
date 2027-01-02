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

package office

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSheetNames(t *testing.T) {
	assert.True(t, SameNames([]string{"a", "b"}, []string{"b", "a"}))
	assert.False(t, SameNames([]string{"a", "b"}, []string{"a", "c"}))
	assert.False(t, SameNames(nil, nil))
	assert.Equal(t, 1, SheetIndex([]string{"Orders", "Sums"}, " sums "))
	assert.Equal(t, -1, SheetIndex([]string{"Orders"}, "Paid"))
}

func TestValuesOfASheet(t *testing.T) {
	text, ok := DateText(46382.5, true, true, false)
	assert.True(t, ok)
	assert.Equal(t, "2026-12-26T12:00:00", text)

	days, clock, ok := DayNumber("2026-12-26T12:00:00")
	assert.True(t, ok)
	assert.True(t, clock)
	assert.InDelta(t, 46382.5, days, 0.0001)

	number, ok := ExactNumber(12)
	assert.True(t, ok)
	assert.Equal(t, "12", number)
	_, ok = ExactNumber("1234567890123456789")
	assert.False(t, ok, "an ID of 19 digits stays a text")
	assert.Equal(t, 3, PlainNumber(3))
	assert.InDelta(t, 3.5, PlainNumber(3.5), 0)
}

func TestCellNames(t *testing.T) {
	column, number := SplitRef(" B12 ")
	assert.Equal(t, []int{1, 12}, []int{column, number})
	column, _ = SplitRef("12")
	assert.Equal(t, -1, column)
	assert.Equal(t, "B12", CellName(12, 1))
}

func TestRowValues_TooManyValues(t *testing.T) {
	_, _, err := SheetWrite{}.RowValues([]any{1, 2, 3}, []string{"a", "b"})
	require.EqualError(t, err, "it has 3 values for 2 columns")
	_, _, err = WriteSheet(nil, SheetWrite{Columns: []string{"a"}, Rows: []any{[]any{1, 2}}})
	require.ErrorContains(t, err, "it has 2 values for 1 columns")
}
