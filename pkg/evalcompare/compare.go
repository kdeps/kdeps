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

// Package evalcompare puts the results of the same evals with different models,
// or with different versions of a project, next to each other.
package evalcompare

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/selftest"
	"github.com/kdeps/kdeps/v3/pkg/usage"
)

// Case is the result of one eval.
type Case struct {
	// Project is the name of the workflow of the eval.
	Project string `json:"project,omitempty"`
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Runs    int    `json:"runs"`
	Passes  int    `json:"passes"`
	// Error is the first check that failed.
	Error   string  `json:"error,omitempty"`
	Answer  string  `json:"answer,omitempty"`
	Seconds float64 `json:"seconds"`
	// Calls, Input and Output are the model calls and their tokens, for all
	// runs of the eval. Cost is in USD, nil when the model has no price here.
	Calls  int64    `json:"calls"`
	Input  int64    `json:"input_tokens"`
	Output int64    `json:"output_tokens"`
	Cost   *float64 `json:"cost,omitempty"`
}

// CaseOf is the result of an eval of project. cause is the error that the
// workflow answered with, or "": it says more than the check that failed.
func CaseOf(project string, res selftest.Result, cause string) Case {
	c := Case{
		Project: project, Name: res.Name, Passed: res.Passed(), Runs: max(res.Runs, 1), Passes: res.Passes,
		Answer: AnswerIn(res.Body), Seconds: res.Took.Round(time.Millisecond).Seconds(),
		Calls: res.Used.Calls, Input: res.Used.Input, Output: res.Used.Output, Cost: costOf(res.Used),
	}
	if c.Passed {
		return c
	}
	if c.Error = cause; cause != "" {
		c.Answer = ""
		return c
	}
	err := res.Err
	if inner := errors.Unwrap(err); inner != nil && c.Runs > 1 {
		err = inner // without "passed 0/3 runs": the table says that
	}
	c.Error = strings.TrimSpace(selftest.Mismatches(err)[0].Error())
	return c
}

func costOf(used usage.Totals) *float64 {
	if used.Calls == 0 || used.NoPrice {
		return nil
	}
	return &used.Cost
}

// answerKeys are the fields that hold the text of an answer, the best one first.
func answerKeys() []string {
	return []string{"answer", "reply", "text", "message", "result", "response", "summary", "output"}
}

