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

package later

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// clock is a store with a time that the test sets.
func clock(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	now := time.Date(2027, time.January, 5, 8, 0, 0, 0, time.UTC)
	s := OpenFile(filepath.Join(t.TempDir(), "later", "shop.json"))
	s.now = func() time.Time { return now }
	return s, &now
}

func only(t *testing.T, s *Store) Job {
	t.Helper()
	jobs, err := s.Jobs()
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	return jobs[0]
}

func TestStore_AddReplacesTheSameIDOfTheSameOwner(t *testing.T) {
	s, now := clock(t)
	first, replaced, err := s.Add(Job{Listener: "r", At: *now, Text: "a"})
	require.NoError(t, err)
	assert.False(t, replaced)
	assert.NotEmpty(t, first.ID)
	for _, owner := range []string{"ann", "bob"} {
		_, replaced, err = s.Add(Job{ID: "x", Owner: owner, Listener: "r", At: *now})
		require.NoError(t, err)
		assert.False(t, replaced)
	}
	_, replaced, err = s.Add(Job{ID: "x", Owner: "bob", Listener: "r", At: now.Add(-time.Hour), Text: "new"})
	require.NoError(t, err)
	assert.True(t, replaced)
	jobs, err := s.Jobs()
	require.NoError(t, err)
	require.Len(t, jobs, 3)
	assert.Equal(t, "new", jobs[0].Text, "the next one first")

	gone, err := s.Remove(func(j Job) bool { return j.Owner == "bob" })
	require.NoError(t, err)
	assert.Len(t, gone, 1)
}

func TestStore_TakeOnlyWhatIsDue(t *testing.T) {
	s, now := clock(t)
	due := now.Add(time.Hour)
	_, _, err := s.Add(Job{ID: "x", Listener: "r", At: due, Text: "a"})
	require.NoError(t, err)
	job, next, err := s.Take("r", 0)
	require.NoError(t, err)
	assert.Nil(t, job)
	assert.True(t, next.Equal(due))
	_, next, err = s.Take("other", 0)
	require.NoError(t, err)
	assert.True(t, next.IsZero())

	*now = due
	job, _, err = s.Take("r", 0)
	require.NoError(t, err)
	require.NotNil(t, job)
	again, _, err := s.Take("r", 0)
	require.NoError(t, err)
	assert.Nil(t, again, "a second process does not get it")
	kept, err := s.Done(job.Claim, nil, 0)
	require.NoError(t, err)
	assert.Nil(t, kept)
	jobs, err := s.Jobs()
	require.NoError(t, err)
	assert.Empty(t, jobs)
}

func TestStore_AFailedJobRunsAgain(t *testing.T) {
	s, now := clock(t)
	_, _, err := s.Add(Job{ID: "x", Listener: "r", At: *now})
	require.NoError(t, err)
	for i, wait := range []time.Duration{time.Minute, 5 * time.Minute, 0} {
		job, _, takeErr := s.Take("r", 3)
		require.NoError(t, takeErr)
		require.NotNil(t, job, i)
		kept, doneErr := s.Done(job.Claim, errors.New("no\n network"), 3)
		require.NoError(t, doneErr)
		assert.Equal(t, "no network", kept.Error)
		if wait > 0 {
			assert.Equal(t, now.Add(wait), kept.Retry)
			*now = now.Add(wait)
		}
	}
	assert.Equal(t, Failed, only(t, s).State)
	*now = now.Add(time.Hour)
	job, _, err := s.Take("r", 3)
	require.NoError(t, err)
	assert.Nil(t, job, "a failed job does not run by itself")

	_, err = s.RunNow(func(Job) bool { return true })
	require.NoError(t, err)
	job, _, err = s.Take("r", 3)
	require.NoError(t, err)
	require.NotNil(t, job)
	assert.Equal(t, 1, job.Tries)
}

func TestStore_AFailedJobIsForgotten(t *testing.T) {
	s, now := clock(t)
	_, _, err := s.Add(Job{ID: "x", Listener: "r", At: *now})
	require.NoError(t, err)
	job, _, err := s.Take("r", 1)
	require.NoError(t, err)
	_, err = s.Done(job.Claim, errors.New("no"), 1)
	require.NoError(t, err)
	assert.Equal(t, Failed, only(t, s).State)
	*now = now.Add(keepFailed + time.Hour)
	jobs, err := s.Jobs()
	require.NoError(t, err)
	assert.Empty(t, jobs)
}

func TestStore_ARepeatingJobComesAgain(t *testing.T) {
	s, now := clock(t) // a Tuesday
	_, _, err := s.Add(Job{ID: "x", Listener: "r", At: *now, Repeat: "daily", Zone: "UTC", Until: now.AddDate(0, 0, 2)})
	require.NoError(t, err)
	for i, fails := range []bool{false, true} {
		job, _, takeErr := s.Take("r", 1)
		require.NoError(t, takeErr)
		require.NotNil(t, job)
		var runErr error
		if fails {
			runErr = errors.New("no")
		}
		kept, doneErr := s.Done(job.Claim, runErr, 1)
		require.NoError(t, doneErr)
		require.NotNil(t, kept, i)
		assert.Equal(t, Waiting, kept.State)
		assert.True(t, kept.At.Equal(now.AddDate(0, 0, 1)), kept.At)
		assert.Equal(t, fails, kept.Error != "")
		*now = now.AddDate(0, 0, 1)
	}
	job, _, err := s.Take("r", 1)
	require.NoError(t, err)
	kept, err := s.Done(job.Claim, nil, 1)
	require.NoError(t, err)
	assert.Nil(t, kept, "until is reached")
}

