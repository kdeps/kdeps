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
	"context"
	"io"
	"log/slog"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func newTestWebServer(t *testing.T) *WebServer {
	t.Helper()
	wf := &domain.Workflow{Settings: domain.WorkflowSettings{WebServer: &domain.WebServerConfig{}}}
	s, err := NewWebServer(wf, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	s.WorkflowDir = t.TempDir()
	return s
}

func portOf(t *testing.T, address string) int {
	t.Helper()
	_, port, err := net.SplitHostPort(strings.TrimPrefix(address, "http://"))
	require.NoError(t, err)
	n, err := strconv.Atoi(port)
	require.NoError(t, err)
	return n
}

func TestAppProxy_TellsTheAppItsPublicAddress(t *testing.T) {
	var got stdhttp.Header
	var path string
	app := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		got, path = r.Header, r.URL.EscapedPath()
		w.Header().Set("Location", r.URL.Query().Get("to"))
		w.WriteHeader(stdhttp.StatusFound)
	}))
	defer app.Close()
	s := newTestWebServer(t)
	port := portOf(t, app.URL)
	route := &domain.WebRoute{Path: "/admin", ServerType: "app", AppPort: port}
	request := func(target string, trusted []string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(stdhttp.MethodGet, target, nil)
		r = r.WithContext(context.WithValue(r.Context(), TrustedProxiesKey, trusted))
		r.Host, r.RemoteAddr = "shop.example", "192.0.2.7:1234"
		r.Header.Set("X-Forwarded-For", "198.51.100.1")
		r.Header.Set("X-Forwarded-Host", "public.example")
		r.Header.Set("X-Forwarded-Proto", "https")
		r.Header.Set("X-Forwarded-Prefix", "/outer")
		w := httptest.NewRecorder()
		s.HandleAppRequest(w, r, route)
		return w
	}

	w := request("/admin/a%2Fb?to=/login%3Fnext%3D1", nil)
	assert.Equal(t, "/a%2Fb", path, "an encoded slash stays encoded")
	assert.Equal(t, "192.0.2.7", got.Get("X-Forwarded-For"), "a caller cannot name another address")
	assert.Equal(t, "shop.example", got.Get("X-Forwarded-Host"))
	assert.Equal(t, "http", got.Get("X-Forwarded-Proto"))
	assert.Equal(t, "/admin", got.Get("X-Forwarded-Prefix"))
	assert.Equal(t, "/admin/login?next=1", w.Header().Get("Location"))

	request("/admin/", []string{"192.0.2.0/24"})
	assert.Equal(t, "198.51.100.1, 192.0.2.7", got.Get("X-Forwarded-For"))
	assert.Equal(t, "public.example", got.Get("X-Forwarded-Host"))
	assert.Equal(t, "https", got.Get("X-Forwarded-Proto"))
	assert.Equal(t, "/outer/admin", got.Get("X-Forwarded-Prefix"))
}

func TestPublicLocation(t *testing.T) {
	for _, tt := range [][3]string{
		{"/login", "/app", "/app/login"},
		{"/app/login", "/app", "/app/login"},
		{"/app", "/app", "/app"},
		{"/apple", "/app", "/app/apple"},
		{"/login", "/", "/login"},
		{"login", "/app", "login"},
		{"http://127.0.0.1:8501/x?a=1#b", "/app/", "/app/x?a=1#b"},
		{"http://localhost:8501/app/x", "/app", "/app/x"},
		{"http://localhost:9999/x", "/app", "http://localhost:9999/x"},
		{"https://other.example/x", "/app", "https://other.example/x"},
		{"://bad", "/app", "://bad"},
	} {
		assert.Equal(t, tt[2], publicLocation(tt[0], tt[1], "8501"), tt[0]+" under "+tt[1])
	}
}

