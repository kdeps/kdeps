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

package barcode_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/barcode"
)

// A camera reads the same text from the lines that kdeps prints.
func TestTerminal_IsReadable(t *testing.T) {
	const link = "http://192.168.178.123:16395/#code=9838f32236a97e6569ba9fee207af63f"
	lines, width, err := barcode.Terminal(link)
	require.NoError(t, err)
	assert.Less(t, width, 50, "it fits a small window")

	const scale = 4
	img := image.NewGray(image.Rect(0, 0, width*scale, len(lines)*2*scale))
	for row, line := range lines {
		assert.True(t, strings.HasPrefix(line, "\x1b["))
		assert.True(t, strings.HasSuffix(line, "\x1b[0m"))
		_, text, _ := strings.Cut(strings.TrimSuffix(line, "\x1b[0m"), "m")
		cells := []rune(text)
		require.Len(t, cells, width)
		for x := range width * scale {
			for y := range 2 * scale {
				cell := cells[x/scale]
				dark := cell == '█' || cell == '▀' && y < scale || cell == '▄' && y >= scale
				c := color.Gray{Y: 255}
				if dark {
					c = color.Gray{}
				}
				img.SetGray(x, row*2*scale+y, c)
			}
		}
	}
	found := barcode.Read(img)
	require.Len(t, found, 1)
	assert.Equal(t, link, found[0].Text)
}

func TestTerminal_TooLong(t *testing.T) {
	_, _, err := barcode.Terminal(strings.Repeat("x", 4000))
	require.Error(t, err)
}
