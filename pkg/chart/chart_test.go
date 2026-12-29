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

package chart_test

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/chart"
)

func sales() map[string]any {
	return map[string]any{
		"type": "bar", "title": "Sales in 2026", "x_label": "Month", "y_label": "EUR",
		"labels": []any{"Jan", "Feb", "Mar"},
		"series": []any{
			map[string]any{"name": "Revenue", "values": []any{120.0, 150.0, 90.0}},
			map[string]any{"name": "Cost", "values": []any{80, "95", -20.5}},
		},
	}
}

func svg(t *testing.T, in map[string]any) string {
	t.Helper()
	spec, err := chart.FromMap(in)
	require.NoError(t, err)
	out, err := chart.SVG(spec)
	require.NoError(t, err)
	return out
}

func TestSVG_BarChart(t *testing.T) {
	out := svg(t, sales())
	assert.True(
		t,
		strings.HasPrefix(
			out,
			`<svg xmlns="http://www.w3.org/2000/svg" width="800" height="450" viewBox="0 0 800 450" role="img" aria-label="Sales in 2026"`,
		),
	)
	assert.Contains(t, out, "<title>Sales in 2026</title>")
	for _, word := range []string{">Sales in 2026<", ">Revenue<", ">Cost<", ">Jan<", ">Feb<", ">Mar<", ">Month<", ">EUR<", ">150<", ">-25<", ">0<"} {
		assert.Contains(t, out, word)
	}
	// The page, two colours of the legend, and a bar for each of the six values.
	assert.Equal(t, 1+2+6, strings.Count(out, "<rect "))
	assert.Equal(t, 3+1, strings.Count(out, `fill="#2563eb"`), "three bars and the legend of the first series")
	assert.Contains(t, out, `transform="rotate(-90 `, "the label of the value axis reads upwards")
	assert.True(t, strings.HasSuffix(out, "</svg>\n"))
}

func TestSVG_SameSpecSameText(t *testing.T) {
	assert.Equal(t, svg(t, sales()), svg(t, sales()))
}

func TestSVG_WordsCannotAddElements(t *testing.T) {
	in := sales()
	in["title"] = `</title><script>alert(1)</script>`
	in["labels"] = []any{`"><image href="https://example.com/x.png"/>`, "a & b", "c\x00\x1b'"}
	in["x_label"] = "<foreignObject>"
	out := svg(t, in)
	for _, bad := range []string{"<script", "<image", "<foreignObject", "\x00", "\x1b"} {
		assert.NotContains(t, out, bad)
	}
	assert.Contains(t, out, "&lt;/title&gt;&lt;script&gt;alert(1)&lt;/script&gt;")
	assert.Contains(t, out, "a &amp; b")
	// Only the elements that the package writes itself.
	for _, part := range strings.Split(out, "<")[1:] {
		name := strings.FieldsFunc(part, func(r rune) bool { return r == ' ' || r == '>' || r == '/' })[0]
		assert.Contains(t, []string{"svg", "title", "rect", "text", "polyline", "polygon", "circle"}, name)
	}
}

func TestSVG_EachType(t *testing.T) {
	points := []any{[]any{150, 50}, []any{160.5, 58}, []any{172, 70}}
	cases := map[string]struct {
		in   map[string]any
		want []string
	}{
		"line": {
			map[string]any{"type": "line", "labels": []any{"a", "b", "c"}, "values": []any{1, nil, 3}},
			[]string{"<circle ", ">a<"},
		},
		"line whole": {
			map[string]any{"type": "line", "labels": []any{"a", "b", "c"}, "values": []any{1, 2, 3}},
			[]string{"<polyline ", `stroke-width="2"`},
		},
		"area": {
			map[string]any{
				"type":    "area",
				"stacked": true,
				"series":  map[string]any{"B": []any{1, 2}, "A": []any{3, 4}},
			},
			[]string{`fill-opacity="0.28"`, ">A<", ">B<", ">1<", ">2<"},
		},
		"pie": {
			map[string]any{
				"type":        "pie",
				"labels":      []any{"Chrome", "Safari"},
				"values":      []any{75, 25},
				"show_values": true,
			},
			[]string{">Chrome: 75% (75)<", ">Safari: 25% (25)<", "<polygon "},
		},
		"scatter": {
			map[string]any{"type": "scatter", "series": []any{map[string]any{"name": "A", "points": points}}},
			[]string{"<circle ", ">160<", ">A<"},
		},
		"across": {
			map[string]any{
				"type":        "bar",
				"horizontal":  true,
				"labels":      []any{"A long name of a customer", "B"},
				"values":      []any{1250000, 310000},
				"show_values": true,
			},
			[]string{">A long name of a customer<", ">1.25M<", ">310,000<", ">0.50M<"},
		},
		"stacked": {
			map[string]any{
				"type":    "column",
				"stacked": true,
				"labels":  []any{"Q1"},
				"series":  []any{map[string]any{"values": []any{1}}, map[string]any{"values": []any{2}}},
			},
			[]string{">Series 1<", ">Series 2<", ">3.0<"},
		},
		"small": {
			map[string]any{
				"values": []any{0.12, 0.15},
				"width":  300,
				"height": 200,
				"min":    0.1,
				"colors": []any{"#f00"},
			},
			[]string{`width="300"`, ">0.12<", `fill="#ff0000"`, ">1<", ">2<"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out := svg(t, tc.in)
			for _, want := range tc.want {
				assert.Contains(t, out, want)
			}
		})
	}
}

