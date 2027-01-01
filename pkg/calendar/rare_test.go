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

package calendar_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/calendar"
)

func TestEvents_RareForms(t *testing.T) {
	for _, tc := range []struct{ name, event, want, note string }{
		{"weeks and seconds", "DTSTART:20270104T090000\nDURATION:P1WT30S\nSUMMARY:a", "2027-01-04T09:00 2027-01-11T09:00 a", ""},
		{"a day with a duration", "DTSTART;VALUE=DATE:20270104\nDURATION:P2D\nSUMMARY:a", "2027-01-04T00:00 2027-01-06T00:00 a", ""},
		{"a duration that is too long", "DTSTART:20270104T090000\nDURATION:P99999999999999999999D", "", "is not a length of time"},
		{"a duration with an unknown letter", "DTSTART:20270104T090000\nDURATION:P1X", "", "is not a length of time"},
		{"a moment that is none", "DTSTART:2027010409Z", "", "DTSTART"},
		{"a changed repeat of no time", "RECURRENCE-ID:soon\nDTSTART:20270104T090000", "", "RECURRENCE-ID"},
		{"a changed repeat with no start", "RECURRENCE-ID:20270104T090000", "", "it has no DTSTART"},
		{"only a changed repeat", "RECURRENCE-ID:20270104T090000\nDTSTART:20270104T100000\nSUMMARY:a", "2027-01-04T10:00 2027-01-04T10:00 a", ""},
		{"too many times in a day", "DTSTART:20270104T090000\nRRULE:FREQ=DAILY;BYHOUR=" + upTo(23) + ";BYMINUTE=" + upTo(59) +
			";BYSECOND=" + upTo(59), "", "repeats too often"},
		{"a day that never comes", "DTSTART:19700104T090000\nRRULE:FREQ=MINUTELY;BYMONTH=2;BYMONTHDAY=30;COUNT=5;X-NOTE=1", "", "repeats too often"},
		{"each minute from long ago", "DTSTART:20270101T090000\nRRULE:FREQ=MINUTELY;INTERVAL=7200\nSUMMARY:a", "2027-01-06T09:00 2027-01-06T09:00 a", ""},
		{"a zone with an unknown name", "DTSTART;TZID=Far/Away:20270104T090000\nSUMMARY:a", "2027-01-04T09:00 2027-01-04T09:00 a", "Far/Away"},
		{"a week of the year", "DTSTART:20260105T090000\nRRULE:FREQ=YEARLY;BYWEEKNO=1\nSUMMARY:a", "2027-01-04T09:00 2027-01-04T09:00 a", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, notes := starts(t, wrap(tc.event), "2027-01-04T00:00", "2027-01-08T00:00")
			if tc.note != "" {
				require.Len(t, notes, 1)
				assert.Contains(t, notes[0], tc.note)
				return
			}
			assert.Empty(t, notes)
			assert.Equal(t, []string{tc.want}, got)
		})
	}
}

func upTo(n int) string {
	var out []string
	for i := range n + 1 {
		out = append(out, strings.Repeat("0", 2-len(itoa(i)))+itoa(i))
	}
	return strings.Join(out, ",")
}

func itoa(n int) string { return time.Time{}.Add(time.Duration(n) * time.Second).Format("5") }

// zoned is a calendar with a time zone of its own and one event in it.
func zoned(zone, start string) []byte {
	return []byte(
		strings.ReplaceAll(
			"BEGIN:VCALENDAR\nX-WR-TIMEZONE:Asia/Tokyo\nBEGIN:VTIMEZONE\nTZID:Ours\nBEGIN:X-NOTE\nEND:X-NOTE\n"+
				zone+"\nEND:VTIMEZONE\nBEGIN:VEVENT\nDTSTART;TZID=Ours:"+start+"\nSUMMARY:a\nEND:VEVENT\nEND:VCALENDAR\n",
			"\n",
			"\r\n",
		),
	)
}

func TestEvents_ZoneOfTheFile(t *testing.T) {
	part := func(name, start, from, to, more string) string {
		return "BEGIN:" + name + "\nDTSTART:" + start + "\nTZOFFSETFROM:" + from + "\nTZOFFSETTO:" + to + more + "\nEND:" + name
	}
	winter := part("STANDARD", "19701025T030000", "+0500", "+0400", "\nRRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU")
	for _, tc := range []struct{ name, zone, start, want string }{
		{"dates of its own", winter + "\n" + part("DAYLIGHT", "20200301T020000", "+0400", "+0500", "\nRDATE:20270301T020000,x"),
			"20270601T120000", "07:00"},
		{"a rule that ended", part("STANDARD", "19701025T030000", "+0500", "+0400",
			"\nRRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU;UNTIL=20001029T000000Z"), "20270601T120000", "08:00"},
		{"a rule with a count", part("STANDARD", "19701025T030000", "+0500", "+0400",
			"\nRRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU;COUNT=3"), "20270601T120000", "08:00"},
		{"before the first change", part("STANDARD", "20300101T000000", "-0300", "+0400", ""), "20270601T120000", "15:00"},
		{"a zone that says nothing", "BEGIN:STANDARD\nDTSTART:19701025T030000\nTZOFFSETFROM:x\nEND:STANDARD", "20270601T120000", "03:00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := calendar.Parse(zoned(tc.zone, tc.start), time.UTC)
			require.NoError(t, err)
			events, _ := c.Events(at(t, "2027-05-30T00:00"), at(t, "2027-06-03T00:00"))
			require.Len(t, events, 1)
			assert.Equal(t, tc.want, events[0].Start.UTC().Format("15:04"))
		})
	}
}

