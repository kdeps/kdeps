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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/datadir"
)

const copyWorkflow = `apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: shop   # the name
  version: "2.1.0"
  targetActionId: response
deploy:
  apiServer:
    portNum: 17311
    routes:
      - {path: /chat, methods: [POST]}
  webServer:
    portNum: 17311
databases:
  main: {setup: db/}
resources:
  - actionId: inline
    flow: {requires: [llm]}
    apiResponse:
      response: {a: get('inline').x}
`

// copyProjects is a folder with the project shop, which has one of each thing
// that a copy must take or leave.
func copyProjects(t *testing.T) {
	t.Helper()
	cleanHome(t)
	t.Chdir(t.TempDir())
	for name, text := range map[string]string{
		"shop/workflow.yaml":                  copyWorkflow,
		"shop/resources/llm.yaml":             "actionId: llm\nchat: {model: {name: pybot}, context: {prompt: hi}}\n",
		"shop/resources/fetch.yaml":           "actionId: fetch\ncomponent: {name: crm, with: {file: list.txt}}\n",
		"shop/resources/response.yaml":        "actionId: response\nflow:\n  requires:\n    - llm\napiResponse: {response: ok}\n",
		"shop/README.md":                      "# shop\nopen http://localhost:17311\nkdeps run shop-1.0.0.kdeps\nA shop is a place.\n",
		"shop/public/index.html":              "<title>shop</title><p>my shop</p>",
		"shop/.env":                           "KEY=1\nKDEPS_BIND_PORT=17311\n",
		"shop/data/main.db":                   "rows",
		"shop/data/main.db-wal":               "more",
		"shop/run.log":                        "log",
		"shop/.git/config":                    "git",
		"shop/list.txt":                       "a list",
		"shop/notes.txt":                      "the notes",
		"shop/components/crm/component.yaml":  "kind: Component\nmetadata: {name: crm}\n",
		"neighbor/workflow.yaml":              strings.ReplaceAll(copyWorkflow, "17311", "17312"),
		"neighbor/resources/unreadable/x.txt": "",
	} {
		writeUndo(t, name, text)
	}
}

func readCopy(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.FromSlash(name))
	require.NoError(t, err)
	return string(raw)
}

func copyRun(t *testing.T, args ...string) (string, error) {
	t.Helper()
	return runUndo(t, keepsVersions(newCopyCmd(), copiesStep), args...)
}

func TestCopy_Agent(t *testing.T) {
	copyProjects(t)
	out, err := copyRun(t, "shop", "shop-nl")
	require.NoError(t, err, out)
	wf := readCopy(t, "shop-nl/workflow.yaml")
	assert.Contains(t, wf, `name: "shop-nl"   # the name`)
	assert.Contains(t, wf, `version: "1.0.0"`)
	assert.Equal(t, 2, strings.Count(wf, "portNum: 17313"), "17312 is the port of the project next to it")
	assert.Equal(t, "# shop-nl\nopen http://localhost:17313\nkdeps run shop-nl-1.0.0.kdeps\nA shop is a place.\n",
		readCopy(t, "shop-nl/README.md"))
	assert.Equal(t, "<title>shop-nl</title><p>my shop</p>", readCopy(t, "shop-nl/public/index.html"))
	assert.Equal(t, "KEY=1\n# KDEPS_BIND_PORT=17311\n", readCopy(t, "shop-nl/.env"))
	for _, name := range []string{"data/main.db", "data/main.db-wal", "run.log", ".git"} {
		assert.NoFileExists(t, filepath.Join("shop-nl", name))
		assert.NoDirExists(t, filepath.Join("shop-nl", name))
	}
	assert.Contains(t, out, "data/main.db. To copy it too: --data")
	assert.Contains(t, out, "cd shop-nl")
	assert.NotContains(t, out, "Take it back")
	assert.Equal(t, copyWorkflow, readCopy(t, "shop/workflow.yaml"))

	out, err = copyRun(t, "shop/workflow.yaml", "full", "--data")
	require.NoError(t, err, out)
	assert.Equal(t, "rows", readCopy(t, "full/data/main.db"))
	assert.Contains(t, readCopy(t, "full/workflow.yaml"), "portNum: 17314")
}

