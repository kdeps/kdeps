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

// Package events provides a structured, machine-readable execution event stream
// for kdeps workflow runs. Events are typed and classified so external systems
// (dashboards, recovery loops, orchestrators) can react without parsing logs.
package events

import "time"

// EventName identifies the lifecycle point of an event.
type EventName string

const (
	// EventWorkflowStarted fires when a workflow begins executing resources.
	EventWorkflowStarted EventName = "workflow.started"
	// EventWorkflowCompleted fires when a workflow finishes successfully.
	EventWorkflowCompleted EventName = "workflow.completed"
	// EventWorkflowFailed fires when a workflow terminates with an error.
	EventWorkflowFailed EventName = "workflow.failed"

	// EventResourceStarted fires immediately before a resource executes.
	EventResourceStarted EventName = "resource.started"
	// EventResourceSkipped fires when a resource is skipped (skip condition or route mismatch).
	EventResourceSkipped EventName = "resource.skipped"
	// EventResourceProgress fires while a step runs a list of items, at most
	// once in a second. Data is a Progress.
	EventResourceProgress EventName = "resource.progress"
	// EventResourceCompleted fires after a resource executes successfully.
	EventResourceCompleted EventName = "resource.completed"
	// EventResourceFailed fires when a resource execution returns an error.
	EventResourceFailed EventName = "resource.failed"
	// EventResourceRetrying fires when a resource is about to be retried.
	EventResourceRetrying EventName = "resource.retrying"
	// EventApprovalWaiting fires when a step waits for a person. Detail is
	// the approval token id; Data holds the name and the message.
	EventApprovalWaiting EventName = "approval.waiting"
)

// FailureClass classifies why a resource or workflow failed.
// Mirrors the taxonomy from claw-code's LaneFailureClass.
type FailureClass string

const (
	// FailureClassValidation indicates an input validation failure.
	FailureClassValidation FailureClass = "validation"
	// FailureClassProvider indicates an LLM/model provider failure.
	FailureClassProvider FailureClass = "provider"
	// FailureClassToolRuntime indicates an exec, browser, or scraper failure.
	FailureClassToolRuntime FailureClass = "tool_runtime"
	// FailureClassCompile indicates a syntax or expression compile failure.
	FailureClassCompile FailureClass = "compile"
	// FailureClassTimeout indicates a timeout or deadline exceeded.
	FailureClassTimeout FailureClass = "timeout"
	// FailureClassPreflight indicates an authentication or authorization failure.
	FailureClassPreflight FailureClass = "preflight"
	// FailureClassInfra indicates a network or connectivity failure.
	FailureClassInfra FailureClass = "infra"
)

// Event is a single lifecycle event emitted during workflow execution.
// Fields are omitted from JSON when empty to keep the stream compact.
type Event struct {
	Event        EventName    `json:"event"`
	WorkflowID   string       `json:"workflowId,omitempty"`
	ActionID     string       `json:"actionId,omitempty"`
	ResourceType string       `json:"resourceType,omitempty"`
	EmittedAt    time.Time    `json:"emittedAt"`
	FailureClass FailureClass `json:"failureClass,omitempty"`
	Detail       string       `json:"detail,omitempty"`
	Data         any          `json:"data,omitempty"`
	// RequestID is the API request the run serves (its meta.requestID), so
	// the events of one request can be told apart from another's.
	RequestID string `json:"requestId,omitempty"`
	// DurationMs is how long the step took (resource.completed and
	// resource.failed).
	DurationMs int64 `json:"durationMs,omitempty"`
	// Usage is the tokens that the model calls of the step took
	// (resource.completed and resource.failed). Nil: it called no model.
	Usage *Usage `json:"usage,omitempty"`
}

// Usage is what the model calls of a step took.
type Usage struct {
	// Model is the model of the last call.
	Model        string `json:"model,omitempty"`
	Calls        int64  `json:"calls"`
	InputTokens  int64  `json:"inputTokens"`
	CachedTokens int64  `json:"cachedTokens,omitempty"`
	OutputTokens int64  `json:"outputTokens"`
	// CostUSD is 0 when no model of the step has a price.
	CostUSD float64 `json:"costUsd,omitempty"`
}

func workflowEvent(name EventName, workflowID string) Event {
	return Event{
		Event:      name,
		WorkflowID: workflowID,
		EmittedAt:  time.Now().UTC(),
	}
}

func resourceEvent(name EventName, workflowID, actionID, resourceType string) Event {
	return Event{
		Event:        name,
		WorkflowID:   workflowID,
		ActionID:     actionID,
		ResourceType: resourceType,
		EmittedAt:    time.Now().UTC(),
	}
}

func failedEvent(
	name EventName,
	workflowID, actionID, resourceType string,
	err error,
) Event {
	ev := resourceEvent(name, workflowID, actionID, resourceType)
	if actionID == "" && resourceType == "" {
		ev = workflowEvent(name, workflowID)
	}
	ev.FailureClass = ClassifyError(err)
	ev.Detail = err.Error()
	return ev
}

// WorkflowStarted returns a workflow.started event.
func WorkflowStarted(workflowID string) Event {
	return workflowEvent(EventWorkflowStarted, workflowID)
}

// WorkflowCompleted returns a workflow.completed event.
func WorkflowCompleted(workflowID string) Event {
	return workflowEvent(EventWorkflowCompleted, workflowID)
}

// WorkflowFailed returns a workflow.failed event with classified failure.
func WorkflowFailed(workflowID string, err error) Event {
	return failedEvent(EventWorkflowFailed, workflowID, "", "", err)
}

// ResourceStarted returns a resource.started event.
func ResourceStarted(workflowID, actionID, resourceType string) Event {
	return resourceEvent(EventResourceStarted, workflowID, actionID, resourceType)
}

// ResourceSkipped returns a resource.skipped event.
func ResourceSkipped(workflowID, actionID, resourceType string) Event {
	return resourceEvent(EventResourceSkipped, workflowID, actionID, resourceType)
}

// Progress is how far a step is with its list of items.
type Progress struct {
	Step  string `json:"step"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
	// Failed are the items of Done that failed and that onError handled.
	Failed int `json:"failed,omitempty"`
}

// ResourceProgress returns a resource.progress event.
func ResourceProgress(workflowID, resourceType string, p Progress) Event {
	ev := resourceEvent(EventResourceProgress, workflowID, p.Step, resourceType)
	ev.Data = p
	return ev
}

// ResourceCompleted returns a resource.completed event.
func ResourceCompleted(workflowID, actionID, resourceType string) Event {
	return resourceEvent(EventResourceCompleted, workflowID, actionID, resourceType)
}

// ResourceFailed returns a resource.failed event with classified failure.
func ResourceFailed(workflowID, actionID, resourceType string, err error) Event {
	return failedEvent(EventResourceFailed, workflowID, actionID, resourceType, err)
}

// ApprovalWaiting builds an approval.waiting event for a step that waits for
// the approval token tokenID.
func ApprovalWaiting(workflowID, actionID, tokenID, name, message string) Event {
	ev := resourceEvent(EventApprovalWaiting, workflowID, actionID, "")
	ev.Detail = tokenID
	ev.Data = map[string]string{"token": tokenID, "name": name, "message": message}
	return ev
}
