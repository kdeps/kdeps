package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/yamlutil"
)

func writeTempConfig(t *testing.T, dir, content string) {
	t.Helper()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	t.Setenv("KDEPS_CONFIG_PATH", path)
}

func loadCfg(t *testing.T) *Config {
	t.Helper()
	cfg, err := LoadStruct()
	require.NoError(t, err)
	return cfg
}

func allCloudProviderKeysYAML() string {
	var b strings.Builder
	for _, p := range cloudProviderList() {
		fmt.Fprintf(&b, "  %s: sk-%s\n", p.yamlKey, p.name)
	}
	return b.String()
}

func TestValidate_ValidConfig_NoWarnings(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	writeTempConfig(t, dir, fmt.Sprintf(`
llm:
  ollama_host: http://localhost:11434
  backend: ollama
  %s: sk-test
defaults:
  timezone: UTC
resource_defaults:
  chat:
    timeout: "60s"
`, p.yamlKey))
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.Empty(t, warnings)
}

func TestValidate_NoFile_NoWarnings(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(dir, "nonexistent.yaml"))
	cfg := loadCfg(t)
	assert.Empty(t, cfg.Validate(""))
}

func TestValidate_UnknownTopLevelKey(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
llm:
  ollama_host: http://localhost:11434
bad_key: true
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "bad_key") && strings.Contains(w, "top-level") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about unknown top-level key bad_key, got: %v", warnings)
}

func TestValidate_ConnectionKeys_NotFlagged(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
sql_connections:
  main:
    connection: postgres://x
http_connections:
  api:
    proxy: ""
search_connections:
  brave:
    key: abc
api_auth_token: secret
identity:
  name: kdeps bot
  email: bot@example.com
`)
	cfg := loadCfg(t)
	for _, w := range cfg.Validate("") {
		assert.NotContains(t, w, "unknown top-level key", "unexpected top-level warning: %s", w)
	}
}

func TestValidate_RemovedMailConnectionKeys_Warn(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
smtp_connections:
  default:
    host: smtp.example.com
imap_connections:
  inbox:
    host: imap.example.com
`)
	cfg := loadCfg(t)
	joined := strings.Join(cfg.Validate(""), "\n")
	assert.Contains(t, joined, "smtp_connections")
	assert.Contains(t, joined, "imap_connections")
}

func TestValidate_UnknownLLMKey(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
llm:
  ollama_host: http://localhost:11434
  openai_apikey: sk-typo
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "openai_apikey") && strings.Contains(w, "llm") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about unknown llm key openai_apikey, got: %v", warnings)
}

func TestValidate_UnknownDefaultsKey(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
defaults:
  timezone: UTC
  time_zone: UTC
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "time_zone") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about unknown defaults key time_zone, got: %v", warnings)
}

func TestValidate_UnknownResourceDefaultsKey(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
resource_defaults:
  chat:
    timeout: "60s"
  llm:
    timeout: "30s"
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "llm") && strings.Contains(w, "resource_defaults") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about unknown resource_defaults key llm, got: %v", warnings)
}

func TestValidate_BackendWithoutAPIKey(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	writeTempConfig(t, dir, fmt.Sprintf(`
llm:
  backend: %s
`, p.name))
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, p.name) && strings.Contains(w, p.yamlKey) {
			found = true
		}
	}
	assert.True(t, found, "expected warning about missing %s, got: %v", p.yamlKey, warnings)
}

func TestValidate_BackendWithAPIKey_NoWarning(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	writeTempConfig(t, dir, fmt.Sprintf(`
llm:
  backend: %s
  %s: sk-test
`, p.name, p.yamlKey))
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	for _, w := range warnings {
		assert.NotContains(t, w, p.yamlKey)
	}
}

func TestValidate_BackendOllama_NoWarning(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
llm:
  backend: ollama
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	for _, w := range warnings {
		assert.NotContains(t, w, "api_key")
	}
}

func TestValidate_InvalidStrategy(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
llm:
  strategy: random_choice
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "strategy") && strings.Contains(w, "random_choice") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about invalid strategy, got: %v", warnings)
}

func TestValidate_ValidStrategies_NoWarning(t *testing.T) {
	dir := t.TempDir()
	for _, s := range []string{"token_threshold", "fallback", "cost_optimized", "round_robin", "auto"} {
		writeTempConfig(t, dir, "llm:\n  strategy: "+s+"\n  models: [llama3.2]\n")
		cfg := loadCfg(t)
		warnings := cfg.Validate("")
		for _, w := range warnings {
			assert.NotContains(t, w, "strategy", "unexpected warning for valid strategy %q: %s", s, w)
		}
	}
}

func TestValidate_BadDuration(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
resource_defaults:
  chat:
    timeout: "not-a-duration"
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "chat.timeout") && strings.Contains(w, "not-a-duration") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about bad duration, got: %v", warnings)
}

