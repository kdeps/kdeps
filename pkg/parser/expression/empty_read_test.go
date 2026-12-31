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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func emptyReadOutputs(name string) (any, error) {
	switch name {
	case "llm":
		return map[string]any{
			"model": "pybot", "nothing": nil, "blank": map[string]any{},
			"message": map[string]any{"role": "assistant", "content": "Hi"},
		}, nil
	case "wide":
		wide := map[string]any{}
		for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n"} {
			wide[k] = 1
		}
		return wide, nil
	case "text":
		return "plain", nil
	case "notRun":
		return nil, nil
	}
	return nil, errors.New("not found")
}

func TestEmptyRead(t *testing.T) {
	tests := []struct{ name, expr, want string }{
		{
			"a near miss names the field", "get('llm').message.contnt",
			"get(\"llm\").message has no field contnt; did you mean content? (it has content, role)",
		},
		{
			"a far miss lists the fields", " output(\"llm\").zzzzzz ",
			"output(\"llm\") has no field zzzzzz (it has blank, message, model, nothing)",
		},
		{"an empty record", "get('llm').blank.title", "get(\"llm\").blank has no field title: it is empty"},
		{
			"many fields are cut", "get('wide').zz",
			"get(\"wide\") has no field zz (it has a, b, c, d, e, f, g, h, i, j, k, l and 2 more)",
		},
		{"a field that is there with no value", "get('llm').nothing", ""},
		{"a field that has a value", "get('llm').message.content", ""},
		{"a field below a missing field is an error of its own", "get('llm').mesage.content", ""},
		{"a field of text", "get('text').length", ""},
		{"a step that did not run", "get('notRun').x", ""},
		{"no step of that name", "get('q').x", ""},
		{"more than a field read", "get('llm').contnt ?? 'none'", ""},
		{"no field read", "get('llm')", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, EmptyRead(tt.expr, emptyReadOutputs))
		})
	}
	assert.Empty(t, EmptyRead("get('llm').contnt", nil))
}

func TestNoteEmptyRead(t *testing.T) {
	var got []string
	api := &domain.UnifiedAPI{
		Get:       func(name string, _ ...string) (any, error) { return emptyReadOutputs(name) },
		Output:    emptyReadOutputs,
		EmptyRead: func(expr, note string) { got = append(got, expr+" | "+note) },
	}
	e := NewEvaluator(api)

	v, err := e.Evaluate(&domain.Expression{Raw: "{{ get('llm').modl }}", Type: domain.ExprTypeInterpolated}, nil)
	assert.NoError(t, err)
	assert.Nil(t, v)
	v, err = e.Evaluate(&domain.Expression{
		Raw: "Say: {{ get('llm').message.contnt }}", Type: domain.ExprTypeInterpolated,
	}, nil)
	assert.NoError(t, err)
	assert.Equal(t, "Say: ", v)
	assert.Equal(t, []string{
		"get('llm').modl | get(\"llm\") has no field modl; did you mean model? (it has blank, message, model, nothing)",
		"get('llm').message.contnt | get(\"llm\").message has no field contnt; did you mean content? (it has content, role)",
	}, got)

	got = nil
	e.NoteEmptyRead("get('llm').modl", "a value") // not empty
	e.NoteEmptyRead("get('llm').model", nil)      // the field is there
	(*Evaluator)(nil).NoteEmptyRead("get('llm').modl", nil)
	NewEvaluator(nil).NoteEmptyRead("get('llm').modl", nil)
	NewEvaluator(&domain.UnifiedAPI{Output: emptyReadOutputs}).NoteEmptyRead("get('llm').modl", nil)
	assert.Empty(t, got)
}
