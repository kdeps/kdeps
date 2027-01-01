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
	"fmt"
	"strings"
	"time"
)

const ruleYears = 5 // that a written rule for summer time is checked with

// zoneName is the name of the time zone of a time. The zone of the computer
// can be without one, and then its definition in the file counts.
func zoneName(at time.Time) string {
	name := at.Location().String()
	if name == "" || knownLocation(name) == nil {
		return "Local time"
	}
	return name
}

// addZone puts the definition of the time zone in the calendar, because
// Outlook needs it.
func (w *writer) addZone(at time.Time) {
	name := zoneName(at)
	for _, c := range w.root.children {
		if c.name == compZone && c.text(paramZone) == name {
			return
		}
	}
	// The zones are before the events, as programs expect.
	w.root.children = append([]*component{zoneComponent(at)}, w.root.children...)
}

func zoneComponent(at time.Time) *component {
	location := at.Location()
	out := &component{name: compZone}
	out.setText(paramZone, zoneName(at))
	found := clockChanges(at.Year(), location)
	if len(found) == 0 {
		_, seconds := at.Zone()
		same := time.Duration(seconds) * time.Second
		always := change{at: date(minZoneYear, time.January, 1), from: same, to: same}
		out.children = append(out.children, zonePartComponent(always))
		return out
	}
	for i, one := range found {
		part := zonePartComponent(one)
		if text := yearlyRule(one, i, location); text != "" {
			part.set(property{name: propRule, value: text})
		}
		out.children = append(out.children, part)
	}
	return out
}

func zonePartComponent(one change) *component {
	name := compStandard
	if one.to > one.from {
		name = compDaylight
	}
	return &component{name: name, props: []property{
		{name: propStart, value: one.at.Format(layoutTime)},
		{name: "TZOFFSETFROM", value: offsetText(one.from)},
		{name: "TZOFFSETTO", value: offsetText(one.to)},
	}}
}

func offsetText(d time.Duration) string {
	sign := "+"
	if d < 0 {
		sign, d = "-", -d
	}
	return fmt.Sprintf("%s%02d%02d", sign, int(d.Hours()), int(d.Minutes())%minutes)
}

// clockChanges are the changes of the clock in a year.
func clockChanges(year int, location *time.Location) []change {
	var out []change
	at := time.Date(year, time.January, 1, 0, 0, 0, 0, location)
	for {
		_, end := at.ZoneBounds()
		if end.IsZero() || end.In(location).Year() > year {
			return out
		}
		_, before := end.Add(-time.Second).In(location).Zone()
		_, after := end.In(location).Zone()
		from, to := time.Duration(before)*time.Second, time.Duration(after)*time.Second
		if from != to {
			out = append(out, change{at: end.UTC().Add(from), from: from, to: to})
		}
		at = end
	}
}

// yearlyRule says when change i of the clock is every year: on the last Sunday
// of March, or on the second one. It is empty when no such rule is correct.
func yearlyRule(one change, i int, location *time.Location) string {
	day := strings.ToUpper(one.at.Weekday().String()[:dayLetters])
	for _, n := range []int{-1, (one.at.Day()-1)/daysOfWeek + 1} {
		text := fmt.Sprintf("FREQ=YEARLY;BYMONTH=%d;BYDAY=%d%s", int(one.at.Month()), n, day)
		rule, err := parseRule(text)
		if err != nil {
			return ""
		}
		dates, err := rule.between(one.at, one.at, date(one.at.Year()+ruleYears, time.January, 1))
		if err == nil && followsRule(dates, i, one.at.Year(), location) {
			return text
		}
	}
	return ""
}

func followsRule(dates []time.Time, i, year int, location *time.Location) bool {
	if len(dates) != ruleYears {
		return false
	}
	for k, at := range dates {
		found := clockChanges(year+k, location)
		if i >= len(found) || !found[i].at.Equal(at) {
			return false
		}
	}
	return true
}
