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
	"log/slog"
	stdhttp "net/http"
	"os/exec"
	"sync"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// WebServer is the HTTP web server for serving static files and proxying apps.
type WebServer struct {
	Workflow    *domain.Workflow
	logger      *slog.Logger
	Router      *Router
	Commands    map[string]*exec.Cmd
	WorkflowDir string

	appsMu sync.Mutex // guards apps and Commands
	apps   map[string]*appProcess
	proxy  *stdhttp.Transport // to the apps

	liveMu sync.RWMutex // guards Router, Workflow and served, which Reload replaces
	served *Router      // the router that holds the web routes: the API one on a shared port

	mu         sync.Mutex // guards httpServer: Start and Shutdown run in different goroutines
	httpServer *stdhttp.Server
}

// NewWebServer creates a new web server.
func NewWebServer(workflow *domain.Workflow, logger *slog.Logger) (*WebServer, error) {
	debugEnter("NewWebServer")
	return &WebServer{
		Workflow:    workflow,
		logger:      logger,
		Router:      NewRouter(),
		Commands:    make(map[string]*exec.Cmd),
		WorkflowDir: ".",
		apps:        make(map[string]*appProcess),
		proxy:       newAppTransport(),
	}, nil
}

// SetWorkflowDir sets the workflow directory for resolving relative paths.
func (s *WebServer) SetWorkflowDir(workflowPath string) {
	debugEnter("SetWorkflowDir")
	s.WorkflowDir = workflowDirFromPath(workflowPath)
}

// Start starts the web server.
func (s *WebServer) Start(ctx context.Context) error {
	debugEnter("Start")
	if !webServerConfigured(s.Workflow) {
		return errors.New("webServer configuration is required")
	}

	s.Router.Use(SecurityHeadersMiddleware(false, webPermissionsFromSettings(s.Workflow.Settings)...))
	registerTrustedProxiesMiddleware(s.Router, s.Workflow.Settings)
	s.applyWebSecurityMiddleware()

	s.SetupWebRoutes(ctx)

	addr := webServerListenAddr(s.Workflow.Settings)

	s.logger.DebugContext(ctx, "starting web server", "addr", addr)

	srv := newDefaultHTTPServer(addr, stdhttp.HandlerFunc(s.serveRouter))
	s.mu.Lock()
	s.httpServer = srv
	s.mu.Unlock()

	cert, cleanup, err := setupTLS(srv, s.Workflow, s.logger)
	if err != nil {
		return err
	}
	defer cleanup()
	if cert != "" {
		s.logBackgroundInfo(ctx, "starting web HTTPS server", "addr", addr, "cert", cert)
		return srv.ListenAndServeTLS("", "")
	}
	return srv.ListenAndServe()
}

// Shutdown gracefully shuts down the web server and stops any running commands.
func (s *WebServer) Shutdown(ctx context.Context) error {
	debugEnter("Shutdown")
	s.mu.Lock()
	srv := s.httpServer
	s.mu.Unlock()
	// The apps stop last: they answer the requests in progress.
	defer s.stopApps(context.WithoutCancel(ctx))
	return shutdownHTTPServerIfRunning(ctx, srv, s.logger, "web")
}

// serveRouter serves with the routes of the last reload.
func (s *WebServer) serveRouter(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	s.liveMu.RLock()
	router := s.Router
	s.liveMu.RUnlock()
	router.ServeHTTP(w, r)
}

// Reload serves the web routes of a changed workflow on router, or on the
// router of this server when router is nil. An app whose route is the same
// keeps running.
func (s *WebServer) Reload(ctx context.Context, workflow *domain.Workflow, router *Router) {
	debugEnter("Reload")
	s.liveMu.Lock()
	s.Workflow = workflow
	if router == nil {
		router = NewRouter()
		router.Middleware = copyRouterMiddleware(s.Router.Middleware)
		s.Router = router
	}
	s.liveMu.Unlock()
	s.stopRemovedApps(ctx, workflow)
	s.RegisterRoutesOn(ctx, router)
}

// SetupWebRoutes sets up web server routes.
func (s *WebServer) SetupWebRoutes(ctx context.Context) {
	debugEnter("SetupWebRoutes")
	s.RegisterRoutesOn(ctx, s.Router)
}

// RegisterRoutesOn registers web server routes on an external router.
func (s *WebServer) RegisterRoutesOn(ctx context.Context, router *Router) {
	debugEnter("RegisterRoutesOn")
	config := s.Workflow.Settings.WebServer
	if !webServerConfigured(s.Workflow) {
		return
	}

	s.liveMu.Lock()
	s.served = router
	s.liveMu.Unlock()

	for _, route := range config.Routes {
		handler := s.CreateWebHandler(ctx, &route)

		registerWebRouteMethods(router, wildcardRoutePath(route.Path), handler)

		s.logWebRouteConfigured(ctx, route)
	}
}

// CreateWebHandler creates a handler for a web route.
func (s *WebServer) CreateWebHandler(
	ctx context.Context,
	route *domain.WebRoute,
) stdhttp.HandlerFunc {
	debugEnter("CreateWebHandler")
	s.startApp(ctx, route)

	return func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		s.dispatchWebRoute(w, r, route)
	}
}

// HandleStaticRequest handles static file serving.
