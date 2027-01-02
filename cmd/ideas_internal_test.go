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

package cmd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/editorschema"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// ideaFormulas are two agents, three components and the chat step, as the
// registry writes them.
func ideaFormulas(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	agent := packageFormula("chatgpt-clone", "1.0.0", "workflow", "http://x/a.kdeps")
	agent.Description = "A private chat page"
	agent.Tags = []string{"chatbot"}
	paid := packageFormula("chat-radio", "1.0.0", "workflow", "http://x/b.kdeps")
	paid.Description, paid.Pricing = "A chatbot on the radio", &formulas.Pricing{OneTime: 59}
	books := packageFormula("bookkeeping-agency", "1.0.0", "agency", "http://x/c.kdeps")
	useFormulas(t, agent, paid, books,
		partFormula("http_request", "kdeps-component", "Make an HTTP request"),
		partFormula("email_send", "kdeps-component", "Send an email"),
		partFormula("jira_get", "kdeps-component", "Read Jira. Needs JIRA_EMAIL"),
		partFormula("read_email_tool", "tool", "Reads an email"),
		formulas.Formula{Name: "base-resource-chat", Type: "resource", Version: "1", Tags: []string{"kdeps", "chat"}})
}

// partFormula is the formula of a part of kdeps, such as the component name.
func partFormula(name, kind, about string) formulas.Formula {
	full := "base-" + strings.TrimPrefix(kind, "kdeps-") + "-" + name
	return formulas.Formula{Name: full, Type: kind, Version: "1.0.0", Description: about}
}

func searchFor(t *testing.T, args ...string) string {
	t.Helper()
	cmd := newRegistrySearchCmd()
	cmd.Flags().Bool("verbose", false, "")
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs(args)
	require.NoError(t, cmd.Execute())
	return out.String()
}

func TestSearch_EverydayWords(t *testing.T) {
	ideaFormulas(t)
	out := searchFor(t, "weather")
	assert.Contains(t, out, "http_request")
	assert.Contains(t, out, "such as a free weather service")
	assert.NotContains(t, out, "Nothing found")

	out = searchFor(t, "invoices")
	assert.Contains(t, out, "bookkeeping-agency")

	// The step for the word comes before one that only names it.
	out = searchFor(t, "emial")
	assert.Contains(t, out, "Nothing found for emial. This is what fits email:")
	assert.Less(t, strings.Index(out, "email_send"), strings.Index(out, "jira_get"))

	// A typing error of a part of the name of an agent.
	out = searchFor(t, "chatgtp")
	assert.Contains(t, out, "This is what fits chatgpt:")
	assert.Contains(t, out, "chatgpt-clone")
	assert.Contains(t, out, "  chat  Ask a model")

	assert.Contains(t, searchFor(t, "repeat"), "kdeps explain flow.items")
	assert.Contains(t, searchFor(t, "banana"), "Nothing found for banana.")
	assert.Contains(t, searchFor(t, "banana", "--type", "tool"), "Nothing found for banana.")
}

func TestNameIdeas(t *testing.T) {
	ideaFormulas(t)
	ctx := t.Context()
	steps := nameIdeas(ctx, "send-email", ideaSteps)
	assert.Contains(t, steps, "email_send")
	assert.NotContains(t, steps, "jira_get", "its description alone has the word")
	assert.Contains(t, steps, "More: kdeps search send email")

	templates := nameIdeas(ctx, "chatbot", ideaTemplates)
	assert.Contains(t, templates, "kdeps new NAME --template AGENT")
	assert.Contains(t, templates, "chatgpt-clone")
	assert.NotContains(t, templates, "chat-radio", "kdeps makes no project of a paid agent")
	assert.Contains(t, nameIdeas(ctx, "chatbot", ideaAgents), "chat-radio")

	assert.Contains(t, nameIdeas(ctx, "jira", ideaAll), "jira_get")
	assert.Empty(t, nameIdeas(ctx, "banana", ideaAll))

	_, err := findFormula(ctx, "chatbot")
	require.ErrorContains(t, withIdeas(ctx, err, "chatbot", ideaAll), "chatgpt-clone")
	offline := withIdeas(ctx, errors.New("no network"), "chatbot", ideaAll)
	assert.Equal(t, "no network\nFind a package, a component or a tool: kdeps search chatbot", offline.Error())
}

// brokenFormulas cannot read the registries from the search with number fail on.
type brokenFormulas struct {
	fakeFormulas

	fail int
	done *int
}

func (b brokenFormulas) Search(ctx context.Context, query string) ([]formulas.Formula, error) {
	*b.done++
	if *b.done >= b.fail {
		return nil, errors.New("no registry")
	}
	return b.fakeFormulas.Search(ctx, query)
}

func TestFindIdeas_RegistryFails(t *testing.T) {
	for query, searches := range map[string]int{"weather": 2, "emial": 3, "invoice": 3} {
		for fail := 1; fail <= searches; fail++ {
			_, err := findIdeas(t.Context(), brokenFormulas{fail: fail, done: new(int)}, query)
			require.ErrorContains(t, err, "no registry", "%s %d", query, fail)
		}
	}
	orig := formulaSource
	t.Cleanup(func() { formulaSource = orig })
	formulaSource = func() (formulaFinder, error) { return brokenFormulas{fail: 1, done: new(int)}, nil }
	assert.Empty(t, nameIdeas(t.Context(), "weather", ideaAll))
	formulaSource = func() (formulaFinder, error) { return nil, errors.New("bad config") }
	assert.Empty(t, nameIdeas(t.Context(), "weather", ideaAll))
}

