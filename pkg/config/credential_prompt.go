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
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"

	"github.com/kdeps/kdeps/v3/pkg/envhelp"
)

// CredentialSource says where a required value was found.
type CredentialSource int

const (
	// SourceMissing means the value is not set in config.yaml or the environment.
	SourceMissing CredentialSource = iota
	// SourceConfig means the value is set in config.yaml.
	SourceConfig
	// SourceEnv means the value is provided by an environment variable.
	SourceEnv
)

// LLMKeySource reports where a cloud backend's API key comes from and the name
// of its environment variable. A non-cloud backend needs no key and reports
// SourceConfig with an empty var, and so does one whose calls go to a server
// of the user's own (llm.base_url). A key in config.yaml is SourceConfig, also
// when the variable has a value.
func LLMKeySource(cfg *Config, backend string) (CredentialSource, string) {
	p, ok := providerByName(backend)
	if !ok {
		return SourceConfig, ""
	}
	if cfg != nil && p.getKey(cfg.LLM) != "" {
		return SourceConfig, p.envVar
	}
	if os.Getenv(p.envVar) != "" {
		return SourceEnv, p.envVar
	}
	if OwnServer(cfg, backend) {
		return SourceConfig, p.envVar
	}
	return SourceMissing, p.envVar
}

// APITokenSource reports where the apiServer auth token comes from. A token in
// config.yaml is SourceConfig, also when KDEPS_API_AUTH_TOKEN has a value.
func APITokenSource(cfg *Config) CredentialSource {
	if cfg != nil && cfg.APIAuthToken != "" {
		return SourceConfig
	}
	if os.Getenv("KDEPS_API_AUTH_TOKEN") != "" {
		return SourceEnv
	}
	return SourceMissing
}

// UnsetProviderKeyError reports that backend's API key is unset, naming the
// env var from its provider file. It returns nil when backend is not a keyed
// cloud provider. Callers use it so an OpenAI-compatible client does not
// report OPENAI_API_KEY for a different provider.
func UnsetProviderKeyError(backend string) error {
	p, ok := providerByName(backend)
	if !ok || p.envVar == "" {
		return nil
	}
	return fmt.Errorf("missing the %s API key, set it in the %s environment variable", backend, p.envVar)
}

// PromptAndSaveLLMKey asks for a cloud backend's API key, saves it under
// llm.<provider>_api_key in config.yaml, and exports its env var so the current
// run picks it up. Returns false (no error) for unknown/non-cloud backends or a
// blank answer.
func PromptAndSaveLLMKey(backend string, out io.StringWriter, in *bufio.Reader) (bool, error) {
	p, ok := providerByName(backend)
	if !ok {
		return false, nil
	}

	w := &fmtWriter{out}
	w.println("")
	w.printf("  The %s backend requires an API key, but none is configured.\n", backend)
	if help, known := envhelp.All().Lookup(p.envVar); known {
		for _, line := range help.Comment() {
			w.println("  " + line)
		}
	}

	key, err := promptSecret(w, in, fmt.Sprintf("  %s API key", backend))
	if err != nil {
		return false, err
	}
	if key == "" {
		return false, nil
	}

	path, pathErr := Path()
	if pathErr != nil {
		return false, pathErr
	}
	if saveErr := injectNestedScalar(path, "llm", p.yamlKey, key); saveErr != nil {
		return false, saveErr
	}
	_ = os.Setenv(p.envVar, key)
	w.printf("  Saved %s to %s\n", p.yamlKey, path)
	return true, nil
}

// SaveDefaultBackend persists llm.backend and exports KDEPS_DEFAULT_BACKEND so a
// cloud model routes to its provider on the current run.
func SaveDefaultBackend(backend string) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if saveErr := injectNestedScalar(path, "llm", "backend", backend); saveErr != nil {
		return saveErr
	}
	_ = os.Setenv("KDEPS_DEFAULT_BACKEND", backend)
	return nil
}

// DefaultBackendConfigured reports whether a default LLM backend is set, in
// config.yaml or the environment.
func DefaultBackendConfigured(cfg *Config) bool {
	if cfg != nil && cfg.LLM.Backend != "" {
		return true
	}
	return os.Getenv("KDEPS_DEFAULT_BACKEND") != ""
}

// PromptAndSaveAPIToken asks for the apiServer auth token (generating a random
// one when the answer is blank), saves it as api_auth_token in config.yaml, and
// exports KDEPS_API_AUTH_TOKEN for the current run. Returns the token used.
func PromptAndSaveAPIToken(out io.StringWriter, in *bufio.Reader) (string, error) {
	w := &fmtWriter{out}
	w.println("")
	w.println("  This agent has an API. Who calls it sends a token, like a password.")

	token, err := promptSecret(w, in, "  API token (Enter: kdeps makes one)")
	if err != nil {
		return "", err
	}
	if token == "" {
		token, err = RandomToken()
		if err != nil {
			return "", err
		}
		w.printf("  Generated token: %s\n", token)
	}

	path, pathErr := Path()
	if pathErr != nil {
		return "", pathErr
	}
	if saveErr := injectTopLevelScalar(path, "api_auth_token", token); saveErr != nil {
		return "", saveErr
	}
	_ = os.Setenv("KDEPS_API_AUTH_TOKEN", token)
	w.printf("  Saved api_auth_token to %s\n", path)
	return token, nil
}

// GenerateAndSaveAPIToken makes a random apiServer auth token, saves it as
// api_auth_token in config.yaml, and exports KDEPS_API_AUTH_TOKEN for the
// current run. It asks nothing, so kdeps run --dev with no terminal (a coding
// agent, a script) starts the same way as one in a terminal. It writes one line that
// names the file and the command that prints the token, never the token itself.
func GenerateAndSaveAPIToken(out io.StringWriter, command string) (string, error) {
	token, err := RandomToken()
	if err != nil {
		return "", err
	}
	path, err := Path()
	if err != nil {
		return "", err
	}
	if err = injectTopLevelScalar(path, "api_auth_token", token); err != nil {
		return "", err
	}
	_ = os.Setenv("KDEPS_API_AUTH_TOKEN", token)
	w := &fmtWriter{out}
	w.printf("  Made an API auth token and saved it as api_auth_token in %s (print it: %s)\n", path, command)
	return token, nil
}

// RandomToken returns a 32-hex-character (16-byte) random token.
func RandomToken() (string, error) {
	b := make([]byte, 16) //nolint:mnd // 128-bit token
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// SaveKnowledgeVault persists knowledge.vault in config.yaml.
func SaveKnowledgeVault(vault string) error {
	path, err := Path()
	if err != nil {
		return err
	}
	return injectNestedScalar(path, "knowledge", "vault", vault)
}
