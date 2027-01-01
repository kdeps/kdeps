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

// Package chart draws a bar, line, area, pie or scatter chart from numbers,
// as SVG text or as a PNG picture. It needs no other program.
package chart

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// The types of chart.
const (
	Bar     = "bar"
	Line    = "line"
	Area    = "area"
	Pie     = "pie"
	Scatter = "scatter"
)

// The limits of a chart.
const (
	defaultWidth  = 800
	defaultHeight = 450
	minSize       = 200
	maxSize       = 4000
	maxSeries     = 24
	maxPoints     = 20000
	maxPieParts   = 12
)

// Series is one row of numbers with a name. A bar, line, area or pie chart
// reads Values, one for each label (NaN is a missing value). A scatter chart
// reads X and Values, one pair for each point.
type Series struct {
	Name   string
	Values []float64
	X      []float64
}

// Spec says what to draw.
type Spec struct {
	Type       string
	Title      string
	XLabel     string
	YLabel     string
	Labels     []string
	Series     []Series
	Stacked    bool
	Horizontal bool
	ShowValues bool
	Width      int
	Height     int
	Colors     []string
	Min        *float64
	Max        *float64
	// Notes is what the chart had to change, such as the parts of a pie that
	// went into "Other". Check fills it.
	Notes []string
}

// Types lists the types in the order of the docs.
func Types() []string { return []string{Bar, Line, Area, Pie, Scatter} }

// Points is the number of values that the chart shows.
func (s *Spec) Points() int {
	n := 0
	for _, series := range s.Series {
		for _, v := range series.Values {
			if !math.IsNaN(v) {
				n++
			}
		}
	}
	return n
}

// Check fills the defaults and says what is wrong with the spec, in words
// for the person or the model that wrote it.
// normalizeType maps chart type aliases onto the five chart types.
func (s *Spec) normalizeType() error {
	s.Type = strings.ToLower(strings.TrimSpace(s.Type))
	switch s.Type {
	case "":
		s.Type = Bar
	case "column", "columns", "bars", "histogram":
		s.Type = Bar
	case "barh", "horizontal_bar", "horizontalbar", "hbar":
		s.Type, s.Horizontal = Bar, true
	case "lines", "spline", "timeseries":
		s.Type = Line
	case "donut", "doughnut":
		s.Type = Pie
	case "points", "dots", "xy":
		s.Type = Scatter
	case Bar, Line, Area, Pie, Scatter:
	default:
		return fmt.Errorf("type %q is not a chart: use %s", s.Type, strings.Join(Types(), ", "))
	}
	return nil
}

func (s *Spec) Check() error {
	if err := s.normalizeType(); err != nil {
		return err
	}
	if s.Width == 0 {
		s.Width = defaultWidth
	}
	if s.Height == 0 {
		s.Height = defaultHeight
	}
	if s.Width < minSize || s.Width > maxSize || s.Height < minSize || s.Height > maxSize {
		return fmt.Errorf(
			"width and height are from %d to %d pixels, not %d by %d",
			minSize,
			maxSize,
			s.Width,
			s.Height,
		)
	}
	if len(s.Series) == 0 {
		return errors.New("the chart has no numbers: give labels with series, or rows with x and y")
	}
	if len(s.Series) > maxSeries {
		return fmt.Errorf("the chart has %d series, and the most is %d", len(s.Series), maxSeries)
	}
	if s.Min != nil && s.Max != nil && *s.Min >= *s.Max {
		return fmt.Errorf("min (%v) must be less than max (%v)", *s.Min, *s.Max)
	}
	for _, c := range s.Colors {
		if _, ok := parseColor(c); !ok {
			return fmt.Errorf("color %q is not a colour: write it as #rrggbb, such as #2563eb", c)
		}
	}
	if s.Type == Scatter {
		return s.checkScatter()
	}
	return s.checkLabelled()
}

