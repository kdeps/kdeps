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
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// detectComponentFieldMistakes finds get('ID').FIELD where ID is a step that
// calls a component whose result has a fixed list of fields
// (interface.outputFields), and FIELD is not in the list:
// get('fetch').boddy. At a run such a read is empty with no error.
func detectComponentFieldMistakes(workflow *domain.Workflow) []AnalysisIssue {
	known := map[string]stepFields{}
	for _, r := range workflow.Resources {
		if fields := componentOutputFields(workflow, r); len(fields) > 0 {
			known[r.ActionID] = stepFields{component: r.Component.Name, fields: fields}
		}
	}
	if len(known) == 0 {
		return nil
	}
	var issues []AnalysisIssue
	for _, r := range workflow.Resources {
		if r == nil {
			continue
		}
		for _, message := range componentFieldMessages(r, known) {
			issues = append(issues, AnalysisIssue{ActionID: r.ActionID, Severity: severityError, Message: message})
		}
	}
	return issues
}

// stepFields is the component that a step calls and the fields of its result.
type stepFields struct {
	component string
	fields    []string
}

// componentOutputFields lists the fields of the result of the step r, or nil
// when they are not known: r calls no component, the component names no
// fields, or the step gives another value (a list with items: or loop:, the
// fallback of onError).
func componentOutputFields(workflow *domain.Workflow, r *domain.Resource) []string {
	if r == nil || r.Component == nil || len(r.Items) > 0 || r.Loop != nil || r.OnError != nil {
		return nil
	}
	comp := workflow.Components[r.Component.Name]
	if comp == nil || comp.Interface == nil {
		return nil
	}
	return comp.Interface.OutputFields
}

// componentFieldMessages lists the reads in r of a field that the result of
// a component step does not have, each one time.
func componentFieldMessages(r *domain.Resource, known map[string]stepFields) []string {
	var out []string
	for _, s := range slices.Concat(resourceExpressionStrings(r), stepStrings(r), bareExpressions(r)) {
		for _, m := range reStepFields.FindAllStringSubmatch(s, -1) {
			step, isKnown := known[m[2]]
			if !isKnown || slices.Contains(step.fields, m[3]) {
				continue
			}
			message := componentFieldProblem(m[1], m[2], m[3], step)
			if !slices.Contains(out, message) {
				out = append(out, message)
			}
		}
	}
	return out
}

// componentFieldProblem says that read('id').field is no field of the result
// of the component step id, with the field that is close to it or the list.
func componentFieldProblem(read, id, field string, step stepFields) string {
	path := fmt.Sprintf("%s('%s')", read, id)
	message := fmt.Sprintf("%s.%s: the output of the step %s (%s) has no field %s",
		path, field, id, step.component, field)
	if closest := suggest.Closest(field, step.fields); closest != "" {
		return fmt.Sprintf("%s; did you mean %s.%s?", message, path, closest)
	}
	return fmt.Sprintf("%s. Its fields: %s", message, strings.Join(step.fields, ", "))
}
