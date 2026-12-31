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

// Package workdays does the arithmetic of deadlines: working days, months
// that keep the day of the month, the start and the end of a period, and
// opening hours. It reads no clock and no network: holidays are the days
// that the caller gives, or the public holidays of a country.
package workdays

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	daysOfWeek      = 7
	monthsOfQuarter = 3
	monthsOfYear    = 12
	hoursOfDay      = 24
	// mostDays is the largest count of working days to add: 2,700 years.
	mostDays = 1_000_000
	dayKey   = "2006-01-02"
)

// Calendar says which days are not working days.
type Calendar struct {
	// Weekend has the days of the week without work. Nil is Saturday and Sunday.
	Weekend map[time.Weekday]bool
	// Holidays has the days without work, as 2006-01-02.
	Holidays map[string]bool
	// Workdays has the days of a weekend that are working days all the same,
	// as 2006-01-02. A day that is also in Holidays is a holiday.
	Workdays map[string]bool
	// countries are the countries whose holidays are in the calendar.
	countries []Country
}

// NewCalendar makes a calendar from holidays and the names of the weekend
// days ("sat", "Sunday"). No names is Saturday and Sunday.
func NewCalendar(holidays []time.Time, weekend []string) (Calendar, error) {
	c := Calendar{Holidays: make(map[string]bool, len(holidays))}
	for _, h := range holidays {
		c.Holidays[h.Format(dayKey)] = true
	}
	if weekend == nil {
		return c, nil
	}
	c.Weekend = make(map[time.Weekday]bool, len(weekend))
	for _, name := range weekend {
		day, ok := weekdayByName(name)
		if !ok {
			return Calendar{}, fmt.Errorf("%q is not a day of the week: write names such as 'sat' and 'sun'", name)
		}
		c.Weekend[day] = true
	}
	if len(c.Weekend) == daysOfWeek {
		return Calendar{}, errors.New("every day of the week is in the weekend: no day is a working day")
	}
	return c, nil
}

func (c Calendar) weekend(day time.Weekday) bool {
	if c.Weekend == nil {
		return day == time.Saturday || day == time.Sunday
	}
	return c.Weekend[day]
}

// IsWorkingDay reports whether the day of t is not in the weekend and not a
// holiday.
func (c Calendar) IsWorkingDay(t time.Time) bool {
	key := t.Format(dayKey)
	return !c.Holidays[key] && (c.Workdays[key] || !c.weekend(t.Weekday()))
}

// Add gives the time of t on the working day that is days working days after
// t, or before t for days below zero. Zero days gives t when its day is a
// working day, else the next working day.
func (c Calendar) Add(t time.Time, days int) (time.Time, error) {
	if days > mostDays || days < -mostDays {
		return time.Time{}, fmt.Errorf("%d working days is too many: the most is %d", days, mostDays)
	}
	step := 1
	if days < 0 {
		step, days = -1, -days
	}
	for !c.IsWorkingDay(t) && days == 0 {
		t = t.AddDate(0, 0, 1)
	}
	for days > 0 {
		t = t.AddDate(0, 0, step)
		if c.IsWorkingDay(t) {
			days--
		}
	}
	return t, nil
}

// Between counts the working days after the day of from, up to and with the
// day of to: Monday to Friday of one week is 4, as the days between them. It
// is below zero when to is first.
func (c Calendar) Between(from, to time.Time) int {
	to = to.In(from.Location())
	a := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	b := time.Date(to.Year(), to.Month(), to.Day(), 0, 0, 0, 0, time.UTC)
	if b.Before(a) {
		return -c.Between(to, from)
	}
	total := int(math.Round(b.Sub(a).Hours() / hoursOfDay))
	perWeek := 0
	for day := time.Sunday; day <= time.Saturday; day++ {
		if !c.weekend(day) {
			perWeek++
		}
	}
	count := total / daysOfWeek * perWeek
	rest := a.AddDate(0, 0, total/daysOfWeek*daysOfWeek)
	for rest.Before(b) {
		rest = rest.AddDate(0, 0, 1)
		if !c.weekend(rest.Weekday()) {
			count++
		}
	}
	for key := range c.Workdays {
		day, err := time.Parse(dayKey, key)
		if err == nil && day.After(a) && !day.After(b) && c.weekend(day.Weekday()) && !c.Holidays[key] {
			count++
		}
	}
	for key := range c.Holidays {
		day, err := time.Parse(dayKey, key)
		if err == nil && day.After(a) && !day.After(b) && !c.weekend(day.Weekday()) {
			count--
		}
	}
	return count
}

