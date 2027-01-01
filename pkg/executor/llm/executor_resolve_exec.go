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

package llm

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
)

// DefaultBuiltinModel is the model of a chat that names none: PyBot, a
// rule-based chatbot (a 14 MB download, no weights) on the file backend.
const DefaultBuiltinModel = PybotModel

// defaultBuiltinModel is the internal alias used by empty-model resolution.
const defaultBuiltinModel = DefaultBuiltinModel

// bestInstalledModelByFitFunc is BestInstalledModelByFit, overridable in
// tests so defaultModelWhenEmpty's new tier can be exercised deterministically
// without depending on what's actually installed on the machine running the
// test suite.
//
//nolint:gochecknoglobals // test-replaceable hook
var bestInstalledModelByFitFunc = BestInstalledModelByFit

// autoRouterPickFunc is AutoRouterPick, overridable in tests so the
// "auto-router" resolution branch can be exercised deterministically without
// depending on real llmfit/installed models/cloud env vars.
//
//nolint:gochecknoglobals // test-replaceable hook
var autoRouterPickFunc = AutoRouterPick

// defaultModelWhenEmpty resolves the model for a chat resource that omits
// `model:`. Order: config router (KDEPS_LLM_ROUTER) -> first config model
// (KDEPS_LLM_MODELS) -> best installed local model by llmfit hardware fit ->
// the built-in llamafile default -- all only on the file backend (explicit
// or defaulted). Returns ("", false) when a cloud/gguf/ollama backend is set
// but no model is configured, so the caller can emit a clear error rather
// than guess a model that backend cannot serve.
//
// The llmfit-based tier is gated by a cheap LookPath first, so the common
// case (llmfit not installed) costs nothing extra per execution; only when
// it's actually present does resolution pay for a `llmfit fit --json` call.
func defaultModelWhenEmpty(ctx context.Context, backend string) (string, bool) {
	if os.Getenv("KDEPS_LLM_ROUTER") != "" {
		return "router", true
	}
	if allowed := allowedModelsFromEnv(); len(allowed) > 0 {
		if first := strings.TrimSpace(allowed[0]); first != "" {
			return first, true
		}
	}
	switch backend {
	case BackendFile:
		if _, err := exec.LookPath("llmfit"); err == nil {
			if alias, _, ok := bestInstalledModelByFitFunc(ctx, AppFS, []string{BackendFile}); ok {
				return alias, true
			}
		}
		return defaultBuiltinModel, true
	default:
		return "", false
	}
}

// chosenModel is the model that the chat names, or the default one for a chat
// that names none. model: auto also sets the backend and base URL.
func (e *Executor) chosenModel(
	evaluator *expression.Evaluator, ctx *executor.ExecutionContext, resolvedConfig *domain.ChatConfig,
) (string, error) {
	modelStr, err := e.evaluateStringOrLiteral(evaluator, ctx, resolvedConfig.Model)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate model: %w", err)
	}
	if modelStr == modelAuto {
		// model: auto, as the agent's --model auto: the best llm.models
		// entry, else the best installed model, else the default resolution.
		m, b := autoModelPick(ctx.Ctx)
		modelStr = m
		if b != "" {
			resolvedConfig.Backend = b
		}
		for _, entry := range ConfiguredModelEntries() {
			if entry.Model == m && entry.Backend == b {
				applyRoute(resolvedConfig, &entry)
				break
			}
		}
	}
	if isSystemSentinel(modelStr) {
		// "system" resolves exactly like an omitted model: router / first
		// configured model / best installed local / built-in default.
		modelStr = ""
	}
	if modelStr == "" {
		backend := resolveBackend(resolvedConfig)
		if OverrideURL() != "" {
			// The override sets a backend of its own, which says nothing about
			// the model.
			backend = resolveBackend(&domain.ChatConfig{})
		}
		fallback, ok := defaultModelWhenEmpty(ctx.Ctx, backend)
		if !ok {
			return "", domain.NewError(domain.ErrCodeInvalidResource,
				"no model configured for backend "+backend+
					": set model: <name> in the resource, or llm.models in ~/.kdeps/config.yaml", nil)
		}
		modelStr = fallback
	}
	return modelStr, nil
}

// checkPromptValue fails a chat whose prompt is an expression with no value,
// when the chat has nothing else to answer (files, messages, a last scenario
// message from the user). The caller can correct such a request.
func checkPromptValue(cfg *domain.ChatConfig, prompt string) error {
	if strings.TrimSpace(prompt) != "" || !executor.ContainsExpressionSyntax(cfg.Prompt) ||
		len(cfg.Files) > 0 || cfg.Messages != "" {
		return nil
	}
	if n := len(cfg.Scenario); n > 0 && cfg.Scenario[n-1].Role == roleUser {
		return nil
	}
	return domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf(
		"the prompt is empty: %s has no value for this request", strings.TrimSpace(cfg.Prompt)))
}

