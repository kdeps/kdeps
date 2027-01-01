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

package evalcompare_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/evalcompare"
	"github.com/kdeps/kdeps/v3/pkg/selftest"
	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func TestAnswerIn(t *testing.T) {
	for body, want := range map[string]string{
		`{"success":true,"data":{"answer":" refund ","model":"x"},"meta":{}}`: "refund",
		`{"success":true,"data":{"label":"a&b"}}`:                             `{"label":"a&b"}`,
		`{"data":"kept"}`:  `{"data":"kept"}`,
		`"just text"`:      "just text",
		"plain <b>\n":      "plain <b>",
		`{"text":"hello"}`: "hello",
	} {
		assert.Equal(t, want, evalcompare.AnswerIn(body), body)
	}
}

func TestCaseOf(t *testing.T) {
	res := selftest.Result{
		Name: "a", Runs: 3, Passes: 1, Took: 1500 * time.Microsecond, Body: `{"text":"no"}`,
		Err:  fmt.Errorf("passed 1/3 runs: %w", errors.Join(errors.New("first"), errors.New("second"))),
		Used: usage.Totals{Calls: 3, Input: 30, Output: 6, Cost: 0.5},
	}
	got := evalcompare.CaseOf("shop", res, "")
	assert.Equal(t, "first", got.Error)
	assert.Equal(t, "no", got.Answer)
	assert.InDelta(t, 0.002, got.Seconds, 1e-9)
	require.NotNil(t, got.Cost)
	assert.InDelta(t, 0.5, *got.Cost, 1e-9)

	got = evalcompare.CaseOf("shop", res, "no key")
	assert.Equal(t, "no key", got.Error)
	assert.Empty(t, got.Answer, "the body of an error is no answer")

	res.Used.NoPrice = true
	assert.Nil(t, evalcompare.CaseOf("shop", res, "").Cost)
}

func one(name string, passed bool, answer string) evalcompare.Case {
	cost := 0.001
	c := evalcompare.Case{
		Project: "shop", Name: name, Passed: passed, Runs: 1, Answer: answer,
		Seconds: 0.5, Calls: 1, Input: 10, Output: 2, Cost: &cost,
	}
	if passed {
		c.Passes = 1
	} else {
		c.Error = "expected something else"
	}
	return c
}

func health() evalcompare.Case {
	return evalcompare.Case{Project: "shop", Name: "health", Passed: true, Runs: 1, Passes: 1}
}

func twoModels() evalcompare.Comparison {
	return evalcompare.New([]evalcompare.Column{
		{Name: "small", Cases: []evalcompare.Case{health(), one("a", true, "x"), one("b", false, "y")}},
		{Name: "large", Cases: []evalcompare.Case{health(), one("a", true, "x"), one("b", true, "z")}},
	}, true)
}

func TestComparison_Models(t *testing.T) {
	all := twoModels()
	assert.Equal(t, 1, all.NoModel, "health calls no model")
	assert.Len(t, all.Rows, 2)
	assert.Equal(t, []int{1}, all.Best())
	assert.Equal(t, []string{"b"}, all.Changed(0, 1))
	assert.Empty(t, all.Changed(1, 0))
	assert.Equal(t, 1, all.RepeatMost())
	s := all.Score(0)
	assert.Equal(t, 1, s.Passed)
	assert.Equal(t, 2, s.Evals)
	assert.Equal(t, int64(10), s.Input)
	require.NotNil(t, s.Cost)
	assert.InDelta(t, 1.0, *s.Cost, 1e-9)

	var out strings.Builder
	require.NoError(t, all.PrintTable(&out, true))
	assert.Equal(t, `                     small    large
a                    pass     pass
b                    FAIL     pass

passed               1 of 2   2 of 2
time of a run        0.5s     0.5s
tokens in            10       10
tokens out           2        2
cost of 1,000 runs   $1.00    $1.00
`, out.String())

	out.Reset()
	all.PrintAnswers(&out, false)
	assert.Equal(t, `
b
   small   y
           FAIL  expected something else
   large   z
`, out.String())
	out.Reset()
	all.PrintAnswers(&out, true)
	assert.Contains(t, out.String(), "\na\n")
}

// An older version can miss an eval, and two evals can have one name.
func TestComparison_Versions(t *testing.T) {
	all := evalcompare.New([]evalcompare.Column{
		{Name: "old", Cases: []evalcompare.Case{one("a", true, "x")}},
		{Name: "new", Cases: []evalcompare.Case{health(), one("a", true, "x"), one("a", false, "x")}},
	}, false)
	require.Len(t, all.Rows, 3)
	assert.Equal(t, "health", all.Rows[0].Name, "the order of the project now")
	assert.Nil(t, all.Rows[2].Cells[0])
	assert.Equal(t, 500*time.Millisecond, all.Score(1).Time, "the time of the evals with a model")
	var out strings.Builder
	require.NoError(t, all.PrintTable(&out, true))
	assert.Contains(t, out.String(), "a                    -        FAIL")
}

func TestPrintTable_NumbersThatAreNotKnown(t *testing.T) {
	stopped := evalcompare.Case{Project: "one", Name: "a", Runs: 2, Error: "no key"}
	unpriced := one("a", true, "x")
	unpriced.Project, unpriced.Cost, unpriced.Runs, unpriced.Passes = "one", nil, 2, 2
	small := 0.00001
	cheap := unpriced
	cheap.Cost, cheap.Seconds = &small, 90
	all := evalcompare.New([]evalcompare.Column{
		{Name: "x", Cases: []evalcompare.Case{stopped}},
		{Name: "y", Cases: []evalcompare.Case{unpriced}},
		{Name: "z", Cases: []evalcompare.Case{cheap}},
	}, true)
	var out strings.Builder
	require.NoError(t, all.PrintTable(&out, true))
	text := strings.Join(strings.Fields(out.String()), " ")
	assert.Contains(t, text, "a FAIL 0/2 pass 2/2 pass 2/2")
	assert.Contains(t, text, "runs passed 0 of 2 2 of 2 2 of 2")
	assert.Contains(t, text, "time of a run - 0.5s 1m30s")
	assert.Contains(t, text, "cost of 1,000 runs - no price $0.0050")
	assert.Equal(t, []int{1, 2}, all.Best())

	out.Reset()
	require.NoError(t, all.PrintTable(&out, false))
	assert.NotContains(t, out.String(), "FAIL", "a question has no checks")
}

func TestPrintTable_ManyEvals(t *testing.T) {
	var cases []evalcompare.Case
	for i := range 50 {
		cases = append(cases, one(fmt.Sprint("case ", i), i != 7, "x"))
	}
	cases[7].Project = "other"
	all := evalcompare.New([]evalcompare.Column{{Name: "x", Cases: cases}}, true)
	var out strings.Builder
	require.NoError(t, all.PrintTable(&out, true))
	assert.Contains(t, out.String(), "other: case 7")
	assert.NotContains(t, out.String(), "case 8")
	assert.Contains(t, out.String(), "(49 more)")
}
