// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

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
		"set exactly one of schedule.at, schedule.cron and schedule.every": {Cron: "* * * * *", Every: "1m"},
		"schedule.every \"500ms\"": {Every: "500ms"},
		"schedule.every \"soon\"":  {Every: "soon"},
		"schedule.timezone applies to schedule.at and schedule.cron only": {Every: "1m", Timezone: "UTC"},
		"schedule.timezone \"Mars/Base\"":                                 {Cron: "* * * * *", Timezone: "Mars/Base"},
		"schedule.cron \"0 9 * *\"":                                       {Cron: "0 9 * *"},
		"schedule.cron \"9:00\"":                                          {Cron: "9:00"},
		"such as at: \"9:00\"":                                            {Every: "1 day"},
		"schedule.at \"9\"":                                               {At: domain.StringList{"9"}},
		"schedule.at \"24:00\"":                                           {At: domain.StringList{"24:00"}},
		"schedule.at \"13pm\"":                                            {At: domain.StringList{"13pm"}},
		"schedule.at \"tomorrow":                                          {At: domain.StringList{"tomorrow 9:00"}},
		"schedule.at \"2027-02-30":                                        {At: domain.StringList{"2027-02-30 9:00"}},
		"schedule.days \"someday\"":                                       {At: domain.StringList{"9:00"}, Days: domain.StringList{"someday"}},
		"schedule.days \"32\"":                                            {At: domain.StringList{"9:00"}, Days: domain.StringList{"32"}},
		"schedule.days \"month\"":                                         {At: domain.StringList{"9:00"}, Days: domain.StringList{"month"}},
		"schedule.days needs a time":                                      {Days: domain.StringList{"monday"}},
		"goes with schedule.at only":                                      {Every: "1h", Days: domain.StringList{"monday"}},
		"not with a date":                                                 {At: domain.StringList{"2027-01-05 9:00"}, Days: domain.StringList{"monday"}},
		"\"Mars/Base\"":                                                   {At: domain.StringList{"9:00"}, Timezone: "Mars/Base"},
		"set the zone with schedule.timezone":                             {Cron: "CRON_TZ=UTC 0 9 * * 1"},
	} {
		_, err := s.Parse()
		require.ErrorContains(t, err, want)
	}
	_, err := (&domain.ListenScheduleSpec{}).Parse()
	require.ErrorContains(t, err, "set exactly one")
}

func TestListenScheduleSpec_ParseAt(t *testing.T) {
	const layout = "Mon 2006-01-02 15:04"
	ams, err := time.LoadLocation("Europe/Amsterdam")
	require.NoError(t, err)
	from := time.Date(2026, 12, 31, 12, 0, 0, 0, ams) // a Thursday
	for name, c := range map[string]struct {
		yaml string
		want []string
	}{
		"each day":  {`at: 9:00`, []string{"Fri 2027-01-01 09:00", "Sat 2027-01-02 09:00"}},
		"later now": {`at: 5pm`, []string{"Thu 2026-12-31 17:00", "Fri 2027-01-01 17:00"}},
		"two times, one of them today": {
			`at: ["8:30 am", "17:30"]`,
			[]string{"Thu 2026-12-31 17:30", "Fri 2027-01-01 08:30", "Fri 2027-01-01 17:30"},
		},
		"a day":         {`{at: "9:00", days: mondays}`, []string{"Mon 2027-01-04 09:00", "Mon 2027-01-11 09:00"}},
		"some days":     {`{at: "9:00", days: "tue, Sat-Sun"}`, []string{"Sat 2027-01-02 09:00", "Sun 2027-01-03 09:00", "Tue 2027-01-05 09:00"}},
		"weekdays":      {`{at: "9:00", days: weekdays}`, []string{"Fri 2027-01-01 09:00", "Mon 2027-01-04 09:00"}},
		"weekend":       {`{at: "9:00", days: [weekend]}`, []string{"Sat 2027-01-02 09:00", "Sun 2027-01-03 09:00", "Sat 2027-01-09 09:00"}},
		"day of month":  {`{at: "9:00", days: [1, 15]}`, []string{"Fri 2027-01-01 09:00", "Fri 2027-01-15 09:00", "Mon 2027-02-01 09:00"}},
		"31":            {`{at: "9:00", days: 31}`, []string{"Sun 2027-01-31 09:00", "Wed 2027-03-31 09:00"}},
		"last":          {`{at: "17:00", days: last}`, []string{"Thu 2026-12-31 17:00", "Sun 2027-01-31 17:00", "Sun 2027-02-28 17:00"}},
		"one time":      {`at: "2027-01-05 09:00"`, []string{"Tue 2027-01-05 09:00", ""}},
		"with a zone":   {`at: 2027-01-05T09:00:00Z`, []string{"Tue 2027-01-05 10:00", ""}},
		"already past":  {`at: "2026-01-05 09:00"`, []string{""}},
		"date and time": {`at: ["2027-01-01 08:00", "9:00"]`, []string{"Fri 2027-01-01 08:00", "Fri 2027-01-01 09:00", "Sat 2027-01-02 09:00"}},
	} {
		var spec domain.ListenScheduleSpec
		require.NoError(t, yaml.Unmarshal([]byte(c.yaml), &spec), name)
		spec.Timezone = "Europe/Amsterdam"
		sched, parseErr := spec.Parse()
		require.NoError(t, parseErr, name)
		at := from
		for _, want := range c.want {
			at = sched.Next(at)
			if want == "" {
				assert.True(t, at.IsZero(), "%s: %s", name, at)
				break
			}
			assert.Equal(t, want, at.Format(layout), name)
		}
	}
	// 02:30 does not exist on 28 March 2027: the run comes at 03:30.
	spec := domain.ListenScheduleSpec{At: domain.StringList{"2:30"}, Timezone: "Europe/Amsterdam"}
	sched, err := spec.Parse()
	require.NoError(t, err)
	assert.Equal(t, "Sun 2027-03-28 03:30", sched.Next(time.Date(2027, 3, 27, 12, 0, 0, 0, ams)).Format(layout))
}
