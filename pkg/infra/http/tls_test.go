// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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
	"crypto/tls"
	"io"
	"log/slog"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/testcert"
)

// tlsWorkflow has a certificate in its own folder, named by a relative path.
func tlsWorkflow(t *testing.T) (*domain.Workflow, *stdhttp.Client) {
	t.Helper()
	dir := t.TempDir()
	client := testcert.Write(t, dir, time.Now().Add(24*time.Hour))
	settings := domain.WorkflowSettings{CertFile: "crt.pem", KeyFile: "./key.pem"}
	return &domain.Workflow{Dir: dir, Settings: settings}, client
}

func TestServeFront_HTTPS(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	srv := &stdhttp.Server{
		ReadHeaderTimeout: time.Second,
		Handler: stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "ok")
		}),
	}
	done := make(chan error, 1)
	wf, client := tlsWorkflow(t)
	go func() { done <- ServeFront(srv, ln, wf, slog.Default()) }()
	resp, err := client.Get("https://" + ln.Addr().String())
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, stdhttp.StatusOK, resp.StatusCode)
	require.NoError(t, srv.Close())
	require.ErrorIs(t, <-done, stdhttp.ErrServerClosed)
}

func TestServeFront_PlainHTTPAndBadCertificate(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	srv := &stdhttp.Server{ReadHeaderTimeout: time.Second, Handler: stdhttp.NotFoundHandler()}
	bad := &domain.Workflow{Settings: domain.WorkflowSettings{CertFile: "nope.pem", KeyFile: "nope.pem"}}
	require.ErrorContains(t, ServeFront(srv, ln, bad, slog.Default()), "deploy.certFile")
	require.ErrorContains(t, CheckCertificate(bad), "nope.pem")
	require.NoError(t, CheckCertificate(&domain.Workflow{}))
	good, _ := tlsWorkflow(t)
	require.NoError(t, CheckCertificate(good))

	done := make(chan error, 1)
	go func() { done <- ServeFront(srv, ln, &domain.Workflow{}, slog.Default()) }()
	resp, err := stdhttp.Get("http://" + ln.Addr().String())
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, stdhttp.StatusNotFound, resp.StatusCode)
	require.NoError(t, srv.Close())
	require.ErrorIs(t, <-done, stdhttp.ErrServerClosed)
}

func TestSetupTLS_LetsEncrypt(t *testing.T) {
	off := ""
	wf := &domain.Workflow{Settings: domain.WorkflowSettings{LetsEncrypt: &domain.LetsEncryptConfig{
		Domains: []string{"api.example.com"}, CacheDir: t.TempDir(), HTTPChallengeAddr: &off,
	}}}
	srv := &stdhttp.Server{ReadHeaderTimeout: time.Second}
	cert, cleanup, err := setupTLS(srv, wf, slog.Default())
	require.NoError(t, err)
	cleanup()
	assert.Equal(t, "letsencrypt:api.example.com", cert)
	assert.NotNil(t, srv.TLSConfig.GetCertificate)

	wf.Settings.LetsEncrypt.Domains = nil
	wf.Settings.LetsEncrypt.Domain = ""
	_, _, err = setupTLS(srv, wf, slog.Default())
	require.ErrorContains(t, err, "domain")
}

// The front ends the TLS connection. Its worker serves plain HTTP, and still
// marks the session cookie as Secure.
func TestSetupTLS_WorkerServesPlainHTTP(t *testing.T) {
	t.Setenv(FrontTokenEnv, "secret")
	wf, _ := tlsWorkflow(t)
	cert, _, err := setupTLS(&stdhttp.Server{ReadHeaderTimeout: time.Second}, wf, slog.Default())
	require.NoError(t, err)
	assert.Empty(t, cert)

	worker := httptest.NewServer(restoreFrontPeer(stdhttp.HandlerFunc(
		func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			SetSessionCookie(w, r, "id")
			_, _ = io.WriteString(w, r.Header.Get(headerFrontTLS))
		})))
	defer worker.Close()
	front := NewFrontProxy(strings.TrimPrefix(worker.URL, "http://"), "secret")
	for name, https := range map[string]bool{"https": true, "http": false} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(stdhttp.MethodGet, "http://agent.example.com/", nil)
			req.Header.Set(headerFrontTLS, "1") // a caller cannot claim HTTPS
			if https {
				req.TLS = &tls.ConnectionState{}
			}
			w := httptest.NewRecorder()
			front.ServeHTTP(w, req)
			assert.Equal(t, https, strings.Contains(w.Header().Get("Set-Cookie"), "Secure"))
			assert.Empty(t, w.Body.String())
		})
	}
}