func TestCopy_AgentLinks(t *testing.T) {
	copyProjects(t)
	writeUndo(t, "facts/a.txt", "a")
	if err := os.Symlink(filepath.Join("..", "facts"), filepath.Join("shop", "facts")); err != nil {
		t.Skip("no links here")
	}
	require.NoError(t, os.Symlink(filepath.Join("..", "nowhere"), filepath.Join("shop", "gone")))
	require.NoError(t, os.Symlink("list.txt", filepath.Join("shop", "same.txt")))
	_, err := copyRun(t, "shop", "deep/er/shop2")
	require.NoError(t, err)
	assert.Equal(t, "a", readCopy(t, "deep/er/shop2/facts/a.txt"))
	assert.Equal(t, "a list", readCopy(t, "deep/er/shop2/same.txt"))
	link, err := os.Readlink(filepath.FromSlash("deep/er/shop2/same.txt"))
	require.NoError(t, err)
	assert.NoFileExists(t, "deep/er/shop2/gone")
	assert.Equal(t, "list.txt", link, "it stays in the copy")
}

func TestCopy_AgentRefused(t *testing.T) {
	copyProjects(t)
	for want, args := range map[string][]string{
		"name the new agent":      {"shop"},
		"already exists":          {"shop", "neighbor"},
		"is inside shop":          {"shop", "shop/two"},
		"a copy of an agent has":  {"shop", "x", "--before", "llm"},
		"no folder with an agent": {"nothing", "x"},
		"a step has none":         {"llm", "x", "--dir", "shop", "--data"},
	} {
		out, err := copyRun(t, args...)
		require.Error(t, err, out)
		assert.Contains(t, err.Error(), want)
	}
	writeUndo(t, "broken/workflow.yaml", "metadata: {name: [\n")
	_, err := copyRun(t, "broken", "broken2")
	require.Error(t, err)
	assert.NoDirExists(t, "broken2", "a copy that fails leaves nothing")
}

func TestCopy_Agency(t *testing.T) {
	cleanHome(t)
	t.Chdir(t.TempDir())
	writeUndo(t, "team/agency.yaml",
		"kind: Agency\nmetadata: {name: team, version: 1.0.0, targetAgentId: front}\nagents:\n  - agents/front\n")
	writeUndo(t, "team/agents/front/workflow.yaml", strings.ReplaceAll(copyWorkflow, "name: shop", "name: front"))
	out, err := copyRun(t, "team", "team2")
	require.NoError(t, err, out)
	assert.Contains(t, out, "Its agents keep their names (front)")
	assert.Contains(t, out, "kdeps run agency.yaml")
	assert.Contains(t, readCopy(t, "team2/agents/front/workflow.yaml"), "portNum: 17312")

	out, err = copyRun(t, "team/agents/front", "team/agents/back")
	require.NoError(t, err, out)
	assert.Contains(t, out, "Added agents/back to the agents: of agency.yaml")
	assert.Contains(t, out, "agent: {name: back, params: {...}}")
	assert.Contains(t, readCopy(t, "team/agency.yaml"), "  - agents/back")
}

func TestCopy_Step(t *testing.T) {
	copyProjects(t)
	t.Chdir("shop")
	out, err := copyRun(t, "llm", "translate")
	require.NoError(t, err, out)
	assert.Contains(t, readCopy(t, "resources/translate.yaml"), "actionId: translate")
	assert.Contains(t, readCopy(t, "resources/response.yaml"), "    - translate")
	assert.Contains(t, out, "get('translate').message.content")
	assert.Contains(t, out, "Take it back: kdeps undo")

	out, err = copyRun(t, "llm", "--before", "translate") // the name is free to choose
	require.NoError(t, err, out)
	assert.Contains(t, readCopy(t, "resources/translate.yaml"), "- llm2")

	out, err = copyRun(t, "inline", "own")
	require.NoError(t, err, out)
	assert.Contains(t, readCopy(t, "resources/own.yaml"),
		"actionId: own\nflow: {requires: [llm]}\napiResponse:\n  response: {a: get('own').x}\n")

	out, err = copyRun(t, "response", "second")
	require.NoError(t, err, out)
	assert.Contains(t, out, "No step requires second")
	assert.Contains(t, out, "in another step")

	for want, args := range map[string][]string{
		"did you mean llm?":                            {"lm", "x"},
		"already in resources":                         {"llm", "fetch"},
		"a step named inline is already in workflow.y": {"llm", "inline"},
		"is not an actionId":                           {"llm", "a b"},
	} {
		_, err = copyRun(t, args...)
		require.ErrorContains(t, err, want)
	}
}

