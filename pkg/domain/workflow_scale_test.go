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

func TestScaleConfig_Check(t *testing.T) {
	ok := []domain.ScaleConfig{
		{}, {Min: 1, Max: 1}, {Max: 5, Idle: "5m", Engine: "keda"}, {Engine: "knative", Idle: "0s"},
	}
	for _, s := range ok {
		assert.NoError(t, s.Check(), "%+v", s)
	}
	bad := map[string]domain.ScaleConfig{
		"deploy.scale.min":          {Min: -1},
		"deploy.scale.max: -":       {Max: -1},
		"is below deploy.scale.min": {Min: 3, Max: 2},
		"deploy.scale.engine":       {Engine: "lambda"},
		"deploy.scale.idle":         {Idle: "later"},
	}
	for want, s := range bad {
		assert.ErrorContains(t, s.Check(), want)
	}
	_, err := (&domain.ScaleConfig{Idle: "-1s"}).IdleDuration()
	assert.Error(t, err)
}

func TestScaleConfig_Helpers(t *testing.T) {
	assert.True(t, (&domain.ScaleConfig{Min: 2, Max: 2}).Fixed())
	assert.False(t, (&domain.ScaleConfig{}).Fixed())
	assert.False(t, (&domain.ScaleConfig{Min: 1, Max: 3}).Fixed())
	assert.Equal(t, "knative", (&domain.ScaleConfig{}).EngineName())
	assert.Equal(t, "keda", (&domain.ScaleConfig{Engine: "keda"}).EngineName())
	d, err := (&domain.ScaleConfig{Idle: "90s"}).IdleDuration()
	require.NoError(t, err)
	assert.Equal(t, 90*time.Second, d)
	d, err = (&domain.ScaleConfig{}).IdleDuration()
	require.NoError(t, err)
	assert.Zero(t, d)
}

func TestWorkflow_DeployScaleYAML(t *testing.T) {
	var wf domain.Workflow
	require.NoError(t, yaml.Unmarshal([]byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: a
deploy:
  scale:
    min: 1
    max: 4
    idle: 5m
    engine: keda
`), &wf))
	require.NotNil(t, wf.Settings.Scale)
	assert.Equal(t, domain.ScaleConfig{Min: 1, Max: 4, Idle: "5m", Engine: "keda"}, *wf.Settings.Scale)
}

func TestWorkflowSettings_WakePort(t *testing.T) {
	api := &domain.APIServerConfig{PortNum: 8080}
	port, err := (&domain.WorkflowSettings{APIServer: api}).WakePort()
	require.NoError(t, err)
	assert.Equal(t, 8080, port)

	port, err = (&domain.WorkflowSettings{WebServer: &domain.WebServerConfig{}}).WakePort()
	require.NoError(t, err)
	assert.Equal(t, domain.DefaultPort, port)

	bad := map[string]domain.WorkflowSettings{
		"needs apiServer or webServer":   {},
		"a listener keeps kdeps running": {APIServer: api, Input: &domain.InputConfig{Listen: []domain.ListenSpec{{}}}},
		"serves one port":                {APIServer: api, WebServer: &domain.WebServerConfig{PortNum: 9090}},
	}
	for want, s := range bad {
		_, wakeErr := s.WakePort()
		assert.ErrorContains(t, wakeErr, want)
	}
}

func TestWorkflowSettings_EffectiveScale(t *testing.T) {
	api := &domain.APIServerConfig{PortNum: 8080}
	assert.Equal(t, domain.ScaleConfig{}, (&domain.WorkflowSettings{APIServer: api}).EffectiveScale())
	assert.Equal(t, domain.ScaleConfig{Min: 1, Max: 1}, (&domain.WorkflowSettings{}).EffectiveScale())
	set := &domain.ScaleConfig{Max: 4}
	assert.Equal(t, *set, (&domain.WorkflowSettings{Scale: set}).EffectiveScale())
}

func TestWorkflowSettings_LocalWake(t *testing.T) {
	api := &domain.APIServerConfig{PortNum: 8080}
	hook := domain.ListenSpec{Webhook: &domain.ListenWebhookSpec{Path: "/h"}}
	listen := func(specs ...domain.ListenSpec) *domain.InputConfig { return &domain.InputConfig{Listen: specs} }

	require.NoError(t, (&domain.WorkflowSettings{APIServer: api}).LocalWake())
	require.ErrorContains(t, (&domain.WorkflowSettings{}).LocalWake(), "needs apiServer or webServer")
	require.NoError(t, (&domain.WorkflowSettings{Input: listen(hook)}).LocalWake(), "a webhook alone wakes it")
	require.NoError(t, (&domain.WorkflowSettings{APIServer: api, Input: listen(hook)}).LocalWake())
	asset := &domain.WorkflowSettings{Input: listen(domain.ListenSpec{Listener: "whatsapp_webhook"})}
	require.NoError(t, asset.LocalWake(), "a listener asset is checked when kdeps run starts")
	sched := domain.ListenSpec{Schedule: &domain.ListenScheduleSpec{Every: "1h"}}
	require.NoError(t, (&domain.WorkflowSettings{Input: listen(sched)}).LocalWake(), "a schedule wakes it by its timer")
	err := (&domain.WorkflowSettings{Input: listen(hook, domain.ListenSpec{File: &domain.ListenFileSpec{Path: "x"}})}).LocalWake()
	require.ErrorContains(t, err, "listen[1] cannot wake kdeps from zero")
	err = (&domain.WorkflowSettings{
		APIServer: api, WebServer: &domain.WebServerConfig{PortNum: 9090}, Input: listen(hook),
	}).LocalWake()
	require.ErrorContains(t, err, "serves one port")
}
