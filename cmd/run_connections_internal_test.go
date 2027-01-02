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
	"io"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/secrets"
)

func TestReferencedConnectionsAndBackends_CloudModel(t *testing.T) {
	wf := &domain.Workflow{
		Resources: []*domain.Resource{
			{ActionID: "triage", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}},
			{ActionID: "draft", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}}, // dup backend
			{ActionID: "local", Chat: &domain.ChatConfig{Model: "llama3.2:1b"}},       // local, no backend
		},
	}
	_, backends := referencedConnectionsAndBackends(wf)
	assert.Equal(t, []string{"deepseek"}, backends)
}

func TestScanWorkflows_NeedsToken(t *testing.T) {
	withAPI := &domain.Workflow{
		Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}},
	}
	noAPI := &domain.Workflow{}

	_, _, needsToken := scanWorkflows([]*domain.Workflow{withAPI})
	assert.True(t, needsToken)

	_, _, needsToken2 := scanWorkflows([]*domain.Workflow{noAPI})
	assert.False(t, needsToken2)
}

// A missing cloud API key / api token in a non-terminal run must be a safe
// no-op (never blocks on stdin).
func TestEnsureWorkflowRuntimeConfig_CloudNoTerminal(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", t.TempDir()+"/config.yaml")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	wf := &domain.Workflow{
		Settings:  domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}},
		Resources: []*domain.Resource{{ActionID: "c", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}}},
	}
	require.NoError(t, ensureWorkflowRuntimeConfig(false, true, wf))
}

// kdeps run --dev with no token and no terminal makes one and saves it, with
// no question, and lists no token line. Without --dev nothing is saved.
func TestEnsureWorkflowRuntimeConfig_DevMakesToken(t *testing.T) {
	path := t.TempDir() + "/config.yaml"
	t.Setenv("KDEPS_CONFIG_PATH", path)
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	wf := &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}}}

	require.NoError(t, ensureWorkflowRuntimeConfig(false, true, wf))
	assert.Empty(t, os.Getenv("KDEPS_API_AUTH_TOKEN"), "plain run: no token made")
	_, statErr := os.Stat(path)
	assert.True(t, os.IsNotExist(statErr), "plain run: config.yaml not written")

	require.NoError(t, ensureWorkflowRuntimeConfig(true, true, wf))
	tok := os.Getenv("KDEPS_API_AUTH_TOKEN")
	require.Len(t, tok, 32)
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(saved), tok)

	// The next --dev run uses the saved token and makes no other.
	t.Setenv("KDEPS_API_AUTH_TOKEN", tok)
	require.NoError(t, ensureWorkflowRuntimeConfig(true, true, wf))
	again, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, string(saved), string(again))
}

// ensureWorkflowRuntimeConfig must be a safe no-op when there is nothing missing
// or when stdin is not a terminal (the test environment), never blocking on a
// read.
func TestEnsureWorkflowConnections_NoTerminalNoPrompt(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", t.TempDir()+"/config.yaml")
	wf := &domain.Workflow{
		Resources: []*domain.Resource{
			{ActionID: "q", HTTPClient: &domain.HTTPClientConfig{ConnectionName: "missing-api"}},
		},
	}
	require.NoError(t, ensureWorkflowRuntimeConfig(false, true, wf))
}

func TestEnsureWorkflowConnections_NoRefs(t *testing.T) {
	require.NoError(t, ensureWorkflowRuntimeConfig(false, true, &domain.Workflow{}))
}

// An LLM key present via env var must not be reported as missing (no prompt).
func TestResolveLLMKeys_EnvNotMissing(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "sk-env")
	missing := resolveLLMKeys(&config.Config{}, []string{"deepseek"})
	assert.Empty(t, missing)
}

func TestResolveLLMKeys_Missing(t *testing.T) {
	t.Setenv("DEEPSEEK_API_KEY", "")
	missing := resolveLLMKeys(&config.Config{}, []string{"deepseek"})
	assert.Equal(t, []string{"deepseek"}, missing)
}

// An api token present via env var must not be reported as needing a prompt.
func TestResolveAPIToken_EnvNotMissing(t *testing.T) {
	t.Setenv("KDEPS_API_AUTH_TOKEN", "env-tok")
	assert.False(t, resolveAPIToken(&config.Config{}, true))
}

func TestResolveAPIToken_Missing(t *testing.T) {
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	assert.True(t, resolveAPIToken(&config.Config{}, true))
	assert.False(t, resolveAPIToken(&config.Config{}, false)) // apiServer not configured
}

