// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package usage_test

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/usage"
)

type (
	tokenLimit = domain.UsageLimit[int64]
	costLimit  = domain.UsageLimit[float64]
)

func limitedRun(ctx context.Context, client string, ledger *usage.Ledger, limits *domain.LimitsConfig) context.Context {
	return usage.WithRun(ctx, usage.Run{Agent: "shop", Client: client, Ledger: ledger, Limits: limits})
}

func limitOf(t *testing.T, err error) string {
	t.Helper()
	var limit *usage.LimitError
	require.ErrorAs(t, err, &limit)
	return limit.Limit
}

func TestAllow_Run(t *testing.T) {
	t.Setenv(usage.PricesEnv, testPrices)
	call := usage.Call{Model: "m1", Backend: "openai", Input: 100, Output: 20}
	ctx := limitedRun(t.Context(), "", nil, &domain.LimitsConfig{Tokens: &tokenLimit{Run: 200}})
	require.NoError(t, usage.Allow(ctx, "m1", "openai"))
	usage.Record(ctx, "s", call)
	require.NoError(t, usage.Allow(ctx, "m1", "openai"))
	usage.Record(ctx, "s", call)
	err := usage.Allow(ctx, "m1", "openai")
	require.EqualError(t, err, "shop used 240 of 200 tokens in this run (deploy.limits.tokens.run)")

	var limit *usage.LimitError
	require.ErrorAs(t, err, &limit)
	status, code, _, details := limit.ModelFailure()
	assert.Equal(t, http.StatusUnprocessableEntity, status)
	assert.Equal(t, "USAGE_LIMIT_REACHED", code)
	assert.NotContains(t, details, "retryAfter", "the same run would stop again")

	ctx = limitedRun(t.Context(), "", nil, &domain.LimitsConfig{Cost: &costLimit{Run: 0.0002}})
	usage.Record(ctx, "s", call)
	assert.Equal(t, "cost.run", limitOf(t, usage.Allow(ctx, "m1", "openai")))
	require.ErrorContains(t, usage.Allow(ctx, "m9", "openai"), "needs the price of m9")
	assert.Equal(t, "cost.run", limitOf(t, usage.Allow(ctx, "any", "ollama")), "a local model needs no price")

	require.NoError(t, usage.Allow(t.Context(), "m1", "openai"), "no run")
	require.NoError(t, usage.Allow(limitedRun(t.Context(), "", nil, &domain.LimitsConfig{}), "m1", "openai"))
}

func TestAllow_DayMonthAndClient(t *testing.T) {
	keepHistory(t)
	t.Setenv(usage.PricesEnv, testPrices)
	call := usage.Call{Model: "m1", Backend: "openai", Input: 100}
	ledger := usage.NewLedger("shop")
	allow := func(client string, limits *domain.LimitsConfig) error {
		return usage.Allow(limitedRun(t.Context(), client, ledger, limits), "m1", "openai")
	}
	perClient := &domain.LimitsConfig{Tokens: &tokenLimit{ClientDay: 200, Day: 300}}
	run := func(client string) { usage.Record(limitedRun(t.Context(), client, ledger, perClient), "s", call) }

	require.NoError(t, allow("a", perClient))
	run("a")
	run("a")
	usage.Record(usage.WithRun(t.Context(), usage.Run{Agent: "other"}), "s", call)
	err := allow("a", perClient)
	assert.Equal(t, "tokens.clientDay", limitOf(t, err))
	require.NoError(t, allow("b", perClient))
	run("b")
	assert.Equal(t, "tokens.day", limitOf(t, allow("b", perClient)))
	assert.Equal(t, "cost.month", limitOf(t, allow("", &domain.LimitsConfig{Cost: &costLimit{Month: 0.0003}})))
	require.NoError(t, allow("", &domain.LimitsConfig{Cost: &costLimit{Month: 0.0004}}))

	var limit *usage.LimitError
	require.ErrorAs(t, err, &limit)
	status, _, _, details := limit.ModelFailure()
	assert.Equal(t, http.StatusTooManyRequests, status)
	assert.Positive(t, details["retryAfter"])
	assert.LessOrEqual(t, details["retryAfter"], 25*3600+1)
	assert.True(t, limit.Until.After(time.Now()))

	ledger = usage.NewLedger("shop") // a new start of kdeps
	assert.Equal(t, "tokens.day", limitOf(t, allow("b", perClient)))
}

func TestAllow_AnAgentThatAnotherAgentCalls(t *testing.T) {
	dir := keepHistory(t)
	limits := &domain.LimitsConfig{Tokens: &tokenLimit{Day: 100}}
	inside := func() context.Context {
		outer := usage.WithStep(usage.WithRun(t.Context(), usage.Run{Agent: "desk", Client: "web"}), "ask")
		return limitedRun(outer, "", usage.NewLedger("shop"), limits)
	}
	usage.Record(inside(), "s", usage.Call{Model: "m", Input: 100})
	assert.Equal(t, "tokens.day", limitOf(t, usage.Allow(inside(), "m", "openai")))

	for agent, calls := range map[string]int64{"desk": 1, "shop": 1, "x": 0} {
		report, err := usage.NewReport(dir, usage.Query{Since: "2d", Agent: agent}, time.Now())
		require.NoError(t, err)
		assert.Equal(t, calls, report.Total.Calls, agent)
	}
}

func TestAllow_ALimitThatCannotBeCountedStopsTheCall(t *testing.T) {
	limits := &domain.LimitsConfig{Tokens: &tokenLimit{Day: 100}}
	ctx := limitedRun(t.Context(), "", usage.NewLedger("shop"), limits)
	t.Setenv(usage.DirEnv, "off")
	require.ErrorContains(t, usage.Allow(ctx, "m", "openai"), "KDEPS_USAGE_DIR is off")
	file := filepath.Join(keepHistory(t), "file")
	require.NoError(t, usage.Allow(ctx, "m", "openai"))
	usage.Record(ctx, "s", usage.Call{Model: "m", Input: 1})
	entries, err := filepath.Glob(filepath.Join(filepath.Dir(file), "*.jsonl"))
	require.NoError(t, err)
	require.NotEmpty(t, entries)
	t.Setenv(usage.DirEnv, entries[0]) // a file, not a folder
	require.ErrorContains(t, usage.Allow(ctx, "m", "openai"), "cannot count")
}