// weekdayByName finds a day of the week by its English name or the first
// two or three letters of it.
func weekdayByName(name string) (time.Weekday, bool) {
	name = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), "."))
	const shortest = 2
	if len(name) < shortest {
		return 0, false
	}
	for day := time.Sunday; day <= time.Saturday; day++ {
		full := strings.ToLower(day.String())
		if name == full || name == full+"s" || (len(name) <= len("thurs") && strings.HasPrefix(full, name)) {
			return day, true
		}
	}
	return 0, false
}

// Weekday finds a day of the week by its English name: "fri", "Friday".
func Weekday(name string) (time.Weekday, bool) { return weekdayByName(name) }

// ISOWeekday is the day of the week from 1, Monday, to 7, Sunday.
func ISOWeekday(t time.Time) int {
	if t.Weekday() == time.Sunday {
		return daysOfWeek
	}
	return int(t.Weekday())
}

// Quarter is the quarter of the year of t, 1 to 4.
func Quarter(t time.Time) int { return (int(t.Month())-1)/monthsOfQuarter + 1 }

// AddMonths adds months and keeps the day of the month. A month that is too
// short gives its last day: one month after 31 January is 28 or 29 February.
func AddMonths(t time.Time, months int) time.Time {
	first := time.Date(t.Year(), t.Month(), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	first = first.AddDate(0, months, 0)
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// unitName is a unit as the functions know it: lower case, no plural s.
func unitName(unit string) string {
	unit = strings.ToLower(strings.TrimSpace(unit))
	if unit == "" {
		return "day"
	}
	return strings.TrimSuffix(unit, "s")
}

// Add adds an amount of a unit to t: seconds, minutes, hours, days, weeks,
// months, quarters or years. Days and longer units move on the calendar, so
// the time of day stays when the clock changes. Months, quarters and years
// take a whole amount.
func Add(t time.Time, amount float64, unit string) (time.Time, error) {
	whole := int(amount)
	isWhole := float64(whole) == amount
	switch name := unitName(unit); name {
	case "second":
		return t.Add(time.Duration(amount * float64(time.Second))), nil
	case "minute":
		return t.Add(time.Duration(amount * float64(time.Minute))), nil
	case "hour":
		return t.Add(time.Duration(amount * float64(time.Hour))), nil
	case "day", "week":
		if name == "week" {
			amount *= daysOfWeek
			whole *= daysOfWeek
		}
		if isWhole {
			return t.AddDate(0, 0, whole), nil
		}
		return t.Add(time.Duration(amount * hoursOfDay * float64(time.Hour))), nil
	case "month", "quarter", "year":
		if !isWhole {
			return time.Time{}, fmt.Errorf(
				"%v %ss is not a whole number: a part of a %s has no fixed length", amount, name, name)
		}
		switch name {
		case "quarter":
			whole *= monthsOfQuarter
		case "year":
			whole *= monthsOfYear
		}
		return AddMonths(t, whole), nil
	}
	return time.Time{}, fmt.Errorf(
		"unknown unit %q: write seconds, minutes, hours, days, weeks, months, quarters or years", unit)
}

// StartOf is the first moment of the period that t is in: an hour, a day, a
// week (from Monday), a month, a quarter or a year.
func StartOf(t time.Time, unit string) (time.Time, error) {
	year, month, day := t.Date()
	zone := t.Location()
	switch unitName(unit) {
	case "minute":
		return t.Truncate(time.Minute), nil
	case "hour":
		return t.Truncate(time.Hour), nil
	case "day":
		return time.Date(year, month, day, 0, 0, 0, 0, zone), nil
	case "week":
		return time.Date(year, month, day-(ISOWeekday(t)-1), 0, 0, 0, 0, zone), nil
	case "month":
		return time.Date(year, month, 1, 0, 0, 0, 0, zone), nil
	case "quarter":
		return time.Date(year, time.Month((Quarter(t)-1)*monthsOfQuarter+1), 1, 0, 0, 0, 0, zone), nil
	case "year":
		return time.Date(year, time.January, 1, 0, 0, 0, 0, zone), nil
	}
	return time.Time{}, fmt.Errorf("unknown unit %q: write hour, day, week, month, quarter or year", unit)
}

// EndOf is the last second of the period that t is in.
func EndOf(t time.Time, unit string) (time.Time, error) {
	start, err := StartOf(t, unit)
	if err != nil {
		return time.Time{}, err
	}
	var next time.Time
	switch unitName(unit) {
	case "minute":
		next = start.Add(time.Minute)
	case "hour":
		next = start.Add(time.Hour)
	case "day":
		next = start.AddDate(0, 0, 1)
	case "week":
		next = start.AddDate(0, 0, daysOfWeek)
	case "month":
		next = start.AddDate(0, 1, 0)
	case "quarter":
		next = start.AddDate(0, monthsOfQuarter, 0)
	default:
		next = start.AddDate(1, 0, 0)
	}
	return next.Add(-time.Second), nil
}
