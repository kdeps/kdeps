package gbnf_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/gbnf"
)

func schemaOf(t *testing.T, text string) map[string]any {
	t.Helper()
	var schema map[string]any
	require.NoError(t, json.Unmarshal([]byte(text), &schema))
	return schema
}

func TestFromSchema(t *testing.T) {
	for name, tc := range map[string]struct {
		schema string
		want   []string
	}{
		"one of the values": {
			`{"type":"object","properties":{"choice":{"type":"string","enum":["a \"b\"","c"]}},"required":["choice"]}`,
			[]string{
				"root ::= r3\n",
				`r1 ::= "\"a \\\"b\\\"\"" | "\"c\""` + "\n",
				`r2 ::= "\"choice\":" space r1` + "\n",
				`r3 ::= "{" space r2 space "}"` + "\n",
			},
		},
		"required in its own order, then the optional ones": {
			`{"properties":{"a":{"type":"integer"},"b":{},"c":{"type":"null"},"d":{"type":"boolean"}},"required":["d","c"]}`,
			[]string{
				`r1 ::= "\"d\":" space boolean`, `r2 ::= "\"c\":" space null`,
				`r3 ::= "\"b\":" space value`, `r4 ::= "\"a\":" space integer`,
				`r5 ::= ("," space (r3))?`, `r6 ::= ("," space (r3 | r4 r5))?`,
				`r7 ::= "{" space r1 "," space r2 r6 space "}"`,
			},
		},
		"nothing required": {
			`{"type":"object","properties":{"a":{"type":"number"}}}`,
			[]string{`r2 ::= "{" space (r1)? space "}"`},
		},
		"a list":              {`{"type":"array","items":{"type":"string"}}`, []string{`r1 ::= "[" space (string ("," space string)*)? space "]"`}},
		"a list of two to 3":  {`{"type":"array","minItems":2,"maxItems":3}`, []string{`r1 ::= "[" space value "," space value ("," space value)? space "]"`}},
		"one of the types":    {`{"type":["string","null"]}`, []string{`r1 ::= string | null`}},
		"one of the schemas":  {`{"anyOf":[{"type":"integer"},{"const":"none"}]}`, []string{`r1 ::= "\"none\""`, `r2 ::= integer | r1`}},
		"an object of no key": {`{"type":"object"}`, []string{"root ::= object\n"}},
	} {
		t.Run(name, func(t *testing.T) {
			got, ok := gbnf.FromSchema(schemaOf(t, tc.schema))
			require.True(t, ok)
			for _, rule := range tc.want {
				assert.Contains(t, got, rule)
			}
		})
	}
}

func TestFromSchema_NoGrammar(t *testing.T) {
	for _, schema := range []string{
		`{"$ref":"#/x"}`, `{"type":"text"}`, `{"enum":[]}`, `{"anyOf":[]}`, `{"anyOf":[1]}`, `{"anyOf":[{"$ref":"x"}]}`,
		`{"type":"object","properties":{"a":1}}`, `{"type":"object","properties":{"a":1},"required":["a"]}`,
		`{"type":"object","properties":{"a":{}},"required":["b"]}`,
		`{"type":"array","items":[{}]}`, `{"type":"array","items":{"not":{}}}`, `{"type":"array","maxItems":0}`,
	} {
		_, ok := gbnf.FromSchema(schemaOf(t, schema))
		assert.False(t, ok, schema)
	}
	deep := map[string]any{"type": "string"}
	for range 40 {
		deep = map[string]any{"type": "array", "items": deep}
	}
	_, ok := gbnf.FromSchema(deep)
	assert.False(t, ok)
	_, ok = gbnf.FromSchema(map[string]any{"enum": []string{"a"}})
	assert.True(t, ok)
	assert.Contains(t, gbnf.JSON(), "root ::= object | array")
}