// A connection present via env vars must not be reported as missing (no prompt).
func TestResolveConnections_EnvNotMissing(t *testing.T) {
	t.Setenv("KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION", "env-dsn")
	cfg := &config.Config{
		SQLConnections: map[string]config.SQLConnectionConfig{"main": {Connection: "env-dsn"}},
	}
	missing := resolveConnections(cfg, []connRef{{config.ConnKindSQL, "main"}})
	assert.Empty(t, missing)
}

func TestResolveConnections_Missing(t *testing.T) {
	t.Setenv("KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION", "")
	missing := resolveConnections(&config.Config{}, []connRef{{config.ConnKindSQL, "main"}})
	assert.Equal(t, []connRef{{config.ConnKindSQL, "main"}}, missing)
}

// TestPrintMissingConnectionEnvVars_DefaultBackend checks the default-backend
// hint names KDEPS_DEFAULT_BACKEND, the variable DefaultBackendConfigured reads.
func TestPrintMissingConnectionEnvVars_DefaultBackend(t *testing.T) {
	oldErr := os.Stderr
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = w
	printMissingConnectionEnvVars(nil, nil, true, false, []string{"openrouter"})
	os.Stderr = oldErr
	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)

	assert.Contains(t, string(out), `export KDEPS_DEFAULT_BACKEND="openrouter"`)
	t.Setenv("KDEPS_DEFAULT_BACKEND", "openrouter")
	assert.True(t, config.DefaultBackendConfigured(nil), "following the hint must satisfy the check")
}

// A worker of the scale-to-zero front does not repeat the block: the front
// printed it already. A plain run and a Kubernetes pod print it.
func TestPrintMissingConnectionEnvVars_ScaleWorkerQuiet(t *testing.T) {
	capture := func() string {
		return stderrOf(t, func() {
			printMissingConnectionEnvVars([]connRef{{config.ConnKindSQL, "main"}}, nil, false, false, nil)
		})
	}
	t.Setenv(scaleDirectEnv, "1")
	t.Setenv(scaleStopAddrEnv, "")
	assert.Empty(t, capture())

	os.Unsetenv(scaleStopAddrEnv)
	out := capture()
	assert.Contains(t, out, `export KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION="<secret>"`)
	// A project needs no connection string: the block names the database of its own.
	assert.Contains(t, out, "\n  or, for a SQLite file that kdeps makes in the project, "+
		"add to workflow.yaml:   databases: {main: {}}\n")
}

// Only an sql connection can be a database of the project.
func TestPrintMissingConnectionEnvVars_ProjectDatabaseForSQLOnly(t *testing.T) {
	out := stderrOf(t, func() {
		printMissingConnectionEnvVars([]connRef{{config.ConnKindHTTP, "crm"}}, nil, false, false, nil)
	})
	assert.NotEmpty(t, out)
	assert.NotContains(t, out, "databases:")
}

// One value that is not set is one line under the first line of the block:
// what to type, and what it is for.
func TestPrintMissingConnectionEnvVars_OneLineEach(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the lines are for PowerShell there")
	}
	t.Setenv("KDEPS_CONFIG_PATH", t.TempDir()+"/config.yaml")
	out := stderrOf(t, func() {
		printMissingConnectionEnvVars(nil, []string{"anthropic"}, false, true, []string{"anthropic"})
	})
	assert.Equal(t, "\n"+notices.Text("run.missing_config")+"\n"+
		`  export ANTHROPIC_API_KEY="<api-key>"   # anthropic API key`+"\n"+
		`  export KDEPS_API_AUTH_TOKEN="<token>"   # API server auth token`+"\n\n", out)
}

// kdeps validate fails on a missing connection or API key, and names it.
// The API token is made by kdeps run, so it never fails validate.
func TestCheckRuntimeConfig(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", t.TempDir()+"/config.yaml")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")

	apiOnly := &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}}}
	require.NoError(t, checkRuntimeConfig(apiOnly))

	cloud := &domain.Workflow{
		Resources: []*domain.Resource{{ActionID: "c", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}}},
	}
	err := checkRuntimeConfig(apiOnly, cloud)
	require.Error(t, err)
	assert.Equal(t, "missing runtime configuration: deepseek API key", err.Error())

	t.Setenv("DEEPSEEK_API_KEY", "sk-test")
	require.NoError(t, checkRuntimeConfig(cloud))
}