func TestFromMap_Rows(t *testing.T) {
	rows := []any{
		map[string]any{"month": "Jan", "sales": "1,200", "cost": 800.0, "note": "x"},
		map[string]any{"month": "Feb", "sales": "$1,500", "cost": nil, "note": "y"},
	}
	spec, err := chart.FromMap(map[string]any{"type": "line", "rows": rows, "x": "month", "y": []any{"sales", "cost"}})
	require.NoError(t, err)
	assert.Equal(t, []string{"Jan", "Feb"}, spec.Labels)
	require.Len(t, spec.Series, 2)
	assert.Equal(t, "sales", spec.Series[0].Name)
	assert.Equal(t, []float64{1200, 1500}, spec.Series[0].Values)
	assert.Equal(t, 3, spec.Points(), "a missing value is not a point")

	// With no y: every other column with a number.
	spec, err = chart.FromMap(map[string]any{"rows": rows, "x": "month"})
	require.NoError(t, err)
	require.Len(t, spec.Series, 2)
	assert.Equal(t, "cost", spec.Series[0].Name)
	assert.Equal(t, "sales", spec.Series[1].Name)

	// The rows of a CSV file: the first row has the names.
	table := []any{[]any{"city", "people"}, []any{"Oslo", 700000}, []any{"Bergen", "290000"}}
	spec, err = chart.FromMap(
		map[string]any{"data": table, "x": "city", "y": "people", "kind": "barh", "xLabel": "People"},
	)
	require.NoError(t, err)
	assert.Equal(t, []string{"Oslo", "Bergen"}, spec.Labels)
	assert.True(t, spec.Horizontal)
	assert.Equal(t, "People", spec.XLabel)

	// A scatter chart reads x as numbers.
	xy := []any{map[string]any{"cm": 150, "kg": 50}, map[string]any{"cm": 172, "kg": 70}}
	spec, err = chart.FromMap(map[string]any{"type": "scatter", "rows": xy, "x": "cm", "y": "kg"})
	require.NoError(t, err)
	assert.Equal(t, []float64{150, 172}, spec.Series[0].X)
	assert.Equal(t, "cm", spec.XLabel)
}