func TestCopy_StepFromAnotherProject(t *testing.T) {
	copyProjects(t)
	writeUndo(t, "shop/resources/quote.yaml.j2", `actionId: quote
flow:
  requires: [fetch]
validations:
  routes: [/chat]
component:
  name: sql
  with:
    connectionName: main
    query: "{{ get('llm').message.content }} {{ env('SHOP_KEY') }} {{ secret('SET') }} {{ file('notes.txt') }}"
`)
	writeUndo(t, "sales/workflow.yaml", "metadata:\n  name: sales\n  targetActionId: response\n")
	writeUndo(t, "sales/resources/response.yaml", "actionId: response\napiResponse: {response: ok}\n")
	writeUndo(t, "sales/resources/llm.yaml", "actionId: llm\nchat: {context: {prompt: other}}\n")
	writeUndo(t, "sales/notes.txt", "my own notes")
	writeUndo(t, "sales/.env", "SET=1\n")
	t.Chdir("sales")
	out, err := copyRun(t, "quote", "offer", "--from", "../shop")
	require.NoError(t, err, out)
	assert.Contains(t, readCopy(t, "resources/offer.yaml.j2"), "actionId: offer")
	assert.Contains(t, out, "Copied with it: resources/fetch.yaml, components/crm, list.txt")
	assert.Contains(t, out, "different in the other one: the step llm, notes.txt")
	assert.Equal(t, "my own notes", readCopy(t, "notes.txt"))
	assert.Equal(t, "a list", readCopy(t, "list.txt"))
	assert.FileExists(t, "components/crm/component.yaml")
	assert.Contains(t, out, "databases: main (see ../shop/workflow.yaml)")
	assert.Contains(t, out, "set in .env: SHOP_KEY\n")
	assert.Contains(t, out, "offer runs only for /chat")
	assert.Contains(t, readCopy(t, "resources/response.yaml"), "- offer")

	_, err = copyRun(t, "llm", "--from", "../shop")
	require.ErrorContains(t, err, "kdeps copy llm llm2 --from ../shop")
	_, err = copyRun(t, "nope", "--from", "../shop")
	require.ErrorContains(t, err, "no step named nope")
	_, err = copyRun(t, "llm", "--from", "../nowhere")
	require.ErrorContains(t, err, "no workflow.yaml")

	// kdeps add and kdeps new with a path of a project name kdeps copy.
	var w bytes.Buffer
	require.ErrorContains(t, addStep(&w, ".", "../shop/resources/llm.yaml", ""), "kdeps copy llm --from ../shop")
	require.ErrorContains(t, addStep(&w, ".", "../shop", ""), "kdeps copy STEP --from ../shop")
	require.ErrorContains(t, newFromAgent(nil, "x", "../shop", false), "kdeps copy ../shop x")
}

func TestCopy_Completion(t *testing.T) {
	copyProjects(t)
	c := newCopyCmd()
	assert.Equal(t, []string{described("neighbor", "an agent in this folder"),
		described("shop", "an agent in this folder")}, copyNames(c, ""))
	require.NoError(t, c.Flags().Set("from", "shop"))
	assert.Equal(t, []string{"fetch", "inline", "llm", "response"}, copyNames(c, ""))
}

func TestWarnSameName(t *testing.T) {
	copyProjects(t)
	var w bytes.Buffer
	warnSameName(&w, "shop", "shop", false)
	assert.Empty(t, w.String(), "the other one does not run")
	warnSameName(&w, "shop", "shop", true)
	assert.Contains(t, w.String(), "neighbor has the name shop too")
	w.Reset()
	warnSameName(&w, "shop", "", true)
	warnSameName(&w, "shop", "other", true)
	assert.Empty(t, w.String())
	writeUndo(t, "a.kdeps", "a package")
	assert.True(t, hasName("a.kdeps", "shop"))
	assert.False(t, hasName("nowhere", "shop"))
}