func TestStore_AJobOfAProcessThatIsGone(t *testing.T) {
	s, now := clock(t)
	_, _, err := s.Add(Job{ID: "x", Listener: "r", At: *now})
	require.NoError(t, err)
	job, _, err := s.Take("r", 3)
	require.NoError(t, err)
	*now = now.Add(time.Minute)
	held, err := s.Hold([]string{job.Claim, "other"})
	require.NoError(t, err)
	assert.Equal(t, []string{job.Claim}, held)
	*now = now.Add(time.Minute)
	valid, err := s.Beat(job.Claim)
	require.NoError(t, err)
	assert.True(t, valid, "hold kept it")
	held, err = s.Hold([]string{job.Claim})
	require.NoError(t, err)
	assert.Empty(t, held, "a run that began beats by itself")

	*now = now.Add(beatStale + time.Second)
	_, _, err = s.Take("r", 3)
	require.NoError(t, err)
	assert.Contains(t, only(t, s).Error, "kdeps stopped")
	valid, err = s.Beat(job.Claim)
	require.NoError(t, err)
	assert.False(t, valid)
	*now = now.Add(time.Minute)
	next, _, err := s.Take("r", 3)
	require.NoError(t, err)
	require.NotNil(t, next)
	assert.Equal(t, 2, next.Tries)
	require.NoError(t, s.Release(next.Claim))
	assert.Equal(t, 1, only(t, s).Tries, "a run that did not start is no try")
}

func TestInMemory(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	end := InMemory()
	_, _, err := Open("shop").Add(Job{ID: "x", Listener: "r", At: time.Now()})
	require.NoError(t, err)
	jobs, err := Open("shop").Jobs()
	require.NoError(t, err)
	assert.Len(t, jobs, 1)
	end()
	assert.NoDirExists(t, Dir())
	jobs, err = Open("shop").Jobs()
	require.NoError(t, err)
	assert.Empty(t, jobs)
}

func TestNext(t *testing.T) {
	ams, err := time.LoadLocation("Europe/Amsterdam")
	require.NoError(t, err)
	at := func(text string) time.Time {
		out, parseErr := time.ParseInLocation("2006-01-02 15:04", text, ams)
		require.NoError(t, parseErr)
		return out
	}
	for _, c := range []struct{ repeat, first, now, want string }{
		{"daily", "2027-03-27 09:00", "2027-03-27 09:00", "2027-03-28 09:00"}, // the clock changes
		{"every day", "2020-01-01 09:00", "2027-03-28 10:00", "2027-03-29 09:00"},
		{"weekdays", "2027-01-08 09:00", "2027-01-08 09:00", "2027-01-11 09:00"},
		{"weekly", "2027-01-05 09:00", "2027-01-20 09:00", "2027-01-26 09:00"},
		{"monthly", "2027-01-31 09:00", "2027-01-31 09:00", "2027-02-28 09:00"},
		{"monthly", "2027-01-31 09:00", "2027-02-28 09:00", "2027-03-31 09:00"},
		{"yearly", "2024-02-29 09:00", "2027-03-01 09:00", "2028-02-29 09:00"},
		{"hourly", "2027-01-05 09:30", "2027-01-05 12:00", "2027-01-05 12:30"},
		{"2 hours", "2027-01-05 09:00", "2027-01-05 12:00", "2027-01-05 13:00"},
		{"every 3 days", "2027-01-05 09:00", "2027-01-05 12:00", "2027-01-08 09:00"},
	} {
		got, nextErr := Next(c.repeat, at(c.first), at(c.now))
		require.NoError(t, nextErr, c.repeat)
		assert.Equal(t, at(c.want).String(), got.String(), "%s from %s after %s", c.repeat, c.first, c.now)
	}
	begin := time.Now()
	_, err = Next("1 minute", at("2020-01-01 00:00"), at("2027-01-01 00:00"))
	require.NoError(t, err)
	assert.Less(t, time.Since(begin), 5*time.Second)
}

// Next gives the same time as a count of each step from the first one.
func TestNext_SameAsEachStep(t *testing.T) {
	first := time.Date(2027, 1, 29, 9, 0, 0, 0, time.UTC) // a Friday, and a day that February does not have
	for _, repeat := range []string{"hourly", "daily", "weekdays", "weekly", "monthly", "yearly", "90 minutes"} {
		step, weekdays, err := stepOf(repeat)
		require.NoError(t, err)
		for _, now := range []time.Time{
			first.Add(-time.Hour), first, first.Add(time.Minute), first.AddDate(0, 0, 1),
			first.AddDate(0, 1, 3), first.AddDate(1, 2, 0), first.AddDate(3, 0, 1),
		} {
			want := first
			for n := 1; !want.After(now) || weekdays && isWeekend(want); n++ {
				want = step(first, n)
			}
			got, nextErr := Next(repeat, first, now)
			require.NoError(t, nextErr)
			assert.Equal(t, want, got, "%s after %s", repeat, now)
		}
	}
}

func TestStart(t *testing.T) {
	saturday := time.Date(2027, time.January, 9, 9, 0, 0, 0, time.UTC)
	at, err := Start("weekdays", saturday)
	require.NoError(t, err)
	assert.Equal(t, time.Monday, at.Weekday())
	at, err = Start("daily", saturday)
	require.NoError(t, err)
	assert.Equal(t, saturday, at)
	_, err = Start("sometimes", saturday)
	require.ErrorContains(t, err, "write hourly, daily")
	_, err = Start("5 seconds", saturday)
	require.ErrorContains(t, err, "the shortest is one minute")
}
