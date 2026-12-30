package templates_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/templates"
)

func envVars(pairs ...string) map[string]any {
	env := map[string]any{}
	for i := 0; i < len(pairs); i += 2 {
		env[pairs[i]] = pairs[i+1]
	}
	return map[string]any{"env": env}
}

func TestRenderYAML(t *testing.T) {
	const comment = "{# c #}"
	tests := []struct{ name, in, want string }{
		{"no template", `a: "{{ n }} {{ get('q') }}"`, `a: "{{ n }} {{ get('q') }}"`},
		{"env value in quotes and no tag", `a: "{{ env.N }} {{ get('q') }}"`, `a: "3 {{ get('q') }}"`},
		{"a number with no quotes and no tag", "port: {{ env.PORT | default(8080) }}", "port: 8080"},
		{
			"no tag, runtime expression next to it",
			"p: {{ env.N }}\nq: \"{{ get('q') }}\"",
			"p: 3\nq: \"{{ get('q') }}\"",
		},
		{"env value", comment + `a: {{ env.A }}`, `a: eu,us`},

		// Every kdeps expression stays, whatever function it starts with.
		{"function not in a list", comment + `a: "{{ upper(get('q')) }}"`, `a: "{{ upper(get('q')) }}"`},
		{"env() call", comment + `a: "{{ env('A') }}"`, `a: "{{ env('A') }}"`},
		{"bare name", comment + `a: "{{ total }}"`, `a: "{{ total }}"`},
		{"not", comment + `a: "{{ !get('q') }}"`, `a: "{{ !get('q') }}"`},
		{"ternary", comment + `a: "{{ env.A == 'x' ? 1 : 2 }}"`, `a: "{{ env('A') == 'x' ? 1 : 2 }}"`},
		{"mixed", comment + `a: "{{ env.A + get('q') }}"`, `a: "{{ env('A') + get('q') }}"`},
		{"mixed in single quotes and no tag", `a: '{{ upper(env.A) }}'`, `a: '{{ upper(env(''A'')) }}'`},
		{"name with an attribute", comment + `a: "{{ get('u').env }}"`, `a: "{{ get('u').env }}"`},
		{"map literal", comment + `a: '{{ {"x": {"y": get("q")}} }}'`, `a: '{{ {"x": {"y": get("q")}} }}'`},
		{"braces in a text", comment + `a: '{{ get("}}") }}'`, `a: '{{ get("}}") }}'`},
		{"over two lines", comment + "a: >-\n  {{ get('q',\n  'x') }}", "a: >-\n  {{ get('q',\n  'x') }}"},
		{"loop function", `{% for x in [1] %}{% endfor %}a: "{{ loop.index() }}"`, `a: "{{ loop.index() }}"`},
		{"raw block", `{% raw %}a: "{{ env.A }}"{% endraw %}`, `a: "{{ env.A }}"`},

		// The names that a template makes.
		{"set", `{% set n = 4 %}a: {{ n * 2 }}`, "a: 8"},
		{"for", `{% for x, y in {'a': 1}.items() %}{{ x }}: {{ y }}{% endfor %}`, "a: 1"},
		{
			"loop.index",
			`{% for x in "a,b" | split(",") %}{{ x }}: {{ loop.index }}` + "\n{% endfor %}",
			"a: 1\nb: 2\n",
		},
		{"macro", `{% macro m(k, v=1) %}{{ k }}: {{ v }}{% endmacro %}{{ m('a') }}`, "a: 1"},
		{"with", `{% with v = 2 %}a: {{ v }}{% endwith %}`, "a: 2"},
		{
			"template name in a kdeps expression",
			`{% for x in ["b"] %}a: "{{ get('k_' + x) }}"{% endfor %}`,
			`a: "{{ get('k_' + 'b') }}"`,
		},
		{
			"template number in a kdeps expression",
			`{% set n = 2 %}a: "{{ get('k') > n }}"`,
			`a: "{{ get('k') > 2 }}"`,
		},
		{
			"template map in a kdeps expression",
			`{% set m = {'x': true} %}a: "{{ get('k') == m.x }}"`,
			`a: "{{ get('k') == true }}"`,
		},

		// Text that only looks like a template.
		{"shell length", `a: "${#list[@]}" # {# c #}`, `a: "${#list[@]}" # `},
		{"no template, shell", `a: "awk '{#x' %{%s}"`, `a: "awk '{#x' %{%s}"`},
		{"literals next to a template", comment + `a: "awk '{#x' %{%s}"`, `a: "awk '{#x' %{%s}"`},

		// A value cannot break the YAML around it.
		{"double quotes", comment + `a: "{{ env.QUOTES }}"`, `a: "say \"hi\" \\ it's"`},
		{"single quotes", comment + `a: '{{ env.QUOTES }}'`, `a: 'say "hi" \ it''s'`},
		{
			"quotes in a block text",
			comment + "a: |\n  \"{{ env.QUOTES }}\"\nb: 1",
			"a: |\n  \"say \"hi\" \\ it's\"\nb: 1",
		},
		{
			"quotes after a block text",
			comment + "- a: |\n    x\n  b: \"{{ env.QUOTES }}\"",
			"- a: |\n    x\n  b: \"say \\\"hi\\\" \\\\ it's\"",
		},
		{"quotes in a plain text", comment + `a: echo "{{ env.QUOTES }}"`, `a: echo "say "hi" \ it's"`},
		{"quotes in a list", comment + `a: [x, "{{ env.QUOTES }}"]`, `a: [x, "say \"hi\" \\ it's"]`},
		{"list from a value", comment + `a: {{ env.LIST }}`, `a: [1, 2]`},
	}
	vars := envVars("A", "eu,us", "N", "3", "QUOTES", `say "hi" \ it's`, "LIST", "[1, 2]")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := templates.RenderYAML(tt.in, "", vars)
			require.NoError(t, err)
			assert.Equal(t, tt.want, out.Text)
		})
	}
}

