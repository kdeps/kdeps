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
	"path"
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// statusNote keeps the status that a handler wrote.
type statusNote struct {
	stdhttp.ResponseWriter

	status int
}

func (n *statusNote) WriteHeader(code int) {
	if n.status == 0 {
		n.status = code
	}
	n.ResponseWriter.WriteHeader(code)
}

// Unwrap gives the writer below to http.ResponseController.
func (n *statusNote) Unwrap() stdhttp.ResponseWriter { return n.ResponseWriter }

// hintNoFile tells the terminal about a request that got the 404 of the
// static files: a static route at / takes each path that no API route has, so
// a wrong API path gets the plain "404 page not found" of the file server.
// The response stays as it is, because a deployed server does not name its
// routes to a client. A missing file of a page (favicon.ico, a .map) gets no
// line.
func (s *WebServer) hintNoFile(r *stdhttp.Request, noted *statusNote) {
	if noted.status != stdhttp.StatusNotFound || !looksLikeAPICall(r.Method, requestPath(r)) {
		return
	}
	s.liveMu.RLock()
	router, workflow := s.served, s.Workflow
	s.liveMu.RUnlock()
	if router == nil {
		return
	}
	s.logger.WarnContext(r.Context(), notices.Text("http.no_file",
		"method", r.Method, "path", requestPath(r), "routes", apiRouteList(router, workflow)))
}

// apiRouteList is routerRouteList without the web routes, which take any path.
func apiRouteList(router *Router, workflow *domain.Workflow) string {
	web := map[string]bool{}
	if webServerConfigured(workflow) {
		for _, route := range workflow.Settings.WebServer.Routes {
			web[wildcardRoutePath(route.Path)] = true
		}
	}
	var routes []string
	for _, route := range strings.Split(routerRouteList(router), ", ") {
		if _, routePath, _ := strings.Cut(route, " "); !web[routePath] {
			routes = append(routes, route)
		}
	}
	return strings.Join(routes, ", ")
}

// looksLikeAPICall is true for a request that a page does not make for its
// own files: a method other than GET and HEAD, or a path with no extension.
func looksLikeAPICall(method, urlPath string) bool {
	if method != stdhttp.MethodGet && method != stdhttp.MethodHead {
		return true
	}
	return path.Ext(strings.TrimSuffix(urlPath, "/")) == ""
}

// answerWrongMethod answers 405 with the methods of the path when an API
// route has the path of the request and not its method, such as GET for a
// route that takes POST. Without it the static route at / takes the request,
// and the caller gets the plain "404 page not found" of the file server. A
// GET or HEAD for a file that is there gets the file.
func (s *WebServer) answerWrongMethod(
	w stdhttp.ResponseWriter, r *stdhttp.Request, files staticFiles, route *domain.WebRoute,
) bool {
	urlPath := requestPath(r)
	if r.Method == stdhttp.MethodGet || r.Method == stdhttp.MethodHead {
		if route.SPA || files.exists(strings.TrimPrefix(urlPath, strings.TrimSuffix(route.Path, "/"))) {
			return false
		}
	}
	s.liveMu.RLock()
	workflow := s.Workflow
	s.liveMu.RUnlock()
	allowed := apiMethods(workflow, urlPath)
	if len(allowed) == 0 || slices.Contains(allowed, r.Method) {
		return false
	}
	respondRouterMethodNotAllowed(w, r, allowed)
	return true
}

// apiMethods are the methods of the API routes of workflow that have urlPath.
func apiMethods(workflow *domain.Workflow, urlPath string) []string {
	if !apiServerConfigured(workflow) {
		return nil
	}
	var methods []string
	for _, route := range workflow.Settings.APIServer.Routes {
		if !domain.MatchRoute(route.Path, urlPath) {
			continue
		}
		for _, m := range route.Methods {
			if !slices.Contains(methods, m) {
				methods = append(methods, m)
			}
		}
	}
	return methods
}
