// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package domain

import (
	"errors"
	"fmt"
	"net/http"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// Error represents a domain error (legacy, kept for backward compatibility).
type Error struct {
	Code    ErrorCode
	Message string
	Cause   error
}

// ErrorCode represents error types.
type ErrorCode int

const (
	// ErrCodeInvalidWorkflow indicates invalid workflow configuration.
	ErrCodeInvalidWorkflow ErrorCode = iota
	// ErrCodeInvalidResource indicates invalid resource configuration.
	ErrCodeInvalidResource
	// ErrCodeDependencyCycle indicates circular dependency.
	ErrCodeDependencyCycle
	// ErrCodeValidationFailed indicates validation failure.
	ErrCodeValidationFailed
	// ErrCodeExecutionFailed indicates execution failure.
	ErrCodeExecutionFailed
	// ErrCodeParseError indicates parsing error.
	ErrCodeParseError
	// ErrCodeExpressionError indicates expression evaluation error.
	ErrCodeExpressionError
)

// NewError creates a new domain error.
func NewError(code ErrorCode, message string, cause error) *Error {
	kdeps_debug.Log("enter: NewError")
	return &Error{
		Code:    code,
		Message: message,
		Cause:   cause,
	}
}

// Error implements the error interface.
func (e *Error) Error() string {
	kdeps_debug.Log("enter: Error")
	// The code stays on the struct; the text a user reads holds no number.
	switch {
	case e.Cause == nil:
		return e.Message
	case e.Message == "":
		return e.Cause.Error()
	}
	return fmt.Sprintf("%s: %v", e.Message, e.Cause)
}

// AppErrorCode represents a machine-readable error code for API responses.
type AppErrorCode string

const (
	// ErrCodeValidation indicates a validation error.
	ErrCodeValidation AppErrorCode = "VALIDATION_ERROR"
	// ErrCodeNotFound indicates a resource was not found.
	ErrCodeNotFound AppErrorCode = "NOT_FOUND"
	// ErrCodeUnauthorized indicates an authentication error.
	ErrCodeUnauthorized AppErrorCode = "UNAUTHORIZED"
	// ErrCodeForbidden indicates an authorization error.
	ErrCodeForbidden AppErrorCode = "FORBIDDEN"
	// ErrCodeBadRequest indicates a malformed request.
	ErrCodeBadRequest AppErrorCode = "BAD_REQUEST"
	// ErrCodeMethodNotAllowed means the path is a route, but not for this method.
	ErrCodeMethodNotAllowed AppErrorCode = "METHOD_NOT_ALLOWED"
	// ErrCodeConflict indicates a resource conflict.
	ErrCodeConflict AppErrorCode = "CONFLICT"
	// ErrCodeIdempotencyMismatch means an idempotency key came with another body.
	ErrCodeIdempotencyMismatch AppErrorCode = "IDEMPOTENCY_KEY_REUSED"
	// ErrCodeRateLimited indicates rate limiting was applied.
	ErrCodeRateLimited AppErrorCode = "RATE_LIMITED"
	// ErrCodeRequestTooLarge indicates the request body is too large.
	ErrCodeRequestTooLarge AppErrorCode = "REQUEST_TOO_LARGE"

	// ErrCodeInternal indicates an internal server error.
	ErrCodeInternal AppErrorCode = "INTERNAL_ERROR"
	// ErrCodeServiceUnavail indicates a service is unavailable.
	ErrCodeServiceUnavail AppErrorCode = "SERVICE_UNAVAILABLE"
	// ErrCodeTimeout indicates a timeout occurred.
	ErrCodeTimeout AppErrorCode = "TIMEOUT"
	// ErrCodeDependencyFailed indicates a dependency service failed.
	ErrCodeDependencyFailed AppErrorCode = "DEPENDENCY_FAILED"

	// ErrCodeResourceFailed indicates a resource execution failed.
	ErrCodeResourceFailed AppErrorCode = "RESOURCE_FAILED"
	// ErrCodePreflightFailed indicates a preflight check failed.
	ErrCodePreflightFailed AppErrorCode = "PREFLIGHT_FAILED"
	// ErrCodeExpressionErr indicates an expression evaluation error.
	ErrCodeExpressionErr AppErrorCode = "EXPRESSION_ERROR"
	// ErrCodeApprovalRejected means a person rejected a step with approval:.
	ErrCodeApprovalRejected AppErrorCode = "APPROVAL_REJECTED"
	// ErrCodeApprovalTimeout means nobody answered a step's approval in time.
	ErrCodeApprovalTimeout AppErrorCode = "APPROVAL_TIMEOUT"
)

// The answers to a step's approval that end the run.
var (
	// ErrApprovalRejected is a no to a step's approval.
	ErrApprovalRejected = errors.New("rejected")
	// ErrApprovalTimedOut is a step's approval that nobody answered in time.
	ErrApprovalTimedOut = errors.New("timed out with no answer")
)

// AppError represents an application error with context for API responses.
type AppError struct {
	// Machine-readable error code
	Code AppErrorCode `json:"code"`

	// Human-readable error message
	Message string `json:"message"`

	// HTTP status code
	StatusCode int `json:"-"`

	// Resource ID where error occurred
	ResourceID string `json:"resourceId,omitempty"`

	// Additional error details
	Details map[string]interface{} `json:"details,omitempty"`

	// Original error
	Err error `json:"-"`

	// Stack trace (debug mode only)
	Stack string `json:"stack,omitempty"`
}

// NewAppError creates a new application error.
func NewAppError(code AppErrorCode, message string) *AppError {
	kdeps_debug.Log("enter: NewAppError")
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: GetHTTPStatus(code),
		Details:    make(map[string]interface{}),
	}
}

