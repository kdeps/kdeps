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

package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestComponentCallYAML(t *testing.T) {
	c := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "http_request", Description: "Make an HTTP request"},
		Interface: &domain.ComponentInterface{Inputs: []domain.ComponentInput{
			{Name: "url", Type: "string", Required: true, Description: "URL to request"},
			{Name: "headers", Type: "object", Description: "HTTP headers"},
			{Name: "retries", Type: "integer", Default: 3},
			{Name: "method", Type: "string", Required: true, Default: "GET"},
		}},
	}
	assert.Equal(t, `actionId: fetch
name: Make an HTTP request
component:
  name: http_request
  with:
    url: ""  # required: URL to request
    # headers: {}  # HTTP headers
    # retries: 3
    # method: GET
`, c.CallYAML("fetch"))
}

func TestComponentCallYAML_WritesASuggestedValue(t *testing.T) {
	c := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "http_request"},
		Interface: &domain.ComponentInterface{Inputs: []domain.ComponentInput{
			{Name: "url", Type: "string", Required: true},
			{Name: "failOnError", Type: "boolean", Default: false, Suggest: true, Description: "true stops the run"},
			{Name: "method", Type: "string", Suggest: "GET"},
			{Name: "timeout", Type: "string"},
		}},
	}
	// A new step gets the suggested value, not the default.
	assert.Equal(t, "actionId: fetch\nname: Call http_request\ncomponent:\n  name: http_request\n  with:\n"+
		"    url: \"\"  # required\n    failOnError: true  # true stops the run\n    method: GET\n    # timeout: \"\"\n",
		c.CallYAML("fetch"))
	// --with wins over it.
	assert.Contains(t, c.CallYAMLWith("fetch", map[string]string{"failOnError": "false"}),
		"    failOnError: false  # true stops the run\n")
}

func TestComponentCallYAML_NoRequiredInputWritesTheFirst(t *testing.T) {
	c := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "python"},
		Interface: &domain.ComponentInterface{Inputs: []domain.ComponentInput{
			{Name: "script", Type: "string"}, {Name: "args", Type: "array"},
		}},
	}
	assert.Equal(t, "actionId: py\nname: Call python\ncomponent:\n  name: python\n  with:\n"+
		"    script: \"\"\n    # args: []\n", c.CallYAML("py"))
}

func TestComponentCallYAML_NoInputs(t *testing.T) {
	c := &domain.Component{Metadata: domain.ComponentMetadata{Name: "x", Description: "a: b"}}
	assert.Equal(t, "actionId: x\nname: \"a: b\"\ncomponent:\n  name: x\n", c.CallYAML("x"))
}

func TestComponentRequireOneOf(t *testing.T) {
	c := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "py", Description: "Run Python"},
		Interface: &domain.ComponentInterface{
			Inputs: []domain.ComponentInput{
				{Name: "script", Type: "string", Description: "Source"},
				{Name: "scriptFile", Type: "string", Description: "A file"},
			},
			RequireOneOf: [][]string{{"script", "scriptFile"}},
		},
	}
	assert.Equal(t, "actionId: run\nname: Run Python\ncomponent:\n  name: py\n  with:\n"+
		"    script: \"\"  # required (or scriptFile): Source\n    # scriptFile: \"\"  # A file\n",
		c.CallYAML("run"))
	assert.Equal(t, []string{"script or scriptFile"}, c.Interface.UnmetOneOf(nil))
	assert.Equal(t, []string{"script or scriptFile"}, c.Interface.UnmetOneOf(map[string]interface{}{"script": " "}))
	assert.Empty(t, c.Interface.UnmetOneOf(map[string]interface{}{"scriptFile": "a.py"}))
}

