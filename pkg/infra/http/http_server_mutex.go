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

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func (s *Server) lockedWorkflow() *domain.Workflow {
	s.mu.RLock()
	workflow := s.Workflow
	s.mu.RUnlock()
	return workflow
}

func (s *Server) lockedWorkflowPath() string {
	s.mu.RLock()
	path := s.workflowPath
	s.mu.RUnlock()
	return path
}

func (s *Server) setWorkflowPathIfEmpty(path string) {
	s.mu.Lock()
	if s.workflowPath == "" {
		s.workflowPath = path
	}
	s.mu.Unlock()
}

// liveHandler serves each request with the current router. A --dev reload
// replaces s.Router, so the next request uses the new routes.
func (s *Server) liveHandler() stdhttp.Handler {
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		s.mu.RLock()
		router := s.Router
		s.mu.RUnlock()
		router.ServeHTTP(w, r)
	})
}
