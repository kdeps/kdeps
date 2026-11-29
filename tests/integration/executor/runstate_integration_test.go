// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package executor_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/runstate"
)

// TestRunState_BusyForTheWholeRun runs a parsed workflow whose model call is
// held open. While it runs, the process is busy: scale to zero and the model
// guard do not stop it. When the run ends, the process is idle.
func TestRunState_BusyForTheWholeRun(t *testing.T) {
	inCall := make(chan bool, 1)
	answer := make(chan struct{})
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		inCall <- runstate.Busy()
		<-answer
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"done"},`+
			`"finish_reason":"stop"}]}`)
	}))
	defer model.Close()
	t.Setenv("KDEPS_LLM_OVERRIDE_URL", model.URL)
	wf, err := parseLimitsWorkflow(t, "    concurrency: 1")
	require.NoError(t, err)

	require.False(t, runstate.Busy())
	done := make(chan error, 1)
	go func() {
		_, runErr := newExecEngine(t).Execute(wf, &executor.RequestContext{Ctx: t.Context()})
		done <- runErr
	}()
	assert.True(t, <-inCall, "busy while the run waits for the model")
	close(answer)
	require.NoError(t, <-done)
	assert.False(t, runstate.Busy(), "idle when the run ended")
}
