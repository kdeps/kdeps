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

package validator

import (
	"fmt"
	"regexp"
	"slices"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// reGetStep matches get('id') with one argument: the read that looks in the
// step outputs first and in the request after that. A read with a second
// argument, such as get('id', 'body'), names its source; get('id.field') does
// not read the step id; and a method call such as data.get('id') in python
// code is not a read of kdeps.
var reGetStep = regexp.MustCompile(`(?:^|[^\w.])get\s*\(\s*['"]([A-Za-z0-9_-]+)['"]\s*\)`)

// detectSkippedStepReads warns about get('id') where id is a step that does
// not run on every request: it has skip:, or it runs only for some routes or
// methods. A step that did not run has no output, and get('id') then reads a
// query value, a body field or a header named id. The caller of the API sets
// those, so the caller can give the step a result. output('id') reads step
// outputs only.
//
// There is no warning when the name is meant to come from the request (a
// validation declares it, or a set() stores it), when the reading step lists
// the query values it takes with validations.params (get refuses a name that
// is not in the list), or when the reading step runs only when the step it
// reads runs: it has the same skip: lines, and each route and method it runs
// for is one of the other step.
func detectSkippedStepReads(workflow *domain.Workflow) []AnalysisIssue {
	steps := make(map[string]*domain.Resource, len(workflow.Resources))
	for _, r := range workflow.Resources {
		if r != nil {
			steps[r.ActionID] = r
		}
	}
	notSteps := namesThatAreNotSteps(workflow)
	var issues []AnalysisIssue
	for _, r := range workflow.Resources {
		if r == nil || r.Installed || (r.Validations != nil && len(r.Validations.Params) > 0) {
			continue
		}
		for _, id := range getReads(r) {
			other := steps[id]
			if other == nil || other.Installed || id == r.ActionID || notSteps[id] {
				continue
			}
			why := whyNotEveryRun(workflow, other, r)
			if why == "" {
				continue
			}
			issues = append(issues, AnalysisIssue{
				ActionID: r.ActionID,
				Severity: severityWarning,
				Message: fmt.Sprintf(
					"get('%s') reads the output of step %s, which %s. When %s does not run, get('%s') reads "+
						"a query value, body field or header named %s from the request, so a caller can set "+
						"the result of the step. Write output('%s'), which reads only the output of a step",
					id, id, why, id, id, id, id),
			})
		}
	}
	return issues
}

// getReads lists the names that the expressions of r read with a get of one
// argument, each one time, sorted.
func getReads(r *domain.Resource) []string {
	var out []string
	for _, s := range slices.Concat(resourceExpressionStrings(r), stepStrings(r), bareExpressions(r)) {
		for _, text := range expressionTexts(s) {
			for _, m := range reGetStep.FindAllStringSubmatch(text, -1) {
				if !slices.Contains(out, m[1]) {
					out = append(out, m[1])
				}
			}
		}
	}
	slices.Sort(out)
	return out
}

// whyNotEveryRun says why step can have no output when reader runs, or "".
func whyNotEveryRun(workflow *domain.Workflow, step, reader *domain.Resource) string {
	v := step.Validations
	if v == nil {
		return ""
	}
	rv := reader.Validations
	if rv == nil {
		rv = &domain.ValidationsConfig{}
	}
	// A reader with the same skip: lines does not run when step does not.
	sameSkip := !slices.ContainsFunc(stepSkips(step), func(e domain.Expression) bool {
		return !slices.ContainsFunc(rv.Skip, func(mine domain.Expression) bool { return mine.Raw == e.Raw })
	})
	if !sameSkip {
		return "has skip: and does not run on every request"
	}
	if !runsWhereverReaderRuns(workflow, v, rv) {
		return "runs only for some routes or methods"
	}
	return ""
}

// reReadsItem finds a skip: line that reads the current item of a list.
var reReadsItem = regexp.MustCompile(`\bitem\b|\bget\(\s*['"](?:current|prev|next|index)['"]`)

// stepSkips returns the skip: lines that can stop the whole step. In a step
// with items:, a line that reads the item leaves out that item only, and the
// step still has an output.
func stepSkips(step *domain.Resource) []domain.Expression {
	if len(step.Items) == 0 {
		return step.Validations.Skip
	}
	return slices.DeleteFunc(slices.Clone(step.Validations.Skip), func(e domain.Expression) bool {
		return reReadsItem.MatchString(e.Raw)
	})
}

// runsWhereverReaderRuns reports whether each route and method that the
// reader runs for is one that the step runs for. It goes by the routes of the
// API server; with none, by the two lists as written.
func runsWhereverReaderRuns(workflow *domain.Workflow, step, reader *domain.ValidationsConfig) bool {
	if len(step.Routes) == 0 && len(step.Methods) == 0 {
		return true
	}
	var routes []domain.Route
	if workflow.Settings.APIServer != nil {
		routes = workflow.Settings.APIServer.Routes
	}
	if len(routes) == 0 {
		return within(reader.Routes, step.Routes) && within(reader.Methods, step.Methods)
	}
	for _, route := range routes {
		methods, runs := readerMethods(route, reader)
		if !runs {
			continue
		}
		if !takesRoute(step.Routes, route.Path) || !within(methods, step.Methods) {
			return false
		}
	}
	return true
}

// readerMethods returns the methods of route that a step limited by reader
// runs for, and whether it runs for the route at all. No methods with runs
// true means each method: the route and the step list none.
func readerMethods(route domain.Route, reader *domain.ValidationsConfig) ([]string, bool) {
	if !takesRoute(reader.Routes, route.Path) {
		return nil, false
	}
	if len(route.Methods) == 0 || len(reader.Methods) == 0 {
		return slices.Concat(route.Methods, reader.Methods), true
	}
	methods := slices.DeleteFunc(slices.Clone(route.Methods), func(m string) bool {
		return !slices.Contains(reader.Methods, m)
	})
	return methods, len(methods) > 0
}

// takesRoute reports whether a step limited to routes runs for path.
func takesRoute(routes []string, path string) bool {
	return len(routes) == 0 || slices.ContainsFunc(routes, func(route string) bool {
		return route == path || domain.MatchRoute(route, path)
	})
}

// within reports whether a step limited to mine runs only where a step
// limited to theirs runs. An empty list is no limit.
func within(mine, theirs []string) bool {
	if len(theirs) == 0 {
		return true
	}
	if len(mine) == 0 {
		return false
	}
	return !slices.ContainsFunc(mine, func(m string) bool { return !slices.Contains(theirs, m) })
}