// renderPrompt is the prompt of the chat after its expressions.
func (e *Executor) renderPrompt(
	evaluator *expression.Evaluator, ctx *executor.ExecutionContext, config *domain.ChatConfig,
) (string, error) {
	if config.LiteralPrompt {
		return config.Prompt, nil
	}
	prompt, err := e.evaluateText(evaluator, ctx, config, config.Prompt)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate prompt: %w", err)
	}
	return prompt, checkPromptValue(config, prompt)
}

func (e *Executor) resolveModelForExecution(
	evaluator *expression.Evaluator,
	ctx *executor.ExecutionContext,
	resolvedConfig *domain.ChatConfig,
) (string, string, []kdepsconfig.ModelEntry, error) {
	asWritten := resolvedConfig.Model
	modelStr, err := e.chosenModel(evaluator, ctx, resolvedConfig)
	if err != nil {
		return "", "", nil, err
	}

	promptStr, err := e.renderPrompt(evaluator, ctx, resolvedConfig)
	if err != nil {
		return "", "", nil, err
	}
	asked, maskErr := maskedPrompt(resolvedConfig, promptStr)
	domain.StepLogFrom(ctx.Ctx).Asked(resolvedConfig.ActionID, asked, maskErr)

	// "auto-router" needs no llm.models config at all -- unlike "router"
	// (which delegates to the user's configured candidates), it always
	// discovers installed local models and, failing that, a cloud model
	// with a key set (AutoRouterPick). Checked before "router" so it never
	// touches KDEPS_LLM_ROUTER.
	routed := modelStr == "auto-router" || modelStr == "router"
	if modelStr == "auto-router" {
		if m, b, ok := autoRouterPickFunc(ctx.Ctx, AppFS); ok {
			modelStr, resolvedConfig.Backend = m, b
		} else {
			modelStr = defaultBuiltinModel
		}
	}

	var fallbackRoutes []kdepsconfig.ModelEntry
	applyModelEntry(resolvedConfig, modelStr)
	if modelStr == "router" {
		modelStr, fallbackRoutes, err = e.applyRouterModel(ctx.Ctx, resolvedConfig, promptStr)
		if err != nil {
			return "", "", nil, err
		}
	}

	resolvedModel := *resolvedConfig
	resolvedModel.Model = modelStr
	askWorkflowContext(ctx.Workflow, &resolvedModel, asWritten)
	if routed {
		reportRoute(ctx, &resolvedModel)
	}

	if len(fallbackRoutes) > 1 {
		// Each route makes its own model available when its turn comes.
		return modelStr, promptStr, fallbackRoutes, nil
	}
	if err = e.ensureModelAvailable(ctx.Ctx, resolvedConfig, modelStr); err != nil {
		return "", "", nil, err
	}

	return modelStr, promptStr, fallbackRoutes, nil
}

// llmCallFailed fails a resource whose model call returned {error: errMsg}.
// It wraps cause when cause produced that text, so the provider status of a
// model failure reaches the served API.
func llmCallFailed(errMsg string, cause error) error {
	if cause != nil && cause.Error() == errMsg {
		return fmt.Errorf("LLM call failed: %w", tooLongStep(cause))
	}
	return fmt.Errorf("LLM call failed: %s", errMsg)
}

// formatExecuteResult applies output caps and optional JSON response parsing.
func (e *Executor) formatExecuteResult(
	response map[string]any,
	config *domain.ChatConfig,
	maxOutputBytes int64,
	cause error,
) (any, error) {
	// callBackendWithFallback turns a failed call (HTTP error, CORS, timeout,
	// no usable message) into {error: ...}. Returning that object as a
	// successful result means downstream get('chat').message.content resolves
	// to <nil> with a cryptic message. Fail the resource with the real cause.
	if errMsg, ok := response[fieldError].(string); ok && errMsg != "" {
		if _, hasMsg := response[jsonFieldMessage]; !hasMsg {
			return nil, llmCallFailed(errMsg, cause)
		}
	}

	if maxOutputBytes > 0 {
		if capErr := capLLMResponseContent(response, maxOutputBytes); capErr != nil {
			return nil, capErr
		}
	}

	if !config.JSONResponse {
		return response, nil
	}

	return e.parseJSONResponse(response, config)
}

// reportRoute puts the route of a chat with model: router or auto-router in
// the _meta of the answer: the model and the backend that the chat calls.
// With KDEPS_LLM_OVERRIDE_URL no route is called, so nothing changes.
func reportRoute(ctx *executor.ExecutionContext, cfg *domain.ChatConfig) {
	if OverrideURL() != "" {
		return
	}
	ctx.AnsweredBy(cfg.Model, resolveBackend(cfg))
}

// reportAnswered reports the route that answered a chat with fallback routes:
// a route that failed gave its place to the next one.
func reportAnswered(ctx *executor.ExecutionContext, cfg *domain.ChatConfig, routes []kdepsconfig.ModelEntry) {
	if len(routes) > 1 {
		reportRoute(ctx, cfg)
	}
}
