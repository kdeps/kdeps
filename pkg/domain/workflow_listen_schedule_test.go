// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestListenScheduleSpec_ParseCron(t *testing.T) {
	ams, err := time.LoadLocation("Europe/Amsterdam")
	require.NoError(t, err)
	s := &domain.ListenScheduleSpec{Cron: "0 9 * * 1", Timezone: "Europe/Amsterdam"}
	sched, err := s.Parse()
	require.NoError(t, err)
	// Sunday 2026-11-29 12:00 in Amsterdam: the next tick is Monday 09:00 there.
	next := sched.Next(time.Date(2026, 11, 29, 12, 0, 0, 0, ams))
	assert.Equal(t, time.Date(2026, 11, 30, 9, 0, 0, 0, ams), next.In(ams))

	daily, err := (&domain.ListenScheduleSpec{Cron: "@daily"}).Parse()
	require.NoError(t, err)
	assert.Equal(t, 0, daily.Next(time.Now()).Hour())
}

func TestListenScheduleSpec_ParseEvery(t *testing.T) {
	sched, err := (&domain.ListenScheduleSpec{Every: "15m"}).Parse()
	require.NoError(t, err)
	at := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	assert.Equal(t, at.Add(15*time.Minute), sched.Next(at))
}

func TestListenScheduleSpec_ParseErrors(t *testing.T) {
	for want, s := range map[string]*domain.ListenScheduleSpec{
		"set exactly one of schedule.cron and schedule.every": {Cron: "* * * * *", Every: "1m"},
		"schedule.every \"500ms\"":                            {Every: "500ms"},
		"schedule.every \"soon\"":                             {Every: "soon"},
		"schedule.timezone applies to schedule.cron only":     {Every: "1m", Timezone: "UTC"},
		"schedule.timezone \"Mars/Base\"":                     {Cron: "* * * * *", Timezone: "Mars/Base"},
		"schedule.cron \"0 9 * *\"":                           {Cron: "0 9 * *"},
		"set the zone with schedule.timezone":                 {Cron: "CRON_TZ=UTC 0 9 * * 1"},
	} {
		_, err := s.Parse()
		require.ErrorContains(t, err, want)
	}
	_, err := (&domain.ListenScheduleSpec{}).Parse()
	require.ErrorContains(t, err, "set exactly one")
}
