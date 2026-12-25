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

// Internal tests for unexported helpers in bootstrap.go and config.go.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"errors"

	"github.com/creack/pty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/nethosts"
)

// --- writeConfig ---

func TestWriteConfig_AllEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, writeConfig(path, Config{}))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, "llm:")
	// registry and storage sections are gone; all empty fields commented out.
	assert.NotContains(t, content, "registry:")
	assert.NotContains(t, content, "storage:")
	assert.Contains(t, content, "# ")
}

func TestWriteConfig_WithValues(t *testing.T) {
	primary := primaryCloudProvider()
	secondary := secondaryCloudProvider()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	cfg := Config{LLM: LLMKeys{OllamaHost: "http://localhost:11434"}}
	primary.setLLMKey(&cfg.LLM, "sk-test")
	secondary.setLLMKey(&cfg.LLM, "ant-test")
	require.NoError(t, writeConfig(path, cfg))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, `ollama_host: "http://localhost:11434"`)
	assert.Contains(t, content, fmt.Sprintf(`%s: "sk-test"`, primary.yamlKey))
	assert.Contains(t, content, fmt.Sprintf(`%s: "ant-test"`, secondary.yamlKey))
}

func TestWriteConfig_MkdirError(t *testing.T) {
	// Use a path where the parent is an existing file (cannot mkdir).
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0600))
	path := filepath.Join(blocker, "sub", "config.yaml")
	err := writeConfig(path, Config{})
	assert.Error(t, err)
}

func TestWriteConfig_QuotesInValue(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	cfg := Config{LLM: LLMKeys{}}
	p.setLLMKey(&cfg.LLM, `key"with"quotes`)
	require.NoError(t, writeConfig(path, cfg))
	data, _ := os.ReadFile(path)
	assert.Contains(t, string(data), `key\"with\"quotes`)
}

// --- bootstrapInteractive ---

// testWriter implements bootstrapWriter for tests.
type testWriter struct{ strings.Builder }

func (tw *testWriter) WriteString(s string) (int, error) { return tw.Builder.WriteString(s) }

func TestBootstrapInteractive_OllamaDefaultHost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	// Input: set up now, choose "4" (ollama), accept default host, no default model
	input := "1\n4\n\n\n"
	reader := bufio.NewReader(strings.NewReader(input))
	var out testWriter
	require.NoError(t, bootstrapInteractive(&out, reader, path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, "ollama_host")
}

func TestBootstrapInteractive_OllamaCustomHost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	// Input: set up now, choose "4" (ollama), custom host, no default model
	input := "1\n4\nhttp://myserver:11434\n\n"
	reader := bufio.NewReader(strings.NewReader(input))
	var out testWriter
	require.NoError(t, bootstrapInteractive(&out, reader, path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, `ollama_host: "http://myserver:11434"`)
}

func TestBootstrapInteractive_OnlineProvider(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	// Set up now. Menu index 3 = cloud. Sub-pick defaults to the first cloud
	// provider, then the API key, then a blank default model.
	input := "1\n3\n\nsk-mykey\n\n"
	reader := bufio.NewReader(strings.NewReader(input))
	var out testWriter
	require.NoError(t, bootstrapInteractive(&out, reader, path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), fmt.Sprintf(`%s: "sk-mykey"`, p.yamlKey))
}

func TestBootstrapInteractive_Skip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	// Input: not now (0). The backend menu is not shown.
	reader := bufio.NewReader(strings.NewReader("0\n"))
	var out testWriter
	require.NoError(t, bootstrapInteractive(&out, reader, path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	// Config should still be written, all keys commented out.
	assert.Contains(t, string(data), "llm:")
	assert.Contains(t, string(data), "# ")
	assert.NotContains(t, out.String(), "How should kdeps run language models?")
	assert.Contains(t, out.String(), "left unset")
}

func TestBootstrapInteractive_EnterSkipsSetup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	reader := bufio.NewReader(strings.NewReader("\n"))
	var out testWriter
	require.NoError(t, bootstrapInteractive(&out, reader, path))
	assert.NotContains(t, out.String(), "How should kdeps run language models?")
	_, err := os.Stat(path)
	assert.NoError(t, err)
}