func TestCopy_FailsWithNothingLeft(t *testing.T) {
	copyProjects(t)
	_, err := copyRun(t, "shop", "shop/list.txt/x")
	require.Error(t, err)
	_, err = copyRun(t, "shop", "neighbor/workflow.yaml/x")
	require.Error(t, err, "a file is in the way")

	require.NoError(t, os.Remove("shop/README.md"))
	writeUndo(t, "shop/README.md/a.txt", "a folder with the name of a file")
	_, err = copyRun(t, "shop", "shop3")
	require.Error(t, err)
	assert.NoDirExists(t, "shop3")
}

func TestCopy_LastPortStays(t *testing.T) {
	copyProjects(t)
	writeUndo(t, "shop/workflow.yaml", strings.ReplaceAll(copyWorkflow, "17311", "65535"))
	out, err := copyRun(t, "shop", "shop3")
	require.NoError(t, err, out)
	assert.Contains(t, readCopy(t, "shop3/workflow.yaml"), "portNum: 65535")
	assert.NotContains(t, out, "Its port is")
}

func TestCopy_StepThatCannotCome(t *testing.T) {
	copyProjects(t)
	writeUndo(t, "shop/resources/bad.yaml", "actionId: bad\nchat: [\n")
	writeUndo(t, "shop/resources/reads.yaml",
		"actionId: reads\nflow: {requires: [fetch]}\napiResponse: {response: ok}\n")
	writeUndo(t, "shop/resources/odd.yaml",
		"actionId: odd\nvalidations: {routes: 3}\ncomponent: {name: python, with: {scriptFile: run.py}}\n")
	writeUndo(t, "shop/resources/mine.yaml",
		"actionId: mine\nvalidations: {routes: [/chat]}\napiResponse: {response: ok}\n")
	writeUndo(t, "shop/team/agency.yaml", "kind: Agency\n")
	t.Chdir("neighbor")
	_, err := copyRun(t, "bad", "--from", "../shop")
	require.Error(t, err)
	assert.NoFileExists(t, "resources/bad.yaml")

	writeUndo(t, "resources/fetch.yaml", "actionId: other\napiResponse: {response: ok}\n")
	_, err = copyRun(t, "reads", "--from", "../shop")
	require.ErrorContains(t, err, "resources/fetch.yaml already exists")

	out, err := copyRun(t, "odd", "--from", "../shop")
	require.NoError(t, err, out)
	out, err = copyRun(t, "mine", "--from", "../shop")
	require.NoError(t, err, out)
	assert.NotContains(t, out, "runs only for", "this project has the route")

	_, err = copyRun(t, "llm", "x", "--dir", "../shop/team")
	require.ErrorContains(t, err, "kdeps add agent")
	assert.Empty(t, copyInstead("../shop/list.txt", "."))
	assert.Empty(t, copyInstead("resources/fetch.yaml", "."))
}

func TestCopy_AgentThatRuns(t *testing.T) {
	askShop(t, echo)
	running := runningAgents(t.Context())
	require.Len(t, running, 1)
	shop, name := agentFolder(running[0]), agentName(running[0])
	t.Chdir(t.TempDir())
	_, err := copyRun(t, shop, "two", "--data")
	require.ErrorContains(t, err, name+" runs, and a copy of its databases can be incomplete")
	out, err := copyRun(t, shop, "two")
	require.NoError(t, err, out)

	// The same name again: both are one agent for what kdeps keeps.
	writeUndo(t, "three/workflow.yaml", "metadata:\n  name: "+name+"\n")
	var w bytes.Buffer
	warnSameName(&w, "three", name, false)
	assert.Contains(t, w.String(), "has the name "+name+" too")

	w.Reset()
	datadir.Unpacked("three", "three.kdeps")
	warnSameName(&w, "three", name, false)
	assert.Empty(t, w.String(), "a package that kdeps unpacked")
}
