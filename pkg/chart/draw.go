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

package chart

import (
	"math"
	"strconv"
	"strings"
)

// rgb is a colour as 0xrrggbb.
type rgb uint32

type pt struct{ x, y float64 }

type anchor int

const (
	start anchor = iota
	middle
	end
)

// canvas is what a chart is drawn with: the SVG text and the PNG picture
// each have one, so that the two look the same.
type canvas interface {
	rect(x, y, w, h float64, fill rgb)
	polygon(points []pt, fill rgb, opacity float64)
	line(points []pt, width float64, stroke rgb)
	circle(x, y, r float64, fill rgb)
	// text writes s with its baseline at y. vertical turns it to read from
	// the bottom to the top, around (x, y).
	text(x, y float64, s string, size float64, bold bool, a anchor, fill rgb, vertical bool)
}

// The colours of a chart.
const (
	white rgb = 0xffffff
	ink   rgb = 0x1b2430
	muted rgb = 0x5c6773
	gridC rgb = 0xe3e7ec
	axisC rgb = 0x8a97a4

	blue   rgb = 0x2563eb
	orange rgb = 0xf59e0b
	green  rgb = 0x16a34a
	red    rgb = 0xdc2626
	purple rgb = 0x7c3aed
	teal   rgb = 0x0891b2
	pink   rgb = 0xdb2777
	stone  rgb = 0x78716c
)

// The sizes of a chart, in pixels.
const (
	pad       = 16.0  // around the chart
	titleSize = 18.0  // letters of the title
	titleGap  = 10.0  // below the title
	titleRise = 3.0   // the baseline of the title above the end of its row
	textSize  = 12.0  // letters of labels and numbers
	smallSize = 11.0  // letters of the number at a mark
	rowHeight = 18.0  // a row of the legend
	maxLabel  = 140.0 // the widest label of a line chart and of the legend
	minLabel  = 48.0  // the room of a label under a narrow bar
	swatch    = 10.0  // the square of a colour in the legend
	swatchGap = 6.0   // between the square and its name
	swatchTop = 2.0   // the square below the top of its row
	legendGap = 16.0  // between two names of the legend
	legendEnd = 4.0   // below the legend
	gap       = 8.0   // between a label and what it names
	tickGap   = 6.0   // between a number of the axis and its line
	halfText  = 4.0   // from the middle of a text to its baseline
	labelDrop = 5.0   // a label under the axis
	labelRoom = 10.0  // between two labels under the axis
	topRoom   = 10.0  // above the highest line
	endRoom   = 14.0  // right of the longest lying bar
	lineGap   = 50.0  // between two lines of the value axis
	tickStep  = 90.0  // between two numbers of a horizontal axis
	minLines  = 3     // lines of the value axis
	maxLines  = 8     //
	minTicks  = 2     // numbers of a horizontal axis
	maxTicks  = 10    //
	barShare  = 0.72  // the part of its room that a group of bars fills
	maxBar    = 90.0  // the widest standing bar
	maxLying  = 60.0  // the thickest lying bar
	barGap    = 1.0   // between two bars of a group
	half      = 0.5
	dot       = 3.0   // radius of a point of a line
	bigDot    = 3.5   // radius of a point of a scatter chart
	manyDots  = 40    // a line with more points has no dots
	stroke    = 2.0   // width of a line
	hair      = 1.0   // width of a line of the axis
	valueRise = 7.0   // the number above a point
	valueRoom = 28.0  // the room that the number at a point needs
	areaShade = 0.28  // an area lets the lines behind it through
	lyingRoom = 0.4   // the part of the width for the labels of lying bars
	maxLying2 = 240.0 // the widest label of a lying bar
	pieRoom   = 0.45  // the part of the width for the names of a pie
	pieShare  = 70.0  // the room for the share next to a name
	pieGap    = 24.0  // between the pie and its names
	minRadius = 40.0  // the smallest pie
	arcStep   = 0.03  // a pie is drawn with a short line for this angle
	cutWidth  = 1.5   // the white line between two parts
	rowText   = 11.0  // the baseline of a name of the pie in its row
	percent   = 100.0
	two       = 2.0
	tiny      = 1e-9
)