func TestBootstrapInteractive_InvalidChoice_DefaultsToFirst(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	// Input: anything other than 1 leaves language models unset.
	reader := bufio.NewReader(strings.NewReader("99\n"))
	var out testWriter
	require.NoError(t, bootstrapInteractive(&out, reader, path))
	// Should complete without error even with invalid choice
	_, err := os.Stat(path)
	assert.NoError(t, err)
}

func TestBootstrapInteractive_WriteError(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root bypasses file permissions")
	}
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0600))
	path := filepath.Join(blocker, "sub", "config.yaml")

	reader := bufio.NewReader(strings.NewReader("0\n"))
	var out testWriter
	err := bootstrapInteractive(&out, reader, path)
	assert.Error(t, err)
}

func TestPromptLine_DefaultOnEmpty(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("\n"))
	result := promptLine(os.Stdout, r, "prompt: ", "mydefault")
	assert.Equal(t, "mydefault", result)
}

func TestPromptLine_ReturnsInput(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("uservalue\n"))
	result := promptLine(os.Stdout, r, "prompt: ", "def")
	assert.Equal(t, "uservalue", result)
}

func TestPromptLine_TrimsWhitespace(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("  hello  \n"))
	result := promptLine(os.Stdout, r, "prompt: ", "def")
	assert.Equal(t, "hello", result)
}

// --- readSecret (non-terminal path) ---

func TestReadSecret_NonTerminal(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("mysecret\n"))
	val, err := readSecret(r)
	require.NoError(t, err)
	assert.Equal(t, "mysecret", val)
}

func TestReadSecret_EmptyLine(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("\n"))
	val, err := readSecret(r)
	require.NoError(t, err)
	assert.Equal(t, "", val)
}

// --- readSecret (terminal path) ---

func TestReadSecret_Terminal(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Skipf("pty not available: %v", err)
	}
	defer master.Close()
	defer slave.Close()

	origStdin := os.Stdin
	os.Stdin = slave
	t.Cleanup(func() { os.Stdin = origStdin })

	// Pre-load the secret into the PTY buffer so ReadPassword reads it.
	_, err = master.WriteString("mysecret\n")
	require.NoError(t, err)

	// fallback is not used in this path.
	fallback := bufio.NewReader(strings.NewReader(""))
	val, err := readSecret(fallback)
	require.NoError(t, err)
	assert.Equal(t, "mysecret", val)
}

// --- applyEnv offline_mode ---

func TestApplyEnv_OfflineMode(t *testing.T) {
	require.NoError(t, os.Unsetenv("KDEPS_OFFLINE_MODE"))
	cfg := Config{Defaults: Defaults{OfflineMode: ptr(true)}}
	applyEnv(cfg)
	assert.Equal(t, "true", os.Getenv("KDEPS_OFFLINE_MODE"))
	// Cleanup
	require.NoError(t, os.Unsetenv("KDEPS_OFFLINE_MODE"))
}

func TestApplyEnv_OfflineMode_NotOverwritten(t *testing.T) {
	t.Setenv("KDEPS_OFFLINE_MODE", "existing")
	cfg := Config{Defaults: Defaults{OfflineMode: ptr(true)}}
	applyEnv(cfg)
	assert.Equal(t, "existing", os.Getenv("KDEPS_OFFLINE_MODE"))
}

func TestApplyEnv_Timezone(t *testing.T) {
	require.NoError(t, os.Unsetenv("TZ"))
	cfg := Config{Defaults: Defaults{Timezone: "America/New_York"}}
	applyEnv(cfg)
	assert.Equal(t, "America/New_York", os.Getenv("TZ"))
	require.NoError(t, os.Unsetenv("TZ"))
}