func TestFromMap_Errors(t *testing.T) {
	labels := []any{"a", "b"}
	rows := []any{map[string]any{"month": "Jan", "sales": "many"}}
	cases := map[string]struct {
		in   map[string]any
		want string
	}{
		"type": {
			map[string]any{"type": "radar", "values": []any{1}},
			`type "radar" is not a chart: use bar, line, area, pie, scatter`,
		},
		"nothing": {
			map[string]any{"type": "bar"},
			"the chart has no numbers: give labels with series, or rows with x and y",
		},
		"key": {
			map[string]any{"values": []any{1}, "legend": true},
			`"legend" is not a setting of a chart: the settings are type, title, labels`,
		},
		"count": {
			map[string]any{"labels": labels, "values": []any{1}},
			"series 1 has 1 values for 2 labels: give one value for each label",
		},
		"word": {map[string]any{"labels": labels, "values": []any{1, "many"}}, "values: many is not a number"},
		"no x": {
			map[string]any{"rows": rows, "y": "sales"},
			"with rows, x names the column of the labels: the columns are month, sales",
		},
		"wrong x": {
			map[string]any{"rows": rows, "x": "date"},
			`rows has no column "date" for x: the columns are month, sales`,
		},
		"row": {
			map[string]any{"rows": rows, "x": "month", "y": "sales"},
			"row 1: sales is many, which is not a number",
		},
		"x alone": {map[string]any{"x": "month", "values": []any{1}}, "x and y name columns of rows"},
		"both":    {map[string]any{"rows": rows, "x": "month", "values": []any{1}}, "give the numbers one way"},
		"pie negative": {
			map[string]any{"type": "pie", "labels": labels, "values": []any{1, -2}},
			"a pie chart cannot show a negative value (b is -2): use a bar chart",
		},
		"size": {
			map[string]any{"values": []any{1}, "width": 50},
			"width and height are from 200 to 4000 pixels, not 50 by 450",
		},
		"colour": {
			map[string]any{"values": []any{1}, "colors": []any{"blue"}},
			`color "blue" is not a colour: write it as #rrggbb`,
		},
		"limits": {map[string]any{"values": []any{1}, "min": 5, "max": 1}, "min (5) must be less than max (1)"},
		"scatter": {
			map[string]any{"type": "scatter", "series": []any{[]any{1, 2}}},
			"a series of a scatter chart is {name: 'A', points: [[1, 2], [3, 4]]}",
		},
		"all missing": {
			map[string]any{"labels": labels, "values": []any{nil, ""}},
			"every value is missing or not a number",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := chart.FromMap(tc.in)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestPie_ManyPartsBecomeOther(t *testing.T) {
	var labels, values []any
	for i := range 20 {
		labels = append(labels, string(rune('A'+i)))
		values = append(values, i+1)
	}
	spec, err := chart.FromMap(map[string]any{"type": "pie", "labels": labels, "values": values})
	require.NoError(t, err)
	assert.Len(t, spec.Labels, 12)
	assert.Equal(t, "Other", spec.Labels[11])
	assert.Equal(t, "J", spec.Labels[0], "the 11 largest parts keep their order")
	assert.InDelta(t, 45.0, spec.Series[0].Values[11], 0.001, "1 to 9 together")
	assert.Equal(t, []string{"the 9 smallest parts are one part with the name Other"}, spec.Notes)
}

func TestPNG(t *testing.T) {
	for _, kind := range chart.Types() {
		in := sales()
		in["type"] = kind
		in["series"] = []any{
			map[string]any{"name": "Revenue", "values": []any{120.0, 150.0, 90.0}, "x": []any{1, 2, 3}},
		}
		in["width"], in["height"] = 640, 360
		spec, err := chart.FromMap(in)
		require.NoError(t, err, kind)
		data, err := chart.PNG(spec)
		require.NoError(t, err, kind)
		img, err := png.Decode(bytes.NewReader(data))
		require.NoError(t, err, kind)
		assert.Equal(t, 640, img.Bounds().Dx())
		assert.Equal(t, 360, img.Bounds().Dy())
		// The corner is the white page, and the picture has the blue of the first series in it.
		r, g, b, _ := img.At(1, 1).RGBA()
		assert.Equal(t, []uint32{0xffff, 0xffff, 0xffff}, []uint32{r, g, b})
		blue := 0
		for y := range 360 {
			for x := range 640 {
				if r, g, b, _ = img.At(x, y).RGBA(); r>>8 == 0x25 && g>>8 == 0x63 && b>>8 == 0xeb {
					blue++
				}
			}
		}
		assert.Greater(t, blue, 60, kind)
	}
}

func TestChart_ManyValuesAndLongWords(t *testing.T) {
	var labels, values []any
	for i := range 5000 {
		labels = append(labels, strings.Repeat("day ", 20))
		values = append(values, float64(i%97)*1e7)
	}
	spec, err := chart.FromMap(
		map[string]any{
			"type":   "line",
			"title":  strings.Repeat("A very long title ", 30),
			"labels": labels,
			"values": values,
		},
	)
	require.NoError(t, err)
	out, err := chart.SVG(spec)
	require.NoError(t, err)
	assert.Contains(t, out, "…<", "a long title is cut")
	assert.Contains(t, out, ">1.0B<")
	assert.Less(t, strings.Count(out, "<text "), 40, "a label for a few of the 5000 points only")
	_, err = chart.PNG(spec)
	require.NoError(t, err)
}
