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
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func writeEntries(t *testing.T, entries ...usage.Entry) string {
	t.Helper()
	dir := t.TempDir()
	for _, e := range entries {
		line, err := json.Marshal(e)
		require.NoError(t, err)
		f, err := os.OpenFile(filepath.Join(dir, e.Time.UTC().Format(time.DateOnly)+".jsonl"),
			os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		require.NoError(t, err)
		_, err = f.Write(append(line, '\n'))
		require.NoError(t, err)
		require.NoError(t, f.Close())
	}
	return dir
}

func TestNewReport(t *testing.T) {
	t.Setenv(usage.PricesEnv, `{"m1": {"input": 1, "output": 1}}`)
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.Local)
	at := func(day int, agent, client, model string) usage.Entry {
		return usage.Entry{
			Time: time.Date(2026, 12, day, 10, 0, 0, 0, time.Local),
			Run:  usage.Run{Agent: agent, Client: client}, Step: "s", Model: model, Input: 100, Output: 10,
		}
	}
	dir := writeEntries(t, at(1, "shop", "", "m1"), at(24, "shop", "web", "m1"), at(25, "shop", "web", "m2"),
		at(25, "desk", "", "m1"))

	report, err := usage.NewReport(dir, usage.Query{}, now)
	require.NoError(t, err)
	require.Len(t, report.Rows, 3)
	assert.Equal(t, []string{"desk", "m1"}, report.Rows[0].Group)
	assert.Equal(t, []string{"shop", "m1"}, report.Rows[1].Group)
	assert.EqualValues(t, 2, report.Rows[1].Calls)
	assert.InDelta(t, 0.00022, report.Rows[1].Cost, 1e-9)
	assert.EqualValues(t, 4, report.Total.Calls)
	assert.True(t, report.Total.NoPrice)
	assert.Equal(t, []string{"m2"}, report.NoPrice)

	report, err = usage.NewReport(dir, usage.Query{Since: "7d", By: "day, client", Agent: "shop"}, now)
	require.NoError(t, err)
	rows, _ := report.Map()["rows"].([]map[string]any)
	require.Len(t, rows, 2)
	assert.Equal(t, "2026-12-24", rows[0]["day"])
	assert.Equal(t, "web", rows[0]["client"])
	assert.InDelta(t, 0.00011, rows[0]["cost"], 1e-9)
	assert.Nil(t, rows[1]["cost"])

	_, err = usage.NewReport(dir, usage.Query{By: "stp"}, now)
	require.EqualError(t, err,
		`cannot group by "stp" (use agent, client, day, model, month, step); did you mean "step"?`)
	_, err = usage.NewReport(dir, usage.Query{Since: "soon"}, now)
	require.ErrorContains(t, err, `since "soon"`)
}

func TestParseSince(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 30, 0, 0, time.Local)
	for text, want := range map[string]string{
		"today": "2026-12-25", "1d": "2026-12-25", "7d": "2026-12-19", "month": "2026-12-01",
		"2026-11-03": "2026-11-03",
	} {
		got, err := usage.ParseSince(text, now)
		require.NoError(t, err, text)
		assert.Equal(t, want, got.Format(time.DateOnly), text)
	}
	for _, text := range []string{"", "0d", "-3d", "xd", "2026-13-01"} {
		_, err := usage.ParseSince(text, now)
		assert.Error(t, err, text)
	}
}
