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

package editorschema_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xeipuuv/gojsonschema"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/editorschema"
	yamlparser "github.com/kdeps/kdeps/v3/pkg/parser/yaml"
)

const repoRoot = "../.."

func options(t *testing.T) editorschema.Options {
	t.Helper()
	opts := editorschema.Options{Models: []string{"router", "qwen3"}}
	for _, name := range yamlparser.AssetComponentNames() {
		comp, err := yamlparser.InstalledAssetComponent(name)
		require.NoError(t, err)
		opts.Components = append(opts.Components, comp)
	}
	require.NotEmpty(t, opts.Components)
	return opts
}

func compiled(t *testing.T, kind string) *gojsonschema.Schema {
	t.Helper()
	data, err := editorschema.Build(kind, options(t))
	require.NoError(t, err)
	schema, err := gojsonschema.NewSchema(gojsonschema.NewBytesLoader(data))
	require.NoError(t, err)
	return schema
}

func problems(t *testing.T, schema *gojsonschema.Schema, text string) []string {
	t.Helper()
	var doc any
	require.NoError(t, yaml.Unmarshal([]byte(text), &doc))
	raw, err := json.Marshal(doc)
	require.NoError(t, err)
	result, err := schema.Validate(gojsonschema.NewBytesLoader(raw))
	require.NoError(t, err)
	var out []string
	for _, e := range result.Errors() {
		out = append(out, e.String())
	}
	return out
}

func TestBuild_UnknownKind(t *testing.T) {
	_, err := editorschema.Build("wrkflow", editorschema.Options{})
	require.ErrorContains(t, err, "known: workflow, resource, component, agency, evals")
}

func TestModeline(t *testing.T) {
	assert.Equal(t, "# yaml-language-server: $schema=https://kdeps.com/schemas/v1/resource.json\n",
		editorschema.Modeline("resource"))
}

// refused reports whether path is a key that two blocks share in kdeps and that
// a file can have only in the other one.
func refused(path string) bool {
	return path == "deploy.input.listen[].idempotency.header" || path == "evals[].then[].assert.error"
}

// Every key that kdeps reads is in the schema and says what it does. A new key
// needs a line in describe.yaml.
func TestBuild_EveryKeyHasADescription(t *testing.T) {
	for _, kind := range []string{"workflow", "resource", "component", "agency"} {
		data, err := editorschema.Build(kind, options(t))
		require.NoError(t, err)
		var root map[string]any
		require.NoError(t, json.Unmarshal(data, &root))
		for _, key := range domain.YAMLKeys(kind) {
			if refused(key.Path) {
				continue
			}
			found := lookup(root, root, strings.Split(key.Path, "."))
			if assert.NotNil(t, found, "%s: %s is not in the schema", kind, key.Path) {
				text := found["description"]
				if text == nil { // with: of a step, see TestBuild_WithSaysWhatTheComponentGives
					text = found["x-kdeps-description"]
				}
				assert.NotEmpty(t, text, "%s: %s has no description in describe.yaml", kind, key.Path)
			}
		}
	}
}

// Every line of describe.yaml is about a key that a schema has.
func TestDescribe_HasNoUnknownKey(t *testing.T) {
	raw, err := os.ReadFile("describe.yaml")
	require.NoError(t, err)
	var texts map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &texts))
	for _, kind := range []string{"workflow", "resource", "component", "agency"} {
		data, buildErr := editorschema.Build(kind, options(t))
		require.NoError(t, buildErr)
		var root map[string]any
		require.NoError(t, json.Unmarshal(data, &root))
		for path := range texts[kind].(map[string]any) {
			assert.NotNil(t, lookup(root, root, strings.Split(path, ".")), "%s: %s", kind, path)
		}
	}
}

