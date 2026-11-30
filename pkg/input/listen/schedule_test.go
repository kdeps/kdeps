// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package listen

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// fakeClock starts at start and moves to each wait's end at once.
func fakeClock(t *testing.T, start time.Time) {
	t.Helper()
	var mu sync.Mutex
	now := start
	oldNow, oldAfter := scheduleNow, scheduleAfter
	scheduleNow = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	scheduleAfter = func(d time.Duration) <-chan time.Time {
		mu.Lock()
		now = now.Add(d)
		at := now
		mu.Unlock()
		c := make(chan time.Time, 1)
		c <- at
		time.Sleep(time.Millisecond) // let the test see the runs
		return c
	}
	t.Cleanup(func() { scheduleNow, scheduleAfter = oldNow, oldAfter })
}

func TestSchedule_CronTicksStartRuns(t *testing.T) {
	_, rec, _, opts := setup(t)
	fakeClock(t, time.Date(2026, 11, 30, 8, 59, 0, 0, time.UTC))
	spec := domain.ListenSpec{ID: "weekly", Schedule: &domain.ListenScheduleSpec{
		Cron: "0 9 * * *", Timezone: "UTC", Event: map[string]any{"task": "scan", "time": "ignored"},
	}}
	require.NoError(t, runFor(t, []domain.ListenSpec{spec}, opts, func() bool { return rec.count() >= 2 }))
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Equal(t, "2026-11-30T09:00:00Z", rec.events[0]["time"], "the tick time wins over event.time")
	assert.Equal(t, "2026-12-01T09:00:00Z", rec.events[1]["time"])
	assert.Equal(t, "scan", rec.events[0]["task"])
}

func TestSchedule_EveryTicks(t *testing.T) {
	_, rec, _, opts := setup(t)
	fakeClock(t, time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))
	spec := domain.ListenSpec{Schedule: &domain.ListenScheduleSpec{Every: "1m"}}
	require.NoError(t, runFor(t, []domain.ListenSpec{spec}, opts, func() bool { return rec.count() >= 2 }))
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Equal(t, "2026-11-30T10:01:00Z", rec.events[0]["time"])
	assert.Equal(t, "2026-11-30T10:02:00Z", rec.events[1]["time"])
}

func TestSchedule_BadSpecFailsAtStart(t *testing.T) {
	_, _, _, opts := setup(t)
	err := Run(t.Context(), []domain.ListenSpec{{ID: "s", Schedule: &domain.ListenScheduleSpec{Cron: "nope"}}}, opts)
	require.ErrorContains(t, err, "listen s: schedule.cron")
}

func TestParseListener_Schedule(t *testing.T) {
	spec, err := parseListener([]byte("version: 1.0.0\nschedule:\n  every: 1h\n"), "hourly")
	require.NoError(t, err)
	require.NotNil(t, spec.Schedule)
	assert.Equal(t, "1h", spec.Schedule.Every)
}
