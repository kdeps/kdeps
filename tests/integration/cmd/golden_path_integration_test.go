// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
)

func runRoot(t *testing.T, args ...string) error {
	t.Helper()
	root := cmd.NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	return root.Execute()
}

// The README quickstart: kdeps new, then kdeps validate. kdeps run with no
// token stops at once with the token error, before it holds the port.
func TestGoldenPath_NewValidateRunWithoutToken(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv("KDEPS_SCALE_DIRECT", "")

	require.NoError(t, runRoot(t, "new", "my-agent"))
	t.Chdir("my-agent")
	// The default template starts on PyBot: no model weights to download.
	llmRes, err := os.ReadFile(filepath.Join("resources", "llm.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(llmRes), "name: pybot")
	require.NoError(t, runRoot(t, "validate", "workflow.yaml"))

	err = runRoot(t, "run", "workflow.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "KDEPS_API_AUTH_TOKEN")
	assert.NotContains(t, err.Error(), "scale to zero")

	// In the project folder the path is optional: run, validate and test
	// work on the current folder.
	require.NoError(t, runRoot(t, "validate"))
	err = runRoot(t, "run")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "KDEPS_API_AUTH_TOKEN", "a bare kdeps run reaches the same token check")
	err = runRoot(t, "run", "a", "b")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "kdeps run does not use \"b\"")

	// Outside a project, the bare command names the folder with no workflow.
	t.Chdir(t.TempDir())
	err = runRoot(t, "validate")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no agency.yaml, component.yaml, or workflow.yaml found in .")
}

// A template that is not a project scaffold (a report page, resource
// snippets) is an error that lists the scaffolds, and nothing is written.
func TestGoldenPath_NewUnknownTemplate(t *testing.T) {
	// The name can be an agent too: no test asks the real registry.
	orig := formulas.ArchiveURL
	formulas.ArchiveURL = func(string) string { return "http://127.0.0.1:1/x" }
	t.Cleanup(func() { formulas.ArchiveURL = orig })
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	for _, tpl := range []string{"knowledge", "resources", "no-such-template"} {
		err := runRoot(t, "new", "x-"+tpl, "--template", tpl)
		require.Error(t, err, tpl)
		assert.Contains(t, err.Error(), `unknown template "`+tpl+`"`)
		assert.Contains(t, err.Error(),
			"agency, api-service, assistant, component, email-bot, github-bot, sql-agent, telegram-bot, whatsapp-bot")
		assert.NoDirExists(t, "x-"+tpl)
	}
}

// Every project scaffold that kdeps new lists writes a project that
// validates, with an AGENTS.md for coding agents.
func TestGoldenPath_EveryTemplateValidates(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION", "")
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "")
	t.Setenv("WHATSAPP_PHONE_NUMBER_ID", "")
	t.Setenv("WHATSAPP_VERIFY_TOKEN", "")
	t.Setenv("WHATSAPP_APP_SECRET", "")
	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("EMAIL_ADDRESS", "me@example.com")
	t.Setenv("EMAIL_PASSWORD", "test-password")
	t.Setenv("GITHUB_TOKEN", "test-token")
	t.Setenv("GITHUB_REPOSITORY", "ann/shop")
	for _, tpl := range []string{
		"agency", "api-service", "assistant", "component", "email-bot", "github-bot", "sql-agent", "telegram-bot", "whatsapp-bot",
	} {
		name := "t-" + tpl
		require.NoError(t, runRoot(t, "new", name, "--template", tpl), tpl)
		assert.FileExists(t, filepath.Join(name, "AGENTS.md"), tpl)
		if tpl == "component" {
			// Like every template, a new component starts on PyBot: no model download.
			data, err := os.ReadFile(filepath.Join(name, "component.yaml"))
			require.NoError(t, err)
			assert.Contains(t, string(data), "        name: pybot\n")
			assert.Contains(t, string(data), `prompt: "{{ get('t-component.question') }}"`)
		}
		if tpl == "sql-agent" {
			// It has its own database. Without databases:, a connection that is
			// not set fails validate, and the error names it.
			file := filepath.Join(name, "workflow.yaml")
			own, err := os.ReadFile(file)
			require.NoError(t, err)
			bare := strings.Replace(string(own), "databases:\n  main:\n    setup: db/\n", "", 1)
			require.NotEqual(t, string(own), bare)
			require.NoError(t, os.WriteFile(file, []byte(bare), 0o600))
			err = runRoot(t, "validate", name)
			require.ErrorContains(t, err, `missing runtime configuration: sql connection "main"`)
			require.NoError(t, os.WriteFile(file, own, 0o600))
		}
		if tpl == "whatsapp-bot" {
			// The reply reads env('WHATSAPP_PHONE_NUMBER_ID'), and its tool needs the token.
			err := runRoot(t, "validate", name)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "environment variable WHATSAPP_PHONE_NUMBER_ID")
			assert.Contains(t, err.Error(), "WHATSAPP_ACCESS_TOKEN for ")
			assert.Contains(t, err.Error(), "WHATSAPP_VERIFY_TOKEN for ")
			assert.Contains(t, err.Error(), "WHATSAPP_APP_SECRET for ")
			assert.NotContains(t, err.Error(), "required environment variables are not set")
			t.Setenv("WHATSAPP_ACCESS_TOKEN", "test-token")
			t.Setenv("WHATSAPP_PHONE_NUMBER_ID", "123")
			t.Setenv("WHATSAPP_VERIFY_TOKEN", "test-verify")
			t.Setenv("WHATSAPP_APP_SECRET", "test-secret")
		}
		require.NoError(t, runRoot(t, "validate", name), tpl)
	}
}