// lookup follows a path of keys in a schema.
func lookup(root, n map[string]any, path []string) map[string]any {
	if n == nil {
		return nil
	}
	if ref, ok := n["$ref"].(string); ok {
		at := root
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			at, _ = at[part].(map[string]any)
		}
		return lookup(root, at, path)
	}
	if len(path) == 0 {
		return n
	}
	name, list := strings.CutSuffix(path[0], "[]")
	var next map[string]any
	if name == "*" {
		next, _ = n["additionalProperties"].(map[string]any)
	} else {
		properties, _ := n["properties"].(map[string]any)
		next, _ = properties[name].(map[string]any)
	}
	if next != nil && list {
		next = entries(root, next)
	}
	if found := lookup(root, next, path[1:]); found != nil {
		return found
	}
	for _, choice := range either(n) {
		if found := lookup(root, choice, path); found != nil {
			return found
		}
	}
	return nil
}

func entries(root, n map[string]any) map[string]any {
	for _, c := range append([]map[string]any{n}, either(n)...) {
		if items, ok := c["items"].(map[string]any); ok {
			return lookup(root, items, nil)
		}
	}
	return nil
}

func either(n map[string]any) []map[string]any {
	var out []map[string]any
	for _, name := range []string{"anyOf", "oneOf"} {
		list, _ := n[name].([]any)
		for _, c := range list {
			if m, ok := c.(map[string]any); ok {
				out = append(out, m)
			}
		}
	}
	return out
}

func TestBuild_Mistakes(t *testing.T) {
	step := compiled(t, "resource")
	tests := map[string]struct{ file, want string }{
		"right":           {"actionId: a\nexec: {command: ls, timeout: 5s}", ""},
		"top level":       {"actionId: a\nexce: {command: ls}", "exce"},
		"in a block":      {"actionId: a\nhttpClient: {url: x, body: {}}", "body"},
		"in before":       {"actionId: a\nbefore: [\"set('a', 1)\", {exec: {cmd: ls}}]", "before"},
		"component":       {"actionId: a\ncomponent: {name: http_request, with: {url: x, metod: GET}}", "metod"},
		"component input": {"actionId: a\ncomponent: {name: http_request, with: {method: GET}}", "url"},
		"rules by name":   {"actionId: a\nvalidations: {fields: {q: {minLength: 1}}, properties: {n: {min: 1}}}", ""},
		"rule of a name":  {"actionId: a\nvalidations: {fields: {q: {minLenght: 1}}}", "minLenght"},
		"no input":        {"actionId: a\ncomponent: {name: http_request}", "with"},
		"named params": {
			"actionId: a\ncomponent: {name: sql, with: {connectionName: a, query: x, params: {id: 1}}}",
			"",
		},
		"your own": {"actionId: a\ncomponent: {name: my-own, with: {anything: 1}}", ""},
		"expression": {
			"actionId: a\ncomponent: {name: http_request, with: {url: x, failOnError: \"{{ get('f') }}\"}}",
			"",
		},
		"model of your own": {"actionId: a\nchat: {model: {name: my-model}, context: {prompt: hi}}", ""},
		"number for text":   {"actionId: a\napproval: {name: 5}", ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := strings.Join(problems(t, step, tt.file), "\n")
			if tt.want == "" {
				assert.Empty(t, got)
				return
			}
			assert.Contains(t, got, tt.want)
		})
	}

	workflow := compiled(t, "workflow")
	head := "apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata: {name: a, targetActionId: b}\n"
	assert.Empty(t, problems(t, workflow, head+"x-mine: 1\nresources: [{actionId: b, exec: {command: ls}}]"))
	assert.Contains(
		t,
		strings.Join(problems(t, workflow, head+"resources: [{actionId: b, exec: {cmd: ls}}]"), ""),
		"cmd",
	)
	assert.Contains(t, strings.Join(problems(t, workflow, head+"deploy: {apiServer: {port: 1}}"), ""), "port")
	databases := "databases: {main: , two: {file: a.db, setup: [a.sql]}, three: {setup: db/}}"
	assert.Empty(t, problems(t, workflow, head+databases))
	assert.Contains(t, strings.Join(problems(t, workflow, head+"databases: {main: {path: a.db}}"), ""), "path")

	component := "apiVersion: kdeps.io/v1\nkind: Component\nmetadata: {name: a}\n" +
		"evals: [{name: one, input: {q: hi}, assert: {body: {contains: hi}}}]\n"
	assert.Empty(t, problems(t, compiled(t, "component"), component))

	evals := compiled(t, "evals")
	assert.Empty(t, problems(t, evals, "- {name: a, request: {path: /a}, assert: {status: 200}}"))
	assert.Empty(t, problems(t, evals, "evals: [{name: a, request: {path: /a}}]"))
	assert.NotEmpty(t, problems(t, evals, "- {name: a, reqest: {path: /a}}"))
}

