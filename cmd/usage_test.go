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

package cmd

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func runUsage(t *testing.T, args ...string) (string, error) {
	t.Helper()
	c := newUsageCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	c.SilenceUsage = true
	err := c.Execute()
	return out.String(), err
}

func TestUsageCmd(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(usage.DirEnv, dir)
	t.Setenv(usage.PricesEnv, `{"m1": {"input": 1, "output": 10}}`)
	out, err := runUsage(t)
	require.NoError(t, err)
	assert.Contains(t, out, "No model calls since")

	ctx := usage.WithRun(t.Context(), usage.Run{Agent: "shop"})
	usage.Record(ctx, "a", usage.Call{Model: "m1", Input: 1000, Output: 200})
	usage.Record(ctx, "b", usage.Call{Model: "m2", Input: 10, Output: 2})

	out, err = runUsage(t, "--since", "2d")
	require.NoError(t, err)
	assert.Regexp(t, `AGENT\s+MODEL\s+CALLS\s+INPUT\s+CACHED\s+OUTPUT\s+COST`, out)
	assert.Regexp(t, `shop\s+m1\s+1\s+1000\s+0\s+200\s+\$0\.003000\n`, out)
	assert.Regexp(t, `shop\s+m2\s+1\s+10\s+0\s+2\s+-\n`, out)
	assert.Regexp(t, `TOTAL\s+2\s+1010\s+0\s+202\s+\$0\.003000\+\n`, out)
	assert.Contains(t, out, "No price for m2.")

	out, err = runUsage(t, "--by", "client", "--agent", "shop")
	require.NoError(t, err)
	assert.Regexp(t, `(?m)^-\s+2\s`, out, "a call with no client")
	assert.NotContains(t, out, "TOTAL")

	out, err = runUsage(t, "--by", "step", "--format", "csv")
	require.NoError(t, err)
	assert.Equal(t, "step,calls,input_tokens,cached_tokens,output_tokens,cost_usd\n"+
		"a,1,1000,0,200,0.003\nb,1,10,0,2,\n", out)

	out, err = runUsage(t, "--format", "json")
	require.NoError(t, err)
	var report map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	assert.Len(t, report["rows"], 2)
}

func TestUsageCmd_Errors(t *testing.T) {
	t.Setenv(usage.DirEnv, t.TempDir())
	_, err := runUsage(t, "--format", "xml")
	require.EqualError(t, err, `--format "xml": use table, json or csv`)
	_, err = runUsage(t, "--by", "nothing")
	require.ErrorContains(t, err, "cannot group by")
	t.Setenv(usage.PricesEnv, "{")
	_, err = runUsage(t)
	require.ErrorContains(t, err, usage.PricesEnv)
	t.Setenv(usage.PricesEnv, "")
	t.Setenv(usage.DirEnv, "off")
	_, err = runUsage(t)
	require.ErrorContains(t, err, "off")
}

func TestUsageUSD(t *testing.T) {
	for usd, want := range map[float64]string{0: "$0.00", 0.000515: "$0.000515", 0.0153: "$0.0153", 12.345: "$12.35"} {
		assert.Equal(t, want, usageUSD(usd))
	}
}
