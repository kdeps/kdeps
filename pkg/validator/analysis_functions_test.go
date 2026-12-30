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

package validator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

func TestAnalyzeWorkflow_UnknownFunction(t *testing.T) {
	wf := &domain.Workflow{Resources: []*domain.Resource{{
		ActionID: "read",
		Items:    []string{"{{ splitt('a,b', ',') }}"},
		Before:   []domain.ActionConfig{{Expr: "set('x', nosuchthing(1))"}},
		Loop:     &domain.LoopConfig{While: "loop.index() < 3"},
		Component: &domain.ComponentCallConfig{Name: "exec", With: map[string]any{
			"command": "echo {{ get('q') | truncate(20) }} {{ item.index() }}",
		}},
		APIResponse: &domain.APIResponseConfig{Response: map[string]any{
			"ok":   "{{ let n = 1; map([n], # + 1) }} {{ session() }} {{ memory_search('x') }}",
			"text": "shorten(5) in plain text, and {{ broken( }}",
		}},
	}}}
	var msgs []string
	for _, issue := range validator.AnalyzeWorkflow(wf).Errors() {
		msgs = append(msgs, issue.Message)
	}
	require.Len(t, msgs, 2)
	assert.Contains(t, msgs[0], "nosuchthing(), which is not a function of kdeps; see https://")
	assert.Contains(t, msgs[1], "splitt(), which is not a function of kdeps; did you mean split()?")
}

func TestExpressionHints(t *testing.T) {
	t.Parallel()
	for expr, want := range map[string]string{
		"set('a', max(get('rows'), .total))": "write max(map(list, .field))",
		"set('a', map(get('rows'),":          `YAML reads " #" as the start of a comment`,
		"set('a', match(get('q'), 'order":    `A quote does not close. If the line has " #" in it`,
		"set('a', parseCSV(get('t')))":       "write fromCSV(text)",
		"set('a', csv(get('t')))":            "write toCSV(rows)",
		"set('a', htmlTable(get('t')))":      "write toTable(rows)",
		"set('a', toFixed(get('t')))":        "write formatNumber(number, digits)",
		"set('a', strftime(get('t')))":       "write formatDate(date, 'YYYY-MM-DD')",
		"set('a', today())":                  "write formatDate(now())",
		"set('a', parseJSON(get('t')))":      "write fromJSON(text)",
		"set('a', stringify(get('t')))":      "write json(value)",
		"set('a', parseXML(get('t')))":       "write fromXML(text)",
		"set('a', yaml(get('t')))":           "write fromYAML(text)",
		"set('a', yamlDump(get('t')))":       "write toYAML(value)",
		"set('a', parseTOML(get('t')))":      "write fromTOML(text)",
		"set('a', ndjson(get('t')))":         "write fromJSONL(text)",
		"set('a', writeJSONL(get('t')))":     "write toJSONL(rows)",
		"set('a', jsonPath(get('t'), 'a'))":  "write safe(value, 'orders[0].customer.name')",
		"set('a', markdown(get('t')))":       "write toHTML(markdown)",
		"set('a', md2html(get('t')))":        "write toHTML(markdown)",
		"set('a', htmlToMarkdown(get('t')))": "write toMarkdown(html)",
		"set('a', stripHTML(get('t')))":      "write toMarkdown(html)",
		"set('a', frontMatter(get('t')))":    "write fromMarkdown(text)",
		"set('a', plot(get('t')))":           "write chart({type: 'bar', labels: labels, values: values})",
		"set('a', barChart(get('t')))":       "write chart({type: 'bar', labels: labels, values: values})",
		"set('a', qrcode(get('t')))":         "write qr('https://example.com')",
		"set('a', compare(get('t'), 'b'))":   "write diff(old, new)",
		"set('a', textDiff(get('t'), 'b'))":  "write diff(old, new)",
		"set('a', jsonDiff(get('t'), 'b'))":  "write changes(old, new, {key: 'id'})",
		"set('a', levenshtein('a', 'b'))":    "write similarity(a, b)",
		"set('a', QRCode(get('t')))":         "write qr('https://example.com')",
		"set('a', ean13(get('t')))":          "write barcode('5901234123457', {type: 'ean13'})",
		"set('a', findAll(get('t'), 'x'))":   "write matchAll(text, pattern)",
		"set('a', regexFind(get('t'), 'x'))": "write match(text, pattern)",
		"set('a', gsub(get('t'), 'x', ''))":  "write regexReplace(text, pattern, with)",
		"set('a', re_split(get('t'), 'x'))":  "write regexSplit(text, pattern)",
		"set('a', emails(get('t')))":         "write extract(text, 'email')",
		"set('a', urls(get('t')))":           "write extract(text, 'link')",
		"set('a', phones(get('t')))":         "write extract(text, 'phone')",
		"set('a', numbers(get('t')))":        "write extract(text, 'number')",
		"set('a', prices(get('t')))":         "write extract(text, 'amount')",
		"set('a', dates(get('t')))":          "write extract(text, 'date')",
		"set('a', hashtags(get('t')))":       "write extract(text, 'hashtag')",
		"set('a', match(get('t'), '[A-'))":   "match(): the pattern '[A-' is not valid: missing closing ]",
		"set('a', get('t') matches 'a**')":   "matches: the pattern 'a**' is not valid",
		"set('a', extract(get('t'), 'zip'))": `extract(): "zip" is not a kind of value that extract finds`,
	} {
		errs := validator.AnalyzeWorkflow(&domain.Workflow{Resources: []*domain.Resource{{
			ActionID: "a", Before: []domain.ActionConfig{{Expr: expr}},
		}}}).Errors()
		require.Len(t, errs, 1, expr)
		assert.Contains(t, errs[0].Message, want, expr)
	}
}

func TestAnalyzeWorkflow_Patterns(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{Resources: []*domain.Resource{{
		ActionID: "read",
		Before: []domain.ActionConfig{
			{Expr: `set('clean', replace(get('q'), '\s+', ' '))`},
			{Expr: `set('clean', replace(get('q'), '\s+', ' '))`},
			{Expr: `{{ set('no', match(get('q'), '#(\d+)')) }}`},
		},
		APIResponse: &domain.APIResponseConfig{Response: map[string]any{
			"parts": "{{ split(get('q'), '[0-9]+') }} and {{ matchAll(get('q'), '(?<=#)x') }}",
			"fine":  "{{ regexReplace(get('q'), '\\s+', ' ') }} {{ extract(get('q'), 'email') }}",
		}},
	}}}
	analysis := validator.AnalyzeWorkflow(wf)
	errs := analysis.Errors()
	require.Len(t, errs, 1)
	assert.Equal(t, "read", errs[0].ActionID)
	assert.Contains(t, errs[0].Message, "matchAll(): the pattern '(?<=#)x' is not valid")
	assert.Contains(t, errs[0].Message, "cannot look ahead or back")
	var warnings []string
	for _, issue := range analysis.Issues {
		if issue.Severity == "warning" {
			warnings = append(warnings, issue.Message)
		}
	}
	assert.Equal(t, []string{
		`replace() looks for the text '\s+' as it is written, not as a pattern. For a pattern, write regexReplace()`,
		`split() looks for the text '[0-9]+' as it is written, not as a pattern. For a pattern, write regexSplit()`,
	}, warnings)
}