func TestRenderYAML_Errors(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{
			"tag with no end",
			"a: 1\n{% if env.X %}\nb: 1\n{% for i in [1] %}\n{% endfor %}\n",
			"line 2: {% if %} has no {% endif %}\n    {% if env.X %}",
		},
		{
			"unknown filter",
			"a: 1\nb: {{ env.A | nope }}\n",
			"line 2: there is no filter nope\n    b: {{ env.A | nope }}",
		},
		{
			"unset number",
			"\nb: {{ env.X | int }}\n",
			"line 2: invalid call to filter 'int': cannot convert undefined to integer\n    b: {{ env.X | int }}",
		},
		{
			"request value in a tag",
			"a: 1\n{% if get('q') %}{% endif %}\n",
			"line 2: get() does not work in {% %}: a template runs when kdeps reads the file, before there is a request\n    {% if get('q') %}{% endif %}",
		},
		{
			"no quotes",
			"a: 1\nn: {{ get('n') }}\n",
			`line 2: put quotes around {{ get('n') }}, as in "{{ get('n') }}"`,
		},
		{
			"no quotes in a list, with a tag",
			"{# c #}\na:\n  - {{ upper('n') }}\n",
			`line 3: put quotes around {{ upper('n') }}, as in "{{ upper('n') }}"`,
		},
		{"no quotes, quotes inside", "n: {{ get(\"n\") }}\n", `as in '{{ get("n") }}'`},
		{"include", "{% include 'nope.yaml' %}", "line 1: unable to load template"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := templates.RenderYAML(tt.in, t.TempDir(), envVars("A", "1"))
			if err == nil { // the template is right, the YAML is not
				var doc any
				err = out.Error(yaml.Unmarshal([]byte(out.Text), &doc))
			}
			require.ErrorContains(t, err, tt.want)
			assert.NotContains(t, err.Error(), "execute template")
		})
	}
}

func TestRenderYAML_Include(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "parts"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parts", "a.yaml"),
		[]byte("{% include 'b.yaml' %}\n{{ name }}: \"{{ upper(get('q')) }}\"\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parts", "b.yaml"), []byte("b: {{ env.A }}"), 0o600))

	out, err := templates.RenderYAML("{% set name = 'x' %}{% include 'parts/a.yaml' %}", dir, envVars("A", "1"))
	require.NoError(t, err)
	assert.Equal(t, "b: 1\nx: \"{{ upper(get('q')) }}\"", out.Text)
}