func TestApplyEnv_PythonVersion(t *testing.T) {
	require.NoError(t, os.Unsetenv("KDEPS_PYTHON_VERSION"))
	cfg := Config{Defaults: Defaults{PythonVersion: "3.11"}}
	applyEnv(cfg)
	assert.Equal(t, "3.11", os.Getenv("KDEPS_PYTHON_VERSION"))
	require.NoError(t, os.Unsetenv("KDEPS_PYTHON_VERSION"))
}

func TestApplyEnv_PermissionSettings(t *testing.T) {
	t.Setenv("KDEPS_PERMISSION_MODE", "")
	t.Setenv("KDEPS_ASK_JUDGE", "")
	t.Setenv("KDEPS_ASK_JUDGE_MIN_CONFIDENCE", "")
	require.NoError(t, os.Unsetenv("KDEPS_PERMISSION_MODE"))
	require.NoError(t, os.Unsetenv("KDEPS_ASK_JUDGE"))
	require.NoError(t, os.Unsetenv("KDEPS_ASK_JUDGE_MIN_CONFIDENCE"))
	minConf := 0.8
	applyEnv(Config{Defaults: Defaults{PermissionMode: "ask", AskJudge: "jev", AskJudgeMinConfidence: &minConf}})
	assert.Equal(t, "ask", os.Getenv("KDEPS_PERMISSION_MODE"))
	assert.Equal(t, "jev", os.Getenv("KDEPS_ASK_JUDGE"))
	assert.Equal(t, "0.8", os.Getenv("KDEPS_ASK_JUDGE_MIN_CONFIDENCE"))
}

func TestApplyEnv_PermissionSettingsEnvWins(t *testing.T) {
	t.Setenv("KDEPS_PERMISSION_MODE", "read-only")
	applyEnv(Config{Defaults: Defaults{PermissionMode: "ask"}})
	assert.Equal(t, "read-only", os.Getenv("KDEPS_PERMISSION_MODE"))
}

func TestApplyEnv_AllowedHosts(t *testing.T) {
	for _, tc := range []struct {
		yaml, want string
	}{
		{"defaults: {}", ""},
		{"defaults: {allowed_hosts: []}", "localhost"},
		{"defaults: {allowed_hosts: [a.example, local]}", "a.example,local"},
	} {
		t.Setenv(nethosts.Env, "")
		require.NoError(t, os.Unsetenv(nethosts.Env))
		var cfg, base Config
		require.NoError(t, yaml.Unmarshal([]byte(tc.yaml), &cfg))
		mergeDefaults(&base.Defaults, &cfg.Defaults)
		applyEnv(base)
		assert.Equal(t, tc.want, os.Getenv(nethosts.Env), tc.yaml)
	}
	assert.Empty(t, validateUnknownKeys([]byte("defaults:\n  allowed_hosts: [a.example]\n")))
}

func TestValidateConfigKeys_PermissionDefaultsKnown(t *testing.T) {
	data := []byte("defaults:\n  permission_mode: ask\n  ask_judge: jev\n" +
		"  ask_judge_min_confidence: 0.9\n  permision_mode: ask\n")
	warnings := validateUnknownKeys(data)
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "permision_mode")
	assert.Contains(t, warnings[0], "permission_mode, ask_judge")
}

// --- writeConfig with defaults ---

func TestWriteConfig_WithDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	cfg := Config{
		Defaults: Defaults{Timezone: "UTC", PythonVersion: "3.11"},
	}
	require.NoError(t, writeConfig(path, cfg))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, `timezone: "UTC"`)
	assert.Contains(t, content, `python_version: "3.11"`)
	assert.Contains(t, content, "defaults:")
}

func TestAppendField_Empty(t *testing.T) {
	var lines []string
	appendField(&lines, "  mykey", "")
	assert.Equal(t, []string{`#   mykey: ""`}, lines)
}

func TestAppendField_NonEmpty(t *testing.T) {
	var lines []string
	appendField(&lines, "  mykey", "myval")
	assert.Equal(t, []string{`  mykey: "myval"`}, lines)
}

// --- yamlQuote ---

func TestYamlQuote_Plain(t *testing.T) {
	assert.Equal(t, `"hello"`, yamlQuote("hello"))
}

