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

func TestStepApprovalConfig(t *testing.T) {
	require.NoError(t, (&domain.StepApprovalConfig{Name: "deploy"}).Check())
	d, err := (&domain.StepApprovalConfig{Name: "deploy", Timeout: "2h"}).TimeoutDuration()
	require.NoError(t, err)
	assert.Equal(t, 2*time.Hour, d)
	d, err = (&domain.StepApprovalConfig{Name: "deploy"}).TimeoutDuration()
	require.NoError(t, err)
	assert.Zero(t, d, "empty: the default applies")
	require.ErrorContains(t, (&domain.StepApprovalConfig{}).Check(), "approval.name is required")
	require.ErrorContains(t, (&domain.StepApprovalConfig{Name: "x", Timeout: "soon"}).Check(),
		`approval.timeout "soon"`)
}

func TestOnErrorConfig_CheckRetry(t *testing.T) {
	require.NoError(t, (&domain.OnErrorConfig{}).CheckRetry())
	require.NoError(t, (&domain.OnErrorConfig{Backoff: 2, MaxDelay: "30s", Jitter: true}).CheckRetry())
	require.ErrorContains(t, (&domain.OnErrorConfig{Backoff: 0.5}).CheckRetry(), "onError.backoff 0.5")
	require.ErrorContains(t, (&domain.OnErrorConfig{MaxDelay: "soon"}).CheckRetry(), `onError.maxDelay "soon"`)
}
