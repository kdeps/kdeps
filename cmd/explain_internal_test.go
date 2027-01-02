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

package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/editorschema"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
)

func runExplainCmd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := newExplainCmd()
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"--dir", t.TempDir()}, args...))
	err := cmd.Execute()
	return out.String(), err
}

// kdeps explain with no word names the first keys, on lines that fit a screen.
func TestExplainCmd_Names(t *testing.T) {
	out, err := runExplainCmd(t)
	require.NoError(t, err)
	assert.Contains(t, out, "one key that says what it does:\n  chat, httpClient, exec, python, component, tool,")
	assert.Regexp(t, `(?m)^Other keys of a step:\n  after, .*flow, .*validations$`, out)
	assert.NotRegexp(t, `(?m)^  .*\bactionId\b`, out, "the first line names actionId")
	assert.Regexp(t,
		`(?m)^Keys of workflow.yaml \(required: apiVersion, kind, metadata\):\n  apiVersion, .*resources`, out)
	assert.Contains(t, out, "What a key does and the keys below it:  kdeps explain chat\n")
	assert.Contains(t, out, "The inputs of a component:              kdeps explain http_request\n")
	assert.Contains(t, out, "Each of these keys with what it does:   kdeps explain --verbose\n")
	assert.NotContains(t, out, "group of keys")
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	assert.LessOrEqual(t, len(lines), 15)
	for _, line := range lines {
		assert.LessOrEqual(t, len(line), explainWidth, line)
	}
	// Every first key of a step is in the list, also one that kdeps gets later.
	index, err := explainIndexFor(t.TempDir(), false)
	require.NoError(t, err)
	names, _ := explainTopNames(index, domain.FileResource)
	require.NotEmpty(t, names)
	for _, name := range names {
		assert.Regexp(t, `\b`+name+`\b`, out)
	}
	for _, name := range stepWorkKeys() {
		assert.Contains(t, names, name, "stepWorkKeys has a key that a step does not have")
	}
}

// With no component known, the short list has no line for one.
func TestPrintExplainNames_NoComponents(t *testing.T) {
	index, err := explainIndexFor(t.TempDir(), false)
	require.NoError(t, err)
	index.names = nil
	var out bytes.Buffer
	printExplainNames(&out, index)
	assert.NotContains(t, out.String(), "The inputs of a component")
	assert.Contains(t, out.String(), "kdeps explain --verbose")
}

func TestExplainCmd_Overview(t *testing.T) {
	cmd := newExplainCmd()
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	cmd.Flags().Bool("verbose", false, "")
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--dir", t.TempDir(), "--verbose"})
	require.NoError(t, cmd.Execute())
	out := buf.String()
	assert.Contains(t, out, "A step (resources/NAME.yaml, or an entry of resources: in workflow.yaml): ")
	assert.Regexp(t, `(?m)^  chat +group of keys +Asks a model\.`, out)
	assert.Regexp(t, `(?m)^  actionId +text +Required\. Name of the step\.`, out)
	assert.Contains(t, out, "\nworkflow.yaml: ")
	assert.Regexp(t, `(?m)^  resources +list of steps `, out)
	assert.Contains(t, out, "kdeps explain chat.loop\n")
	assert.Contains(t, out, "The inputs of a component:         kdeps explain http_request\n")
	assert.Regexp(t, `(?m)^The components \(\d+\): +kdeps info components$`, out)
	assert.Contains(t, out, explainDocs)
	for _, line := range strings.Split(out, "\n") {
		assert.LessOrEqual(t, len(line), explainWidth+len(explainDocs), line)
	}
}

func TestExplainCmd_OneKey(t *testing.T) {
	out, err := runExplainCmd(t, "flow.onError.action")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "flow.onError.action\n  In a step: resources/NAME.yaml"), out)
	assert.Contains(t, out, "  Holds:     text\n  Values:    continue, fail, retry\n")
	assert.Contains(t, out, "  Where it goes:\n    flow:\n      onError:\n        action: continue\n")
	assert.NotContains(t, out, "Keys below it")
	assert.Contains(t, out, "\nDocs:  "+explainDocs+"\n")
}