func TestYamlQuote_WithQuotes(t *testing.T) {
	assert.Equal(t, `"he said \"hi\""`, yamlQuote(`he said "hi"`))
}

func TestYamlQuote_Empty(t *testing.T) {
	assert.Equal(t, `""`, yamlQuote(""))
}

// --- dirOf ---

func TestDirOf_WithSeparator(t *testing.T) {
	assert.Equal(t, "/home/user/.kdeps", dirOf("/home/user/.kdeps/config.yaml"))
}

func TestDirOf_NoSeparator(t *testing.T) {
	assert.Equal(t, ".", dirOf("config.yaml"))
}

func TestDirOf_Root(t *testing.T) {
	assert.Equal(t, "", dirOf("/config.yaml"))
}

// --- providerNames ---

func TestProviderNames_NonEmpty(t *testing.T) {
	names := providerNames()
	assert.Equal(t, len(allProviderNames()), len(names))
	assert.Equal(t, "file", names[0])
	assert.Equal(t, ollamaBackendStr, names[1])
	for _, p := range cloudProviderList() {
		assert.Contains(t, names, p.name)
	}
}

func TestCloudProvidersList_UniqueNames(t *testing.T) {
	seen := make(map[string]bool, len(cloudProviderList()))
	for _, p := range cloudProviderList() {
		assert.False(t, seen[p.name], "duplicate provider %s", p.name)
		seen[p.name] = true
		mapped, ok := providerByName(p.name)
		require.True(t, ok)
		assert.Equal(t, p.name, mapped.name)
		assert.Equal(t, p.yamlKey, mapped.yamlKey)
		assert.Equal(t, p.envVar, mapped.envVar)
	}
}

func TestKnownLLMKeys_IncludesCloudProviderFields(t *testing.T) {
	for _, p := range cloudProviderList() {
		assert.True(t, knownLLMKeys()[p.yamlKey], "missing %s", p.yamlKey)
	}
}

func TestCloudProviders_SetOnConfigWorks(t *testing.T) {
	for _, p := range cloudProviderList() {
		cfg := &Config{}
		p.setOnConfig(cfg, "test-key")
		assert.Equal(t, "test-key", p.getKey(cfg.LLM), "backend %s", p.name)
	}
}

func TestBuildRoutingExamplesSection_UsesCloudProviders(t *testing.T) {
	section := buildRoutingExamplesSection()
	require.GreaterOrEqual(t, len(cloudProviderList()), 2)
	for _, p := range cloudProviderList()[:2] {
		assert.Contains(t, section, p.name)
	}
	assert.Contains(t, section, ollamaBackendStr)
}

func TestBuildAgentsExampleSection_UsesCloudProviders(t *testing.T) {
	section := buildAgentsExampleSection()
	require.GreaterOrEqual(t, len(cloudProviderList()), 2)
	for _, p := range cloudProviderList()[:2] {
		assert.Contains(t, section, p.name)
		assert.Contains(t, section, p.yamlKey)
	}
}

// --- Bootstrap via writeConfig path (integration through public API) ---

func TestBootstrap_WritesAllProviders(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("KDEPS_CONFIG_PATH", path)

	// Non-interactive env → Scaffold() is called.
	require.NoError(t, Bootstrap(os.Stdout))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	for _, p := range cloudProviderList() {
		assert.Contains(t, content, p.yamlKey, "missing %s in template", p.yamlKey)
	}
	for _, name := range providerNames() {
		assert.Contains(t, content, name, "missing provider %s in template", name)
	}
}

func TestDoctorSpotCheckEnvVars_FromProviders(t *testing.T) {
	spotCheck := doctorSpotCheckEnvVars()
	require.NotEmpty(t, spotCheck)
	for _, p := range cloudProviderList() {
		if p.doctorSpotCheck {
			assert.Contains(t, spotCheck, p.envVar, p.name)
		} else {
			assert.NotContains(t, spotCheck, p.envVar, p.name)
		}
	}
}

// --- Path ---

func TestPath_EnvOverride(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", "/tmp/myconfig.yaml")
	p, err := Path()
	require.NoError(t, err)
	assert.Equal(t, "/tmp/myconfig.yaml", p)
}

