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
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// validateValues checks field values for correctness.
func (c *Config) validateValues() []string {
	var warnings []string

	warnings = append(warnings, c.strategyWarnings()...)

	if b := c.LLM.Backend; b != "" && !isSupportedBackend(b) {
		hint := suggest.Hint(b, allProviderNames())
		switch {
		case c.LLM.BaseURL == "":
			warnings = append(warnings, fmt.Sprintf(
				"llm.backend %q is not a supported backend and has no llm.base_url: "+
					"chat calls will fail%s; valid values: %s",
				b, hint, strings.Join(allProviderNames(), ", ")))
		case hint != "":
			// Any name is good for a server of one's own, but this one looks
			// like a typo, and a key set for the provider is then not sent.
			warnings = append(warnings, fmt.Sprintf(
				"llm.backend %q is not a provider, so kdeps sends no key to llm.base_url%s", b, hint))
		}
	}

	// Backend set but no corresponding API key.
	if !isLocalBackend(c.LLM.Backend) {
		if p, ok := providerByName(c.LLM.Backend); ok {
			if getLLMAPIKey(c.LLM, c.LLM.Backend) == "" && !OwnServer(c, c.LLM.Backend) {
				warnings = append(warnings, fmt.Sprintf(
					"llm.backend is %q but llm.%s is not set",
					c.LLM.Backend, p.yamlKey))
			}
		}
	}

	for _, field := range configDurationFields(c) {
		warnings = append(warnings, validateDuration(field.path, field.value)...)
	}

	if c.Knowledge != nil && c.Knowledge.Recall.Hops > 2 {
		warnings = append(warnings, fmt.Sprintf(
			"knowledge.recall.hops %d exceeds the supported range; use 1 or 2",
			c.Knowledge.Recall.Hops,
		))
	}

	return warnings
}

type configDurationField struct {
	path  string
	value string
}

func configDurationFields(c *Config) []configDurationField {
	rd := c.ResourceDefaults
	return []configDurationField{
		{"resource_defaults.chat.timeout", rd.Chat.Timeout},
		{"resource_defaults.http.timeout", rd.HTTP.Timeout},
		{"resource_defaults.http.retry_backoff", rd.HTTP.RetryBackoff},
		{"resource_defaults.http.retry_max_backoff", rd.HTTP.RetryMaxBackoff},
		{"resource_defaults.python.timeout", rd.Python.Timeout},
		{"resource_defaults.exec.timeout", rd.Exec.Timeout},
		{"resource_defaults.sql.timeout", rd.SQL.Timeout},
		{"resource_defaults.onError.retry_delay", rd.OnError.RetryDelay},
	}
}

// validateDuration checks if a string parses as a valid Go duration.
func validateDuration(field, value string) []string {
	if value == "" {
		return nil
	}
	if _, _, err := domain.StepDuration(field, value); err != nil {
		return []string{fmt.Sprintf(
			"%s %q is not a valid duration (e.g. \"30s\", \"5m\")", field, value)}
	}
	return nil
}

// validateAgentProfiles checks that agent entries in the config reference
// installed workflows and are not empty.
func (c *Config) validateAgentProfiles(agentsDir string) []string {
	if len(c.Agents) == 0 {
		return nil
	}

	var warnings []string
	workflowNames := ScanWorkflowNames(agentsDir)

	for name, profile := range c.Agents {
		if len(workflowNames) > 0 && !workflowNames[name] {
			warnings = append(warnings, fmt.Sprintf(
				"agents.%q does not match any installed workflow metadata.name", name))
		}

		if profile.IsEmptyAgentProfile() {
			warnings = append(warnings, fmt.Sprintf(
				"agents.%q has no non-empty fields set — profile has no effect", name))
		}
	}

	return warnings
}
