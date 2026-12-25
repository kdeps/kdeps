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

package expression

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/locale"
)

// zoneAndLanguage reads the last arguments of formatDate and date: a time
// zone, a language, or both in any order.
func zoneAndLanguage(options []string) (*time.Location, *locale.Locale, error) {
	var zone *time.Location
	var names *locale.Locale
	for _, option := range options {
		var err error
		switch {
		case locale.IsCode(option) && names == nil:
			if names, err = locale.Find(option); err != nil {
				return nil, nil, err
			}
		case !locale.IsCode(option) && zone == nil:
			if zone, err = time.LoadLocation(option); err != nil {
				return nil, nil, fmt.Errorf(
					"unknown time zone %q: write a name such as Europe/Amsterdam", option)
			}
		default:
			return nil, nil, errors.New("a date takes one time zone and one language: " +
				"write formatDate(date, 'D MMMM YYYY', 'Europe/Paris', 'fr')")
		}
	}
	return zone, names, nil
}

// namedFormat is the format that long or short stands for in the language, or
// format itself.
func namedFormat(format string, names *locale.Locale) string {
	long, short := "D MMMM YYYY", defaultDateFormat
	if names != nil {
		long, short = names.Long, names.Short
	}
	switch format {
	case "long":
		return long
	case "short":
		return short
	default:
		return format
	}
}

// nameIn is the name of the month or the day, or the word for AM or PM, that
// part p of a format writes, or "" when p is not a name or names is nil.
func nameIn(names *locale.Locale, p datePart, at time.Time, withDay bool) string {
	const noon = 12
	if names == nil || p.layout == "" {
		return ""
	}
	switch p.text {
	case "MMMM":
		if withDay {
			return names.Months[at.Month()-1]
		}
		return names.MonthsAlone[at.Month()-1]
	case "MMM":
		return names.MonthsShort[at.Month()-1]
	case "dddd":
		return names.Days[at.Weekday()]
	case "ddd":
		return names.DaysShort[at.Weekday()]
	case "A", "a":
		return names.DayHalves[at.Hour()/noon]
	default:
		return ""
	}
}

// inEnglish writes the names of a language in text as the English ones that
// time.Parse reads.
func inEnglish(names *locale.Locale, parts []datePart, text string) string {
	if names == nil {
		return text
	}
	month := func(layout string) func(int) string {
		return func(i int) string { return time.Date(0, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC).Format(layout) }
	}
	for _, p := range parts {
		switch p.layout {
		case "January":
			text = replaceName(text, month(p.layout), names.Months, names.MonthsAlone)
		case "Jan":
			text = replaceName(text, month(p.layout), names.MonthsShort, names.Months, names.MonthsAlone)
		case "Monday":
			text = replaceName(text, func(i int) string { return time.Weekday(i).String() }, names.Days)
		case "Mon":
			text = replaceName(text, func(i int) string { return time.Weekday(i).String()[:3] },
				names.DaysShort, names.Days)
		case "PM", "pm":
			text = replaceName(text, func(i int) string { return half(p.layout, i) },
				names.DayHalves)
		}
	}
	return text
}

// replaceName replaces the longest name of the lists that is in text, in
// capitals or not, by the English name with the same place in its list.
func replaceName(text string, english func(int) string, lists ...[]string) string {
	type match struct {
		from, length int
		name         string
	}
	var found []match
	lower := strings.ToLower(text)
	if len(lower) != len(text) { // a letter that has another length in lower case
		lower = text
	}
	for _, list := range lists {
		for i, name := range list {
			if at := strings.Index(lower, strings.ToLower(name)); at >= 0 {
				found = append(found, match{at, len(name), english(i)})
			}
		}
	}
	if len(found) == 0 {
		return text
	}
	best := slices.MaxFunc(found, func(a, b match) int { return cmp.Compare(a.length, b.length) })
	return text[:best.from] + best.name + text[best.from+best.length:]
}

// half is am for 0 and pm for 1, in capitals as layout is.
func half(layout string, i int) string {
	word := []string{"am", "pm"}[i]
	if layout == "PM" {
		return strings.ToUpper(word)
	}
	return word
}