func TestPath_Default(t *testing.T) {
	require.NoError(t, os.Unsetenv("KDEPS_CONFIG_PATH"))
	p, err := Path()
	require.NoError(t, err)
	home, _ := os.UserHomeDir()
	assert.Equal(t, filepath.Join(home, ".kdeps", "config.yaml"), p)
}

// --- Bootstrap ---

func TestBootstrap_SkipBootstrap(t *testing.T) {
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("KDEPS_CONFIG_PATH", path)

	// Should return nil without creating a file.
	require.NoError(t, Bootstrap(os.Stdout))
	_, err := os.Stat(path)
	assert.True(t, os.IsNotExist(err))
}

// --- Bootstrap Path error ---

func TestBootstrap_PathError(t *testing.T) {
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "")
	// Make Path() return an error by emptying HOME so os.UserHomeDir() fails.
	t.Setenv("KDEPS_CONFIG_PATH", "")
	t.Setenv("HOME", "")

	// Path() error branch returns nil (non-fatal).
	err := Bootstrap(os.Stdout)
	assert.NoError(t, err)
}

// --- Bootstrap interactive terminal path ---

func TestBootstrap_InteractivePath(t *testing.T) {
	master, slave, err := pty.Open()
	if err != nil {
		t.Skipf("pty not available: %v", err)
	}
	defer master.Close()
	defer slave.Close()

	origStdin := os.Stdin
	os.Stdin = slave
	t.Cleanup(func() { os.Stdin = origStdin })

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	t.Setenv("KDEPS_CONFIG_PATH", path)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "")

	// Pre-fill PTY: choose ollama (2), accept default host (empty gives default).
	_, err = master.WriteString("2\n\n")
	require.NoError(t, err)

	outFile, err := os.CreateTemp(dir, "bootstrap-out-*.txt")
	require.NoError(t, err)
	defer outFile.Close()

	require.NoError(t, Bootstrap(outFile))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "ollama_host")
}

// --- GetDefaults YAML parse error ---

// stubDefaults makes GetDefaults read data (or fail with err) until the test ends.
func stubDefaults(t *testing.T, data []byte, err error) {
	t.Helper()
	orig := readDefaults
	readDefaults = func() ([]byte, error) { return data, err }
	parsedDefaults = nil
	t.Cleanup(func() {
		readDefaults = orig
		parsedDefaults = nil
	})
}

func TestGetDefaults_ParseError(t *testing.T) {
	stubDefaults(t, []byte("invalid: {{"), nil)
	d, err := GetDefaults()
	require.ErrorContains(t, err, "parse executor defaults")
	require.NotNil(t, d, "callers dereference the result without checking")
}

func TestGetDefaults_MissingIsZeroAndNotCached(t *testing.T) {
	stubDefaults(t, nil, errors.New("no such file"))
	d, err := GetDefaults()
	require.ErrorContains(t, err, "run kdeps upgrade")
	require.NotNil(t, d)
	assert.Equal(t, 60*time.Second, d.Chat.TimeoutDuration(), "accessors fall back")

	readDefaults = func() ([]byte, error) { return []byte("version: 1.0.0\nchat:\n  timeout: 5s\n"), nil }
	d, err = GetDefaults()
	require.NoError(t, err)
	assert.Equal(t, 5*time.Second, d.Chat.TimeoutDuration(), "a later install is picked up")
}

func TestGetDefaults_FromAssets(t *testing.T) {
	parsedDefaults = nil
	t.Cleanup(func() { parsedDefaults = nil })
	d, err := GetDefaults()
	require.NoError(t, err)
	assert.Equal(t, 8192, d.Chat.ContextLength)
	assert.Equal(t, VectorStoreDefaults{
		TopK: 5, ChromaURL: "http://localhost:8000", RedisURL: "redis://localhost:6379", MongoDBDatabase: "kdeps",
	}, d.VectorStore)
	assert.Equal(t, SessionStoreDefaults{MongoDBDatabase: "kdeps", MongoDBCollection: "sessions"}, d.SessionStore)
	require.Error(t, assets.Install(t.TempDir(), "defaults/executors", []byte("version: 2.0.0\nchat: [\n"), false))
	require.Error(t, assets.Remove(t.TempDir(), "defaults/executors"), "required")
}

