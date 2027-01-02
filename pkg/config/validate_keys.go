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
	"maps"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/spf13/afero"

	"github.com/kdeps/kdeps/v3/pkg/suggest"
	"github.com/kdeps/kdeps/v3/pkg/yamlutil"
)

// Validate checks the config for common mistakes and returns human-readable
// warnings. Validation is non-fatal: the config is still usable even when
// warnings are returned.
func (c *Config) Validate(agentsDir string) []string {
	var warnings []string

	path, _ := Path()
	if path == "" {
		return warnings
	}

	data, err := afero.ReadFile(AppFS, path)
	if err != nil {
		return warnings // file doesn't exist or unreadable, skip validation
	}

	warnings = append(warnings, validateUnknownKeys(data)...)
	warnings = append(warnings, c.validateValues()...)
	warnings = append(warnings, c.validateAgentProfiles(agentsDir)...)

	return warnings
}

// validateUnknownKeys re-parses the raw YAML to detect keys that don't
// correspond to any known config field (likely typos).
func validateUnknownKeys(data []byte) []string {
	var warnings []string

	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return warnings
	}
	if len(doc.Content) == 0 {
		return warnings
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return warnings
	}

	// Check top-level keys.
	topUnknown := yamlutil.UnknownKeys(root, knownTopLevelKeys)
	llmKeys := knownLLMKeys()
	topKeys := slices.Sorted(maps.Keys(knownTopLevelKeys))
	for _, k := range topUnknown {
		if now := goneTopLevelKeys[k]; now != "" {
			warnings = append(warnings, fmt.Sprintf("%s is a key of an older kdeps, and has no effect: %s", k, now))
			continue
		}
		if llmKeys[k] {
			warnings = append(warnings, fmt.Sprintf(
				"%s is at the top level, where kdeps does not read it: move it below llm: and indent it by two spaces",
				k,
			))
			continue
		}
		warnings = append(warnings, fmt.Sprintf(
			"unknown top-level key %q%s — check for typos "+
				"(valid keys: %s)", k, suggest.Hint(k, topKeys), strings.Join(topKeys, ", ")))
	}

	// Check sub-keys of each known section.
	warnings = append(warnings, llmKeyWarnings(root)...)
	warnings = append(warnings, modelEntryWarnings(root)...)
	warnings = append(warnings, resourceDefaultsWarnings(root)...)
	warnings = append(warnings, subKeyWarnings(root, "defaults", knownDefaultsKeys,
		"unknown defaults key %q — valid keys: timezone, python_version, offline_mode, "+
			"allowed_hosts, permission_mode, ask_judge, ask_judge_min_confidence")...)
	warnings = append(warnings, subKeyWarnings(root, "resource_defaults", knownResourceDefaultsKeys,
		"unknown resource_defaults key %q — valid keys: chat, http, python, exec, sql, onError")...)
	warnings = append(warnings, subKeyWarnings(root, "knowledge", knownKnowledgeKeys,
		"unknown knowledge key %q — valid keys: enabled, vault, "+
			"workflow_notes, recall, extract, build")...)
	warnings = append(warnings, subKeyWarnings(root, "approval_email", knownApprovalEmailKeys,
		"unknown approval_email key %q — valid keys: to, from, link_url, "+
			"smtp_host, smtp_port, smtp_username, smtp_password")...)
	warnings = append(warnings, subKeyWarnings(root, "alerts", map[string]bool{"to": true, "ping": true},
		"unknown alerts key %q — valid keys: to, ping")...)

	warnings = append(warnings, nestedKeyWarnings(root)...)

	return warnings
}

// llmKeyWarnings reports unknown keys under llm:.
func llmKeyWarnings(root *yaml.Node) []string {
	node := yamlutil.MappingChild(root, "llm")
	if node == nil {
		return nil
	}
	known := knownLLMKeys()
	var warnings []string
	for _, key := range yamlutil.UnknownKeys(node, known) {
		warnings = append(warnings, fmt.Sprintf("unknown llm key %q%s — check for typos in API key or field name",
			key, suggest.Hint(key, slices.Sorted(maps.Keys(known)))))
	}
	return warnings
}

// subKeyWarnings reports unknown keys under a named mapping section using msgFmt
// (which must contain a single %q verb for the offending key).
func subKeyWarnings(root *yaml.Node, section string, known map[string]bool, msgFmt string) []string {
	node := yamlutil.MappingChild(root, section)
	if node == nil {
		return nil
	}
	var warnings []string
	for _, k := range yamlutil.UnknownKeys(node, known) {
		warnings = append(warnings, fmt.Sprintf(msgFmt, k))
	}
	return warnings
}