func TestValidate_GoodDuration_NoWarning(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
resource_defaults:
  chat:
    timeout: "120s"
  http:
    timeout: "5m"
    retry_backoff: "1s"
    retry_max_backoff: "30s"
  python:
    timeout: "60s"
  exec:
    timeout: "30s"
  sql:
    timeout: "60s"
  onError:
    retry_delay: "2s"
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	for _, w := range warnings {
		assert.NotContains(t, w, "duration", "unexpected duration warning: %s", w)
	}
}

func TestValidate_EmptyAgentProfile(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
agents:
  empty_profile: {}
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.NotEmpty(t, warnings)
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "empty_profile") && strings.Contains(w, "no non-empty fields") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about empty agent profile, got: %v", warnings)
}

func TestValidate_AgentProfileWithFields_NoWarning(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	writeTempConfig(t, dir, fmt.Sprintf(`
llm:
  backend: %s
  %s: sk-global
agents:
  my_agent:
    llm:
      %s: sk-agent
`, p.name, p.yamlKey, p.yamlKey))
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	for _, w := range warnings {
		assert.NotContains(t, w, "no non-empty fields")
	}
}

func TestValidate_AgentProfileWithWorkflow(t *testing.T) {
	agentsDir := t.TempDir()
	// Create a mock workflow with metadata.name
	workflowDir := filepath.Join(agentsDir, "my_agent")
	require.NoError(t, os.MkdirAll(workflowDir, 0755))
	workflowYAML := "metadata:\n  name: my_agent\n"
	require.NoError(t, os.WriteFile(filepath.Join(workflowDir, "workflow.yaml"), []byte(workflowYAML), 0644))

	dir := t.TempDir()
	p := primaryCloudProvider()
	writeTempConfig(t, dir, fmt.Sprintf(`
agents:
  my_agent:
    llm:
      %s: sk-test
  unknown_agent:
    llm:
      backend: %s
`, p.yamlKey, p.name))
	cfg := loadCfg(t)
	warnings := cfg.Validate(agentsDir)

	// unknown_agent should trigger a warning.
	found := false
	for _, w := range warnings {
		if strings.Contains(w, "unknown_agent") && strings.Contains(w, "does not match") {
			found = true
		}
	}
	assert.True(t, found, "expected warning about unreferenced agent, got: %v", warnings)

	// my_agent should NOT trigger a "does not match" warning.
	for _, w := range warnings {
		assert.NotContains(t, w, "my_agent")
	}
}

func TestValidate_MultipleWarnings(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	writeTempConfig(t, dir, fmt.Sprintf(`
unknown_top: true
llm:
  bad_llm_key: true
  backend: %s
  strategy: invalid
resource_defaults:
  chat:
    timeout: "bad"
`, p.name))
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.GreaterOrEqual(t, len(warnings), 4, "expected at least 4 warnings, got %d: %v", len(warnings), warnings)
}

func TestCollectUnknownKeys(t *testing.T) {
	var node yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte("a: 1\nb: 2\nc: 3"), &node))
	root := node.Content[0]
	known := map[string]bool{"a": true, "b": true}
	unknown := yamlutil.UnknownKeys(root, known)
	assert.Equal(t, []string{"c"}, unknown)
}

func TestFindMappingValue(t *testing.T) {
	var node yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte("a:\n  x: 1\nb: 2"), &node))
	root := node.Content[0]
	found := yamlutil.MappingChild(root, "a")
	require.NotNil(t, found)
	assert.Equal(t, yaml.MappingNode, found.Kind)
	assert.Nil(t, yamlutil.MappingChild(root, "b"))
	assert.Nil(t, yamlutil.MappingChild(root, "missing"))
}

func TestHasCloudProviderKey(t *testing.T) {
	assert.False(t, hasCloudProviderKey(LLMKeys{}))
	llm := LLMKeys{}
	primaryCloudProvider().setLLMKey(&llm, "sk-test")
	assert.True(t, hasCloudProviderKey(llm))
}

func TestGetLLMAPIKey_AllBackends(t *testing.T) {
	cfg := &Config{}
	for _, p := range cloudProviderList() {
		p.setLLMKey(&cfg.LLM, "sk-"+p.name)
	}
	for _, p := range cloudProviderList() {
		assert.Equal(t, "sk-"+p.name, getLLMAPIKey(cfg.LLM, p.name))
	}
	assert.Equal(t, "", getLLMAPIKey(cfg.LLM, "unknown"))
	assert.Equal(t, "", getLLMAPIKey(LLMKeys{}, primaryCloudProvider().name))
}