func palette() []rgb { return []rgb{blue, orange, green, red, purple, teal, pink, stone} }

func parseColor(s string) (rgb, bool) {
	const short, long = 3, 6
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == short {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != long {
		return 0, false
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return rgb(n), true
}

func (s *Spec) color(i int) rgb {
	if i < len(s.Colors) {
		c, _ := parseColor(s.Colors[i])
		return c
	}
	colors := palette()
	return colors[i%len(colors)]
}

type frame struct{ left, top, right, bottom float64 }

func (f frame) width() float64  { return f.right - f.left }
func (f frame) height() float64 { return f.bottom - f.top }

type painter struct {
	c canvas
	m *measurer
	s *Spec
}

// label writes a small grey text, as the axes have.
func (p *painter) label(x, y float64, s string, a anchor) {
	p.c.text(x, y, s, textSize, false, a, muted, false)
}

func (p *painter) width(s string) float64 { return p.m.width(s, textSize, false) }

// paint draws the chart of a checked spec on the canvas.
func paint(c canvas, m *measurer, s *Spec) {
	p := &painter{c: c, m: m, s: s}
	w, h := float64(s.Width), float64(s.Height)
	c.rect(0, 0, w, h, white)
	top := pad
	if s.Title != "" {
		c.text(
			w/two,
			top+titleSize-titleRise,
			m.fit(s.Title, titleSize, true, w-two*pad),
			titleSize,
			true,
			middle,
			ink,
			false,
		)
		top += titleSize + titleGap
	}
	box := frame{left: pad, top: top, right: w - pad, bottom: h - pad}
	if s.Type == Pie {
		p.pie(box)
		return
	}
	box.top = p.legend(box)
	switch {
	case s.Type == Scatter:
		p.scatter(box)
	case s.Type == Bar && s.Horizontal:
		p.barsAcross(box)
	default:
		p.upright(box)
	}
}

// legend draws a colour and a name for each series, in as many rows as the
// width needs, and returns where the chart starts below it. One series with
// no name has no legend.
func (p *painter) legend(box frame) float64 {
	if len(p.s.Series) == 1 && p.s.Series[0].Name == "" {
		return box.top
	}
	x, y := box.left, box.top
	for i, series := range p.s.Series {
		name := series.Name
		if name == "" {
			name = "Series " + strconv.Itoa(i+1)
		}
		name = p.m.fit(name, textSize, false, maxLabel)
		width := swatch + swatchGap + p.width(name)
		if x > box.left && x+width > box.right {
			x, y = box.left, y+rowHeight
		}
		p.c.rect(x, y+swatchTop, swatch, swatch, p.s.color(i))
		p.c.text(x+swatch+swatchGap, y+rowText, name, textSize, false, start, ink, false)
		x += width + legendGap
	}
	return y + rowHeight + legendEnd
}

// valueRange is the lowest and highest value that the value axis shows.
func (s *Spec) valueRange() (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	see := func(v float64) {
		if !math.IsNaN(v) {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
	}
	if s.Stacked && (s.Type == Bar || s.Type == Area) {
		for i := range s.Labels {
			up, down := s.stackEnds(i)
			see(up)
			see(down)
		}
	} else {
		for _, series := range s.Series {
			for _, v := range series.Values {
				see(v)
			}
		}
	}
	if s.Type == Bar || s.Type == Area || startsNearZero(lo, hi) {
		lo, hi = math.Min(lo, 0), math.Max(hi, 0)
	}
	return widen(lo, hi, s.Min, s.Max)
}

// stackEnds is the top and the bottom of the stack at label i.
func (s *Spec) stackEnds(i int) (float64, float64) {
	up, down := 0.0, 0.0
	for _, series := range s.Series {
		if v := nan0(series.Values[i]); v >= 0 {
			up += v
		} else {
			down += v
		}
	}
	return up, down
}

// startsNearZero says that an axis from lo to hi shows more with 0 on it.
func startsNearZero(lo, hi float64) bool { return lo > 0 && lo < hi/two }

func widen(lo, hi float64, lowest, highest *float64) (float64, float64) {
	if lo == hi {
		if lo == 0 {
			hi = 1
		} else {
			lo, hi = lo-math.Abs(lo)/two, hi+math.Abs(hi)/two
		}
	}
	if lowest != nil && *lowest < hi {
		lo = *lowest
	}
	if highest != nil && *highest > lo {
		hi = *highest
	}
	return lo, hi
}

type scale struct {
	lo, hi, step float64
	ticks        []float64
}

// newScale finds round numbers for about n lines between lo and hi. An end
// that the spec set (fixedLo, fixedHi) stays as it is.
func newScale(lo, hi float64, n int, fixedLo, fixedHi bool) scale {
	const ten = 10
	n = max(n, minTicks)
	rough := (hi - lo) / float64(n)
	power := math.Pow(ten, math.Floor(math.Log10(rough)))
	step := power
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if step = m * power; step >= rough {
			break
		}
	}
	sc := scale{lo: lo, hi: hi, step: step}
	if !fixedLo {
		sc.lo = math.Floor(lo/step+tiny) * step
	}
	if !fixedHi {
		sc.hi = math.Ceil(hi/step-tiny) * step
	}
	for v := math.Ceil(sc.lo/step-tiny) * step; v <= sc.hi+step*tiny; v += step {
		if math.Abs(v) < step*tiny {
			v = 0
		}
		sc.ticks = append(sc.ticks, v)
	}
	return sc
}

// lines is the number of lines for an axis of this length.
func lines(length, between float64, least, most int) int {
	return min(max(int(length/between), least), most)
}

func (sc scale) at(v, from, to float64) float64 {
	v = math.Min(math.Max(v, sc.lo), sc.hi)
	return from + (v-sc.lo)/(sc.hi-sc.lo)*(to-from)
}

func (sc scale) label(v float64) string {
	return formatNumber(v, sc.step, math.Max(math.Abs(sc.lo), math.Abs(sc.hi)))
}

// base is where bars and areas start: 0, or the end of the axis nearest to it.
func (sc scale) base() float64 { return math.Min(math.Max(0, sc.lo), sc.hi) }

const (
	million   = 1e6
	billion   = 1e9
	maxDigits = 6
)

// formatNumber writes v with the digits that step needs, with a comma for
// each thousand, and as 1.5M or 2B when the largest number is that large.
func formatNumber(v, step, largest float64) string {
	const ten, thousand = 10, 3
	if v == 0 {
		return "0"
	}
	unit := ""
	switch {
	case largest >= billion:
		v, step, unit = v/billion, step/billion, "B"
	case largest >= million:
		v, step, unit = v/million, step/million, "M"
	}
	digits := 0
	if step > 0 && step < 1 {
		digits = min(int(math.Ceil(-math.Log10(step)-tiny)), maxDigits)
		// A step such as 0.25 needs one digit more than 0.2.
		if scaled := step * math.Pow(ten, float64(digits)); math.Abs(scaled-math.Round(scaled)) > tiny*million {
			digits++
		}
	}
	out := strconv.FormatFloat(v, 'f', digits, 64)
	whole, rest, _ := strings.Cut(out, ".")
	sign := ""
	if strings.HasPrefix(whole, "-") {
		sign, whole = "-", whole[1:]
	}
	for i := len(whole) - thousand; i > 0; i -= thousand {
		whole = whole[:i] + "," + whole[i:]
	}
	if rest != "" {
		whole += "." + rest
	}
	return sign + whole + unit
}

// valueLabel writes a value next to its mark: at most two digits after the point.
func valueLabel(v float64) string {
	const tenth, hundredth, ten = 0.1, 0.01, 10
	abs := math.Abs(v)
	step := 1.0
	switch {
	case abs >= billion:
		step = billion * hundredth
	case abs >= million:
		step = million * hundredth
	case abs == math.Trunc(abs):
	case math.Abs(v*ten-math.Round(v*ten)) < tiny:
		step = tenth
	default:
		step = hundredth
	}
	return formatNumber(v, step, abs)
}

// axisLabels writes the two axis labels and returns the frame without them
// and without the row of labels under the axis.
func (p *painter) axisLabels(box frame) frame {
	plot := box
	if p.s.XLabel != "" {
		p.label(
			(box.left+box.right)/two,
			box.bottom-titleRise,
			p.m.fit(p.s.XLabel, textSize, false, box.width()),
			middle,
		)
		plot.bottom -= textSize + gap
	}
	plot.bottom -= textSize + labelRoom
	if p.s.YLabel != "" {
		text := p.m.fit(p.s.YLabel, textSize, false, plot.height())
		p.c.text(box.left+textSize, (plot.top+plot.bottom)/two, text, textSize, false, middle, muted, true)
		plot.left += textSize + labelRoom
	}
	return plot
}

// axes draws the lines and numbers of the value axis and the two axis
// labels, and returns the frame of the marks.
func (p *painter) axes(box frame, sc scale) frame {
	box.top += topRoom
	box.right -= gap
	plot := p.axisLabels(box)
	widest := 0.0
	for _, v := range sc.ticks {
		widest = math.Max(widest, p.width(sc.label(v)))
	}
	plot.left += widest + gap
	for _, v := range sc.ticks {
		y := sc.at(v, plot.bottom, plot.top)
		p.c.line([]pt{{plot.left, y}, {plot.right, y}}, hair, gridC)
		p.label(plot.left-tickGap, y+halfText, sc.label(v), end)
	}
	return plot
}

// labelsBelow writes the labels under the bands of an upright chart, and
// leaves labels out when there is no room for each of them.
func (p *painter) labelsBelow(plot frame) {
	n := len(p.s.Labels)
	band := plot.width() / float64(n)
	// The label of a bar stays under its bar. A line has room for a longer
	// label, and shows one label in a few when there are many.
	room := maxLabel
	if p.s.Type == Bar {
		room = math.Max(band-gap, minLabel)
	}
	widest := 0.0
	labels := make([]string, n)
	for i, label := range p.s.Labels {
		labels[i] = p.m.fit(label, textSize, false, room)
		widest = math.Max(widest, p.width(labels[i]))
	}
	every := max(1, int(math.Ceil((widest+labelRoom)/band)))
	for i := 0; i < n; i += every {
		p.label(plot.left+band*(float64(i)+half), plot.bottom+textSize+labelDrop, labels[i], middle)
	}
}

// upright draws bars that stand, lines and areas.
func (p *painter) upright(box frame) {
	s := p.s
	lo, hi := s.valueRange()
	sc := newScale(lo, hi, lines(box.height(), lineGap, minLines, maxLines), s.Min != nil, s.Max != nil)
	plot := p.axes(box, sc)
	band := plot.width() / float64(len(s.Labels))
	y := func(v float64) float64 { return sc.at(v, plot.bottom, plot.top) }
	x := func(i int) float64 { return plot.left + band*(float64(i)+half) }
	p.labelsBelow(plot)
	if s.Type == Bar {
		p.standingBars(band, sc.base(), x, y)
	} else {
		for k := range s.Series {
			p.lineOrArea(k, band, sc.base(), x, y)
		}
	}
	p.c.line([]pt{{plot.left, y(sc.base())}, {plot.right, y(sc.base())}}, hair, axisC)
}

// groups is the number of bars next to each other at one label.
func (s *Spec) groups() int {
	if s.Stacked {
		return 1
	}
	return len(s.Series)
}

// stack keeps where the next bar of a stack starts, above and below the base.
type stack struct{ base, up, down float64 }

func newStack(base float64) *stack { return &stack{base: base, up: base, down: base} }

// span gives the two ends of the bar of value v. A bar that is not stacked
// goes from the base to its value.
func (st *stack) span(v float64, stacked bool) (float64, float64) {
	switch {
	case !stacked:
		return st.base, v
	case v >= 0:
		st.up += v
		return st.up - v, st.up
	default:
		st.down += v
		return st.down - v, st.down
	}
}

func (p *painter) standingBars(band, base float64, x func(int) float64, y func(float64) float64) {
	s := p.s
	groups := float64(s.groups())
	width := math.Min(band*barShare/groups, maxBar)
	for i := range s.Labels {
		st := newStack(base)
		for k, series := range s.Series {
			v := series.Values[i]
			if math.IsNaN(v) {
				continue
			}
			left := x(i) - width*groups/two
			if !s.Stacked {
				left += width * float64(k)
			}
			from, to := st.span(v, s.Stacked)
			top, bottom := math.Min(y(from), y(to)), math.Max(y(from), y(to))
			p.c.rect(left+barGap/two, top, width-barGap, bottom-top, s.color(k))
			if !s.ShowValues || s.Stacked {
				continue
			}
			at := top - halfText
			if v < 0 {
				at = bottom + smallSize + swatchTop
			}
			p.c.text(left+width/two, at, valueLabel(v), smallSize, false, middle, ink, false)
		}
	}
}

// lineOrArea draws series k. A missing value breaks the line. Stacked areas
// lie on the areas of the series before them.
func (p *painter) lineOrArea(k int, band, base float64, x func(int) float64, y func(float64) float64) {
	s := p.s
	stacked := s.Stacked && s.Type == Area
	var run, floor []pt
	flush := func() {
		if s.Type == Area && len(run) > 0 {
			shape := append([]pt(nil), run...)
			for i := len(floor) - 1; i >= 0; i-- {
				shape = append(shape, floor[i])
			}
			p.c.polygon(shape, s.color(k), areaShade)
		}
		switch len(run) {
		case 0:
		case 1:
			p.c.circle(run[0].x, run[0].y, dot, s.color(k))
		default:
			p.c.line(run, stroke, s.color(k))
		}
		run, floor = nil, nil
	}
	for i, v := range s.Series[k].Values {
		from := base
		if stacked {
			from = base + s.below(k, i)
			v = from + nan0(v)
		}
		if math.IsNaN(v) {
			flush()
			continue
		}
		run = append(run, pt{x(i), y(v)})
		floor = append(floor, pt{x(i), y(from)})
	}
	flush()
	if !stacked {
		p.dots(k, band, x, y)
	}
}

// dots draws the points of a line with few points, and their numbers.
func (p *painter) dots(k int, band float64, x func(int) float64, y func(float64) float64) {
	s := p.s
	if len(s.Labels) > manyDots && !s.ShowValues {
		return
	}
	for i, v := range s.Series[k].Values {
		if math.IsNaN(v) {
			continue
		}
		p.c.circle(x(i), y(v), dot, s.color(k))
		if s.ShowValues && band > valueRoom {
			p.c.text(x(i), y(v)-valueRise, valueLabel(v), smallSize, false, middle, ink, false)
		}
	}
}

// below is the sum at label i of the series before series k.
func (s *Spec) below(k, i int) float64 {
	sum := 0.0
	for _, series := range s.Series[:k] {
		sum += nan0(series.Values[i])
	}
	return sum
}

// longestValue is the width of the widest number at a mark.
func (p *painter) longestValue() float64 {
	longest := 0.0
	for _, series := range p.s.Series {
		for _, v := range series.Values {
			if !math.IsNaN(v) {
				longest = math.Max(longest, p.m.width(valueLabel(v), smallSize, false))
			}
		}
	}
	return longest
}

// barsAcross draws bars that lie: the labels are at the left, one below the
// other, which has room for long names.
func (p *painter) barsAcross(box frame) {
	s := p.s
	lo, hi := s.valueRange()
	box.right -= endRoom
	box.top += halfText
	plot := p.axisLabels(box)
	labels := make([]string, len(s.Labels))
	widest := 0.0
	for i, label := range s.Labels {
		labels[i] = p.m.fit(label, textSize, false, math.Min(box.width()*lyingRoom, maxLying2))
		widest = math.Max(widest, p.width(labels[i]))
	}
	plot.left += widest + gap
	if s.ShowValues && !s.Stacked {
		// Room for the number at the end of the longest bar.
		plot.right -= p.longestValue()
		if lo < 0 {
			plot.left += p.longestValue()
		}
	}
	sc := newScale(lo, hi, lines(plot.width(), tickStep, minTicks, maxLines), s.Min != nil, s.Max != nil)
	x := func(v float64) float64 { return sc.at(v, plot.left, plot.right) }
	for _, v := range sc.ticks {
		p.c.line([]pt{{x(v), plot.top}, {x(v), plot.bottom}}, hair, gridC)
		p.label(x(v), plot.bottom+textSize+labelDrop, sc.label(v), middle)
	}
	band := plot.height() / float64(len(labels))
	every := max(1, int(math.Ceil((textSize+titleRise)/band)))
	for i := 0; i < len(labels); i += every {
		p.label(plot.left-gap, plot.top+band*(float64(i)+half)+halfText, labels[i], end)
	}
	p.lyingBars(plot, band, sc.base(), x)
	p.c.line([]pt{{x(sc.base()), plot.top}, {x(sc.base()), plot.bottom}}, hair, axisC)
}

func (p *painter) lyingBars(plot frame, band, base float64, x func(float64) float64) {
	s := p.s
	groups := float64(s.groups())
	height := math.Min(band*barShare/groups, maxLying)
	for i := range s.Labels {
		st := newStack(base)
		for k, series := range s.Series {
			v := series.Values[i]
			if math.IsNaN(v) {
				continue
			}
			top := plot.top + band*(float64(i)+half) - height*groups/two
			if !s.Stacked {
				top += height * float64(k)
			}
			from, to := st.span(v, s.Stacked)
			left, right := math.Min(x(from), x(to)), math.Max(x(from), x(to))
			p.c.rect(left, top+barGap/two, right-left, height-barGap, s.color(k))
			if !s.ShowValues || s.Stacked || height < smallSize {
				continue
			}
			if v < 0 {
				p.c.text(left-halfText, top+height/two+halfText, valueLabel(v), smallSize, false, end, ink, false)
			} else {
				p.c.text(right+halfText, top+height/two+halfText, valueLabel(v), smallSize, false, start, ink, false)
			}
		}
	}
}

// pointRange is the lowest and highest x and y of the points of a scatter chart.
func (s *Spec) pointRange() (float64, float64, float64, float64) {
	xlo, xhi := math.Inf(1), math.Inf(-1)
	ylo, yhi := math.Inf(1), math.Inf(-1)
	for _, series := range s.Series {
		for i := range series.Values {
			xlo, xhi = math.Min(xlo, series.X[i]), math.Max(xhi, series.X[i])
			ylo, yhi = math.Min(ylo, series.Values[i]), math.Max(yhi, series.Values[i])
		}
	}
	if startsNearZero(ylo, yhi) {
		ylo = 0
	}
	if startsNearZero(xlo, xhi) {
		xlo = 0
	}
	ylo, yhi = widen(ylo, yhi, s.Min, s.Max)
	xlo, xhi = widen(xlo, xhi, nil, nil)
	return xlo, xhi, ylo, yhi
}

// scatter draws points with numbers on both axes.
func (p *painter) scatter(box frame) {
	s := p.s
	xlo, xhi, ylo, yhi := s.pointRange()
	ys := newScale(ylo, yhi, lines(box.height(), lineGap, minLines, maxLines), s.Min != nil, s.Max != nil)
	plot := p.axes(box, ys)
	xs := newScale(xlo, xhi, lines(plot.width(), tickStep, minTicks, maxTicks), false, false)
	for _, v := range xs.ticks {
		x := xs.at(v, plot.left, plot.right)
		p.c.line([]pt{{x, plot.top}, {x, plot.bottom}}, hair, gridC)
		p.label(x, plot.bottom+textSize+labelDrop, xs.label(v), middle)
	}
	p.c.line([]pt{{plot.left, plot.bottom}, {plot.right, plot.bottom}}, hair, axisC)
	p.c.line([]pt{{plot.left, plot.top}, {plot.left, plot.bottom}}, hair, axisC)
	for k, series := range s.Series {
		for i, v := range series.Values {
			if v >= ys.lo && v <= ys.hi {
				p.c.circle(
					xs.at(series.X[i], plot.left, plot.right),
					ys.at(v, plot.bottom, plot.top),
					bigDot,
					s.color(k),
				)
			}
		}
	}
}

// pie draws the parts of one series, with a name and a share for each.
func (p *painter) pie(box frame) {
	s := p.s
	values := s.Series[0].Values
	total := 0.0
	for _, v := range values {
		total += nan0(v)
	}
	rows := make([]string, len(values))
	widest := 0.0
	for i, v := range values {
		share := strconv.FormatFloat(nan0(v)/total*percent, 'f', 1, 64)
		rows[i] = p.m.fit(
			s.Labels[i],
			textSize,
			false,
			box.width()*pieRoom-pieShare,
		) + ": " + strings.TrimSuffix(
			share,
			".0",
		) + "%"
		if s.ShowValues {
			rows[i] += " (" + valueLabel(nan0(v)) + ")"
		}
		widest = math.Max(widest, p.width(rows[i]))
	}
	names := widest + swatch + swatchGap + pieGap
	radius := math.Max(math.Min(box.width()-names, box.height())/two, minRadius)
	cx, cy := box.left+(box.width()-names)/two, (box.top+box.bottom)/two
	p.parts(cx, cy, radius, values, total)
	x := cx + radius + pieGap
	y := math.Max(box.top, cy-float64(len(rows))*rowHeight/two)
	for i, row := range rows {
		p.c.rect(x, y+swatchTop, swatch, swatch, s.color(i))
		p.c.text(x+swatch+swatchGap, y+rowText, row, textSize, false, start, ink, false)
		y += rowHeight
	}
}

// parts draws the parts of a pie from the top, clockwise, and a white line
// between two parts.
func (p *painter) parts(cx, cy, radius float64, values []float64, total float64) {
	const turn = two * math.Pi
	edge := func(a float64) pt { return pt{cx + radius*math.Cos(a), cy + radius*math.Sin(a)} }
	angle := -math.Pi / two
	var cuts []float64
	for i, v := range values {
		sweep := nan0(v) / total * turn
		if sweep <= 0 {
			continue
		}
		shape := []pt{{cx, cy}}
		steps := max(minTicks, int(math.Ceil(sweep/arcStep)))
		for k := 0; k <= steps; k++ {
			shape = append(shape, edge(angle+sweep*float64(k)/float64(steps)))
		}
		if sweep >= turn-tiny {
			shape = shape[1:] // the whole circle
		} else {
			cuts = append(cuts, angle)
		}
		p.c.polygon(shape, p.s.color(i), 1)
		angle += sweep
	}
	for _, a := range cuts {
		p.c.line([]pt{{cx, cy}, edge(a)}, cutWidth, white)
	}
}
