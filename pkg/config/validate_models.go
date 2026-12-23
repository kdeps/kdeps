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
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/suggest"
	"github.com/kdeps/kdeps/v3/pkg/yamlutil"
)

// yamlKeys is the set of YAML keys of a config struct.
func yamlKeys(of any) map[string]bool {
	t := reflect.TypeOf(of)
	keys := make(map[string]bool, t.NumField())
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
		if name != "" && name != "-" {
			keys[name] = true
		}
	}
	return keys
}

func unknownKey(where, key string, known map[string]bool) string {
	names := slices.Sorted(maps.Keys(known))
	return fmt.Sprintf("unknown key %q in %s%s (valid keys: %s)",
		key, where, suggest.Hint(key, names), strings.Join(names, ", "))
}

// modelEntryWarnings reports unknown keys in the entries of llm.models.
func modelEntryWarnings(root *yaml.Node) []string {
	models := yamlutil.ChildValue(yamlutil.MappingChild(root, "llm"), "models")
	if models == nil || models.Kind != yaml.SequenceNode {
		return nil
	}
	var warnings []string
	known := yamlKeys(ModelEntry{})
	for i, entry := range models.Content {
		if entry.Kind != yaml.MappingNode {
			continue
		}
		for _, key := range yamlutil.UnknownKeys(entry, known) {
			warnings = append(warnings, unknownKey(fmt.Sprintf("llm.models[%d]", i), key, known))
		}
	}
	return warnings
}

// resourceDefaultsWarnings reports unknown keys in each part of
// resource_defaults.
func resourceDefaultsWarnings(root *yaml.Node) []string {
	defaults := yamlutil.MappingChild(root, "resource_defaults")
	if defaults == nil {
		return nil
	}
	parts := map[string]any{
		"chat": ChatDefaults{}, "http": HTTPDefaults{}, "python": PythonDefaults{},
		"exec": ExecDefaults{}, "sql": SQLDefaults{}, "onError": OnErrorDefaults{},
	}
	var warnings []string
	for _, part := range slices.Sorted(maps.Keys(parts)) {
		node := yamlutil.MappingChild(defaults, part)
		if node == nil {
			continue
		}
		known := yamlKeys(parts[part])
		for _, key := range yamlutil.UnknownKeys(node, known) {
			warnings = append(warnings, unknownKey("resource_defaults."+part, key, known))
		}
	}
	return warnings
}

// strategyWarnings checks llm.strategy and the llm.models entries it uses.
func (c *Config) strategyWarnings() []string {
	var warnings []string
	if !validStrategies[c.LLM.Strategy] {
		valid := slices.Sorted(maps.Keys(validStrategies))
		valid = slices.DeleteFunc(valid, func(s string) bool { return s == "" })
		warnings = append(warnings, fmt.Sprintf("llm.strategy %q is not a valid strategy%s — valid values: %s",
			c.LLM.Strategy, suggest.Hint(c.LLM.Strategy, valid), strings.Join(valid, ", ")))
	}
	if c.LLM.Strategy != "" && len(c.LLM.Models) == 0 {
		warnings = append(warnings, fmt.Sprintf(
			"llm.strategy is %q but llm.models is empty: a chat with model: router fails", c.LLM.Strategy))
	}
	for i, entry := range c.LLM.Models {
		for _, problem := range c.modelEntryProblems(entry) {
			warnings = append(warnings, fmt.Sprintf("llm.models[%d] (%s): %s", i, entry.Model, problem))
		}
	}
	return warnings
}

func (c *Config) modelEntryProblems(entry ModelEntry) []string {
	var problems []string
	if entry.Model == "" {
		problems = append(problems, "it has no model")
	}
	backend := entry.Backend
	if backend == "" {
		backend = c.LLM.Backend
	}
	provider, cloud := providerByName(backend)
	if entry.Backend != "" && entry.BaseURL == "" && !isSupportedBackend(entry.Backend) {
		problems = append(problems, fmt.Sprintf("there is no backend %q%s",
			entry.Backend, suggest.Hint(entry.Backend, allProviderNames())))
	}
	if !cloud {
		return problems
	}
	if entry.Backend != "" && entry.BaseURL == "" && provider.envVar != "" && !configuredOwnServer(c, backend) &&
		provider.getKey(c.LLM) == "" && os.Getenv(provider.envVar) == "" {
		problems = append(problems, fmt.Sprintf("the %s backend needs a key: set llm.%s or %s",
			backend, provider.yamlKey, provider.envVar))
	}
	if c.LLM.Strategy == strategyCostOptimized && entry.CostPerInputToken == nil {
		problems = append(problems, "it has no cost_per_input_token, so cost_optimized takes it as free")
	}
	return problems
}

// isSupportedBackend reports whether kdeps knows where backend is.
func isSupportedBackend(backend string) bool {
	return backend == ggufBackendStr || backend == "local" || slices.Contains(allProviderNames(), backend)
}
