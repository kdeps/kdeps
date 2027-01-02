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

package listen

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/tests/googletest"
)

// useSheet makes the listener google_sheet_rows of the repo look each second,
// at g.
func useSheet(t *testing.T, g *googletest.Google) {
	t.Helper()
	data := strings.Replace(string(repoListener(t, "google_sheet_rows")), "every: 60s", "every: 1s", 1)
	useListener(t, "google_sheet_rows", []byte(data))
	before := api.HTTPToolClient
	api.HTTPToolClient = &http.Client{Transport: g}
	t.Cleanup(func() { api.HTTPToolClient = before })
	t.Setenv("GOOGLE_SERVICE_ACCOUNT", googletest.Key(t))
}

func TestGoogleSheetRows(t *testing.T) {
	_, rec, out, opts := setup(t)
	g := googletest.New(&googletest.Tab{Title: "Answers", Rows: googletest.Values(
		[]any{"Email", "Your question"}, []any{"ann@example.com", "Old"},
	)})
	useSheet(t, g)
	specs := []domain.ListenSpec{{Listener: "google_sheet_rows", With: map[string]any{"url": googletest.URL}}}
	added := false
	require.NoError(t, runFor(t, specs, opts, func() bool {
		if !added && strings.Contains(out.String(), "first look") {
			g.Add([]any{"bob@example.com", "New"}, []any{"eve@example.com", "Next"})
			added = true
		}
		return rec.count() >= 2
	}))
	assert.Contains(t, out.String(), "[listen google_sheet_rows] first look: ")
	events := rec.snapshot()
	require.Len(t, events, 2, "no run for the row that was there")
	assert.Equal(t, "New", events[0]["Your question"])
	assert.InDelta(t, 3, events[0]["rowNumber"], 0)
	assert.Equal(t, "eve@example.com", events[1]["Email"])

	// A row that came while kdeps was off runs at the next start.
	g.Add([]any{"dee@example.com", "Later"})
	require.NoError(t, runFor(t, specs, opts, func() bool { return rec.count() >= 3 }))
	assert.Equal(t, "Later", rec.snapshot()[2]["Your question"])
}

// A person types a row cell by cell: a checkbox says that it is complete.
func TestGoogleSheetRows_WhenReady(t *testing.T) {
	_, rec, out, opts := setup(t)
	g := googletest.New(&googletest.Tab{Title: "Plan", Rows: googletest.Values(
		[]any{"Task", "Ready"}, []any{"Old", true}, []any{"Half", false},
	)})
	useSheet(t, g)
	specs := []domain.ListenSpec{{
		ID: "ready", When: "{{.event.Ready}}",
		Poll: &domain.ListenPollSpec{
			Tool: "google_sheet_read", Every: "1s", Items: "rows",
			With:  map[string]any{"url": googletest.URL, "rowNumber": true},
			Watch: &domain.ListenWatchSpec{ID: "rowNumber", Value: "Ready"},
		},
	}}
	changed := false
	require.NoError(t, runFor(t, specs, opts, func() bool {
		if !changed && strings.Contains(out.String(), "first look") {
			g.Set(3, 2, true)
			g.Add([]any{"Not yet", false})
			changed = true
		}
		return rec.count() >= 1
	}))
	require.Len(t, rec.snapshot(), 1)
	assert.Equal(t, "Half", rec.snapshot()[0]["Task"])
}