func TestAppRoute_AddsTheSlash(t *testing.T) {
	s := newTestWebServer(t)
	route := &domain.WebRoute{Path: "/tools/app", ServerType: "app", AppPort: 1}
	w := httptest.NewRecorder()
	s.HandleAppRequest(w, httptest.NewRequest(stdhttp.MethodGet, "/tools/app?a=1", nil), route)
	assert.Equal(t, stdhttp.StatusTemporaryRedirect, w.Code)
	assert.Equal(t, "app/?a=1", w.Header().Get("Location"))

	w = httptest.NewRecorder()
	s.HandleAppRequest(w, httptest.NewRequest(stdhttp.MethodPost, "/tools/app", nil), route)
	assert.Equal(t, stdhttp.StatusBadGateway, w.Code, "a POST goes to the app")
}

func TestAppRoute_WaitsForTheApp(t *testing.T) {
	s := newTestWebServer(t)
	free, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := free.Addr().String()
	require.NoError(t, free.Close())
	route := &domain.WebRoute{Path: "/app", ServerType: "app", AppPort: portOf(t, address)}
	s.newApp(route)

	app := &stdhttp.Server{
		Addr:              address,
		ReadHeaderTimeout: time.Second,
		Handler: stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "app is up")
		}),
	}
	defer app.Close()
	time.AfterFunc(300*time.Millisecond, func() { _ = app.ListenAndServe() })

	w := httptest.NewRecorder()
	s.HandleAppRequest(w, httptest.NewRequest(stdhttp.MethodGet, "/app/", nil), route)
	assert.Equal(t, "app is up", w.Body.String())
}

func TestAppRoute_SaysWhyTheAppDoesNotAnswer(t *testing.T) {
	s := newTestWebServer(t)
	route := &domain.WebRoute{Path: "/app", ServerType: "app", AppPort: 1, Command: "exit 3"}
	s.StartAppCommand(t.Context(), route)
	w := httptest.NewRecorder()
	s.HandleAppRequest(w, httptest.NewRequest(stdhttp.MethodGet, "/app/", nil), route)
	assert.Equal(t, stdhttp.StatusBadGateway, w.Code)
	assert.Contains(t, w.Body.String(), "its command stopped; the kdeps log says why")

	s.newApp(route)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, s.waitForApp(ctx, route), errAppWaitCancel)
}

// A shell that dies alone would leave the app that it started.
func TestStopApps_StopsWhatTheCommandStarted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	s := newTestWebServer(t)
	route := &domain.WebRoute{Path: "/app", ServerType: "app", Command: "sleep 300 & echo $! > pid; wait"}
	go s.StartAppCommand(t.Context(), route)

	var pid int
	require.Eventually(t, func() bool {
		data, err := os.ReadFile(filepath.Join(s.WorkflowDir, "pid"))
		if err != nil {
			return false
		}
		pid, err = strconv.Atoi(strings.TrimSpace(string(data)))
		return err == nil
	}, 5*time.Second, 20*time.Millisecond)
	s.Stop(t.Context())
	assert.Eventually(t, func() bool { return !processRuns(pid) }, 5*time.Second, 20*time.Millisecond)
}

func processRuns(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil || process.Signal(syscall.Signal(0)) != nil {
		return false
	}
	// A stopped process that nobody waited for is not running.
	stat, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	return err != nil || !strings.Contains(string(stat), ") Z ")
}

func TestAppWebSocket_KeepsTheSubprotocol(t *testing.T) {
	app := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		upgrader := websocket.Upgrader{Subprotocols: []string{"streamlit"}}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = conn.Close()
		}
	}))
	defer app.Close()
	s := newTestWebServer(t)
	route := &domain.WebRoute{Path: "/app", ServerType: "app", AppPort: portOf(t, app.URL)}
	front := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		s.HandleAppRequest(w, r, route)
	}))
	defer front.Close()

	address, err := url.Parse(front.URL)
	require.NoError(t, err)
	dialer := websocket.Dialer{Subprotocols: []string{"other", "streamlit"}}
	conn, resp, err := dialer.Dial("ws://"+address.Host+"/app/stream", nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	defer conn.Close()
	assert.Equal(t, "streamlit", conn.Subprotocol())
}