// CallYAMLWith writes a given value in place of the empty one, and an
// optional input that has a value is a line, not a comment.
func TestCallYAMLWith(t *testing.T) {
	c := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "fetch"},
		Interface: &domain.ComponentInterface{Inputs: []domain.ComponentInput{
			{Name: "url", Type: "string", Required: true, Description: "URL to request"},
			{Name: "query", Type: "object"},
			{Name: "method", Type: "string"},
		}},
	}
	got := c.CallYAMLWith("f", map[string]string{"url": "https://example.com", "query": " {q: 1} "})
	assert.Contains(t, got, "    url: \"https://example.com\"  # URL to request\n")
	assert.Contains(t, got, "    query: {q: 1}\n")
	assert.Contains(t, got, "    # method: \"\"\n")
	assert.Equal(t, c.CallYAML("f"), c.CallYAMLWith("f", nil))
}

// A string input keeps its text: a value that YAML would read as a number,
// a boolean, nothing or a second key is quoted.
func TestInputValueYAML(t *testing.T) {
	text := domain.ComponentInput{Name: "v", Type: "string"}
	for value, want := range map[string]string{
		"plain":            "plain",
		"two words":        "two words",
		"true":             `"true"`,
		"42":               `"42"`,
		"null":             `"null"`,
		"":                 `""`,
		"- item":           `"- item"`,
		"a: b":             `"a: b"`,
		"{{ get('q') }}":   `"{{ get('q') }}"`,
		"line one\nline 2": `"line one\nline 2"`,
	} {
		assert.Equal(t, want, domain.InputValueYAML(text, value), value)
	}
	assert.Equal(t, "true", domain.InputValueYAML(domain.ComponentInput{Type: "boolean"}, " true "))
	assert.Equal(t, "[a, b]", domain.InputValueYAML(domain.ComponentInput{Type: "array"}, "[a, b]"))
	assert.Equal(t, "plain", domain.InputValueYAML(domain.ComponentInput{}, "plain"))
}

// manyInputs is a component with the inputs a to i: b must be set, c has a
// suggested value, and h or i must be set.
func manyInputs(name string) *domain.Component {
	c := &domain.Component{
		Metadata:  domain.ComponentMetadata{Name: name},
		Interface: &domain.ComponentInterface{RequireOneOf: [][]string{{"h", "i"}}},
	}
	for _, in := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} {
		c.Interface.Inputs = append(c.Interface.Inputs, domain.ComponentInput{Name: in, Type: "string"})
	}
	c.Interface.Inputs[1].Required = true
	c.Interface.Inputs[2].Suggest = "x"
	return c
}

func TestMainInputs(t *testing.T) {
	c := manyInputs("many")
	first, more := c.Interface.MainInputs()
	assert.Equal(t, "a, b, c, d, h, i", domain.InputNames(first), "five to think about, and the suggested one")
	assert.Equal(t, "e, f, g", domain.InputNames(more))

	c.Interface.Inputs = c.Interface.Inputs[:7]
	first, more = c.Interface.MainInputs()
	assert.Len(t, first, 7, "a short list is whole")
	assert.Empty(t, more)

	first, more = (*domain.ComponentInterface)(nil).MainInputs()
	assert.Empty(t, first)
	assert.Empty(t, more)
}

func TestCallYAML_NamesTheInputsThatFewStepsUse(t *testing.T) {
	c := manyInputs("many")
	got := c.CallYAMLWith("m", map[string]string{"f": "1"})
	assert.Contains(t, got, "    f: \"1\"\n", "an input that the person set is there")
	assert.True(t, strings.HasSuffix(got, "    # more inputs: e, g (kdeps explain many --verbose)\n"), got)
	assert.NotContains(t, got, "# e:")

	full := c.FullCallYAML("m", nil)
	assert.Contains(t, full, "    # e: \"\"\n")
	assert.NotContains(t, full, "more inputs")
}

// kdeps explain python shows the key python of a step, not the component.
func TestExplainName(t *testing.T) {
	assert.Equal(t, "component.python", domain.ExplainName("python"))
	assert.Equal(t, "http_request", domain.ExplainName("http_request"))
	assert.Contains(t, manyInputs("python").CallYAML("p"), "(kdeps explain component.python --verbose)")
}
