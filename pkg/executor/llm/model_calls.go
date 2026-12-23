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
	"fmt"
	"strings"
	"time"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
)

// modelCalls makes the model calls of one chat step: to one model, or with
// the fallback strategy to the first route that answers.
type modelCalls struct {
	e       *Executor
	ctx     context.Context
	cfg     *domain.ChatConfig
	timeout time.Duration
	usage   *usageMeter

	// thinking is what the chat itself sets: a route's model can add its own.
	thinking *domain.ThinkingConfig
	routes   []kdepsconfig.ModelEntry
	current  int
	calls    map[int]chatCall
	failed   []string
}

// call sends one request. With routes, a failure moves on to the next route,
// and the later requests of the step stay on the route that answered.
func (m *modelCalls) call(messages []map[string]any, rc ChatRequestConfig) (map[string]any, error) {
	for {
		response, err := m.callRoute(messages, rc)
		if err == nil || len(m.routes) == 0 {
			return response, err
		}
		route := m.routes[m.current]
		m.failed = append(m.failed, fmt.Sprintf("%s (%s)", route.Model, resolveBackend(m.cfg)))
		if m.current == len(m.routes)-1 || m.ctx.Err() != nil {
			if len(m.failed) > 1 {
				err = fmt.Errorf("no route of llm.models answered, tried %s: %w", strings.Join(m.failed, ", "), err)
			}
			return response, err
		}
		m.current++
		next := m.routes[m.current]
		m.cfg.Model, m.cfg.Backend, m.cfg.BaseURL = next.Model, next.Backend, next.BaseURL
		m.cfg.Thinking = m.thinking
		kdepslog.Warn("Model call failed, trying the next route",
			"failed", m.failed[len(m.failed)-1], "next", next.Model, "error", err.Error())
	}
}

// callRoute calls the current model, and makes it available first when it is
// a route.
func (m *modelCalls) callRoute(messages []map[string]any, rc ChatRequestConfig) (map[string]any, error) {
	call, ok := m.calls[m.current]
	if !ok {
		if len(m.routes) > 1 {
			if err := m.e.ensureModelAvailable(m.ctx, m.cfg, m.cfg.Model); err != nil {
				return nil, err
			}
			applyThinkingDefault(m.cfg, m.cfg.Model)
		}
		call = m.build()
		if m.calls == nil {
			m.calls = map[int]chatCall{}
		}
		m.calls[m.current] = call
	}
	if m.current > 0 {
		backend, _ := resolveBackendAndBaseURL(m.cfg)
		rc.ContextLength = m.e.resolveChatRequestConfig(m.cfg, nil, backend).ContextLength
	}
	return call(messages, rc)
}

// build is the call to the model that cfg names, with its retries.
func (m *modelCalls) build() chatCall {
	cfg := *m.cfg
	backend, baseURL := resolveBackendAndBaseURL(&cfg)
	retries := retriesFor(&cfg)
	if m.current < len(m.routes)-1 && cfg.Retries == nil {
		// The next route is quicker than a wait for this one.
		retries = 0
	}
	// The retry transport retries a busy model before the first byte with
	// the same count; withRetry retries other transient failures.
	callCtx, transportGaveUp := WithRetryBudget(m.ctx, retries)
	call := freeModelCall(backend, cfg.Model, func(model string) chatCall {
		return langchainChatCall(callCtx, &cfg, backend, baseURL, model, m.timeout)
	})
	return m.usage.count(withRetry(m.ctx, limitBody(backend, call), retries, transportGaveUp))
}