// Error implements error interface.
func (e *AppError) Error() string {
	kdeps_debug.Log("enter: Error")
	if e.ResourceID != "" {
		return fmt.Sprintf("[%s] %s (resource: %s)", e.Code, e.Message, e.ResourceID)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap returns the underlying error.
func (e *AppError) Unwrap() error {
	kdeps_debug.Log("enter: Unwrap")
	return e.Err
}

// WithResource adds resource context to error.
func (e *AppError) WithResource(resourceID string) *AppError {
	kdeps_debug.Log("enter: WithResource")
	e.ResourceID = resourceID
	return e
}

// WithDetails adds additional details to error.
func (e *AppError) WithDetails(key string, value interface{}) *AppError {
	kdeps_debug.Log("enter: WithDetails")
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// WithError wraps an underlying error.
func (e *AppError) WithError(err error) *AppError {
	kdeps_debug.Log("enter: WithError")
	e.Err = err
	if e.Message == "" && err != nil {
		e.Message = err.Error()
	}
	return e
}

// WithStack adds stack trace (debug mode).
func (e *AppError) WithStack(stack string) *AppError {
	kdeps_debug.Log("enter: WithStack")
	e.Stack = stack
	return e
}

// appErrorHTTPStatus maps AppErrorCode values to HTTP status codes.
var appErrorHTTPStatus = map[AppErrorCode]int{ //nolint:gochecknoglobals // lookup table
	ErrCodeValidation:          http.StatusBadRequest,
	ErrCodeBadRequest:          http.StatusBadRequest,
	ErrCodeNotFound:            http.StatusNotFound,
	ErrCodeUnauthorized:        http.StatusUnauthorized,
	ErrCodeForbidden:           http.StatusForbidden,
	ErrCodeMethodNotAllowed:    http.StatusMethodNotAllowed,
	ErrCodeConflict:            http.StatusConflict,
	ErrCodeIdempotencyMismatch: http.StatusUnprocessableEntity,
	ErrCodeRateLimited:         http.StatusTooManyRequests,
	ErrCodeRequestTooLarge:     http.StatusRequestEntityTooLarge,
	ErrCodeTimeout:             http.StatusGatewayTimeout,
	ErrCodeServiceUnavail:      http.StatusServiceUnavailable,
	ErrCodeInternal:            http.StatusInternalServerError,
	ErrCodeDependencyFailed:    http.StatusInternalServerError,
	ErrCodeResourceFailed:      http.StatusInternalServerError,
	ErrCodePreflightFailed:     http.StatusBadRequest,
	ErrCodeExpressionErr:       http.StatusInternalServerError,
	ErrCodeApprovalRejected:    http.StatusForbidden,
	ErrCodeApprovalTimeout:     http.StatusRequestTimeout,
}

// GetHTTPStatus maps error code to HTTP status.
func GetHTTPStatus(code AppErrorCode) int {
	kdeps_debug.Log("enter: GetHTTPStatus")
	if status, ok := appErrorHTTPStatus[code]; ok {
		return status
	}
	return http.StatusInternalServerError
}

// ValidationError represents a single validation error.
type ValidationError struct {
	Field   string      `json:"field"`
	Type    string      `json:"type"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	kdeps_debug.Log("enter: Error")
	if e.Field != "" {
		return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
	}
	return fmt.Sprintf("validation error: %s", e.Message)
}

// ErrUnknownStorage says that set() names a storage that kdeps does not have.
var ErrUnknownStorage = errors.New("unknown storage")

// ErrSavedValues says that the values of set(..., 'saved') cannot be read. They
// are there, so a get() with a default does not hide it.
var ErrSavedValues = errors.New("cannot read the saved values")