// AnswerIn is what a person reads in the body of a response: the field with the
// answer, or else all data, without what kdeps puts around it.
func AnswerIn(body string) string {
	var doc any
	if json.Unmarshal([]byte(body), &doc) != nil {
		return strings.TrimSpace(body)
	}
	if m, ok := doc.(map[string]any); ok {
		if data, has := m["data"]; has && m["success"] != nil {
			doc = data
		}
	}
	if m, ok := doc.(map[string]any); ok {
		for _, key := range answerKeys() {
			if text, isText := m[key].(string); isText {
				return strings.TrimSpace(text)
			}
		}
	}
	if text, ok := doc.(string); ok {
		return strings.TrimSpace(text)
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if enc.Encode(doc) != nil {
		return body
	}
	return strings.TrimSpace(out.String())
}

// Column is one model or one version of the project.
type Column struct {
	Name string `json:"name"`
	// Model is the name for kdeps model; "" for the project as it is.
	Model string `json:"model,omitempty"`
	Cases []Case `json:"evals"`
}

// Row is one eval with its result in each column, nil where it did not run.
type Row struct {
	Name  string
	Cells []*Case
}

func (r Row) all(check func(*Case) bool) bool {
	return !slices.ContainsFunc(r.Cells, func(c *Case) bool { return !check(c) })
}

// AllPass reports whether the eval passed in each column.
func (r Row) AllPass() bool { return r.all(func(c *Case) bool { return c != nil && c.Passed }) }

func (r Row) callsNoModel() bool {
	return r.all(func(c *Case) bool { return c != nil && c.Passed && c.Calls == 0 })
}

// Comparison is the results of all columns.
type Comparison struct {
	Columns []Column
	Rows    []Row
	// NoModel is the number of evals that are left out because they call no
	// model in any column, such as one with mock:.
	NoModel int
}

// caseKey is an eval in every column: two evals can have one name.
type caseKey struct {
	project, name string
	nth           int
}

func byKey(cases []Case) ([]caseKey, map[caseKey]*Case) {
	keys, found := make([]caseKey, 0, len(cases)), map[caseKey]*Case{}
	for i := range cases {
		key := caseKey{cases[i].Project, cases[i].Name, 0}
		for found[key] != nil {
			key.nth++
		}
		keys, found[key] = append(keys, key), &cases[i]
	}
	return keys, found
}

// New compares columns. With onlyModel, an eval that calls no model is left out.
func New(columns []Column, onlyModel bool) Comparison {
	cmp := Comparison{Columns: columns}
	var keys []caseKey
	found := make([]map[caseKey]*Case, len(columns))
	projects := map[string]bool{}
	for i := len(columns) - 1; i >= 0; i-- { // the last column is the project now: its order counts
		var own []caseKey
		own, found[i] = byKey(columns[i].Cases)
		for _, key := range own {
			projects[key.project] = true
			if !slices.Contains(keys, key) {
				keys = append(keys, key)
			}
		}
	}
	for _, key := range keys {
		row := Row{Name: key.name, Cells: make([]*Case, len(columns))}
		if len(projects) > 1 {
			row.Name = key.project + ": " + key.name
		}
		for i := range columns {
			row.Cells[i] = found[i][key]
		}
		if onlyModel && row.callsNoModel() {
			cmp.NoModel++
			continue
		}
		cmp.Rows = append(cmp.Rows, row)
	}
	return cmp
}

// Score is the result of one column over the rows of a comparison.
type Score struct {
	Evals, Passed int
	Runs, Passes  int
	// Time is how long an eval that calls a model takes, the middle one. 0 is
	// not known.
	Time time.Duration
	// Input and Output are the tokens of one run, on average.
	Input, Output int64
	// Cost is the price in USD of 1,000 runs, nil when it is not known.
	Cost *float64
}

// perThousand is how many runs the cost is for: the cost of one is too small to read.
const perThousand = 1000

// Score is the result of column i.
func (c Comparison) Score(i int) Score {
	var s Score
	var times []float64
	cost, known, runs := 0.0, true, 0
	for _, row := range c.Rows {
		one := row.Cells[i]
		if one == nil {
			continue
		}
		s.Evals, s.Runs, s.Passes = s.Evals+1, s.Runs+one.Runs, s.Passes+one.Passes
		if one.Passed {
			s.Passed++
		}
		if one.Calls == 0 {
			continue
		}
		runs += one.Runs
		s.Input, s.Output = s.Input+one.Input, s.Output+one.Output
		times = append(times, one.Seconds)
		if one.Cost != nil {
			cost += *one.Cost
		} else {
			known = false
		}
	}
	if runs == 0 {
		return s
	}
	slices.Sort(times)
	s.Time = time.Duration(times[len(times)/2] * float64(time.Second))
	s.Input, s.Output = s.Input/int64(runs), s.Output/int64(runs)
	if known {
		cost = cost / float64(runs) * perThousand
		s.Cost = &cost
	}
	return s
}

// Best are the columns that pass the most evals, and of those the ones whose
// runs pass most often.
func (c Comparison) Best() []int {
	var best []int
	var top Score
	for i := range c.Columns {
		s := c.Score(i)
		switch {
		case len(best) == 0 || s.Passed > top.Passed || s.Passed == top.Passed && s.Passes > top.Passes:
			best, top = []int{i}, s
		case s.Passed == top.Passed && s.Passes == top.Passes:
			best = append(best, i)
		}
	}
	return best
}

// Changed are the evals that pass in column to and not in column from.
func (c Comparison) Changed(from, to int) []string {
	var names []string
	passes := func(one *Case) bool { return one != nil && one.Passed }
	for _, row := range c.Rows {
		if !passes(row.Cells[from]) && passes(row.Cells[to]) {
			names = append(names, row.Name)
		}
	}
	return names
}

// RepeatMost is the largest number of runs of one eval.
func (c Comparison) RepeatMost() int {
	most := 0
	for _, row := range c.Rows {
		for _, one := range row.Cells {
			if one != nil {
				most = max(most, one.Runs)
			}
		}
	}
	return most
}

func (c Case) mark() string {
	switch {
	case c.Runs > 1 && c.Passed:
		return fmt.Sprintf("pass %d/%d", c.Passes, c.Runs)
	case c.Runs > 1:
		return fmt.Sprintf("FAIL %d/%d", c.Passes, c.Runs)
	case c.Passed:
		return "pass"
	}
	return "FAIL"
}