func TestEvents_Persons(t *testing.T) {
	file := wrap("DTSTART:20270104T090000\nSUMMARY:a\nORGANIZER:ann\nATTENDEE:mailto:b%zz@x.example")
	c, err := calendar.Parse(file, time.UTC)
	require.NoError(t, err)
	events, _ := c.Events(at(t, "2027-01-04T00:00"), at(t, "2027-01-05T00:00"))
	require.Len(t, events, 1)
	assert.Equal(t, "ann", events[0].Organizer)
	require.Len(t, events[0].Attendees, 1)
	assert.Equal(t, "b%zz@x.example", events[0].Attendees[0].Email)
}

func TestFree_EventsThatOverlap(t *testing.T) {
	hours, err := calendar.ParseHours("09:00-13:00")
	require.NoError(t, err)
	days, err := calendar.ParseDays("mon")
	require.NoError(t, err)
	spans, _ := calendar.Free(calendar.FreeSearch{
		From: at(t, "2027-01-04T09:00"), To: at(t, "2027-01-04T13:00"), Length: time.Hour, Step: time.Hour,
		Hours: calendar.Hours{Parts: hours, Days: days},
	}, []calendar.Event{
		{Start: at(t, "2027-01-04T09:00"), End: at(t, "2027-01-04T10:30")},
		{Start: at(t, "2027-01-04T10:00"), End: at(t, "2027-01-04T12:00")},
	}, 9)
	require.Len(t, spans, 1)
	assert.True(t, at(t, "2027-01-04T12:00").Equal(spans[0].Start))
}

const onlyChanged = "UID:a\nRECURRENCE-ID:20270104T090000\nDTSTART:20270104T100000\nSUMMARY:a\nATTENDEE:mailto:b@x.example"

func TestWrite_OnlyAChangedRepeat(t *testing.T) {
	file := wrap(onlyChanged)
	_, err := calendar.Write(file, calendar.Change{ID: "a", Title: "b"}, amsterdam(t))
	require.ErrorContains(t, err, "the file has only a changed repeat of this event")
	_, err = calendar.Write(file, calendar.Change{ID: "a", Occurrence: at(t, "2027-01-05T09:00")}, amsterdam(t))
	require.ErrorContains(t, err, "does not take place at")

	out := write(
		t,
		file,
		calendar.Change{ID: "a", Occurrence: at(t, "2027-01-04T09:00"), Title: "b", Organizer: "me@x.example"},
	)
	assert.Equal(t, "b", out.Event.Title)
	assert.Contains(t, string(out.Invitation), "ORGANIZER:mailto:me@x.example")

	out = write(t, file, calendar.Change{ID: "a", Cancel: true})
	assert.Equal(t, calendar.Cancelled, out.Done)
	assert.NotContains(t, string(out.File), "BEGIN:VEVENT")
}

func TestWrite_RepeatInUTC(t *testing.T) {
	file := wrap(
		"UID:a\nDTSTART:20270104T090000Z\nDTEND:20270104T100000Z\nRRULE:FREQ=DAILY\nSUMMARY:a\nBEGIN:VALARM\nEND:VALARM",
	)
	day := time.Date(2027, time.January, 6, 9, 0, 0, 0, time.UTC)
	out := write(t, file, calendar.Change{ID: "a", Occurrence: day, Title: "b", Reminder: 5})
	assert.Contains(t, string(out.File), "RECURRENCE-ID:20270106T090000Z")
	assert.Equal(t, 2, strings.Count(string(out.File), "BEGIN:VALARM"), "the reminder takes the place of the old one")

	free := true
	out = write(t, file, calendar.Change{ID: "a", Occurrence: day, Start: day, Free: &free, IfFree: true})
	assert.Empty(t, out.Conflicts, "an event that takes no time is in the way of nothing")
}

func TestWrite_BrokenEvent(t *testing.T) {
	change := calendar.Change{ID: "a", Occurrence: at(t, "2027-01-04T09:00"), Title: "b"}
	_, err := calendar.Write(wrap("UID:a\nRRULE:FREQ=DAILY"), change, amsterdam(t))
	require.ErrorContains(t, err, "it has no DTSTART")
	_, err = calendar.Write(wrap("UID:a\nDTSTART:20270104T090000\nRRULE:FREQ=OFTEN"), change, amsterdam(t))
	require.ErrorContains(t, err, "does not know the repeat")

	out := write(t, wrap("UID:a\nSUMMARY:x"), calendar.Change{ID: "a", Title: "b"})
	assert.Equal(t, "b", out.Event.Title)
}

func TestWrite_ZonesOfTheComputer(t *testing.T) {
	for name, zone := range map[string]*time.Location{
		"Local time": time.FixedZone("Local", 2*60*60), "": time.FixedZone("", 2*60*60),
		"America/Sao_Paulo": nil, "Africa/Casablanca": nil,
	} {
		if zone == nil {
			var err error
			zone, err = time.LoadLocation(name)
			require.NoError(t, err)
		}
		start := time.Date(2018, time.June, 4, 9, 0, 0, 0, zone)
		out, err := calendar.Write(nil, calendar.Change{Title: "a", Start: start, Repeat: "FREQ=DAILY;COUNT=2"}, zone)
		require.NoError(t, err)
		c, err := calendar.Parse(out.File, time.UTC)
		require.NoError(t, err)
		events, notes := c.Events(start.Add(-time.Hour), start.Add(time.Hour))
		assert.Empty(t, notes)
		require.Len(t, events, 1, string(out.File))
		assert.True(t, start.Equal(events[0].Start), "%s: %s\n%s", name, events[0].Start, out.File)
	}
}
