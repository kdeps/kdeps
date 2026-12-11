// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http_integration_test

import (
	"errors"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	httppkg "github.com/kdeps/kdeps/v3/pkg/infra/http"
)

// TestDevMode_ErrorNamesItsCause: under --dev a failed request answers with
// its cause; without --dev or DEBUG it answers only "Internal server error".
func TestDevMode_ErrorNamesItsCause(t *testing.T) {
	t.Setenv("DEBUG", "")
	fail := func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		err := errors.New("sql connection 'main' is not set")
		httppkg.RespondWithError(w, r, err, httppkg.GetDebugMode(r.Context()))
	}
	for devMode, want := range map[bool]string{
		true:  `"message":"Internal server error: sql connection 'main' is not set"`,
		false: `"message":"Internal server error"`,
	} {
		w := httptest.NewRecorder()
		httppkg.DebugModeMiddleware(devMode)(fail)(w, httptest.NewRequest(stdhttp.MethodPost, "/api/query", nil))
		assert.Equal(t, stdhttp.StatusInternalServerError, w.Code)
		assert.Contains(t, w.Body.String(), want)
	}
}
