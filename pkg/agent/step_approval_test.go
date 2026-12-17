// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package agent

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// decideStep runs waitStepApproval and applies decide to the token it waits for.
func decideStep(t *testing.T, timeout time.Duration, decide func(id string)) error {
	t.Helper()
	ids := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		done <- waitStepApproval(t.Context(), "deploy", "Deploy v1?", timeout, func(id string) { ids <- id })
	}()
	id := <-ids
	tok := GlobalApprovalTokenRegistry.Get(id)
	require.NotNil(t, tok)
	assert.Equal(t, "step:deploy", tok.Scope.ToolName, "approval_list shows the step")
	assert.Equal(t, "Deploy v1?", tok.Scope.Action)
	if decide != nil {
		decide(id)
	}
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("the step did not stop waiting")
		return nil
	}
}

func TestWaitStepApproval_Granted(t *testing.T) {
	var id string
	err := decideStep(t, time.Minute, func(tokenID string) {
		id = tokenID
		require.True(t, GlobalApprovalTokenRegistry.Grant(tokenID, "user", "", "ok"))
	})
	require.NoError(t, err)
	assert.Equal(t, TokenConsumed, GlobalApprovalTokenRegistry.status(id), "a used approval is consumed")
}

func TestWaitStepApproval_Rejected(t *testing.T) {
	err := decideStep(t, time.Minute, func(id string) { GlobalApprovalTokenRegistry.Revoke(id) })
	require.ErrorIs(t, err, errStepRejected)
}

func TestWaitStepApproval_TimedOut(t *testing.T) {
	err := decideStep(t, 300*time.Millisecond, nil)
	require.ErrorIs(t, err, errStepTimedOut)
}

func TestWaitStepApproval_RunEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- waitStepApproval(ctx, "deploy", "", time.Minute, func(string) { cancel() })
	}()
	require.ErrorIs(t, <-done, context.Canceled)
	assert.Equal(
		t,
		TokenExpired,
		GlobalApprovalTokenRegistry.status("apt-unknown"),
		"an unknown token reads as expired",
	)
}

func TestDecideFromEmail(t *testing.T) {
	err := decideStep(t, time.Minute, func(id string) {
		require.NoError(t, decideFromEmail(id, true))
		require.ErrorIs(t, decideFromEmail(id, false), errNotPending, "a granted token is not answered twice")
	})
	require.NoError(t, err)
	err = decideStep(t, time.Minute, func(id string) { require.NoError(t, decideFromEmail(id, false)) })
	require.ErrorIs(t, err, errStepRejected)
	require.ErrorIs(t, decideFromEmail("no-such-token", true), errNotPending)
}
