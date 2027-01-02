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

package config

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/usage"
	"github.com/kdeps/kdeps/v3/pkg/utils/dotpath"

	"github.com/kdeps/kdeps/v3/pkg/netenv"
	"github.com/kdeps/kdeps/v3/pkg/nethosts"
)

// GetField retrieves a config value by dot-path (e.g. "llm.openai_api_key").
func (c *Config) GetField(path string) (any, error) {
	if key, ok := strings.CutPrefix(path, "llm."); ok && !strings.Contains(key, ".") && !knownLLMKeys()[key] {
		return nil, fmt.Errorf("field %q not found", key)
	}
	value, err := dotpath.Get(c, path)
	if err != nil {
		return nil, err
	}
	return plainValue(value), nil
}

// plainValue is the value that an optional setting points to. One that is not
// set is false for a bool, else nil.
func plainValue(value any) any {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Pointer || v.Type().Elem().Kind() == reflect.Struct {
		return value
	}
	if !v.IsNil() {
		return v.Elem().Interface()
	}
	if v.Type().Elem().Kind() == reflect.Bool {
		return false
	}
	return nil
}

// SetField updates a config field by dot-path and syncs the corresponding env var.
func (c *Config) SetField(path string, value any) error {
	// llm keys without a field land in LLMKeys.Keys; only a provider's
	// configKey may go there.
	if key, ok := strings.CutPrefix(path, "llm."); ok && !strings.Contains(key, ".") && !knownLLMKeys()[key] {
		return fmt.Errorf("field %q not found", key)
	}
	if err := dotpath.Set(c, path, value); err != nil {
		return err
	}
	// Sync env var if this path has a known mapping.
	if envVar, ok := configEnvVar(path); ok {
		val := fmt.Sprintf("%v", value)
		_ = os.Setenv(envVar, val)
	}
	return nil
}

// ToMap returns the config as a nested map[string]any keyed by yaml field names.
func (c *Config) ToMap() map[string]any {
	return dotpath.StructToMap(c)
}

//nolint:gochecknoglobals // read-only lookup table
var configEnvVarStatic = map[string]string{
	"llm.ollama_host":                   EnvOllamaHost,
	pathLLMBackend:                      EnvDefaultBackend,
	"llm.base_url":                      "KDEPS_LLM_BASE_URL",
	pathLLMModels:                       EnvLLMModels,
	pathLLMPrices:                       usage.PricesEnv,
	"llm.models_dir":                    "KDEPS_MODELS_DIR",
	"llm.ctx_size":                      "KDEPS_CTX_SIZE",
	"llm.aria2c_flags":                  "KDEPS_ARIA2C_FLAGS",
	"defaults.timezone":                 "TZ",
	"defaults.python_version":           "KDEPS_PYTHON_VERSION",
	"defaults.offline_mode":             "KDEPS_OFFLINE_MODE",
	"defaults.allowed_hosts":            nethosts.Env,
	"defaults.permission_mode":          "KDEPS_PERMISSION_MODE",
	"defaults.ask_judge":                "KDEPS_ASK_JUDGE",
	"defaults.ask_judge_min_confidence": "KDEPS_ASK_JUDGE_MIN_CONFIDENCE",
	"network.proxy":                     "HTTPS_PROXY",
	"network.no_proxy":                  "NO_PROXY",
	"network.ca_file":                   netenv.CAFileEnv,
	"knowledge.vault":                   "KDEPS_KNOWLEDGE_VAULT",
	"api_auth_token":                    "KDEPS_API_AUTH_TOKEN",
	"approval_email.to":                 "KDEPS_APPROVAL_EMAIL_TO",
	"approval_email.from":               "KDEPS_APPROVAL_EMAIL_FROM",
	"approval_email.link_url":           "KDEPS_APPROVAL_EMAIL_LINK_URL",
	"approval_email.smtp_host":          "KDEPS_SMTP_HOST",
	"approval_email.smtp_port":          "KDEPS_SMTP_PORT",
	"approval_email.smtp_username":      "KDEPS_SMTP_USERNAME",
	"approval_email.smtp_password":      "KDEPS_SMTP_PASSWORD",
	"alerts.to":                         "KDEPS_ALERT_TO",
	"alerts.ping":                       "KDEPS_ALERT_PING",
	// Per-resource defaults
	"resource_defaults.chat.timeout":            "KDEPS_CHAT_TIMEOUT",
	"resource_defaults.chat.context_length":     "KDEPS_CHAT_CONTEXT_LENGTH",
	"resource_defaults.chat.streaming":          EnvChatStreaming,
	"resource_defaults.chat.temperature":        EnvChatTemperature,
	"resource_defaults.chat.max_tokens":         EnvChatMaxTokens,
	"resource_defaults.chat.top_p":              EnvChatTopP,
	"resource_defaults.chat.frequency_penalty":  EnvChatFrequencyPenalty,
	"resource_defaults.chat.presence_penalty":   EnvChatPresencePenalty,
	"resource_defaults.chat.max_output_bytes":   EnvChatMaxOutputBytes,
	"resource_defaults.http.max_response_bytes": EnvHTTPMaxResponseBytes,
	"resource_defaults.python.max_output_bytes": EnvPythonMaxOutputBytes,
	"resource_defaults.exec.max_output_bytes":   EnvExecMaxOutputBytes,
	"resource_defaults.http.timeout":            "KDEPS_HTTP_TIMEOUT",
	"resource_defaults.http.follow_redirects":   EnvHTTPFollowRedirects,
	"resource_defaults.http.proxy":              "KDEPS_HTTP_PROXY",
	"resource_defaults.http.retry_max_attempts": EnvHTTPRetryMaxAttempts,
	"resource_defaults.http.retry_backoff":      "KDEPS_HTTP_RETRY_BACKOFF",
	"resource_defaults.http.retry_max_backoff":  "KDEPS_HTTP_RETRY_MAX_BACKOFF",
	"resource_defaults.http.retry_on":           "KDEPS_HTTP_RETRY_ON",
	"resource_defaults.python.timeout":          "KDEPS_PYTHON_TIMEOUT",
	"resource_defaults.exec.timeout":            "KDEPS_EXEC_TIMEOUT",
	"resource_defaults.sql.timeout":             "KDEPS_SQL_TIMEOUT",
	"resource_defaults.sql.max_rows":            "KDEPS_SQL_MAX_ROWS",
	"resource_defaults.onError.action":          "KDEPS_ON_ERROR_ACTION",
	"resource_defaults.onError.max_retries":     "KDEPS_ON_ERROR_MAX_RETRIES",
	"resource_defaults.onError.retry_delay":     "KDEPS_ON_ERROR_RETRY_DELAY",
}

// configEnvVar maps a config dot-path to the corresponding env var name.
// Returns ("", false) when there is no env var for the given path.
func configEnvVar(path string) (string, bool) {
	if v, ok := configEnvVarStatic[path]; ok {
		return v, true
	}
	if keyField, ok := strings.CutPrefix(path, "llm."); ok {
		for _, p := range cloudProviderList() {
			if p.yamlKey == keyField {
				return p.envVar, true
			}
		}
	}
	return "", false
}

// AgentsDir returns the directory where installed agents are stored.
// Env var KDEPS_AGENTS_DIR takes precedence, then the default ~/.kdeps/agents/.
func AgentsDir(_ *Config) (string, error) {
	if d := osGetenv("KDEPS_AGENTS_DIR"); d != "" {
		return d, nil
	}
	home, err := osUserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home directory: %w", err)
	}
	return filepath.Join(home, configDirName, "agents"), nil
}
