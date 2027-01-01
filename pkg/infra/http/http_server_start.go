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
	"net"
	stdhttp "net/http"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/runstate"
)

// openAndServe is srv.ListenAndServe, or ListenAndServeTLS with withTLS, that
// also records the address this process holds.
func openAndServe(srv *stdhttp.Server, withTLS bool) error {
	addr, err := net.ResolveTCPAddr("tcp", srv.Addr)
	if err != nil {
		return err
	}
	ln, err := net.ListenTCP("tcp", addr)
	if err != nil {
		return err
	}
	runstate.Listening(ln.Addr().String())
	if withTLS {
		return srv.ServeTLS(ln, "", "")
	}
	return srv.Serve(ln)
}

func (s *Server) logStartingHTTPS(addr, certFile string) {
	s.logger.Info("starting HTTPS server", "addr", addr, "cert", certFile)
}

func (s *Server) logStartingHTTP(addr string) {
	s.logger.Debug("starting HTTP server", "addr", addr)
}

func (s *Server) listenAndServe(addr string) error {
	cert, cleanup, err := setupTLS(s.httpServer, s.Workflow, s.logger)
	if err != nil {
		return err
	}
	defer cleanup()
	if cert != "" {
		s.logStartingHTTPS(addr, cert)
		return openAndServe(s.httpServer, true)
	}
	s.logStartingHTTP(addr)
	return openAndServe(s.httpServer, false)
}

func (s *Server) enableHotReloadIfDev(devMode bool) {
	if !shouldEnableHotReload(devMode, s.Watcher) {
		return
	}
	if err := s.SetupHotReload(); err != nil {
		logHotReloadSetupWarning(s.logger, err)
	}
}

// setupCoreMiddleware wires the base middleware. Under --dev an error
// response carries its cause, as with DEBUG=1.
func (s *Server) setupCoreMiddleware(devMode bool) {
	var permissions []string
	if serverHasWorkflow(s) {
		permissions = webPermissionsFromSettings(s.Workflow.Settings)
	}
	s.Router.Use(SecurityHeadersMiddleware(true, permissions...))
	if serverHasWorkflow(s) {
		registerTrustedProxiesMiddleware(s.Router, s.Workflow.Settings)
	}
	s.Router.Use(RequestIDMiddleware())
	s.Router.Use(DebugModeMiddleware(devMode || s.errorDetails))
	s.Router.Use(SessionMiddleware())
	s.Router.Use(s.sessionTTLMiddleware())
}

// sessionTTLMiddleware puts the workflow's session: ttl in the request
// context, for the lifetime of the session cookie.
func (s *Server) sessionTTLMiddleware() func(stdhttp.HandlerFunc) stdhttp.HandlerFunc {
	return func(next stdhttp.HandlerFunc) stdhttp.HandlerFunc {
		return func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			if workflow := s.lockedWorkflow(); workflow != nil {
				if ttl, err := workflow.Settings.Session.TTLDuration(); err == nil {
					r = r.WithContext(withSessionTTL(r.Context(), ttl))
				}
			}
			next(w, r)
		}
	}
}

func workflowTLSCertificates(workflow *domain.Workflow) (string, string) {
	if workflow == nil {
		return "", ""
	}
	return workflow.Settings.CertFile, workflow.Settings.KeyFile
}

func newDefaultHTTPServer(addr string, handler stdhttp.Handler) *stdhttp.Server {
	return &stdhttp.Server{
		Addr:         addr,
		Handler:      restoreFrontPeer(handler),
		ReadTimeout:  DefaultHTTPReadTimeout,
		WriteTimeout: DefaultHTTPWriteTimeout,
		IdleTimeout:  DefaultHTTPIdleTimeout,
	}
}

func newUploadInfrastructure() (domain.FileStore, *UploadHandler, error) {
	fileStore, err := NewTemporaryFileStore(defaultUploadDir())
	if err != nil {
		return nil, nil, uploadInfrastructureCreateFailed(err)
	}
	return fileStore, NewUploadHandler(fileStore, int64(MaxUploadSize)), nil
}
