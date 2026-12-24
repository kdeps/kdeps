// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestDrainDuration(t *testing.T) {
	wf := &domain.Workflow{}
	assert.Equal(t, time.Minute, config.DrainDuration(wf), "the listen.drain default")
	wf.Settings.Limits = &domain.LimitsConfig{Drain: "1500ms"}
	assert.Equal(t, 1500*time.Millisecond, config.DrainDuration(wf))
	assert.Equal(t, 17, config.StopSeconds(wf))
	assert.Equal(t, 27, config.ContainerStopSeconds(wf))
	wf.Settings.Limits.Drain = "0s"
	assert.Zero(t, config.DrainDuration(wf), "0s: end the runs at once")
}