func TestConfigureBackendChoice_InvalidIsNoop(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader(""))
	var out testWriter
	cfg := &Config{}
	require.NoError(t, configureBackendChoice(&out, reader, &fmtWriter{w: &out}, cfg, "99"))
	assert.Empty(t, cfg.LLM.Backend)
	require.NoError(t, configureBackendChoice(&out, reader, &fmtWriter{w: &out}, cfg, "0"))
	assert.Empty(t, cfg.LLM.Backend)
}

func TestConfigureLlamafile(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("\n")) // accept default model
	var out testWriter
	cfg := &Config{}
	require.NoError(t, configureBackendChoice(&out, reader, &fmtWriter{w: &out}, cfg, "1"))
	assert.Equal(t, fileBackendStr, cfg.LLM.Backend)
	require.Len(t, cfg.LLM.Models, 1)
	assert.Equal(t, "llama3.2:1b", cfg.LLM.Models[0].Model)
}

func TestConfigureGGUF(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("qwen3.5-4b\n"))
	var out testWriter
	cfg := &Config{}
	require.NoError(t, configureBackendChoice(&out, reader, &fmtWriter{w: &out}, cfg, "2"))
	assert.Equal(t, ggufBackendStr, cfg.LLM.Backend)
	require.Len(t, cfg.LLM.Models, 1)
	assert.Equal(t, "qwen3.5-4b", cfg.LLM.Models[0].Model)
}

func TestConfigureRouter(t *testing.T) {
	// two models then blank to finish, then strategy "2" (round_robin)
	reader := bufio.NewReader(strings.NewReader(
		"deepseek-chat\ndeepseek\ngpt-4o\nopenai\n\n2\n"))
	var out testWriter
	cfg := &Config{}
	require.NoError(t, configureBackendChoice(&out, reader, &fmtWriter{w: &out}, cfg, "5"))
	require.Len(t, cfg.LLM.Models, 2)
	assert.Equal(t, "deepseek-chat", cfg.LLM.Models[0].Model)
	assert.Equal(t, "deepseek", cfg.LLM.Models[0].Backend)
	assert.Equal(t, strategyRoundRobin, cfg.LLM.Strategy)
}

func TestAppendModelsAndStrategy(t *testing.T) {
	// Neither strategy nor models: nothing appended.
	var lines []string
	appendModelsAndStrategy(&lines, LLMKeys{})
	assert.Empty(t, lines)

	// Strategy only.
	lines = nil
	appendModelsAndStrategy(&lines, LLMKeys{Strategy: strategyRoundRobin})
	require.Len(t, lines, 1)
	assert.Contains(t, lines[0], strategyRoundRobin)

	// Strategy plus models: both serialized, models as a nested YAML list.
	lines = nil
	appendModelsAndStrategy(&lines, LLMKeys{
		Strategy: strategyRoundRobin,
		Models:   ModelList{{Model: "gpt-4o", Backend: "openai"}},
	})
	joined := strings.Join(lines, "\n")
	assert.Contains(t, joined, strategyRoundRobin)
	assert.Contains(t, joined, "models:")
	assert.Contains(t, joined, "gpt-4o")
}

func TestBootstrapInteractive_CloudKeyReadError(t *testing.T) {
	origReadSecret := readSecretFunc
	t.Cleanup(func() { readSecretFunc = origReadSecret })
	readSecretFunc = func(_ *bufio.Reader) (string, error) {
		return "", errors.New("secret read failed")
	}

	// Set up now, "3" = cloud, blank provider sub-pick, then the (failing) key read.
	reader := bufio.NewReader(strings.NewReader("1\n3\n\n"))
	var out testWriter
	err := bootstrapInteractive(&out, reader, "/tmp/test-config.yaml")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "secret read failed")
}
