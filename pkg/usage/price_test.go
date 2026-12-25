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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/usage"
)

const testPrices = `{"m1": {"input": 1, "output": 10, "cached": 0.1}, "m2": {"input": 2, "output": 4}}`

func TestCostOf(t *testing.T) {
	t.Setenv(usage.PricesEnv, testPrices)
	call := usage.Call{Input: 1000, Cached: 600, Output: 200}
	for name, tc := range map[string]struct {
		model, backend string
		want           float64
		known          bool
	}{
		"cached input has its own price":   {"m1", "openai", (400*1 + 600*0.1 + 200*10) / 1e6, true},
		"no price for cached input":        {"m2", "openai", (1000*2 + 200*4) / 1e6, true},
		"a release date in the name":       {"m2-2026-05-01", "openai", (1000*2 + 200*4) / 1e6, true},
		"a short release date":             {"m2-20260501", "anthropic", (1000*2 + 200*4) / 1e6, true},
		"unknown":                          {"m3", "openai", 0, false},
		"a model on this computer is free": {"m3", "ollama", 0, true},
	} {
		t.Run(name, func(t *testing.T) {
			call.Model, call.Backend = tc.model, tc.backend
			usd, ok := usage.CostOf(call)
			assert.Equal(t, tc.known, ok)
			assert.InDelta(t, tc.want, usd, 1e-9)
		})
	}
}

func TestPrices_BadJSON(t *testing.T) {
	t.Setenv(usage.PricesEnv, "gpt=1")
	_, err := usage.Prices()
	require.ErrorContains(t, err, usage.PricesEnv)
	_, ok := usage.CostOf(usage.Call{Model: "gpt"})
	assert.False(t, ok)
	t.Setenv(usage.PricesEnv, "")
	prices, err := usage.Prices()
	require.NoError(t, err)
	assert.Empty(t, prices)
}