func TestExplainCmd_KeyWithKeysBelow(t *testing.T) {
	out, err := runExplainCmd(t, "chat.loop")
	require.NoError(t, err)
	assert.Contains(t, out, "  Holds:     group of keys or true or false\n")
	assert.Contains(t, out, "  Where it goes:\n    chat:\n      loop:\n")
	assert.Contains(t, out, "\nKeys below it (")
	assert.Regexp(t, `(?m)^  maxRounds +number +\S`, out)
	assert.Contains(t, out, "\nShow one:  kdeps explain chat.loop.")
}

// A path can have any case, spaces for dots, and no marks of a list or of a
// name of your own. The marks are in what kdeps explain prints.
func TestExplainCmd_WaysToWriteAPath(t *testing.T) {
	for _, args := range [][]string{
		{"validations.fields.*.type"}, {"validations.fields.type"}, {"Validations.Fields.Type"},
		{"validations", "fields", "type"}, {"step.validations.fields.type"}, {"resources.validations.fields.type"},
	} {
		out, err := runExplainCmd(t, args...)
		require.NoError(t, err, args)
		assert.True(t, strings.HasPrefix(out, "validations.fields.*.type\n"), out)
		assert.Contains(t, out, "    validations:\n      fields:\n        NAME:\n          type: string\n")
	}

	out, err := runExplainCmd(t, "deploy.apiServer.routes")
	require.NoError(t, err)
	assert.Contains(t, out, "deploy.apiServer.routes\n  In workflow.yaml\n")
	assert.Contains(t, out, "  Holds:     list of groups of keys\n")
	assert.Regexp(t, `(?m)^  path +text +Required\. `, out)
	assert.Contains(t, out, "Show one:  kdeps explain deploy.apiServer.routes.background\n")

	out, err = runExplainCmd(t, "deploy.apiServer.routes.path")
	require.NoError(t, err)
	assert.Contains(t, out, "deploy.apiServer.routes[].path\n")
	assert.Contains(t, out, "  Required:  yes\n")
	assert.Contains(t, out, "      apiServer:\n        routes:\n          - path: ...\n")
}

// A key that more than one file has is shown for the first file, with the
// command for each other file.
func TestExplainCmd_KeyOfMoreThanOneFile(t *testing.T) {
	out, err := runExplainCmd(t, "metadata.name")
	require.NoError(t, err)
	assert.Contains(t, out, "metadata.name\n  In workflow.yaml\n")
	assert.Contains(t, out, "Also in component.yaml:  kdeps explain component.metadata.name\n")
	assert.Contains(t, out, "Also in agency.yaml:  kdeps explain agency.metadata.name\n")

	out, err = runExplainCmd(t, "component.metadata.name")
	require.NoError(t, err)
	assert.Contains(t, out, "metadata.name\n  In component.yaml, the file of a component of your own\n")
	assert.NotContains(t, out, "Also in")

	// component is also a key of a step.
	out, err = runExplainCmd(t, "component")
	require.NoError(t, err)
	assert.Contains(t, out, "component\n  In a step: ")
	out, err = runExplainCmd(t, "component.interface")
	require.NoError(t, err)
	assert.Contains(t, out, "interface\n  In component.yaml")
	assert.Contains(t, out, "Show one:  kdeps explain interface.inputs\n")
}

func TestExplainCmd_StepsInAnotherFile(t *testing.T) {
	out, err := runExplainCmd(t, "before")
	require.NoError(t, err)
	assert.Contains(t, out, "  Holds:     list of steps\n")
	assert.Contains(t, out, "kdeps explain lists the keys of a step.")
	assert.NotContains(t, out, "Keys below it")
}

func TestExplainCmd_ComponentInputs(t *testing.T) {
	out, err := runExplainCmd(t, "http_request")
	require.NoError(t, err)
	assert.Contains(t, out, "http_request\n  In the component http_request: a step calls it with component:\n")
	assert.Contains(t, out, "  Where it goes:\n    component:\n      name: http_request\n      with:\n")
	assert.Regexp(t, `(?m)^  url +text +Required\. `, out)
	assert.Contains(t, out, "Show one:  kdeps explain http_request.url\n")
	assert.Contains(t, out, "Add it to a project:  kdeps add http_request\n")
	assert.NotContains(t, out, explainDocs)

	out, err = runExplainCmd(t, "http_request.url")
	require.NoError(t, err)
	assert.Contains(t, out, "  Required:  yes\n")
	assert.Contains(t, out, "      name: http_request\n      with:\n        url: ...\n")
}