func TestValidate_UnreadableConfig(t *testing.T) {
	// Config was loaded from a file that was then deleted.
	// Validate should handle the missing file gracefully.
	dir := t.TempDir()
	p := primaryCloudProvider()
	writeTempConfig(t, dir, fmt.Sprintf("llm:\n  %s: sk-test\n", p.yamlKey))
	cfg := loadCfg(t)
	require.NoError(t, os.Remove(filepath.Join(dir, "config.yaml")))
	warnings := cfg.Validate("")
	assert.Empty(t, warnings)
}

func TestValidate_ValidateCalledAfterLoad(t *testing.T) {
	p := primaryCloudProvider()
	dir := t.TempDir()
	writeTempConfig(t, dir, fmt.Sprintf(`
llm:
  backend: %s
%sresource_defaults:
  chat:
    timeout: "60s"
`, p.name, allCloudProviderKeysYAML()))
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	assert.Empty(t, warnings)
}

func TestValidateUnknownKeys_EmptyDoc(t *testing.T) {
	warnings := validateUnknownKeys([]byte(""))
	assert.Empty(t, warnings)
}

func TestValidateUnknownKeys_ScalarRoot(t *testing.T) {
	// YAML that is just a scalar, not a mapping
	warnings := validateUnknownKeys([]byte("just-a-string"))
	assert.Empty(t, warnings)
}

func TestValidateUnknownKeys_MalformedYAML(t *testing.T) {
	warnings := validateUnknownKeys([]byte("{{invalid"))
	assert.Empty(t, warnings)
}

func TestScanWorkflowNames_EmptyDir(t *testing.T) {
	assert.Nil(t, ScanWorkflowNames(""))
}

func TestScanWorkflowNames_NonExistentDir(t *testing.T) {
	assert.Nil(t, ScanWorkflowNames("/nonexistent/path/12345"))
}

func TestScanWorkflowNames_EmptyDirNoFiles(t *testing.T) {
	dir := t.TempDir()
	assert.Nil(t, ScanWorkflowNames(dir))
}

func TestScanWorkflowNames_DirWithNonDirEntries(t *testing.T) {
	dir := t.TempDir()
	// Create a file (not a directory) in agents dir
	require.NoError(t, os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hello"), 0644))
	assert.Nil(t, ScanWorkflowNames(dir))
}

func TestScanWorkflowNames_NoWorkflowYAML(t *testing.T) {
	dir := t.TempDir()
	agentDir := filepath.Join(dir, "some_agent")
	require.NoError(t, os.MkdirAll(agentDir, 0755))
	// Create a file that is NOT workflow.yaml
	require.NoError(t, os.WriteFile(filepath.Join(agentDir, "README.md"), []byte("readme"), 0644))
	assert.Nil(t, ScanWorkflowNames(dir))
}

func TestScanWorkflowNames_WorkflowWithEmptyName(t *testing.T) {
	dir := t.TempDir()
	agentDir := filepath.Join(dir, "empty_agent")
	require.NoError(t, os.MkdirAll(agentDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(agentDir, "workflow.yaml"),
		[]byte("metadata:\n  name: \"\"\n"), 0644))
	assert.Nil(t, ScanWorkflowNames(dir))
}

func TestScanWorkflowNames_WorkflowWithoutMetadata(t *testing.T) {
	dir := t.TempDir()
	agentDir := filepath.Join(dir, "no_meta_agent")
	require.NoError(t, os.MkdirAll(agentDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(agentDir, "workflow.yaml"),
		[]byte("resources:\n  - name: test\n"), 0644))
	assert.Nil(t, ScanWorkflowNames(dir))
}

func TestValidate_AgentProfileNoWorkflows(t *testing.T) {
	dir := t.TempDir()
	p := primaryCloudProvider()
	writeTempConfig(t, dir, fmt.Sprintf(`
agents:
  some_agent:
    llm:
      %s: sk-test
`, p.yamlKey))
	cfg := loadCfg(t)
	// AgentsDir is empty string — no workflow discovery, so no "does not match" warning
	warnings := cfg.Validate("")
	for _, w := range warnings {
		assert.NotContains(t, w, "does not match any installed workflow")
	}
}

func TestValidate_BackendAllProvidersAPIKeyCheck(t *testing.T) {
	for _, p := range cloudProviderList() {
		dir := t.TempDir()
		writeTempConfig(t, dir, "llm:\n  backend: "+p.name+"\n")
		cfg := loadCfg(t)
		warnings := cfg.Validate("")
		found := false
		for _, w := range warnings {
			if strings.Contains(w, p.name) && strings.Contains(w, "not set") {
				found = true
			}
		}
		assert.True(t, found, "expected warning for backend %q without API key, got: %v", p.name, warnings)
	}
}

func TestValidate_UnknownBackendNoAPIKeyWarning(t *testing.T) {
	dir := t.TempDir()
	writeTempConfig(t, dir, `
llm:
  backend: unknown_provider
`)
	cfg := loadCfg(t)
	warnings := cfg.Validate("")
	// Unknown backend is not in cloudProviders, so no API key warning
	for _, w := range warnings {
		assert.NotContains(t, w, "not set")
	}
}

func TestIsLocalBackend(t *testing.T) {
	assert.True(t, isLocalBackend(""))
	assert.True(t, isLocalBackend(ollamaBackendStr))
	assert.False(t, isLocalBackend(primaryCloudProvider().name))
}

func TestIsEmptyAgentProfile(t *testing.T) {
	var nilConfig *Config
	assert.True(t, nilConfig.IsEmptyAgentProfile())
	empty := Config{}
	assert.True(t, empty.IsEmptyAgentProfile())
	llm := LLMKeys{}
	primaryCloudProvider().setLLMKey(&llm, "sk-test")
	assert.False(t, (&Config{LLM: llm}).IsEmptyAgentProfile())
	assert.False(t, (&Config{Defaults: Defaults{Timezone: "UTC"}}).IsEmptyAgentProfile())
	assert.False(t, (&Config{ResourceDefaults: ResourceDefaults{
		Chat: ChatDefaults{Timeout: "60s"},
	}}).IsEmptyAgentProfile())
	assert.False(t, (&Config{ResourceDefaults: ResourceDefaults{
		Chat: ChatDefaults{Streaming: new(true)},
	}}).IsEmptyAgentProfile())
	assert.False(t, (&Config{ResourceDefaults: ResourceDefaults{
		Chat: ChatDefaults{MaxOutputBytes: 1024},
	}}).IsEmptyAgentProfile())
	assert.False(t, (&Config{ResourceDefaults: ResourceDefaults{
		HTTP: HTTPDefaults{MaxResponseBytes: 2048},
	}}).IsEmptyAgentProfile())
	assert.False(t, (&Config{ResourceDefaults: ResourceDefaults{
		Python: PythonDefaults{MaxOutputBytes: 512},
	}}).IsEmptyAgentProfile())
}

func TestValidateUnknownKeys_Knowledge(t *testing.T) {
	warnings := validateUnknownKeys([]byte("knowledge:\n  vault: ~/notes\n  recall:\n    hops: 2\n  vaul: x\n"))
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], `unknown knowledge key "vaul"`)

	cfg := &Config{}
	mergeConfig(cfg, &Config{Knowledge: &KnowledgeConfig{Vault: "/v"}})
	assert.Equal(t, "/v", cfg.Knowledge.Vault)
}