// An editor shows no mistake in a file that comes with kdeps.
func TestBuild_ShippedFilesAreRight(t *testing.T) {
	schemas := map[string]*gojsonschema.Schema{}
	for _, kind := range editorschema.Kinds() {
		schemas[kind] = compiled(t, kind)
	}
	checked := 0
	for _, dir := range []string{"examples", "assets/components"} {
		err := filepath.WalkDir(filepath.Join(repoRoot, dir), func(path string, _ fs.DirEntry, err error) error {
			if err != nil || filepath.Ext(path) != ".yaml" {
				return err
			}
			kind := strings.TrimSuffix(filepath.Base(path), ".yaml")
			if filepath.Base(filepath.Dir(path)) == "resources" {
				kind = domain.FileResource
			}
			schema := schemas[kind]
			if schema == nil {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			assert.Empty(t, problems(t, schema, string(data)), path)
			checked++
			return nil
		})
		require.NoError(t, err)
	}
	assert.Greater(t, checked, 100)
}

// An editor shows the first text it finds for a key. At with: of a step that
// calls a known component that is the text of the component with its result,
// and for another component the text of all steps.
func TestBuild_WithSaysWhatTheComponentGives(t *testing.T) {
	opts := options(t)
	opts.Results = map[string]string{"http_request": "Fields: body, data"}
	data, err := editorschema.Build("resource", opts)
	require.NoError(t, err)
	var root map[string]any
	require.NoError(t, json.Unmarshal(data, &root))
	call := lookup(root, root, []string{"component"})
	require.NotNil(t, call)
	with := call["properties"].(map[string]any)["with"].(map[string]any)
	assert.Nil(t, with["description"], "the text of all steps would hide the one of the component")
	general, _ := with["x-kdeps-description"].(string)
	require.NotEmpty(t, general)

	rules := call["allOf"].([]any)
	texts := map[string]string{}
	var other string
	for _, r := range rules {
		rule := r.(map[string]any)
		name := rule["if"].(map[string]any)["properties"].(map[string]any)["name"].(map[string]any)
		if then, ok := rule["then"].(map[string]any); ok {
			w := then["properties"].(map[string]any)["with"].(map[string]any)
			texts[name["const"].(string)], _ = w["description"].(string)
			continue
		}
		w := rule["else"].(map[string]any)["properties"].(map[string]any)["with"].(map[string]any)
		other, _ = w["description"].(string)
		assert.Len(t, name["enum"], len(opts.Components))
	}
	assert.Equal(t, general, other)
	assert.Len(t, texts, len(opts.Components))
	for name, text := range texts {
		assert.True(t, strings.HasPrefix(text, "The inputs of "+name), "%s: %s", name, text)
	}
	assert.Contains(t, texts["http_request"], "\n\nThe step gives a result. Fields: body, data")
	assert.NotContains(t, texts["exec"], "result")

	// kdeps explain still has the text of all steps.
	keys, err := editorschema.Keys("resource", opts)
	require.NoError(t, err)
	for _, key := range keys {
		if key.Path == "component.with" {
			assert.Equal(t, general, key.Description)
			return
		}
	}
	t.Fatal("component.with is not in the keys")
}
