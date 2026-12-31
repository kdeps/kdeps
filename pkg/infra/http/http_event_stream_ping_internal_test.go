// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestEventStream_PingsWhileAStepIsSilent(t *testing.T) {
	r := httptest.NewRequestWithContext(t.Context(), stdhttp.MethodPost, "/chat", nil)
	r.Header.Set("Accept", eventStreamContentType)
	w := httptest.NewRecorder()
	events := newEventStream(w, r)
	stop := events.keepAlive(5 * time.Millisecond)
	assert.Eventually(t, func() bool {
		events.mu.Lock()
		defer events.mu.Unlock()
		return strings.Contains(w.Body.String(), "event: ping\ndata: {\"text\":\"\"}\n\n")
	}, 5*time.Second, time.Millisecond)
	stop()
	answer := newBufferedAnswer()
	answer.WriteHeader(stdhttp.StatusInternalServerError)
	answer.Header().Set(headerContentType, "application/json")
	_, _ = answer.Write([]byte(`{"success":false}`))
	events.finish(answer)
	assert.Equal(t, stdhttp.StatusOK, w.Code, "the stream began with the ping")
	assert.True(t, strings.HasSuffix(w.Body.String(), "event: error\ndata: {\"success\":false}\n\n"), w.Body.String())
}

func TestSendsFile(t *testing.T) {
	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{TargetActionID: "answer"},
		Resources: []*domain.Resource{
			nil, {ActionID: "answer", APIResponse: &domain.APIResponseConfig{File: "a.pdf"}},
		},
	}
	assert.True(t, sendsFile(workflow))
	workflow.Metadata.TargetActionID = "other"
	assert.False(t, sendsFile(workflow))
	assert.False(t, sendsFile(nil))
}
