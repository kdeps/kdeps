// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package executor

import (
	"context"
	"errors"
	"fmt"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/usage"
)

// startRun applies deploy.limits to one run. It waits for a free slot when
// the workflow sets concurrency, then starts the timeout. release frees the
// slot and stops the timer.
func (e *Engine) startRun(
	parent context.Context,
	callerGone <-chan struct{},
	workflow *domain.Workflow,
) (context.Context, func(), error) {
	limits := workflow.Settings.Limits
	if limits == nil {
		return parent, func() {}, nil
	}
	timeout, err := limits.TimeoutDuration()
	if err != nil {
		return nil, nil, err
	}
	freeSlot, err := e.takeRunSlot(parent, callerGone, limits.Concurrency)
	if err != nil {
		return nil, nil, err
	}
	if timeout == 0 {
		return parent, freeSlot, nil
	}
	ctx, cancel := context.WithTimeoutCause(parent, timeout, errRunTimeout)
	return ctx, func() { cancel(); freeSlot() }, nil
}

// ledgerOf is what the agent used today and this month, for deploy.limits. The
// runs of an engine share it.
func (e *Engine) ledgerOf(agent string) *usage.Ledger {
	stored, _ := e.setupEngine().ledgers.LoadOrStore(agent, usage.NewLedger(agent))
	ledger, _ := stored.(*usage.Ledger)
	return ledger
}

// errRunTimeout is the cause of a run context that deploy.limits.timeout ended.
var errRunTimeout = errors.New("deploy.limits.timeout")

// callerGone closes when the caller of a run goes away. It is nil, so never
// closed, for a run with no caller that can go away.
func callerGone(reqCtx *RequestContext) <-chan struct{} {
	if reqCtx == nil || reqCtx.Caller == nil {
		return nil
	}
	return reqCtx.Caller.Done()
}

// takeRunSlot waits for one of the concurrency slots of this engine. A run
// whose caller went away gets no slot.
func (e *Engine) takeRunSlot(
	ctx context.Context,
	callerGone <-chan struct{},
	concurrency int,
) (func(), error) {
	if concurrency <= 0 {
		return func() {}, nil
	}
	e.runSlotsOnce.Do(func() { e.runSlots = make(chan struct{}, concurrency) })
	select {
	case e.runSlots <- struct{}{}:
		select {
		case <-callerGone:
			<-e.runSlots
			return nil, domain.ErrCallerGone
		default:
		}
		return func() { <-e.runSlots }, nil
	case <-callerGone:
		return nil, domain.ErrCallerGone
	case <-ctx.Done():
		if errors.Is(context.Cause(ctx), domain.ErrServerStopping) {
			return nil, domain.ErrServerStopping
		}
		return nil, fmt.Errorf("waiting for a run slot (deploy.limits.concurrency): %w", ctx.Err())
	}
}

// runLimitError names deploy.limits.timeout when the run stopped on it, and
// says when the run ended because kdeps stopped.
func runLimitError(ctx context.Context, workflow *domain.Workflow, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(context.Cause(ctx), domain.ErrServerStopping) {
		return fmt.Errorf("%w: %w", domain.ErrServerStopping, err)
	}
	if !errors.Is(context.Cause(ctx), errRunTimeout) {
		return err
	}
	return fmt.Errorf("run stopped after %s (deploy.limits.timeout): %w",
		workflow.Settings.Limits.Timeout, err)
}
