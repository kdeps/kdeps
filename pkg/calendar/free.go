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

package calendar

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Span is a period of time.
type Span struct {
	Start time.Time
	End   time.Time
}

// Hours are the parts of a day when an appointment is possible, on the days of
// the week in Days.
type Hours struct {
	Parts [][2]time.Duration
	Days  []time.Weekday
}

// FreeSearch says which free time to look for.
type FreeSearch struct {
	From, To time.Time
	// Length is how long the appointment takes.
	Length time.Duration
	// Step is the time between two starts, counted from the start of the hours.
	Step time.Duration
	// Gap stays free before and after each event.
	Gap   time.Duration
	Hours Hours
}

// ParseHours reads "09:00-12:30, 13:00-17:00".
func ParseHours(text string) ([][2]time.Duration, error) {
	var out [][2]time.Duration
	for part := range strings.SplitSeq(text, ",") {
		first, last, found := strings.Cut(strings.ReplaceAll(part, " ", ""), "-")
		start, err := timeOfDay(first)
		end, endErr := timeOfDay(last)
		if !found || err != nil || endErr != nil || end <= start {
			return nil, fmt.Errorf("%q is not a part of a day, such as 09:00-17:00", strings.TrimSpace(part))
		}
		out = append(out, [2]time.Duration{start, end})
	}
	slices.SortFunc(out, func(a, b [2]time.Duration) int { return int(a[0] - b[0]) })
	return out, nil
}

func timeOfDay(text string) (time.Duration, error) {
	if text == "24:00" {
		return hoursOfDay * time.Hour, nil
	}
	at, err := time.Parse("15:04", text)
	if err != nil {
		return 0, err
	}
	return time.Duration(at.Hour())*time.Hour + time.Duration(at.Minute())*time.Minute, nil
}

// ParseDays reads the days of the week: "mon-fri", "mon, wed" or "all".
func ParseDays(text string) ([]time.Weekday, error) {
	bad := errors.New("weekdays: write days such as mon-fri, or mon, wed, sat, or all")
	var out []time.Weekday
	for part := range strings.SplitSeq(strings.ToUpper(text), ",") {
		part = strings.ReplaceAll(part, " ", "")
		if part == "ALL" {
			part = "MON-SUN"
		}
		first, last, isRange := strings.Cut(part, "-")
		if !isRange {
			last = first
		}
		if len(first) < 2 || len(last) < 2 {
			return nil, bad
		}
		day, ok := weekdayOf(first[:2])
		end, endOK := weekdayOf(last[:2])
		if !ok || !endOK {
			return nil, bad
		}
		out = append(out, day)
		for day != end {
			day = (day + 1) % daysOfWeek
			out = append(out, day)
		}
	}
	return out, nil
}

// Free gives the times when an appointment fits between the busy ones. It
// stops after limit times, and reports whether there are more.
func Free(search FreeSearch, busy []Event, limit int) ([]Span, bool) {
	taken := taken(busy, search.Gap)
	var out []Span
	for day := search.From; day.Before(search.To); day = onDay(day, hoursOfDay*time.Hour) {
		if !slices.Contains(search.Hours.Days, day.Weekday()) {
			continue
		}
		for _, one := range search.offers(day) {
			if clash(taken, one) {
				continue
			}
			if len(out) == limit {
				return out, true
			}
			out = append(out, one)
		}
	}
	return out, false
}

// offers are the times of a day in the hours and in the period.
func (s FreeSearch) offers(day time.Time) []Span {
	var out []Span
	for _, part := range s.Hours.Parts {
		end := onDay(day, part[1])
		if end.After(s.To) {
			end = s.To
		}
		for at := part[0]; ; at += s.Step {
			one := Span{Start: onDay(day, at)}
			one.End = one.Start.Add(s.Length)
			if one.End.After(end) {
				break
			}
			if !one.Start.Before(s.From) {
				out = append(out, one)
			}
		}
	}
	return out
}

// onDay is a time of the clock on the day.
func onDay(day time.Time, at time.Duration) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, int(at/time.Minute), 0, 0, day.Location())
}

// taken are the busy periods with the gap around them, in order and joined.
func taken(busy []Event, gap time.Duration) []Span {
	var all []Span
	for _, e := range busy {
		if !e.Free && e.End.After(e.Start) {
			all = append(all, Span{Start: e.Start.Add(-gap), End: e.End.Add(gap)})
		}
	}
	slices.SortFunc(all, func(a, b Span) int { return a.Start.Compare(b.Start) })
	var out []Span
	for _, one := range all {
		if last := len(out) - 1; last >= 0 && !one.Start.After(out[last].End) {
			if one.End.After(out[last].End) {
				out[last].End = one.End
			}
			continue
		}
		out = append(out, one)
	}
	return out
}

func clash(taken []Span, one Span) bool {
	i, _ := slices.BinarySearchFunc(taken, one.Start, func(s Span, start time.Time) int {
		if s.End.After(start) {
			return 1
		}
		return -1
	})
	return i < len(taken) && taken[i].Start.Before(one.End)
}
