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

package config

import (
	"net/url"
	"os"
	"strings"
)

// envLLMBaseURL holds llm.base_url.
const envLLMBaseURL = "KDEPS_LLM_BASE_URL"

// keylessToken is the key kdeps sends to an own server that has no key set.
// Most of them read no key, and the client library refuses an empty one.
const keylessToken = "no-key"

// DefaultBaseURL is llm.base_url (KDEPS_LLM_BASE_URL) for a call to backend.
// It belongs to llm.backend, so a call that names another backend does not
// get it: its key must not go to that server. Without llm.backend it is the
// server of every call.
func DefaultBaseURL(backend string) string {
	def := os.Getenv(EnvDefaultBackend)
	if def == "" || backend == "" || def == backend {
		return os.Getenv(envLLMBaseURL)
	}
	return ""
}

// ServerBaseURL is the OpenAI SDK base URL of a server that the user names:
// "/v1" when it has no path, and no /chat/completions at the end.
func ServerBaseURL(raw string) string {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	base = strings.TrimSuffix(base, "/chat/completions")
	if u, err := url.Parse(base); err == nil && u.Host != "" && u.Path == "" && u.RawQuery == "" {
		return base + "/v1"
	}
	return base
}

// isOwnServer reports whether baseURL is another server than backend's own.
func isOwnServer(backend, baseURL string) bool {
	if baseURL == "" {
		return false
	}
	u, err := url.Parse(ServerBaseURL(baseURL))
	if err != nil {
		return true
	}
	if strings.HasSuffix(strings.ToLower(u.Hostname()), "api.anthropic.com") {
		return false
	}
	p, _ := LookupProvider(backend)
	own, err := url.Parse(p.BaseURL())
	return err != nil || own.Host == "" || !strings.EqualFold(own.Host, u.Host)
}

// DefaultServer returns llm.backend and, when its calls go to a server of the
// user's own, the address of that server.
func DefaultServer() (string, string) {
	backend := os.Getenv(EnvDefaultBackend)
	if base := DefaultBaseURL(backend); isOwnServer(backend, base) {
		return backend, base
	}
	return backend, ""
}

// ProviderToken is the key to send with a call to backend at baseURL (empty:
// the backend's own address). A server of the user's own needs no key.
// Without a key for a cloud provider it returns an error that names its
// environment variable.
func ProviderToken(backend, baseURL string) (string, error) {
	p, ok := providerByName(backend)
	if ok && p.envVar != "" {
		if key := os.Getenv(p.envVar); key != "" {
			return key, nil
		}
	}
	if isOwnServer(backend, baseURL) {
		return keylessToken, nil
	}
	return "", UnsetProviderKeyError(backend)
}

// configuredOwnServer reports whether the calls to backend go to a server of
// the user's own: llm.base_url in cfg or KDEPS_LLM_BASE_URL.
func configuredOwnServer(cfg *Config, backend string) bool {
	def, base := os.Getenv(EnvDefaultBackend), os.Getenv(envLLMBaseURL)
	if cfg != nil {
		if def == "" {
			def = cfg.LLM.Backend
		}
		if base == "" {
			base = cfg.LLM.BaseURL
		}
	}
	return (def == "" || def == backend) && isOwnServer(backend, base)
}