func TestEverydayHint(t *testing.T) {
	assert.Equal(t, "Steps for weather: http_request, web_search. Add one to a project: kdeps add NAME. "+
		"Agents for it: kdeps search weather", everydayHint("weather"))
	assert.Contains(t, everydayHint("repeat"), "kdeps explain flow.items")
	assert.Empty(t, everydayHint("banana"))

	root := createRootCommand()
	require.ErrorContains(t, notCommandError(root, []string{"email"}, "email"), "Steps for email: email_send")
	require.ErrorContains(t, notCommandError(root, []string{"modle"}, "modle"), "Did you mean kdeps model?")
	require.ErrorContains(t, findCommands(&bytes.Buffer{}, root, "spreadsheets"), "Steps for spreadsheet: sheet_read")
	index, err := newExplainIndex(explainFiles(), editorschema.Options{})
	require.NoError(t, err)
	require.ErrorContains(t, index.noMatch("weather"), "Steps for weather: http_request")
}

// Each key that the table names is one that kdeps explain shows.
func TestEverydayTasks_KeysExist(t *testing.T) {
	index, err := newExplainIndex(explainFiles(), editorschema.Options{})
	require.NoError(t, err)
	for _, task := range suggest.Tasks() {
		if task.Explain != "" {
			assert.NotEmpty(t, index.find(task.Explain), task.Explain)
		}
	}
}

func TestAgentHint(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	assert.Contains(t, agentHint("shop"), "install it first: kdeps install shop", "no copy of the registry")
	dir := filepath.Join(home, ".kdeps", "registries", "kdeps", "registry", "formulas")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(dir), ".fetched"), []byte("now"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "shop.yaml"), []byte("name: shop\n"), 0o600))
	assert.Contains(t, agentHint("shop"), "kdeps install shop")
	assert.Equal(t, "No agent of kdeps.io has this name. Find one: kdeps search weather", agentHint("weather"))
}

func TestModelHint(t *testing.T) {
	hint := modelHint("mistral")
	assert.Contains(t, hint, "\nLocal models: mistral7")
	assert.NotContains(t, hint, "mistral7:", "one size of a model")
	assert.Contains(t, hint, "\nCloud models: mistral-")
	assert.Contains(t, modelHint("llama3.9"), "did you mean")
	assert.Empty(t, modelHint("banana"))
}

func TestEdit_ProjectAndSteps(t *testing.T) {
	ideaFormulas(t)
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "resources"), 0o750))
	workflow := "metadata:\n  name: p\nresources:\n  - actionId: inline\n    name: I\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(workflow), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "a.yaml"), []byte("actionId: fetch\n"), 0o600))
	var opened []string
	orig := launchEditorFunc
	t.Cleanup(func() { launchEditorFunc = orig })
	launchEditorFunc = func(p string) error { opened = append(opened, filepath.Base(p)); return nil }
	edit := func(args ...string) error {
		opened = nil
		cmd := newEditCmd()
		cmd.SilenceUsage, cmd.SilenceErrors = true, true
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetArgs(args)
		return cmd.Execute()
	}

	require.NoError(t, edit("--dir", dir))
	assert.Equal(t, []string{"workflow.yaml"}, opened)
	require.NoError(t, edit("--dir", dir, "fetch", "inline"))
	assert.Equal(t, []string{"a.yaml", "workflow.yaml"}, opened)
	require.ErrorContains(t, edit("--dir", dir, "fetc"), "did you mean fetch?")
	assert.Empty(t, opened)

	// A ready-made agent, in a project and outside one.
	for _, in := range []string{dir, t.TempDir()} {
		require.ErrorContains(t, edit("--dir", in, "chatgpt-clone"),
			"kdeps new my-chatgpt-clone --template chatgpt-clone")
	}
	require.NoError(t, os.MkdirAll(filepath.Join(os.Getenv("HOME"), ".kdeps", "agents", "mine"), 0o750))
	require.ErrorContains(t, edit("--dir", dir, "mine"), "mine is a ready-made agent")

	empty := t.TempDir()
	require.ErrorContains(t, edit("--dir", empty), "no workflow.yaml in")
	require.ErrorContains(t, edit("--dir", empty, "fetch"), "no workflow.yaml in")
	require.ErrorContains(t, edit("--formula"), "name the package")
	require.ErrorContains(t, edit("--formula", "chatbot"), "chatgpt-clone")
	require.NoError(t, edit("--formula", "chatgpt-clone"))
	assert.Equal(t, []string{"chatgpt-clone.yaml"}, opened)
	require.NoError(t, edit("kdeps/registry/chatgpt-clone"))

	launchEditorFunc = func(string) error { return errors.New("editor failed") }
	require.ErrorContains(t, edit("--dir", dir, "fetch"), "editor failed")
	formulaSource = func() (formulaFinder, error) { return nil, errors.New("bad config") }
	require.ErrorContains(t, edit("--dir", dir, "other"), "the project has no step named other")
}
