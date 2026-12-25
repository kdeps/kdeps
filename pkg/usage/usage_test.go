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
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func TestRecord_CountsForTheStepAndTheRunsAroundIt(t *testing.T) {
	outer, outerMeter := usage.WithMeter(t.Context())
	inner, innerMeter := usage.WithMeter(usage.WithStep(outer, "ask-agent"))

	usage.Record(inner, "chat", usage.Call{Model: "m1", Input: 100, Cached: 60, Output: 20})
	usage.Record(outer, "own", usage.Call{Model: "m2", Input: 5, Output: 1, Estimated: true})

	assert.Equal(t, usage.Totals{Calls: 1, Input: 100, Cached: 60, Output: 20, Model: "m1", NoPrice: true},
		innerMeter.Step("chat"))
	assert.Equal(t, innerMeter.Step("chat"), outerMeter.Step("ask-agent"))
	assert.Equal(t, usage.Totals{
		Calls: 2, Input: 105, Cached: 60, Output: 21, Model: "m2", Estimated: true, NoPrice: true,
	}, outerMeter.Total())
	assert.Zero(t, outerMeter.Step("chat"))
	assert.Same(t, innerMeter, usage.From(inner))
}

func TestWithStep_TheOutermostStepCounts(t *testing.T) {
	ctx, meter := usage.WithMeter(t.Context())
	ctx = usage.WithStep(usage.WithStep(ctx, "component"), "inside")
	usage.Record(ctx, "deeper", usage.Call{Input: 1})
	assert.EqualValues(t, 1, meter.Step("component").Calls)
	assert.Zero(t, meter.Step("inside"))
}

func TestWithoutMeter(t *testing.T) {
	ctx := usage.WithStep(t.Context(), "x")
	usage.Record(ctx, "x", usage.Call{Input: 1})
	assert.Nil(t, usage.From(ctx))
	assert.Zero(t, usage.From(ctx).Total())
	assert.Zero(t, usage.From(ctx).Step("x"))
	var none context.Context
	assert.Nil(t, usage.From(none))
}

func TestTotals_MapAndLogFields(t *testing.T) {
	assert.Empty(t, usage.Totals{}.LogFields())
	total := usage.Totals{Calls: 2, Input: 30, Cached: 10, Output: 5, Estimated: true, Cost: 0.25}
	assert.Equal(t, []any{
		"input_tokens", int64(30), "output_tokens", int64(5), "cached_tokens", int64(10),
		"cost_usd", 0.25, "tokens_estimated", true,
	}, total.LogFields())
	assert.Equal(t, map[string]any{
		"calls": int64(2), "promptTokens": int64(30), "cachedTokens": int64(10),
		"completionTokens": int64(5), "totalTokens": int64(35), "cost": 0.25,
	}, total.Map())
	total.NoPrice = true
	assert.Nil(t, total.Map()["cost"], "the cost of a part is not the cost")
}
