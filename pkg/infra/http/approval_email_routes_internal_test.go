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

package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/approvalmail"
)

// The approve page is served only when approval email is set, and outside
// the API auth token (the link's signature is its credential).
func TestSetupApprovalEmailRoutes(t *testing.T) {
	t.Setenv(approvalmail.EnvHost, "")
	t.Setenv(approvalmail.EnvTo, "")
	off := &Server{Router: NewRouter()}
	off.setupApprovalEmailRoutes()
	assert.Nil(t, findRouterHandler(off.Router, stdhttp.MethodGet, approvalmail.Path+"apt-1"))

	t.Setenv(approvalmail.EnvHost, "smtp.example.com")
	t.Setenv(approvalmail.EnvTo, "ops@example.com")
	on := &Server{Router: NewRouter()}
	on.setupApprovalEmailRoutes()
	for _, m := range []string{stdhttp.MethodGet, stdhttp.MethodPost} {
		h := findRouterHandler(on.Router, m, approvalmail.Path+"apt-1")
		if assert.NotNil(t, h, m) {
			rec := httptest.NewRecorder()
			h(rec, httptest.NewRequest(m, approvalmail.Path+"apt-1?sig=bad", nil))
			assert.Equal(t, stdhttp.StatusNotFound, rec.Code, "a bad signature opens nothing")
		}
	}
	assert.True(t, isPublicAPIPath(approvalmail.Path+"apt-1"))

	// Behind the API router's ResponseWriterWrapper the page stays HTML.
	rec := httptest.NewRecorder()
	h := findRouterHandler(on.Router, stdhttp.MethodGet, approvalmail.Path+"apt-1")
	link := approvalmail.Link("", "apt-1")
	h(&ResponseWriterWrapper{ResponseWriter: rec}, httptest.NewRequest(stdhttp.MethodGet, link, nil))
	assert.Equal(t, stdhttp.StatusGone, rec.Code)
	assert.Contains(t, rec.Body.String(), "<!DOCTYPE html>", "the wrapper does not HTML-escape the page")
}
