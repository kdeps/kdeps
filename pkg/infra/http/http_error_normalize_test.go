// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package http

import (
	"fmt"
	stdhttp "net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestErrorDetailString_Nil(t *testing.T) {
	assert.Empty(t, errorDetailString(nil))
}

// fakePreflightError mirrors executor.PreflightError without importing it.
type fakePreflightError struct {
	code    int
	message string
}

func (e *fakePreflightError) Error() string {
	return fmt.Sprintf("preflight error (code %d): %s", e.code, e.message)
}

func (e *fakePreflightError) PreflightStatus() (int, string) {
	return e.code, e.message
}

func TestNormalizeToAppError_PreflightUsesConfiguredCode(t *testing.T) {
	preflight := &fakePreflightError{code: 400, message: "'q' is required"}
	wrapped := fmt.Errorf("preflight check failed for llm: %w", preflight)

	appErr := normalizeToAppError(wrapped, false)

	assert.Equal(t, domain.ErrCodePreflightFailed, appErr.Code)
	assert.Equal(t, stdhttp.StatusBadRequest, appErr.StatusCode)
	assert.Equal(t, "'q' is required", appErr.Message)
}

func TestNormalizeToAppError_PreflightInvalidCodeFallsBack(t *testing.T) {
	for _, code := range []int{0, 99, 600, 9999} {
		appErr := normalizeToAppError(&fakePreflightError{code: code, message: "bad input"}, false)

		assert.Equal(t, domain.ErrCodePreflightFailed, appErr.Code)
		assert.Equal(t, domain.GetHTTPStatus(domain.ErrCodePreflightFailed), appErr.StatusCode, "code %d", code)
		assert.Equal(t, "bad input", appErr.Message)
	}
}

func TestNormalizeToAppError_AppErrorTakesPrecedence(t *testing.T) {
	appErr := normalizeToAppError(domain.NewAppError(domain.ErrCodeNotFound, "missing"), false)
	assert.Equal(t, domain.ErrCodeNotFound, appErr.Code)
}

// fakeModelError mirrors llm.ModelError without importing it.
type fakeModelError struct{ status int }

func (e *fakeModelError) Error() string { return "API returned unexpected status code: 503: busy" }

func (e *fakeModelError) ModelFailure() (int, string, string, map[string]any) {
	return e.status, "MODEL_UNAVAILABLE", "Model m failed (provider status 503): busy. Retry later.",
		map[string]any{"nextStep": "Retry later.", "providerStatus": 503}
}

func TestNormalizeToAppError_ModelFailure(t *testing.T) {
	// A resource wrapper around the model failure does not hide it.
	wrapped := domain.NewAppError(domain.ErrCodeResourceFailed, "resource failed").
		WithError(fmt.Errorf("LLM call failed: %w", &fakeModelError{status: 503}))

	appErr := normalizeToAppError(fmt.Errorf("run: %w", wrapped), false)

	assert.Equal(t, domain.AppErrorCode("MODEL_UNAVAILABLE"), appErr.Code)
	assert.Equal(t, stdhttp.StatusServiceUnavailable, appErr.StatusCode)
	assert.Equal(t, "Model m failed (provider status 503): busy. Retry later.", appErr.Message)
	assert.Equal(t, "Retry later.", appErr.Details["nextStep"])
	assert.Equal(t, 503, appErr.Details["providerStatus"])
	assert.Empty(t, appErr.Stack)
	assert.NotContains(t, appErr.Message, "Internal server error")
}

func TestNormalizeToAppError_ModelFailureBadStatusIs502(t *testing.T) {
	for _, status := range []int{0, 99, 600} {
		appErr := normalizeToAppError(&fakeModelError{status: status}, false)
		assert.Equal(t, stdhttp.StatusBadGateway, appErr.StatusCode, "status %d", status)
	}
}

func TestNormalizeToAppError_ModelFailureDebugDetails(t *testing.T) {
	appErr := normalizeToAppError(&fakeModelError{status: 503}, true)
	assert.Empty(t, appErr.Stack, "the handler's stack says nothing about the error")
	assert.Equal(t, "API returned unexpected status code: 503: busy", appErr.Details["error"])
}

// A rejected or unanswered approval is its own error, not a 500, and the
// message names the approval.
func TestNormalizeToAppError_Approval(t *testing.T) {
	rejected := fmt.Errorf("resource llm: %w", fmt.Errorf("approval answer: %w", domain.ErrApprovalRejected))
	got := normalizeToAppError(rejected, false)
	assert.Equal(t, domain.ErrCodeApprovalRejected, got.Code)
	assert.Equal(t, 403, got.StatusCode)
	assert.Equal(t, "approval answer: rejected", got.Message)

	timedOut := fmt.Errorf("approval deploy: %w", domain.ErrApprovalTimedOut)
	got = normalizeToAppError(timedOut, false)
	assert.Equal(t, domain.ErrCodeApprovalTimeout, got.Code)
	assert.Equal(t, 408, got.StatusCode)
	assert.Equal(t, "approval deploy: timed out with no answer", got.Message)

	assert.Equal(t, "rejected", approvalMessage(domain.ErrApprovalRejected))
}
