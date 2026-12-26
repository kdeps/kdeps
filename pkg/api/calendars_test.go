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

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const workCalendar = "../calendar/testdata/work.ics"

type calendarOut struct {
	From     string              `json:"from"`
	To       string              `json:"to"`
	Timezone string              `json:"timezone"`
	Events   []calendarEvent     `json:"events"`
	Slots    []map[string]string `json:"slots"`
	Notes    []string            `json:"notes"`
}

func callCalendar(t *testing.T, tool string, args map[string]any) calendarOut {
	t.Helper()
	args[argTimezone] = "Europe/Amsterdam"
	text, err := CallTool(t.Context(), tool, args)
	require.NoError(t, err)
	var out calendarOut
	require.NoError(t, json.Unmarshal([]byte(text), &out))
	return out
}

func TestCalendarRead(t *testing.T) {
	out := callCalendar(t, toolCalendarRead, map[string]any{
		"calendar": workCalendar, "from": "2027-01-08", "to": "2027-01-08", "query": "",
	})
	assert.Equal(t, "2027-01-08T00:00:00+01:00", out.From)
	assert.Equal(t, "2027-01-09T00:00:00+01:00", out.To)
	require.Len(t, out.Events, 2)
	assert.Equal(t, calendarEvent{
		ID: "holiday", Title: "Holiday", Start: "2027-01-08", End: "2027-01-09", AllDay: true, Busy: true,
		Location: "Home; sweet", Description: "One\nTwo", Calendar: "Work, Ann",
	}, out.Events[0])
	assert.Equal(t, "2027-01-08T09:00:00+01:00", out.Events[1].Start)

	out = callCalendar(t, toolCalendarRead, map[string]any{
		"calendar": []any{workCalendar}, "from": "2027-01-01T00:00:00Z", "query": "THE BOSS", "limit": float64(1),
	})
	assert.Equal(t, "2027-01-08T00:00:00+01:00", out.To, "7 days")
	require.Len(t, out.Events, 1)
	assert.Equal(t, "bo@example.com", out.Events[0].Organizer)
	assert.Len(t, out.Events[0].Attendees, 2)
	assert.Equal(t, "there are 2 events: these are the first 1", out.Notes[len(out.Notes)-1])

	out = callCalendar(t, toolCalendarRead, map[string]any{"calendar": workCalendar})
	assert.Contains(t, out.From, "T00:00:00", "without from, it is all of today")
}

func TestCalendarFree(t *testing.T) {
	args := map[string]any{
		"calendar": workCalendar, "from": "2027-01-06", "to": "2027-01-08",
		"minutes": "120", "hours": "13:00-17:00", "weekdays": []any{"wed", "thu", "fri"},
	}
	out := callCalendar(t, toolCalendarFree, args)
	assert.Equal(t, []map[string]string{
		{"start": "2027-01-06T15:00:00+01:00", "end": "2027-01-06T17:00:00+01:00"},
		{"start": "2027-01-07T13:00:00+01:00", "end": "2027-01-07T15:00:00+01:00"},
		{"start": "2027-01-07T15:00:00+01:00", "end": "2027-01-07T17:00:00+01:00"},
	}, out.Slots)

	args["limit"], args["gap"] = float64(1), float64(10)
	out = callCalendar(t, toolCalendarFree, args)
	assert.Equal(t, "2027-01-07T13:00:00+01:00", out.Slots[0]["start"])
	assert.Contains(t, out.Notes[len(out.Notes)-1], "there are more")

	today := time.Now().UTC().Format(dayLayout)
	for _, from := range []any{"", today} {
		text, err := CalendarFree(t.Context(), map[string]any{
			"calendar": workCalendar, "from": from, "timezone": "UTC", "hours": "00:00-24:00", "weekdays": "all",
		})
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal([]byte(text), &out))
		start, err := time.Parse(time.RFC3339, out.From)
		require.NoError(t, err)
		assert.WithinDuration(t, time.Now(), start, time.Minute, "a free time is not in the past")
	}
}

func TestCalendar_Address(t *testing.T) {
	data, err := os.ReadFile(workCalendar)
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/private-abc/basic.ics":
			_, _ = w.Write(data)
		case "/page", "/wrong.ics":
			_, _ = w.Write([]byte("<html>"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	period := map[string]any{"from": "2027-01-08", "to": "2027-01-08"}

	t.Setenv(envCalendar, server.URL+"/private-abc/basic.ics, "+workCalendar)
	assert.Len(t, callCalendar(t, toolCalendarRead, period).Events, 4)

	closed := httptest.NewServer(nil)
	closed.Close()
	for address, want := range map[string]string{
		server.URL + "/private-x": "it answered 404 Not Found",
		server.URL + "/page":      "it answered with something else than a calendar",
		server.URL + "/wrong.ics": "this is not an iCalendar (.ics) file",
		closed.URL + "/private-x": "the calendar at 127.0.0.1",
	} {
		t.Setenv(envCalendar, address)
		_, err = CalendarRead(t.Context(), nil)
		require.ErrorContains(t, err, want)
		assert.NotContains(t, err.Error(), "private-x", "the address is a secret")
	}
	address, ok := calendarAddress("webcal://p01.example.com/published/2/x")
	require.True(t, ok)
	assert.Equal(t, "https", address.Scheme)
	google, _ := calendarAddress("https://calendar.google.com/calendar/ical/x")
	assert.Contains(t, calendarHint(google), "secret address")
}

func TestCalendar_Errors(t *testing.T) {
	t.Setenv(envCalendar, "")
	bad := filepath.Join(t.TempDir(), "bad.ics")
	require.NoError(t, os.WriteFile(bad, []byte("x"), 0o600))
	for want, args := range map[string]map[string]any{
		"set CALENDAR_URL":            {},
		"none.ics: ":                  {"calendar": "none.ics"},
		"bad.ics: this is not an iCa": {"calendar": bad},
		`"Mars" is not a time zone`:   {"timezone": "Mars"},
		`from: "soon" is not a date`:  {"from": "soon"},
		"to: write a date such as":    {"to": 5},
		"is not after from":           {"from": "2027-01-08", "to": "2027-01-01"},
		"5 years apart":               {"from": "2027-01-08", "to": "2037-01-01"},
		"calendar is not a list":      {"calendar": "[1"},
	} {
		_, err := CalendarRead(t.Context(), args)
		require.ErrorContains(t, err, want)
	}
	for want, args := range map[string]map[string]any{
		"such as 09:00-17:00":  {"hours": "9 to 5"},
		"weekdays: write days": {"weekdays": "work"},
		"numbers of minutes":   {"minutes": float64(-1)},
		"is not a date":        {"from": "x"},
		"set CALENDAR_URL":     {},
	} {
		_, err := CalendarFree(t.Context(), args)
		require.ErrorContains(t, err, want)
	}
	for _, call := range []string{toolCalendarRead, toolCalendarFree} {
		assert.Equal(t, []string{"a.ics", "../b.ics"},
			FilePaths(call, map[string]any{"calendar": "a.ics, https://x.example/c.ics, ../b.ics"}))
	}

	t.Setenv(envWorkspaceRoot, t.TempDir())
	outside, err := filepath.Abs(workCalendar)
	require.NoError(t, err)
	_, err = CalendarRead(t.Context(), map[string]any{"calendar": outside})
	require.ErrorContains(t, err, "escapes workspace root")
	t.Setenv(envCalendar, outside)
	_, err = CalendarRead(t.Context(), nil)
	require.NoError(t, err, "the user set this one")
}