func TestValidate_KnowledgeRecallHops(t *testing.T) {
	// Validate returns nothing when no config file exists. CI has none.
	writeTempConfig(t, t.TempDir(), "knowledge:\n  recall:\n    hops: 3\n")
	cfg := &Config{Knowledge: &KnowledgeConfig{
		Recall: KnowledgeRecallConfig{Hops: 3},
	}}
	warnings := cfg.Validate("")
	require.Contains(t, warnings, "knowledge.recall.hops 3 exceeds the supported range; use 1 or 2")

	for _, hops := range []int{0, 1, 2} {
		cfg.Knowledge.Recall.Hops = hops
		for _, warning := range cfg.Validate("") {
			assert.NotContains(t, warning, "knowledge.recall.hops")
		}
	}
}

func TestSaveKnowledgeVault(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("KDEPS_CONFIG_PATH", p)
	require.NoError(t, SaveKnowledgeVault("/notes"))
	cfg, err := LoadStruct()
	require.NoError(t, err)
	require.NotNil(t, cfg.Knowledge)
	assert.Equal(t, "/notes", cfg.Knowledge.Vault)
}

// A removed backend left in config.yaml (m365) is named at load, not first
// seen as a wrong "missing OpenAI key" error on the first chat call.
func TestValidate_UnknownBackend_Warns(t *testing.T) {
	writeTempConfig(t, t.TempDir(), "llm:\n  backend: m365\n")
	warnings := loadCfg(t).Validate("")
	require.NotEmpty(t, warnings)
	assert.Contains(t, strings.Join(warnings, "\n"), `llm.backend "m365" is not a supported backend`)
}

func TestValidate_KnownOrServedBackends_NoBackendWarning(t *testing.T) {
	for _, cfg := range []string{
		"llm:\n  backend: file\n",
		"llm:\n  backend: gguf\n",
		"llm:\n  backend: local\n",
		"llm:\n  backend: ollama\n",
		"llm:\n  backend: vllm\n  base_url: http://127.0.0.1:8000/v1\n",
	} {
		writeTempConfig(t, t.TempDir(), cfg)
		for _, w := range loadCfg(t).Validate("") {
			assert.NotContains(t, w, "is not a supported backend", cfg)
		}
	}
}
