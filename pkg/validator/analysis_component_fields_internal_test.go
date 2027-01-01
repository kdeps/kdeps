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
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// componentFieldWorkflow is a step fetch that calls http_request, whose
// result has the fields statusCode, body and data, a step run that calls a
// component with no list of fields, and a step that reads them with reads.
func componentFieldWorkflow(fetch *domain.Resource, reads ...string) *domain.Workflow {
	response := map[string]any{}
	for i, read := range reads {
		response[string(rune('a'+i))] = read
	}
	fetch.ActionID = "fetch"
	fetch.Component = &domain.ComponentCallConfig{Name: "http_request"}
	return &domain.Workflow{
		Components: map[string]*domain.Component{
			"http_request": {
				Interface: &domain.ComponentInterface{OutputFields: []string{"statusCode", "body", "data"}},
			},
			"python":    {Interface: &domain.ComponentInterface{Output: "{{ fromJSON(output('call').body) }}"}},
			"read_file": {Interface: &domain.ComponentInterface{Output: "{{ output('call').body }}"}},
			"mixed": {Interface: &domain.ComponentInterface{
				Output: "{{ get('mixed.format') == 'json' ? fromJSON(output('call').body) : output('call').body }}",
			}},
			"bare": {},
			"lists_only": {Interface: &domain.ComponentInterface{
				OutputListFields: map[string][]string{"rows": {"id", "name"}},
			}},
			"feed_read": {Interface: &domain.ComponentInterface{
				OutputFields:     []string{"items", "title", "url"},
				OutputListFields: map[string][]string{"items": {"title", "url", "date"}},
			}},
			"email_read": {Interface: &domain.ComponentInterface{
				Output:           "{{ fromJSON(output('call').body) }}",
				OutputItemFields: []string{"text", "subject", "from"},
			}},
		},
		Resources: []*domain.Resource{
			fetch,
			{ActionID: "run", Component: &domain.ComponentCallConfig{Name: "python"}},
			{ActionID: "plain", Component: &domain.ComponentCallConfig{Name: "bare"}},
			{ActionID: "read", Component: &domain.ComponentCallConfig{Name: "read_file"}},
			{ActionID: "lines", Component: &domain.ComponentCallConfig{Name: "read_file"}, Items: []string{"a"}},
			{ActionID: "search", Component: &domain.ComponentCallConfig{Name: "mixed"}},
			{ActionID: "mail", Component: &domain.ComponentCallConfig{Name: "email_read"}},
			{ActionID: "mails", Component: &domain.ComponentCallConfig{Name: "email_read"}, Loop: &domain.LoopConfig{}},
			{ActionID: "feed", Component: &domain.ComponentCallConfig{Name: "feed_read"}},
			{ActionID: "table", Component: &domain.ComponentCallConfig{Name: "lists_only"}},
			{ActionID: "gone", Component: &domain.ComponentCallConfig{Name: "not-installed"}},
			nil,
			{ActionID: "response", APIResponse: &domain.APIResponseConfig{Response: response}},
		},
	}
}