// env('NAME') with no fallback in a workflow resource must be set; a
// fallback or a set variable passes.
func TestMissingToolsAndEnv_EnvCalls(t *testing.T) {
	t.Setenv("KDEPS_T_REQUIRED", "")
	t.Setenv("KDEPS_T_SET", "yes")
	wf := &domain.Workflow{Resources: []*domain.Resource{{
		ActionID: "r",
		HTTPClient: &domain.HTTPClientConfig{
			URL: "https://example.com/{{ env('KDEPS_T_REQUIRED') }}/{{ env('KDEPS_T_SET') }}/" +
				"{{ env('KDEPS_T_FALLBACK', 'd') }}/{{ env( \"KDEPS_T_REQUIRED\" ) }}",
		},
	}}}
	envs, toolErrs := missingToolsAndEnv([]*domain.Workflow{wf})
	assert.Equal(t, []string{"KDEPS_T_REQUIRED"}, envs)
	assert.Empty(t, toolErrs)

	err := checkRuntimeConfig(wf)
	require.Error(t, err)
	assert.Equal(t, "missing runtime configuration: environment variable KDEPS_T_REQUIRED", err.Error())

	t.Setenv("KDEPS_T_REQUIRED", "x")
	require.NoError(t, checkRuntimeConfig(wf))
}

// chatWithoutBackend is true only when a chat has no backend: of its own.
func TestChatWithoutBackend(t *testing.T) {
	set := &domain.Workflow{Resources: []*domain.Resource{
		{ActionID: "c", Chat: &domain.ChatConfig{Model: "openai/gpt-4o-mini", Backend: "openrouter"}},
	}}
	unset := &domain.Workflow{Resources: []*domain.Resource{
		{ActionID: "c", Chat: &domain.ChatConfig{Model: "openai/gpt-4o-mini", Backend: "openrouter"}},
		{ActionID: "d", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}},
	}}
	assert.False(t, chatWithoutBackend([]*domain.Workflow{set}))
	assert.True(t, chatWithoutBackend([]*domain.Workflow{unset}))
	assert.False(t, chatWithoutBackend([]*domain.Workflow{nil, {}}))
}

// runtimeConfigStderr runs ensureWorkflowRuntimeConfig on wf with no terminal
// and returns what it printed to stderr.
func runtimeConfigStderr(t *testing.T, wf *domain.Workflow) string {
	t.Helper()
	return stderrOf(t, func() { require.NoError(t, ensureWorkflowRuntimeConfig(false, true, wf)) })
}

// stderrOf is what run writes to stderr.
func stderrOf(t *testing.T, run func()) string {
	t.Helper()
	orig := os.Stderr
	t.Cleanup(func() { os.Stderr = orig })
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = w
	run()
	os.Stderr = orig
	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

// The KDEPS_DEFAULT_BACKEND hint shows only when a chat has no backend:, since
// a chat with its own backend: never reads the default.
func TestEnsureWorkflowRuntimeConfig_BackendHintOnlyWithoutBackend(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", t.TempDir()+"/config.yaml")
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv("DEEPSEEK_API_KEY", "set")
	chat := func(backend string) *domain.Workflow {
		return &domain.Workflow{Resources: []*domain.Resource{
			{ActionID: "c", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash", Backend: backend}},
		}}
	}
	assert.Contains(t, runtimeConfigStderr(t, chat("")), `KDEPS_DEFAULT_BACKEND="deepseek"`)
	assert.NotContains(t, runtimeConfigStderr(t, chat("deepseek")), "KDEPS_DEFAULT_BACKEND")
}

// checkToolEnv passes when no called tool needs a key; ensureWorkflowRuntimeConfig
// runs it after the connection and key checks.
func TestCheckToolEnv_NoTools(t *testing.T) {
	wf := &domain.Workflow{Resources: []*domain.Resource{{ActionID: "r", APIResponse: &domain.APIResponseConfig{}}}}
	require.NoError(t, checkToolEnv([]*domain.Workflow{wf}))
	require.NoError(t, ensureWorkflowRuntimeConfig(false, true, wf))
}

func TestScanWorkflows_BackendThatAChatCalls(t *testing.T) {
	scan := func(def string, chat domain.ChatConfig) ([]string, bool) {
		t.Setenv("KDEPS_DEFAULT_BACKEND", def)
		wf := &domain.Workflow{Resources: []*domain.Resource{{ActionID: "llm", Chat: &chat}}}
		_, backends := referencedConnectionsAndBackends(wf)
		return backends, chatWithoutBackend([]*domain.Workflow{wf})
	}
	backends, unset := scan("", domain.ChatConfig{Model: "gpt-4o"})
	assert.Equal(t, []string{"openai"}, backends)
	assert.True(t, unset)
	backends, unset = scan("", domain.ChatConfig{Model: "gpt-4o", Backend: "openrouter"})
	assert.Equal(t, []string{"openrouter"}, backends, "backend: wins over the model name")
	assert.False(t, unset)
	backends, _ = scan("groq", domain.ChatConfig{Model: "llama-3.1-8b-instant"})
	assert.Equal(t, []string{"groq"}, backends)
	backends, _ = scan("ollama", domain.ChatConfig{Model: "gpt-4o"})
	assert.Empty(t, backends)
	backends, _ = scan("", domain.ChatConfig{Model: "gpt-4o", BaseURL: "http://own:8000/v1"})
	assert.Empty(t, backends)
}

func TestEnsureOllamaRunning_AnotherMachineIsNotStarted(t *testing.T) {
	dial, start := isOllamaRunningFunc, startOllamaServerFunc
	t.Cleanup(func() { isOllamaRunningFunc, startOllamaServerFunc = dial, start })
	isOllamaRunningFunc = func(string, int) bool { return false }
	startOllamaServerFunc = func(string, int) error { return assert.AnError }
	require.NoError(t, ensureOllamaRunning("http://192.0.2.1:11434/v1"))
	require.Error(t, ensureOllamaRunning("http://localhost:11434"))
	require.Error(t, ensureOllamaRunning("0.0.0.0:11434"))
}

// A missing token is one error with its fix, not a block and then the error.
func TestEnsureConnections_OnlyTheTokenIsMissing(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", t.TempDir()+"/config.yaml")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv("DEEPSEEK_API_KEY", "")
	wf := &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}}}
	ensure := func() { require.NoError(t, ensureConnectionsAndKeys(false, true, []*domain.Workflow{wf})) }
	assert.Empty(t, stderrOf(t, ensure))

	wf.Resources = []*domain.Resource{{ActionID: "c", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}}}
	out := stderrOf(t, ensure)
	assert.Contains(t, out, "DEEPSEEK_API_KEY")
	assert.Contains(t, out, "KDEPS_API_AUTH_TOKEN", "with other missing values, the block has them all")
}

