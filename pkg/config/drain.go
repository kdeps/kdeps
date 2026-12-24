// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package config

import (
	"math"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

const (
	// kdepsStopMargin is the time in seconds that kdeps has after the drain
	// time to end the runs that are left and stop.
	kdepsStopMargin = 15
	// containerStopMargin is the time in seconds that the other programs of
	// the image have to stop after kdeps.
	containerStopMargin = 10
)

// DrainDuration is how long the runs of workflow get to finish when kdeps
// stops: deploy.limits.drain, else the listen.drain default.
func DrainDuration(workflow *domain.Workflow) time.Duration {
	defaults, _ := GetDefaults()
	return workflow.Settings.DrainDuration(defaults.Listen.DrainDuration())
}

// StopSeconds is how long a process manager waits for kdeps to stop before
// it kills it.
func StopSeconds(workflow *domain.Workflow) int {
	return int(math.Ceil(DrainDuration(workflow).Seconds())) + kdepsStopMargin
}

// ContainerStopSeconds is StopSeconds for a container of a kdeps image.
func ContainerStopSeconds(workflow *domain.Workflow) int {
	return StopSeconds(workflow) + containerStopMargin
}