func TestDetectComponentFieldMistakes(t *testing.T) {
	for read, want := range map[string]string{
		"get('fetch').boddy": "get('fetch').boddy: the output of the step fetch (http_request) has no field boddy; " +
			"did you mean get('fetch').body?",
		"{{ output('fetch')?.title }}": "output('fetch').title: the output of the step fetch (http_request) has no field title. " +
			"Its fields: statusCode, body, data",
		"get('fetch').status_code == 200": "did you mean get('fetch').statusCode?",
		"{{ get('read').content }}": "get('read').content: the output of the step read (read_file) is text, " +
			"which has no field content. Read get('read'), or fromJSON(get('read')) for a field of a text with JSON",
		"{{ get('mail').subject }}": "get('mail').subject: the output of the step mail (email_read) is a list, " +
			"which has no field subject. Read it from an item: get('mail')[0].subject",
		"get('mail').count": "get('mail').count: the output of the step mail (email_read) is a list, which has no " +
			"field count. Read an item with get('mail')[0]; the fields of an item: text, subject, from",
		"get('mail')[2].subjct": "get('mail')[2].subjct: an item of the output of the step mail (email_read) has no " +
			"field subjct; did you mean get('mail')[2].subject?",
		"output('mail')[0]?.size": "output('mail')[0].size: an item of the output of the step mail (email_read) has " +
			"no field size. Its fields: text, subject, from",
		"{{ get('feed').items[0].titel }}": "get('feed').items[0].titel: an item of items of the output of the step " +
			"feed (feed_read) has no field titel; did you mean get('feed').items[0].title?",
		"output('feed')?.items[i]?.size": "output('feed').items[i].size: an item of items of the output of the step " +
			"feed (feed_read) has no field size. Its fields: title, url, date",
		"get('table').rows[0].nam": "get('table').rows[0].nam: an item of rows of the output of the step table " +
			"(lists_only) has no field nam; did you mean get('table').rows[0].name?",
		"get('feed')?.items?.[0]?.titel": "get('feed').items[0].titel: an item of items of the output of the step " +
			"feed (feed_read) has no field titel; did you mean get('feed').items[0].title?",
		"get('feed').items.date": "get('feed').items.date: items of the output of the step feed (feed_read) is a " +
			"list, which has no field date. Read it from an item: get('feed').items[0].date",
	} {
		issues := detectComponentFieldMistakes(componentFieldWorkflow(&domain.Resource{}, read, read))
		require.Len(t, issues, 1, read)
		assert.Equal(t, "response", issues[0].ActionID)
		assert.Equal(t, severityError, issues[0].Severity)
		assert.Contains(t, issues[0].Message, want)
	}
}

func TestDetectComponentFieldMistakes_LeavesTheRest(t *testing.T) {
	// Fields that the result has, a field below one of them, the result as
	// one value, and steps whose fields are not known.
	assert.Empty(t, detectComponentFieldMistakes(componentFieldWorkflow(&domain.Resource{},
		"get('fetch').body", "get('fetch').data.title", "get('fetch')?.statusCode", "get('fetch')",
		"get('run').anything", "get('plain').anything", "get('gone').anything", "get('q').text",
		"data.get('fetch').title", "get('read')", "fromJSON(get('read')).rows", "get('lines').first",
		"get('search').results", "get('mail')[0].subject", "get('mail')[1]?.text", "get('mail')", "len(get('mail'))",
		"get('mails').subject", "get('mails')[0].nope", "get('fetch')[0].nope",
		// A list field: a field of an item, a call on the list, a field that
		// is no list, and a name below the list that no item has.
		"get('feed').items[0].title", "get('feed')?.items?.[0]?.url",
		"get('feed').items[1]?.url", "get('feed').items.filter(.url != '')",
		"get('feed').title.size", "get('feed').items.length", "get('feed').items",
		// A component with list fields and no list of all fields.
		"get('table').count", "get('table').rows[0].id")))

	// These steps give another value than the result of the component.
	for name, fetch := range map[string]*domain.Resource{
		"items":   {Items: []string{"a", "b"}},
		"loop":    {Loop: &domain.LoopConfig{}},
		"onError": {OnError: &domain.OnErrorConfig{}},
	} {
		assert.Empty(t, detectComponentFieldMistakes(componentFieldWorkflow(fetch, "get('fetch').title")), name)
	}

	// A project with no component that names its fields.
	assert.Empty(t, detectComponentFieldMistakes(&domain.Workflow{Resources: []*domain.Resource{
		{ActionID: "response", APIResponse: &domain.APIResponseConfig{Response: map[string]any{"a": "get('x').y"}}},
	}}))
}

func TestAnalyzeWorkflow_ComponentFieldIsAnError(t *testing.T) {
	workflow := componentFieldWorkflow(&domain.Resource{}, "get('fetch').boddy")
	workflow.Resources = slices.DeleteFunc(workflow.Resources, func(r *domain.Resource) bool { return r == nil })
	wa := AnalyzeWorkflow(workflow)
	found := false
	for _, issue := range wa.Errors() {
		found = found || issue.Message == "get('fetch').boddy: the output of the step fetch (http_request) "+
			"has no field boddy; did you mean get('fetch').body?"
	}
	assert.True(t, found, "%v", wa.Errors())
}
