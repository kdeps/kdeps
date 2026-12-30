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

package llm

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"strings"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func applyLLMRouter(
	ctx context.Context, logger *slog.Logger, cfg *domain.ChatConfig, promptStr string,
) []kdepsconfig.ModelEntry {
	uc, ok := configuredModels()
	if !ok || len(uc.Models) == 0 {
		return nil
	}
	switch uc.Strategy {
	case "":
		// A plain list of models: the first one is the default.
		applyRoute(cfg, &uc.Models[0])
		return nil
	case "fallback":
		return resolvedRoutes(cfg, SortedFallbackRoutes(uc.Models))
	}
	if entry, err := NewRouter(uc.Strategy, uc.Models, logger).Select(ctx, "", promptStr); err == nil && entry != nil {
		applyRoute(cfg, entry)
	}
	return nil
}

// configuredModels parses KDEPS_LLM_ROUTER into a UnifiedModelsConfig.
// ok=false when the env var is unset or doesn't parse.
func configuredModels() (kdepsconfig.UnifiedModelsConfig, bool) {
	routerJSON := os.Getenv("KDEPS_LLM_ROUTER")
	if routerJSON == "" {
		return kdepsconfig.UnifiedModelsConfig{}, false
	}
	var uc kdepsconfig.UnifiedModelsConfig
	if err := json.Unmarshal([]byte(routerJSON), &uc); err != nil {
		return kdepsconfig.UnifiedModelsConfig{}, false
	}
	return uc, true
}

// ConfiguredModelEntries returns the model entries configured via
// KDEPS_LLM_ROUTER (i.e. llm.models in ~/.kdeps/config.yaml), regardless of
// strategy. Used as the shared candidate pool for the "auto" strategy in
// both the workflow router (this file) and agent-loop mode's --model auto
// sentinel (cmd/serve.go). Returns nil when nothing is configured.
func ConfiguredModelEntries() []kdepsconfig.ModelEntry {
	uc, ok := configuredModels()
	if !ok {
		return nil
	}
	return uc.Models
}

// MissingModel says why a chat has no model to call, or "" when it has one:
// model: router needs llm.strategy and llm.models, and a chat with no model
// needs a list of models, except on the file backend, which has a default.
func MissingModel(cfg *domain.ChatConfig) string {
	if OverrideURL() != "" || cfg.MockReply != nil {
		return ""
	}
	switch model := strings.TrimSpace(cfg.Model); {
	case model == "router":
		if uc, ok := configuredModels(); !ok || uc.Strategy == "" || len(uc.Models) == 0 {
			return "model: router needs llm.strategy and llm.models in ~/.kdeps/config.yaml"
		}
	case model == "" || isSystemSentinel(model):
		if backend := resolveBackend(cfg); backend != BackendFile && len(allowedModelsFromEnv()) == 0 &&
			os.Getenv("KDEPS_LLM_ROUTER") == "" && !strings.Contains(backend, "{{") {
			return "no model configured for the " + backend + " backend: set name: under model:, or llm.models in ~/.kdeps/config.yaml"
		}
	}
	return ""
}

// resolvedRoutes applies the first route to cfg and returns all of them, each
// with the backend and base URL it calls.
func resolvedRoutes(cfg *domain.ChatConfig, routes []kdepsconfig.ModelEntry) []kdepsconfig.ModelEntry {
	resource := *cfg
	for i := range routes {
		route := resource
		applyRoute(&route, &routes[i])
		routes[i].Model, routes[i].Backend, routes[i].BaseURL = route.Model, route.Backend, route.BaseURL
	}
	applyRoute(cfg, &routes[0])
	return routes
}

// applyModelEntry gives a chat that names a model of llm.models, and no
// backend, the backend and base URL of that entry.
func applyModelEntry(cfg *domain.ChatConfig, model string) {
	if cfg.Backend != "" && !isSystemSentinel(cfg.Backend) || cfg.BaseURL != "" {
		return
	}
	for _, entry := range ConfiguredModelEntries() {
		if entry.Model == model {
			applyRoute(cfg, &entry)
			return
		}
	}
}

func applyRoute(cfg *domain.ChatConfig, r *kdepsconfig.ModelEntry) {
	if r.Model != "" {
		cfg.Model = r.Model
	}
	if r.Backend != "" && r.Backend != cfg.Backend {
		if cfg.Backend != "" {
			cfg.BaseURL = "" // a server of the backend that cfg names
		}
		cfg.Backend = r.Backend
	}
	if r.BaseURL != "" {
		cfg.BaseURL = r.BaseURL
	}
}

// allowedModelsFromEnv returns the user's configured llm.models names (via
// KDEPS_LLM_MODELS), used only as the "first configured model" default when
// a resource's model: is empty -- see defaultModelWhenEmpty. It is never
// used to override a model a resource or the agent loop explicitly
// specified; kdeps trusts an explicit model choice unconditionally.
func allowedModelsFromEnv() []string {
	v := os.Getenv("KDEPS_LLM_MODELS")
	if v == "" {
		return nil
	}
	return strings.Split(v, ",")
}

const strategyRoundRobin = "round_robin"

// subagentRoutes gives each subagent of a chat with model: router the next
// route of the round_robin strategy, so that the subagents use all the model
// servers of llm.models. chat is the chat before a route was applied. It
// returns nil when the chat or the strategy does not ask for that.
//
// A route that kdeps must start on this computer is left out, because only
// the model of the chat is started. The route that the chat got is the
// exception. Without a usable route, the function returns an empty model.
func subagentRoutes(
	logger *slog.Logger, chat *domain.ChatConfig, model, backend, baseURL string,
) func() (string, string, string) {
	uc, ok := configuredModels()
	if strings.TrimSpace(chat.Model) != "router" || !ok || uc.Strategy != strategyRoundRobin || len(uc.Models) == 0 {
		return nil
	}
	before := *chat
	router := NewRouter(uc.Strategy, uc.Models, logger)
	return func() (string, string, string) {
		for range uc.Models {
			entry, _ := router.selectRoundRobin("")
			route := before
			applyRoute(&route, entry)
			routeBackend, routeURL := resolveBackendAndBaseURL(&route)
			same := route.Model == model && routeBackend == backend && routeURL == baseURL
			if same || !isLocalBackend(routeBackend) || route.BaseURL != "" {
				return route.Model, routeBackend, routeURL
			}
		}
		return "", "", ""
	}
}