// The templates with evals pass kdeps test as created: no model, no database
// and no token. The cases of a bot give it an event and mock the reply.
func TestGoldenPath_TemplateEvalsPass(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv("KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION", "")
	t.Setenv("TELEGRAM_BOT_TOKEN", "")
	t.Setenv("TELEGRAM_TOKEN", "")
	t.Setenv("WHATSAPP_ACCESS_TOKEN", "")
	t.Setenv("WHATSAPP_PHONE_NUMBER_ID", "")
	for _, tpl := range []string{"api-service", "email-bot", "github-bot", "sql-agent", "telegram-bot", "whatsapp-bot"} {
		name := "e-" + tpl
		require.NoError(t, runRoot(t, "new", name, "--template", tpl), tpl)
		data, err := os.ReadFile(filepath.Join(name, "workflow.yaml"))
		require.NoError(t, err, tpl)
		assert.Contains(t, string(data), "\nevals:\n", tpl)
		require.NoError(t, runRoot(t, "test", name), tpl)
	}
}

// The step from PyBot to a real model: kdeps model switches each chat step
// of a new project in place, the project still validates, and a cloud
// model with no key fails kdeps validate with the missing key.
func TestGoldenPath_ModelSwitch(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Setenv("ANTHROPIC_API_KEY", "")

	require.NoError(t, runRoot(t, "new", "my-agent"))
	t.Chdir("my-agent")
	llm := filepath.Join("resources", "llm.yaml")

	// --plan shows the change and writes nothing.
	before, err := os.ReadFile(llm)
	require.NoError(t, err)
	require.NoError(t, runRoot(t, "model", "llama3.2", "--dry-run"))
	after, err := os.ReadFile(llm)
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after), "--plan writes nothing")

	require.NoError(t, runRoot(t, "model", "llama3.2"))
	raw, err := os.ReadFile(llm)
	require.NoError(t, err)
	assert.Contains(t, string(raw), "    name: llama3.2\n")
	assert.NotContains(t, string(raw), "name: pybot")
	assert.Contains(t, string(raw), "# PyBot: a rule-based chatbot", "the comments stay")
	require.NoError(t, runRoot(t, "validate", "workflow.yaml"))

	require.NoError(t, runRoot(t, "model", "claude-sonnet-4-6"))
	raw, err = os.ReadFile(llm)
	require.NoError(t, err)
	assert.Contains(t, string(raw), "    backend: anthropic\n")
	err = runRoot(t, "validate", "workflow.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "anthropic API key")

	require.NoError(t, runRoot(t, "model", "pybot"))
	raw, err = os.ReadFile(llm)
	require.NoError(t, err)
	assert.Contains(t, string(raw), "    name: pybot\n")
	assert.NotContains(t, string(raw), "backend: anthropic")
	require.NoError(t, runRoot(t, "validate", "workflow.yaml"))

	err = runRoot(t, "model", "no-such-model")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `unknown model "no-such-model"`)
}

// kdeps run --plan on a new project: it shows the server and the model,
// starts nothing and changes no project file.
func TestGoldenPath_RunPlan(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv("KDEPS_MODELS_DIR", t.TempDir())
	// An earlier test can leave a default backend or an override URL in the
	// process environment; kdeps run would follow them, and so does the plan.
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv("KDEPS_LLM_OVERRIDE_URL", "")

	require.NoError(t, runRoot(t, "new", "my-agent"))
	t.Chdir("my-agent")
	before := projectFiles(t)

	root := cmd.NewRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"run", "workflow.yaml", "--plan"})
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), "Plan for my-agent v1.0.0, nothing is started:")
	assert.Contains(t, out.String(), "  Runs: a server on ")
	assert.Contains(t, out.String(), "    llm: pybot, PyBot")
	assert.Contains(t, out.String(), "  API token: not set.")
	assert.Contains(t, out.String(), "Next: kdeps run workflow.yaml without --plan starts it")
	assert.Equal(t, before, projectFiles(t), "--plan changes no project file")
}

// projectFiles is every file under the current folder with its content.
func projectFiles(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	require.NoError(t, filepath.WalkDir(".", func(p string, d os.DirEntry, err error) error {
		require.NoError(t, err)
		if !d.IsDir() {
			raw, readErr := os.ReadFile(p)
			require.NoError(t, readErr)
			files[p] = string(raw)
		}
		return nil
	}))
	return files
}

// stdoutOf runs f and returns what it wrote to os.Stdout.
func stdoutOf(t *testing.T, f func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	done := make(chan string)
	go func() {
		data, _ := io.ReadAll(r)
		done <- string(data)
	}()
	f()
	os.Stdout = orig
	require.NoError(t, w.Close())
	return <-done
}

// After kdeps new, kdeps validate ends with the command that runs the
// project, and the help screens are plain text the user can read.
func TestGoldenPath_ValidateNamesTheNextStep(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	require.NoError(t, runRoot(t, "new", "my-agent"))
	t.Chdir("my-agent")

	var err error
	out := stdoutOf(t, func() { err = runRoot(t, "validate") })
	require.NoError(t, err)
	assert.Contains(t, out, "Validation successful!\nNext: kdeps run --dev\n")

	help, err := runRootOut(t, "run", "--help")
	require.NoError(t, err)
	assert.Contains(t, help, `--instrument string[="auto"]`)
	assert.NotContains(t, help, "\x00")
	assert.NotContains(t, help, "Instant startup")
	help, err = runRootOut(t, "new", "--help")
	require.NoError(t, err)
	assert.Contains(t, help, "Project template: api-service (default), agency, assistant, component, email-bot, "+
		"github-bot, sql-agent, telegram-bot, whatsapp-bot")
}
