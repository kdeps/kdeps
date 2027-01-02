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

func TestLimitsConfig_TimeoutDuration(t *testing.T) {
	d, err := (&domain.LimitsConfig{}).TimeoutDuration()
	require.NoError(t, err)
	assert.Zero(t, d)

	d, err = (&domain.LimitsConfig{Timeout: "90s"}).TimeoutDuration()
	require.NoError(t, err)
	assert.Equal(t, 90*time.Second, d)

	for _, bad := range []string{"soon", "0s", "-5s"} {
		_, err = (&domain.LimitsConfig{Timeout: bad}).TimeoutDuration()
		require.Error(t, err, bad)
		assert.Contains(t, err.Error(), "deploy.limits.timeout")
	}
}

func TestLimitsConfig_Check(t *testing.T) {
	require.NoError(t, (&domain.LimitsConfig{Timeout: "1m", Concurrency: 4}).Check())
	err := (&domain.LimitsConfig{Concurrency: -1}).Check()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "deploy.limits.concurrency")
	require.Error(t, (&domain.LimitsConfig{Timeout: "x"}).Check())
}

func TestWorkflow_DeployLimitsDecode(t *testing.T) {
	var wf domain.Workflow
	require.NoError(t, yaml.Unmarshal([]byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: w
  targetActionId: a
deploy:
  limits:
    timeout: 60s
    concurrency: 4
`), &wf))
	require.NotNil(t, wf.Settings.Limits)
	assert.Equal(t, "60s", wf.Settings.Limits.Timeout)
	assert.Equal(t, 4, wf.Settings.Limits.Concurrency)
}

func TestLimitsConfig_Drain(t *testing.T) {
	for _, bad := range []string{"soon", "-1s", "60"} {
		limits := domain.LimitsConfig{Drain: bad}
		require.ErrorContains(t, limits.Check(), "deploy.limits.drain", bad)
		settings := domain.WorkflowSettings{Limits: &limits}
		assert.Equal(t, time.Second, settings.DrainDuration(time.Second), bad)
	}
	good := domain.LimitsConfig{Drain: "2m"}
	require.NoError(t, good.Check())
	settings := domain.WorkflowSettings{Limits: &good}
	assert.Equal(t, 2*time.Minute, settings.DrainDuration(time.Second))
	settings.Limits = nil
	assert.Equal(t, time.Second, settings.DrainDuration(time.Second))
}

func TestLimitsConfig_Usage(t *testing.T) {
	var none *domain.LimitsConfig
	assert.False(t, none.NeedsHistory())
	l := &domain.LimitsConfig{Tokens: &domain.UsageLimit[int64]{Run: 5}}
	require.NoError(t, l.Check())
	assert.False(t, l.NeedsHistory())
	l.Cost = &domain.UsageLimit[float64]{ClientDay: 0.5}
	assert.True(t, l.NeedsHistory())
	l.Cost.Month = -1
	require.ErrorContains(t, l.Check(), "deploy.limits.cost: a limit is below 0")
}

func TestAlertsConfig(t *testing.T) {
	var wf domain.Workflow
	require.NoError(t, yaml.Unmarshal([]byte("deploy: {alerts: {after: 3, remind: 2d}}"), &wf))
	require.NoError(t, wf.Settings.Alerts.Check())
	assert.Equal(t, 3, wf.Settings.Alerts.After)
	d, err := wf.Settings.Alerts.RemindDuration()
	require.NoError(t, err)
	assert.Equal(t, 48*time.Hour, d)
	require.NoError(t, (*domain.AlertsConfig)(nil).Check())
	require.ErrorContains(t, (&domain.AlertsConfig{After: -1}).Check(), "deploy.alerts.after")
	for _, bad := range []string{"soon", "-1h", "0s"} {
		require.ErrorContains(t, (&domain.AlertsConfig{Remind: bad}).Check(), "deploy.alerts.remind")
	}
}