func TestWebServer_Reload(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sleep")
	}
	s := newTestWebServer(t)
	defer s.Stop(t.Context())
	require.NoError(t, os.WriteFile(filepath.Join(s.WorkflowDir, "index.html"), []byte("page"), 0o600))
	with := func(routes ...domain.WebRoute) *domain.Workflow {
		return &domain.Workflow{Settings: domain.WorkflowSettings{WebServer: &domain.WebServerConfig{Routes: routes}}}
	}
	page := domain.WebRoute{Path: "/", ServerType: "static", PublicPath: "."}
	app := domain.WebRoute{Path: "/app", ServerType: "app", Command: "sleep 300"}
	started := func(path string) *appProcess {
		t.Helper()
		require.Eventually(t, func() bool {
			s.appsMu.Lock()
			defer s.appsMu.Unlock()
			return s.apps[path] != nil && s.apps[path].cmd != nil
		}, 5*time.Second, 10*time.Millisecond)
		return s.app(path)
	}

	s.Reload(t.Context(), with(page, app), nil)
	first := started("/app")
	w := httptest.NewRecorder()
	s.serveRouter(w, httptest.NewRequest(stdhttp.MethodGet, "/", nil))
	assert.Equal(t, "page", w.Body.String())

	router := NewRouter()
	s.Reload(t.Context(), with(page, app), router)
	assert.Same(t, first, s.app("/app"), "the same app keeps running")
	assert.False(t, first.stopped())
	assert.NotNil(t, findRouterHandler(router, stdhttp.MethodHead, "/"))

	app.Command = "sleep 301"
	s.Reload(t.Context(), with(page, app), nil)
	second := started("/app")
	assert.NotSame(t, first, second)
	assert.True(t, first.stopped(), "the changed app replaced the old one")

	s.Reload(t.Context(), with(page), nil)
	assert.True(t, second.stopped(), "a removed route stops its app")
	assert.Nil(t, s.app("/app"))
}

func TestStaticRoute(t *testing.T) {
	s := newTestWebServer(t)
	for name, text := range map[string]string{
		"index.html": "home", ".env": "S=1", ".git/config": "x", ".well-known/a.txt": "public",
		"plain/a.txt": "a", "sub/index.html": "sub",
	} {
		file := filepath.Join(s.WorkflowDir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o750))
		require.NoError(t, os.WriteFile(file, []byte(text), 0o600))
	}
	get := func(route *domain.WebRoute, target string) (int, string) {
		w := httptest.NewRecorder()
		s.HandleStaticRequest(w, httptest.NewRequest(stdhttp.MethodGet, target, nil), route)
		return w.Code, strings.TrimSpace(w.Body.String())
	}
	for _, routePath := range []string{"/", "/docs", "/docs/"} {
		prefix := strings.TrimSuffix(routePath, "/")
		for _, tt := range []struct {
			target string
			spa    bool
			code   int
			body   string
		}{
			{"/", false, 200, "home"},
			{"/sub/", false, 200, "sub"},
			{"/.well-known/a.txt", false, 200, "public"},
			{"/.env", false, 404, ""},
			{"/.git/config", false, 404, ""},
			{"/plain/", false, 404, ""},
			{"/plain/a.txt", false, 200, "a"},
			{"/users/7", false, 404, ""},
			{"/users/7", true, 200, "home"},
			{"/sub/", true, 200, "sub"},
			{"/logo.png", true, 404, ""},
			{"/.git", true, 404, ""},
		} {
			code, body := get(&domain.WebRoute{Path: routePath, SPA: tt.spa}, prefix+tt.target)
			assert.Equal(t, tt.code, code, routePath+" "+tt.target)
			if tt.body != "" {
				assert.Equal(t, tt.body, body, routePath+" "+tt.target)
			}
		}
	}
	code, _ := get(&domain.WebRoute{Path: "/docs"}, "/docs")
	assert.Equal(t, stdhttp.StatusTemporaryRedirect, code)
}