func TestRenderYAML_LinesOfTheFile(t *testing.T) {
	in := "a: 1\n{% if env.X %}\nb: 1\nc: 1\n{% endif %}\n{% for i in [1, 2] %}\nd{{ i }}: 1\n{% endfor %}\nlast: 1\n"
	out, err := templates.RenderYAML(in, "", envVars())
	require.NoError(t, err)
	assert.True(t, out.Moved())

	var doc yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(out.Text), &doc))
	out.SetLines(&doc)
	lines := map[string]int{}
	for i := 0; i < len(doc.Content[0].Content); i += 2 {
		lines[doc.Content[0].Content[i].Value] = doc.Content[0].Content[i].Line
	}
	assert.Equal(t, map[string]int{"a": 1, "d1": 7, "d2": 7, "last": 9}, lines)

	require.EqualError(t, out.Error(errors.New("yaml: line 1: x")), "yaml: line 1: x")
	assert.Equal(t, 0, out.Line(0))

	same, err := templates.RenderYAML("{# c #}\na: 1\n", "", envVars())
	require.NoError(t, err)
	assert.False(t, same.Moved())
	require.EqualError(t, same.Error(errors.New("yaml: line 2: x")), "yaml: line 2: x")
}

func TestRendered_ErrorNamesAValueWithNoQuotes(t *testing.T) {
	out, err := templates.RenderYAML("{# c #}\na: 1\nb: {{ env.A }}\n", "", envVars("A", "x: y"))
	require.NoError(t, err)
	var doc any
	yamlErr := yaml.Unmarshal([]byte(out.Text), &doc)
	require.Error(t, yamlErr)
	require.ErrorContains(
		t,
		out.Error(yamlErr),
		`line 3: mapping values are not allowed in this context; if the value of {{ env.A }} is a text, put it in quotes: "{{ env.A }}"`,
	)
}

func TestRendered_ErrorExplainsABackslashInDoubleQuotes(t *testing.T) {
	out, err := templates.RenderYAML("a: 1\nb: \"{{ match(get('q'), '\\d+') }}\"\n", "", envVars())
	require.NoError(t, err)
	var doc any
	yamlErr := yaml.Unmarshal([]byte(out.Text), &doc)
	require.Error(t, yamlErr)
	message := out.Error(yamlErr).Error()
	assert.Contains(t, message, "line 2: found unknown escape character: in double quotes YAML reads \\ as")
	assert.Contains(t, message, `needs \\d there`)
	assert.Contains(t, message, `'{{ match(text, "\d+") }}'`)
}

func TestRendered_ErrorExplainsARecordWithoutQuotes(t *testing.T) {
	for source, want := range map[string]string{
		"a: 1\ntoken: jwt({sub: 'ann'}, secret('K'))\n": `line 2 has { } with ": " inside, which YAML reads as its own. ` +
			`Put the whole value in quotes: "jwt({sub: 'ann'}, secret('K'))"`,
		"before:\n  - set('t', jwt({sub: \"ann\"}, 'k'))\n": `line 2 has { } with ": " inside, which YAML reads as ` +
			`its own. Put the whole value in quotes: 'set(''t'', jwt({sub: "ann"}, ''k''))'`,
	} {
		out, err := templates.RenderYAML(source, "", envVars())
		require.NoError(t, err)
		var doc any
		yamlErr := yaml.Unmarshal([]byte(out.Text), &doc)
		require.Error(t, yamlErr, source)
		assert.Contains(t, out.Error(yamlErr).Error(), want)
	}
	// Another cause of the same YAML error gets no such hint.
	out, err := templates.RenderYAML("a: b: c\n", "", envVars())
	require.NoError(t, err)
	var doc any
	yamlErr := yaml.Unmarshal([]byte(out.Text), &doc)
	require.Error(t, yamlErr)
	assert.NotContains(t, out.Error(yamlErr).Error(), "{ }")
}
