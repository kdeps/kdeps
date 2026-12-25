// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package usage

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// group is what a report groups e by, and false for an unknown name.
func (e Entry) group(name string) (string, bool) {
	switch name {
	case "agent":
		return e.Agent, true
	case "client":
		return e.Client, true
	case "day":
		return e.Time.Local().Format(time.DateOnly), true
	case "model":
		return e.Model, true
	case "month":
		return e.Time.Local().Format("2006-01"), true
	case "step":
		return e.Step, true
	}
	return "", false
}

// Groupings is what a report can group by.
func Groupings() []string { return []string{"agent", "client", "day", "model", "month", "step"} }

// DefaultBy is how a report groups when nobody says.
const DefaultBy = "agent,model"

// DefaultSince is how far a report goes back when nobody says.
const DefaultSince = "30d"

// Query selects calls of the history and says how to add them up.
type Query struct {
	// Since is today, month, a number of days (7d) or a date (2026-12-01).
	Since string
	// By is the grouping, comma-separated.
	By string
	// Agent keeps only the calls of this agent, also those that it made for
	// another agent.
	Agent string
}

// Row is the total of one group.
type Row struct {
	Group []string
	Totals
}

// Report is the usage since a time, in groups.
type Report struct {
	Since time.Time
	By    []string
	Rows  []Row
	Total Totals
	// NoPrice is the models that have no price.
	NoPrice []string
}

// NewReport adds up the calls in dir that q selects.
func NewReport(dir string, q Query, now time.Time) (Report, error) {
	since, err := ParseSince(cmp.Or(q.Since, DefaultSince), now)
	if err != nil {
		return Report{}, err
	}
	by := strings.Split(cmp.Or(strings.ReplaceAll(q.By, " ", ""), DefaultBy), ",")
	for _, name := range by {
		if !slices.Contains(Groupings(), name) {
			return Report{}, fmt.Errorf("cannot group by %q (use %s)%s",
				name, strings.Join(Groupings(), ", "), suggest.Hint(name, Groupings()))
		}
	}
	entries, err := History(dir, since)
	if err != nil {
		return Report{}, err
	}
	report := Report{Since: since, By: by}
	rows := map[string]int{}
	for _, e := range entries {
		if q.Agent != "" && !e.by(q.Agent) {
			continue
		}
		report.Total = report.Total.plus(e.call(), e.Cost)
		if e.Cost == nil && !slices.Contains(report.NoPrice, e.Model) {
			report.NoPrice = append(report.NoPrice, e.Model)
		}
		group := make([]string, len(by))
		for i, name := range by {
			group[i], _ = e.group(name)
		}
		key := strings.Join(group, "\x00")
		at, ok := rows[key]
		if !ok {
			at = len(report.Rows)
			rows[key] = at
			report.Rows = append(report.Rows, Row{Group: group})
		}
		report.Rows[at].Totals = report.Rows[at].plus(e.call(), e.Cost)
	}
	slices.SortFunc(report.Rows, func(a, b Row) int { return slices.Compare(a.Group, b.Group) })
	slices.Sort(report.NoPrice)
	return report, nil
}

// Map is r as JSON gives it.
func (r Report) Map() map[string]any {
	rows := make([]map[string]any, len(r.Rows))
	for i, row := range r.Rows {
		rows[i] = row.Map()
		for j, name := range r.By {
			rows[i][name] = row.Group[j]
		}
	}
	return map[string]any{
		"since": r.Since.Format(time.RFC3339), "by": r.By, "rows": rows, "total": r.Total.Map(),
	}
}

// ParseSince reads today, month, 7d or 2026-12-01.
func ParseSince(text string, now time.Time) (time.Time, error) {
	y, m, d := now.Local().Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, time.Local)
	switch text {
	case "today":
		return midnight, nil
	case "month":
		return time.Date(y, m, 1, 0, 0, 0, 0, time.Local), nil
	}
	if number, ok := strings.CutSuffix(text, "d"); ok {
		if days, err := strconv.Atoi(number); err == nil && days > 0 {
			return midnight.AddDate(0, 0, 1-days), nil // 1d is today
		}
	}
	if day, err := time.ParseInLocation(time.DateOnly, text, time.Local); err == nil {
		return day, nil
	}
	return time.Time{}, fmt.Errorf("since %q: write today, month, a number of days (7d) or a date (2026-12-01)", text)
}
