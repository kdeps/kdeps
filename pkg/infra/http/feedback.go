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
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	stdhttp "net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/feedback"
	"github.com/kdeps/kdeps/v3/pkg/instrument"
	"github.com/kdeps/kdeps/v3/pkg/jsonutil"
)

// Feedback on answers: with deploy.apiServer.feedback, each answer carries an
// address of its own. POST {"good": false, "comment": "..."} to it says what a
// person thinks of the answer. kdeps feedback shows what people said.

const (
	// feedbackPath is where a person rates an answer: /_kdeps/feedback/<id>.
	feedbackPath = managementPathPrefix + "/feedback/"
	// feedbackHeader carries the address of an answer. A JSON answer also has
	// it in meta.feedback.
	feedbackHeader  = "Kdeps-Feedback"
	metaFeedbackKey = "feedback"
	maxFeedbackBody = 16 << 10
)

type feedbackKey struct{}

// rateable is the request of an answer that a person can rate.
type rateable struct {
	entry *feedback.Entry
	// open is true once the answer is there.
	open bool
}

// offerFeedback prepares r so that a person can rate its answer. An eval case
// of kdeps test gets the plain answer.
func (s *Server) offerFeedback(r *stdhttp.Request, reqCtx *RequestContext) *stdhttp.Request {
	workflow := s.lockedWorkflow()
	if reqCtx.Steps != nil || workflow == nil || workflow.Settings.APIServer == nil ||
		!workflow.Settings.APIServer.Feedback {
		return r
	}
	entry := &feedback.Entry{
		ID: feedback.NewID(), Workflow: workflow.Metadata.Name, Version: workflow.Metadata.Version,
		Request: rateableRequest(reqCtx),
	}
	return r.WithContext(context.WithValue(r.Context(), feedbackKey{}, &rateable{entry: entry}))
}

// rateableRequest is what a person asked, without passwords and keys, and
// without the headers and the address of the caller.
func rateableRequest(reqCtx *RequestContext) feedback.Request {
	out := feedback.Request{
		Method: reqCtx.Method, Path: reqCtx.Path, URL: reqCtx.Path, Client: reqCtx.Client, ID: reqCtx.ID,
	}
	if address, err := url.Parse(reqCtx.URL); err == nil {
		query := address.Query()
		for name := range query {
			if instrument.Sensitive(name) {
				query.Del(name)
			}
		}
		if len(query) > 0 {
			out.URL += "?" + query.Encode()
		}
	}
	if len(reqCtx.Body) > 0 {
		out.Body, _ = jsonutil.Marshal(instrument.Redact(reqCtx.Body))
	} else {
		out.RawBody = reqCtx.RawBody
	}
	if kind := reqCtx.Headers[headerContentType]; kind != "" {
		out.Headers = map[string]string{headerContentType: kind}
	}
	for _, f := range reqCtx.Files {
		out.Files = append(out.Files, feedback.File{
			Name: f.Name, FieldName: f.FieldName, MimeType: f.MimeType, Size: f.Size,
		})
	}
	return out
}

// openFeedback keeps the answer for the person who can rate it, and puts the
// address in the headers. An apiResponse with success: false is no answer.
func (s *Server) openFeedback(w stdhttp.ResponseWriter, r *stdhttp.Request, result any) {
	offer, ok := r.Context().Value(feedbackKey{}).(*rateable)
	if !ok {
		return
	}
	data := result
	if whole, isAPI := parseAPIResultMap(result); isAPI {
		if !apiResultSuccessValue(whole) {
			return
		}
		data = apiResultData(whole)
		meta, _ := apiResultMetaRaw(whole).(map[string]any)
		if file, isFile := meta[jsonFieldFile].(*domain.ResponseFile); isFile && file != nil {
			data, offer.entry.File = nil, filepath.Base(file.Path)
		}
	}
	if data != nil {
		offer.entry.Answer, _ = jsonutil.Marshal(parseJSONStringPayload(data))
	}
	offer.entry.At = time.Now()
	s.rateable.Add(offer.entry)
	offer.open = true
	setResponseHeader(w, feedbackHeader, feedbackPath+offer.entry.ID)
}

// feedbackAddress is where a person rates the answer to r, or "".
func feedbackAddress(ctx context.Context) string {
	if offer, ok := ctx.Value(feedbackKey{}).(*rateable); ok && offer.open {
		return feedbackPath + offer.entry.ID
	}
	return ""
}

func (s *Server) setupFeedbackRoutes() {
	if apiServerConfigured(s.Workflow) {
		s.Router.POST(feedbackPath+"*", s.HandleFeedback)
	}
}

func (s *Server) feedbackStore() *feedback.Store {
	return feedback.At(filepath.Dir(cmp.Or(s.workflowPath, defaultWorkflowFile)))
}

// HandleFeedback takes what a person says about an answer:
// POST /_kdeps/feedback/<id> with {"good": true} or {"good": false,
// "comment": "..."}. The id is the right to do so: only the caller of the
// answer has it.
func (s *Server) HandleFeedback(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	debugEnter("HandleFeedback")
	workflow := s.lockedWorkflow()
	if workflow.Settings.APIServer == nil || !workflow.Settings.APIServer.Feedback {
		respondMiddlewareError(
			w,
			r,
			domain.ErrCodeNotFound,
			"this agent takes no feedback: deploy.apiServer.feedback is off",
		)
		return
	}
	var said struct {
		Good    *bool  `json:"good"`
		Comment string `json:"comment"`
	}
	body, err := io.ReadAll(stdhttp.MaxBytesReader(w, r.Body, maxFeedbackBody))
	if err != nil {
		respondMiddlewareError(w, r, domain.ErrCodeRequestTooLarge, "the feedback is too long")
		return
	}
	if json.Unmarshal(bytes.TrimPrefix(body, utf8BOM), &said) != nil || said.Good == nil {
		respondMiddlewareError(w, r, domain.ErrCodeBadRequest,
			`send JSON: {"good": true}, or {"good": false, "comment": "what was wrong"}`)
		return
	}
	entry, err := s.feedbackStore().Rate(
		&s.rateable, strings.TrimPrefix(r.URL.Path, feedbackPath), *said.Good, said.Comment)
	switch {
	case errors.Is(err, feedback.ErrUnknown):
		respondMiddlewareError(w, r, domain.ErrCodeNotFound, err.Error())
		return
	case err != nil:
		s.logger.ErrorContext(r.Context(), "feedback: cannot keep what a person said", logKeyError, err)
		respondMiddlewareError(w, r, domain.ErrCodeInternal, "kdeps cannot keep the feedback now")
		return
	}
	// The log does not show the comment: it can be personal.
	s.logger.InfoContext(r.Context(), "Feedback", "good", entry.Good, "commented", entry.Comment != "",
		logKeyPath, entry.Request.Path, logKeyRequestID, entry.Request.ID, "show", "kdeps feedback "+entry.Short())
	writeJSONResponse(w, stdhttp.StatusOK, map[string]any{"good": entry.Good, "comment": entry.Comment})
}

// HandleManagementFeedback returns what people said about the answers.
// GET /_kdeps/feedback.
func (s *Server) HandleManagementFeedback(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
	debugEnter("HandleManagementFeedback")
	list, err := s.feedbackStore().List()
	if err != nil {
		writeJSONResponse(w, stdhttp.StatusInternalServerError, managementErrorPayload(err.Error()))
		return
	}
	writeJSONResponse(w, stdhttp.StatusOK, feedback.NewReport(list))
}