// The components of the project have their inputs too.
func TestExplainCmd_ComponentOfTheProject(t *testing.T) {
	dir := t.TempDir()
	comp := filepath.Join(dir, "components", "greeter")
	require.NoError(t, os.MkdirAll(comp, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(comp, "component.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Component
metadata: {name: greeter, description: Says hello, version: 1.0.0}
interface:
  inputs:
    - {name: who, type: string, required: true, description: Who to greet}
    - {name: loud, type: boolean, default: false, description: Shout}
    - {name: times, type: integer}
    - {name: words, type: array}
    - {name: more, type: object}
resources:
  - actionId: say
    exec: {command: "echo hello"}
`), 0o600))
	cmd := newExplainCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--dir", dir, "greeter"})
	require.NoError(t, cmd.Execute())
	text := out.String()
	assert.Contains(t, text, "greeter\n  In the component greeter")
	assert.Contains(t, text, "  Says hello\n")
	assert.Regexp(t, `(?m)^  who +text +Required\. Who to greet$`, text)
	assert.Regexp(t, `(?m)^  loud +true or false +Shout$`, text)
	assert.Regexp(t, `(?m)^  times +number$`, text)
	assert.Regexp(t, `(?m)^  words +list$`, text)
	assert.Regexp(t, `(?m)^  more +group of keys$`, text)

	out.Reset()
	cmd.SetArgs([]string{"--dir", dir, "greeter.loud"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "  Default:   false\n")
	assert.Contains(t, out.String(), "        loud: false\n")

	out.Reset()
	cmd.SetArgs([]string{"--dir", dir, "says", "hello"})
	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "Components\n  greeter    Says hello\n")
	assert.Contains(t, out.String(),
		`1 found for "says hello" (keys: 0, components: 1). Show one:  kdeps explain greeter`)
}

func TestExplainCmd_FindsKeysByWords(t *testing.T) {
	out, err := runExplainCmd(t, "timeout")
	require.NoError(t, err)
	assert.Regexp(t, `(?m)^A step \(.*\)\n  approval\.timeout +text +How long the step waits, such as 15m\.$`, out)
	assert.Regexp(t, `(?m)^workflow\.yaml\n  deploy\.limits\.timeout `, out)
	assert.Contains(t, out, ` found for "timeout" (keys: `)
	assert.Contains(t, out, "Show one:  kdeps explain approval.timeout\n")
	// A key with the word as its name comes before one with the word in its name.
	assert.Less(t, strings.Index(out, "exec.timeout"), strings.Index(out, "chat.model.ollamaPullTimeout"))

	out, err = runExplainCmd(t, "retry", "attempts")
	require.NoError(t, err)
	assert.Contains(t, out, "httpClient.retry.maxAttempts")
	assert.Contains(t, out, "flow.onError.maxRetries")

	// The list entries of a path that is shown can be typed in a shell.
	out, err = runExplainCmd(t, "jsonPath", "exists")
	require.NoError(t, err)
	assert.Contains(t, out, "Show one:  kdeps explain evals.assert.body.jsonPath.exists\n")
}

func TestExplainCmd_NothingFound(t *testing.T) {
	_, err := runExplainCmd(t, "chat.loop.maxRuonds")
	require.EqualError(t, err, `chat.loop has no key "maxRuonds"; did you mean "maxRounds"?; its keys: `+
		`compact, keep, maxRounds, memory, session, subagents, tools`)
	_, err = runExplainCmd(t, "chat.loop.maxRounds.more")
	require.EqualError(t, err,
		"chat.loop.maxRounds has no keys below it; see it with: kdeps explain chat.loop.maxRounds")
	_, err = runExplainCmd(t, "valdations")
	require.EqualError(t, err, `no key matches "valdations"; did you mean validations?`)
	_, err = runExplainCmd(t, "http_reqest")
	require.EqualError(t, err, `no key matches "http_reqest"; did you mean http_request?`)
	_, err = runExplainCmd(t, "zzzz", "qqqq")
	require.EqualError(t, err, `no key matches "zzzz qqqq"; kdeps explain lists the first keys`)
}

// A word can be the task of a function of an expression, such as the path
// of an uploaded file: the search names the functions and their command.
func TestExplainCmd_NamesTheFunctionsOfAWord(t *testing.T) {
	out, err := runExplainCmd(t, "upload")
	require.NoError(t, err)
	assert.Contains(t, out, `found for "upload"`)
	assert.True(t, strings.HasSuffix(
		out,
		"Functions of an expression for \"upload\": get, file, info. Show them:  kdeps explain functions upload\n",
	), out)

	// More functions than the line names.
	names := foundFunctionNames(t, "list")
	assert.Equal(t, `Functions of an expression for "list": `+
		strings.Join(names[:explainFunctionNames], ", ")+
		fmt.Sprintf(" and %d more. Show them:  kdeps explain functions list", len(names)-explainFunctionNames),
		explainFunctionsLine("list"))

	// A word of no function adds no line, and JSON stays JSON.
	out, err = runExplainCmd(t, "maxRounds")
	require.NoError(t, err)
	assert.NotContains(t, out, "Functions of an expression")
	assert.Empty(t, explainFunctionsLine("zzzz"))
	out, err = runExplainCmd(t, "upload", "--json")
	require.NoError(t, err)
	assert.NotContains(t, out, "Functions of an expression")

	// A word of a function alone.
	_, err = runExplainCmd(t, "distinct")
	require.EqualError(t, err,
		`no key matches "distinct", but a function of an expression does: kdeps explain functions distinct`)
}

// foundFunctionNames are the names of the functions that kdeps explain functions finds for a word.
func foundFunctionNames(t *testing.T, word string) []string {
	t.Helper()
	found, err := findFunctions(expression.Catalog(), word)
	require.NoError(t, err)
	names := make([]string, 0, len(found))
	for _, doc := range found {
		names = append(names, doc.Name)
	}
	require.Greater(t, len(names), explainFunctionNames)
	return names
}

func TestExplainCmd_JSON(t *testing.T) {
	read := func(args ...string) []editorschema.Key {
		out, err := runExplainCmd(t, append(args, "--json")...)
		require.NoError(t, err)
		var keys []editorschema.Key
		require.NoError(t, json.Unmarshal([]byte(out), &keys))
		return keys
	}
	keys := read("chat.loop")
	require.Greater(t, len(keys), 3)
	assert.Equal(t, "chat.loop", keys[0].Path)
	assert.Equal(t, "resource", keys[0].File)
	assert.Contains(t, keys[0].Keys, "maxRounds")
	assert.Len(t, keys, len(keys[0].Keys)+1)

	keys = read("timeout")
	assert.Equal(t, "approval.timeout", keys[0].Path)

	all := read()
	assert.Greater(t, len(all), 600)
	files := map[string]int{}
	for _, key := range all {
		files[key.File]++
		assert.NotEmpty(t, key.Type, key.Path)
	}
	for _, file := range []string{"resource", "workflow", "component", "agency", "components/http_request"} {
		assert.Positive(t, files[file], file)
	}
}

// Every key has a description: kdeps explain and an editor show it.
func TestExplainCmd_EveryKeyHasADescription(t *testing.T) {
	index, err := explainIndexFor("", true)
	require.NoError(t, err)
	for _, key := range index.keys {
		assert.NotEmpty(t, key.Description, "%s of %s: add it to pkg/editorschema/describe.yaml", key.Path, key.File)
		found := index.find(key.File + "." + key.Path)
		if key.File != "resource" || len(found) == 0 { // a step also has a key "component"
			require.NotEmpty(t, found, key.Path)
		}
		assert.NotEmpty(t, index.find(explainRef(index, key)), key.Path)
		assert.Equal(t, len(key.Keys), len(index.below(key)), "%s of %s", key.Path, key.File)
	}
}

func TestExplainCmd_BrokenProject(t *testing.T) {
	dir := t.TempDir()
	comp := filepath.Join(dir, "components", "broken")
	require.NoError(t, os.MkdirAll(comp, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(comp, "component.yaml"), []byte("kind: ["), 0o600))
	cmd := newExplainCmd()
	cmd.SilenceUsage, cmd.SilenceErrors = true, true
	cmd.SetArgs([]string{"--dir", dir, "chat"})
	require.ErrorContains(t, cmd.Execute(), "broken")

	_, err := newExplainIndex([]string{"nothing"}, editorschema.Options{})
	require.ErrorContains(t, err, "unknown kind of file")
}

func TestExplainTexts(t *testing.T) {
	assert.Equal(t, "other", explainFileLabel("other"))
	assert.Equal(t, "Required. What \\| it does. Values: <span v-pre>`a`</span>. Default: <span v-pre>`a`</span>.",
		explainMarkdownText(editorschema.Key{
			Description: "What | it does.", Required: true, Values: []string{"a"}, Default: "a",
		}))
}

// The docs site reads {{ }} in a page as an expression of its own.
func TestExplainMarkdown_KeepsExpressionsAsText(t *testing.T) {
	text := explainMarkdownText(editorschema.Key{Description: "Such as {{ get('q') }}."})
	assert.Equal(t, "<span v-pre>Such as {{ get('q') }}.</span>", text)
	out, err := runExplainCmd(t, "--markdown")
	require.NoError(t, err)
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "{{") {
			assert.Regexp(t, `<span v-pre>[^<]*\{\{`, line)
		}
	}
}

func TestExplainPlace(t *testing.T) {
	place := func(path, kind string, values ...string) string {
		return explainPlace(editorschema.Key{File: "resource", Path: path, Type: kind, Values: values})
	}
	assert.Equal(t, "    a:\n      - b:\n          c: 1\n", place("a[].b.c", "number"))
	assert.Equal(t, "    a:\n      NAME:\n        b: true\n", place("a.*.b", "true or false"))
	assert.Equal(t, "    a:\n      - ...\n", place("a", "list of text"))
	assert.Equal(t, "    a: [GET]\n", place("a", "list of text", "GET", "POST"))
	assert.Equal(t, "    a:\n      NAME: ...\n", place("a", "names of your own"))
	assert.Equal(t, "    a:\n", place("a", "any value"))
}

func TestExplainShort(t *testing.T) {
	assert.Equal(t, "One. Two.", explainShort("One.  Two.", 30))
	assert.Equal(t, "The first sentence is here.",
		explainShort("The first sentence is here. The second one is long.", 40))
	assert.Equal(t, "One long sentence with no end in...",
		explainShort("One long sentence with no end in sight at all", 36))
	many := strings.Split(strings.Repeat("v,", explainMaxValues+2), ",")
	assert.True(t, strings.HasSuffix(explainValues(many[:explainMaxValues+2]), " and 2 more"))
}

// The key list of the docs is what kdeps explain --markdown prints. After a
// change to describe.yaml or to a schema, write the page again:
//
//	go run . explain --markdown > docs/v2/reference/key-list.md
func TestExplainCmd_DocsPageIsCurrent(t *testing.T) {
	out, err := runExplainCmd(t, "--markdown")
	require.NoError(t, err)
	page, err := os.ReadFile(filepath.Join(repoRoot(t), "docs", "v2", "reference", "key-list.md"))
	require.NoError(t, err)
	assert.Equal(t, out, strings.ReplaceAll(string(page), "\r\n", "\n"),
		"write the page again: go run . explain --markdown > docs/v2/reference/key-list.md")

	assert.Contains(t, out, "\n## A step\n\n"+
		"A step (resources/NAME.yaml, or an entry of resources: in workflow.yaml).\n\n"+
		"| Key | Holds | What it does |\n| :--- | :--- | :--- |\n| <span v-pre>`actionId`</span> | text | Required. ")
	assert.Contains(t, out, "\n### chat\n\n| Key | Holds | What it does |\n")
	assert.Contains(t, out, "\n### metadata (component)\n")
	assert.Contains(t, out,
		"Values: <span v-pre>`continue`</span>, <span v-pre>`fail`</span>, <span v-pre>`retry`</span>.")
}