// kdeps run starts with a key that is not set. "Server ready!" then has a
// line that says so: the block with the key is many lines above it.
func TestEnsureConnections_ServerReadyNamesWhatIsNotSet(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", t.TempDir()+"/config.yaml")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "t")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Cleanup(func() { configNotSet = nil })
	wf := &domain.Workflow{Resources: []*domain.Resource{
		{ActionID: "c", Chat: &domain.ChatConfig{Model: "deepseek-v4-flash"}},
	}}
	ensure := func() { require.NoError(t, ensureConnectionsAndKeys(false, true, []*domain.Workflow{wf})) }
	_ = stderrOf(t, ensure)
	assert.Equal(t, []string{"deepseek API key"}, configNotSet)
	var ready strings.Builder
	printServerReady(&ready)
	assert.Equal(t, "\nServer ready!\n"+
		"  The deepseek API key is not set, so the steps that use it fail until it is set (see above).\n",
		ready.String())

	configNotSet = missingNames([]connRef{{kind: "sql", name: "main"}}, []string{"deepseek"})
	ready.Reset()
	printServerReady(&ready)
	assert.Equal(t, "\nServer ready!\n"+
		"  Not set: sql connection \"main\", deepseek API key. "+
		"The steps that use them fail until they are set (see above).\n", ready.String())

	// With the key set, the next run has the plain line again.
	t.Setenv("DEEPSEEK_API_KEY", "k")
	_ = stderrOf(t, ensure)
	ready.Reset()
	printServerReady(&ready)
	assert.Equal(t, "\nServer ready!\n", ready.String())
}

// A vault that is locked can hold the value, so the block says how to open it.
func TestPrintGaps_LockedVault(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KDEPS_CONFIG_PATH", home+"/config.yaml")
	t.Setenv(secrets.EnvPassword, "")
	t.Setenv(secrets.EnvPasswordFile, "")
	require.NoError(t, os.WriteFile(secrets.ProjectPath(dir), []byte("x"), 0o600))
	secrets.UseProject(dir)
	t.Cleanup(func() { secrets.UseProject("") })
	hint := notices.Text("run.vault_locked", "vaults", secrets.ProjectPath(dir))
	assert.Contains(t, stderrOf(t, func() {
		printGaps([]toolGap{{name: "exa_search", sources: [][]string{{"EXA_API_KEY"}}}})
	}), hint)
	assert.NotContains(t, stderrOf(t, func() { printGaps([]toolGap{{name: "llm", text: "no model"}}) }), hint)
}
