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
	"context"
	"errors"
	"maps"
	stdhttp "net/http"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func (s *Server) ParseRequest(
	r *stdhttp.Request,
	uploadedFiles []*domain.UploadedFile,
) *RequestContext {
	debugEnter("ParseRequest")
	query := firstValuesFromMultiMap(r.URL.Query())
	// The path names what the caller wants: ?id=2 does not change /users/1.
	params, _ := r.Context().Value(pathParamsKey{}).(map[string]string)
	maps.Copy(query, params)
	headers := firstValuesFromMultiMap(r.Header)

	body, rawBody := parseRequestBody(r)

	trustedProxies := trustedProxiesForWorkflow(s.lockedWorkflow())
	clientIP := extractClientIP(r, trustedProxies)
	// Use the ID that the response header and body show, so a 500 and its
	// log line name the same request.
	requestID := GetRequestID(r.Context())
	if requestID == "" {
		requestID = newRequestID()
	}

	values := map[string][]string(maps.Clone(r.PostForm))
	if values == nil {
		values = map[string][]string{}
	}
	maps.Copy(values, r.URL.Query())

	files := uploadedFilesToFileUploads(uploadedFiles)

	// A kdeps test case ends its run at its timeout. The run of a live client
	// does not end when the client goes away.
	steps := domain.StepLogFrom(r.Context())
	var evalCtx context.Context
	if steps != nil {
		evalCtx = r.Context()
	}

	base := requestBaseURL(r, trustedProxies)
	return &RequestContext{
		URL:       base + r.URL.RequestURI(),
		BaseURL:   base,
		Ctx:       evalCtx,
		Caller:    r.Context(),
		Method:    r.Method,
		Path:      requestPath(r),
		Headers:   headers,
		Query:     query,
		Values:    values,
		Body:      body,
		RawBody:   rawBody,
		Files:     files,
		IP:        clientIP,
		Client:    GetAPIClient(r.Context()),
		ID:        requestID,
		SessionID: "",
		Mocks:     domain.MockReplies(r.Context()),
		Steps:     steps,
		Approve:   domain.ApproverFrom(r.Context()),
	}
}

func (s *Server) processRequestUploads(
	w stdhttp.ResponseWriter,
	r *stdhttp.Request,
) ([]*domain.UploadedFile, bool) {
	if !shouldSkipBodyLimit(r) {
		return nil, true
	}

	files, err := s.uploadHandler.HandleUpload(r)
	if err != nil {
		s.respondWithRequestError(w, r, uploadRequestAppError(err))
		return nil, false
	}

	return files, true
}

func (s *Server) applySessionFromRequestContext(
	r *stdhttp.Request,
	reqCtx *RequestContext,
) *stdhttp.Request {
	if reqCtx.SessionID == "" {
		return r
	}
	if !shouldUpdateSessionContext(r, reqCtx.SessionID) {
		return r
	}
	return r.WithContext(withSessionIDContext(r.Context(), reqCtx.SessionID))
}

func (s *Server) cleanupUploadedFiles(uploadedFiles []*domain.UploadedFile) {
	for _, file := range uploadedFiles {
		if delErr := s.fileStore.Delete(file.ID); delErr != nil {
			logUploadCleanupFailure(s.logger, file.ID, delErr)
		}
	}
}

func (s *Server) respondWorkflowError(w stdhttp.ResponseWriter, r *stdhttp.Request, err error) {
	if errors.Is(err, domain.ErrCallerGone) {
		s.logger.InfoContext(r.Context(), err.Error(),
			logKeyPath, requestPath(r), logKeyRequestID, GetRequestID(r.Context()))
		return // nobody reads the answer
	}
	s.logWorkflowExecutionFailure(r, err)
	s.respondWithRequestError(w, r, err)
}
