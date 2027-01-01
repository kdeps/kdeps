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
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/usage"
)

func keepHistory(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "usage")
	t.Setenv(usage.DirEnv, dir)
	return dir
}

func TestHistoryDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(usage.DirEnv, "")
	assert.Equal(t, filepath.Join(home, ".kdeps", "usage"), usage.HistoryDir())

	usage.Record(usage.WithRun(t.Context(), usage.Run{Agent: "a"}), "s", usage.Call{Input: 1})
	assert.NoDirExists(t, usage.HistoryDir(), "a program that uses the packages of kdeps keeps no history")
	require.NoError(t, usage.KeepHistory())
	assert.Equal(t, filepath.Join(home, ".kdeps", "usage"), os.Getenv(usage.DirEnv))
	t.Setenv(usage.DirEnv, "off")
	assert.Empty(t, usage.HistoryDir())
	require.NoError(t, usage.KeepHistory())
	usage.Record(usage.WithRun(t.Context(), usage.Run{Agent: "a"}), "s", usage.Call{Input: 1})
	t.Setenv(usage.DirEnv, home)
	assert.Equal(t, home, usage.HistoryDir())
}

func TestHistory_EachCallOnceForTheOutermostRun(t *testing.T) {
	t.Setenv(usage.PricesEnv, "")
	dir := keepHistory(t)
	outer := usage.WithRun(t.Context(), usage.Run{Agent: "shop", Client: "web", ID: "r1"})
	inner := usage.WithRun(usage.WithStep(outer, "ask"), usage.Run{Agent: "helper"})
	usage.Record(inner, "chat", usage.Call{Model: "m1", Input: 1000, Cached: 600, Output: 200})
	usage.Record(t.Context(), "none", usage.Call{Model: "m1", Input: 1}) // no run

	since := time.Now().Add(-time.Hour)
	entries, err := usage.History(dir, since)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	e := entries[0]
	assert.Equal(t, usage.Run{Agent: "shop", Client: "web", ID: "r1"}, e.Run)
	assert.Equal(t, "ask", e.Step)
	assert.Nil(t, e.Cost)

	t.Setenv(usage.PricesEnv, testPrices)
	entries, err = usage.History(dir, since)
	require.NoError(t, err)
	require.NotNil(t, entries[0].Cost, "a price that comes later counts for past calls")
	assert.InDelta(t, 0.00246, *entries[0].Cost, 1e-9)
}

func TestHistory_ManyRunsAtTheSameTime(t *testing.T) {
	dir := keepHistory(t)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			usage.Record(usage.WithRun(t.Context(), usage.Run{Agent: "a"}), "s", usage.Call{Model: "m", Input: 1})
		})
	}
	wg.Wait()
	entries, err := usage.History(dir, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	assert.Len(t, entries, 50)
}

func TestHistory_DropsOldDaysAndSkipsBrokenLines(t *testing.T) {
	dir := keepHistory(t)
	require.NoError(t, os.MkdirAll(dir, 0o700))
	old := filepath.Join(dir, "2020-01-01.jsonl")
	other := filepath.Join(dir, "notes.txt")
	yesterday := filepath.Join(dir, time.Now().UTC().AddDate(0, 0, -1).Format(time.DateOnly)+".jsonl")
	for file, text := range map[string]string{old: "{}\n", other: "mine", yesterday: "{\"time\": \"20\n"} {
		require.NoError(t, os.WriteFile(file, []byte(text), 0o600))
	}
	usage.Record(usage.WithRun(t.Context(), usage.Run{Agent: "a"}), "s", usage.Call{Model: "m", Input: 1})
	assert.NoFileExists(t, old)
	assert.FileExists(t, other)
	entries, err := usage.History(dir, time.Now().AddDate(0, 0, -2))
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestHistory_NoFolder(t *testing.T) {
	entries, err := usage.History(filepath.Join(t.TempDir(), "none"), time.Time{})
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestRecord_AHistoryThatCannotBeWrittenStopsNothing(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	t.Setenv(usage.DirEnv, file)
	ctx := usage.WithRun(t.Context(), usage.Run{Agent: "a"})
	usage.Record(ctx, "s", usage.Call{Input: 1})
	assert.EqualValues(t, 1, usage.From(ctx).Total().Calls)
}

// kdeps test counts the calls of an eval around its runs: the history still has
// the agent of the run.
func TestWatch_TheRunInsideKeepsItsHistory(t *testing.T) {
	dir := keepHistory(t)
	ctx, seen := usage.Watch(t.Context())
	run := usage.WithRun(ctx, usage.Run{Agent: "shop", Client: "ann"})
	called := usage.WithRun(run, usage.Run{Agent: "helper"})
	usage.Record(called, "ask", usage.Call{Model: "m", Input: 3, Output: 1})
	assert.Equal(t, int64(1), seen.Total().Calls)
	entries, err := usage.History(dir, time.Time{})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "shop", entries[0].Agent)
	assert.Equal(t, []string{"helper"}, entries[0].Inside)
	require.NoError(t, usage.Allow(called, "m", "openai"))
}