func (s *Spec) checkScatter() error {
	total := 0
	for i := range s.Series {
		series := &s.Series[i]
		if len(series.X) != len(series.Values) {
			return fmt.Errorf(
				"series %s has %d x values and %d y values",
				seriesName(series.Name, i),
				len(series.X),
				len(series.Values),
			)
		}
		kept := 0
		for j := range series.Values {
			if finite(series.X[j]) && finite(series.Values[j]) {
				series.X[kept], series.Values[kept] = series.X[j], series.Values[j]
				kept++
			}
		}
		series.X, series.Values = series.X[:kept], series.Values[:kept]
		total += kept
	}
	if total == 0 {
		return errors.New(
			"a scatter chart needs points: give each series points [[x, y], ...], or rows with x and y of numbers",
		)
	}
	if total > maxPoints {
		return fmt.Errorf("the chart has %d points, and the most is %d", total, maxPoints)
	}
	return nil
}

func (s *Spec) checkLabelled() error {
	longest := len(s.Labels)
	for _, series := range s.Series {
		longest = max(longest, len(series.Values))
	}
	if longest == 0 || s.Points() == 0 {
		return errors.New("the chart has no numbers: every value is missing or not a number")
	}
	if longest*len(s.Series) > maxPoints {
		return fmt.Errorf("the chart has %d values, and the most is %d", longest*len(s.Series), maxPoints)
	}
	if len(s.Labels) > 0 {
		for i, series := range s.Series {
			if len(series.Values) != len(s.Labels) {
				return fmt.Errorf("series %s has %d values for %d labels: give one value for each label",
					seriesName(series.Name, i), len(series.Values), len(s.Labels))
			}
		}
	}
	for len(s.Labels) < longest {
		s.Labels = append(s.Labels, strconv.Itoa(len(s.Labels)+1))
	}
	for i := range s.Series {
		for len(s.Series[i].Values) < longest {
			s.Series[i].Values = append(s.Series[i].Values, math.NaN())
		}
		for j, v := range s.Series[i].Values {
			if math.IsInf(v, 0) {
				s.Series[i].Values[j] = math.NaN()
			}
		}
	}
	if s.Type == Pie {
		return s.checkPie()
	}
	return nil
}

// checkPie keeps one series with no negative values, and puts the smallest
// parts of a pie with many parts into "Other".
func (s *Spec) checkPie() error {
	if len(s.Series) > 1 {
		s.Notes = append(s.Notes, fmt.Sprintf("a pie chart shows one series: it shows %s, and not the other %d",
			seriesName(s.Series[0].Name, 0), len(s.Series)-1))
		s.Series = s.Series[:1]
	}
	values := s.Series[0].Values
	total := 0.0
	for i, v := range values {
		if v < 0 {
			return fmt.Errorf("a pie chart cannot show a negative value (%s is %v): use a bar chart", s.Labels[i], v)
		}
		if !math.IsNaN(v) {
			total += v
		}
	}
	if total <= 0 {
		return errors.New("a pie chart needs a value above zero")
	}
	if len(values) <= maxPieParts {
		return nil
	}
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return nan0(values[order[a]]) > nan0(values[order[b]]) })
	keep := append([]int(nil), order[:maxPieParts-1]...)
	sort.Ints(keep)
	labels := make([]string, 0, maxPieParts)
	parts := make([]float64, 0, maxPieParts)
	kept := 0.0
	for _, i := range keep {
		labels = append(labels, s.Labels[i])
		parts = append(parts, values[i])
		kept += nan0(values[i])
	}
	s.Notes = append(
		s.Notes,
		fmt.Sprintf("the %d smallest parts are one part with the name Other", len(values)-len(keep)),
	)
	labels = append(labels, "Other")
	parts = append(parts, total-kept)
	s.Labels, s.Series[0].Values = labels, parts
	return nil
}

func seriesName(name string, index int) string {
	if name != "" {
		return strconv.Quote(name)
	}
	return strconv.Itoa(index + 1)
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func nan0(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return v
}
