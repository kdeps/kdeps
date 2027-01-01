// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package http

import (
	"errors"
	"log/slog"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestWebServer_HandleAppRequest_ParseURLError(t *testing.T) {
	orig := parseProxyURL
	t.Cleanup(func() { parseProxyURL = orig })
	parseProxyURL = func(string) (*url.URL, error) {
		return nil, errors.New("parse failed")
	}

	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{WebServer: &domain.WebServerConfig{}}}
	webServer, err := NewWebServer(workflow, slog.Default())
	require.NoError(t, err)

	route := &domain.WebRoute{AppPort: 8080, Path: "/"}
	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	webServer.HandleAppRequest(rec, req, route)
	assert.Equal(t, stdhttp.StatusInternalServerError, rec.Code)
}

func TestWebServer_HandleWebSocketProxy_NonSwitchingResponse(t *testing.T) {
	echoSrv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		upgrader := websocket.Upgrader{CheckOrigin: func(*stdhttp.Request) bool { return true }}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
	}))
	defer echoSrv.Close()

	wsURL := "ws://" + echoSrv.Listener.Addr().String()
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	require.NoError(t, err)

	orig := dialTargetWebSocketHook
	t.Cleanup(func() { dialTargetWebSocketHook = orig })
	dialTargetWebSocketHook = func(_ url.URL, _ stdhttp.Header) (*websocket.Conn, *stdhttp.Response, error) {
		return conn, &stdhttp.Response{StatusCode: stdhttp.StatusBadRequest, Body: stdhttp.NoBody}, nil
	}

	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{WebServer: &domain.WebServerConfig{}}}
	webServer, err := NewWebServer(workflow, slog.Default())
	require.NoError(t, err)

	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	req.Header.Set("Sec-WebSocket-Version", "13")
	rec := httptest.NewRecorder()

	targetURL, err := url.Parse(wsURL)
	require.NoError(t, err)
	webServer.HandleWebSocketProxy(rec, req, targetURL, &domain.WebRoute{Path: "/"})
	assert.Equal(t, stdhttp.StatusBadGateway, rec.Code)
}

func TestWebServer_HandleWebSocketProxy_HandshakeFailure(t *testing.T) {
	targetSrv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.WriteHeader(stdhttp.StatusBadRequest)
	}))
	defer targetSrv.Close()

	targetURL, err := url.Parse("ws://" + targetSrv.Listener.Addr().String())
	require.NoError(t, err)

	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{WebServer: &domain.WebServerConfig{}}}
	webServer, err := NewWebServer(workflow, slog.Default())
	require.NoError(t, err)

	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	req.Header.Set("Sec-WebSocket-Version", "13")
	rec := httptest.NewRecorder()

	webServer.HandleWebSocketProxy(rec, req, targetURL, &domain.WebRoute{Path: "/"})
	assert.Equal(t, stdhttp.StatusBadGateway, rec.Code)
}

func TestResolveRouteHeaderValue(t *testing.T) {
	t.Setenv("ROUTE_HDR_TOKEN", "tok-123")

	assert.Equal(t, "plain", resolveRouteHeaderValue("plain"))
	assert.Equal(t, "Bearer tok-123", resolveRouteHeaderValue("Bearer {{ env('ROUTE_HDR_TOKEN') }}"))
	assert.Equal(t, "Bearer tok-123", resolveRouteHeaderValue(`Bearer {{env("ROUTE_HDR_TOKEN")}}`))
	// Unset variables resolve to an empty string, like env() in workflows.
	assert.Equal(t, "Bearer ", resolveRouteHeaderValue("Bearer {{ env('ROUTE_HDR_UNSET_VAR') }}"))
	// Other expression forms are left untouched: header values only support env().
	assert.Equal(t, "{{ get('q') }}", resolveRouteHeaderValue("{{ get('q') }}"))
}

func TestApplyRouteHeaders_Empty(t *testing.T) {
	header := stdhttp.Header{}
	applyRouteHeaders(header, nil)
	assert.Empty(t, header)
}

func TestWebSocketOriginAllowed(t *testing.T) {
	tests := []struct {
		name    string
		origin  string
		allowed []string
		want    bool
	}{
		{"no origin", "", nil, true},
		{"same origin", "http://app.local:16395", nil, true},
		{"same origin, other case", "http://APP.local:16395", nil, true},
		{"cross origin", "http://evil.example", nil, false},
		{"cross origin, other port", "http://app.local:9999", nil, false},
		{"listed origin", "http://ui.example", []string{"http://ui.example"}, true},
		{"wildcard", "http://evil.example", []string{"*"}, true},
		{"bad origin", "://bad", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(stdhttp.MethodGet, "http://app.local:16395/ws", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			assert.Equal(t, tt.want, webSocketOriginAllowed(req, tt.allowed))
		})
	}
}

func TestWebServer_WebSocketAllowedOrigins(t *testing.T) {
	newServer := func(settings domain.WorkflowSettings) *WebServer {
		s, err := NewWebServer(&domain.Workflow{Settings: settings}, slog.Default())
		require.NoError(t, err)
		return s
	}

	assert.Nil(t, (&WebServer{}).webSocketAllowedOrigins(), "nil workflow")
	assert.Nil(t, newServer(domain.WorkflowSettings{}).webSocketAllowedOrigins(), "no apiServer")
	assert.Nil(t, newServer(domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}}).webSocketAllowedOrigins(),
		"no cors block")
	assert.Equal(t, []string{"http://ui.example"}, newServer(domain.WorkflowSettings{
		APIServer: &domain.APIServerConfig{CORS: &domain.CORS{AllowOrigins: []string{"http://ui.example"}}},
	}).webSocketAllowedOrigins())
	assert.Equal(t, []string{"*"}, newServer(domain.WorkflowSettings{
		APIServer: &domain.APIServerConfig{CORS: &domain.CORS{}},
	}).webSocketAllowedOrigins(), "cors block with no origins allows all")
}

// The router wraps each response: an app route must still get the connection.
func TestWebServer_AppWebSocketThroughTheRouter(t *testing.T) {
	app := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		if kind, text, readErr := conn.ReadMessage(); readErr == nil {
			_ = conn.WriteMessage(kind, append([]byte("echo "), text...))
		}
	}))
	defer app.Close()

	route := domain.WebRoute{Path: "/app", ServerType: "app", AppPort: app.Listener.Addr().(*net.TCPAddr).Port}
	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{
		WebServer: &domain.WebServerConfig{Routes: []domain.WebRoute{route}},
	}}
	webServer, err := NewWebServer(workflow, slog.Default())
	require.NoError(t, err)
	router := NewRouter()
	router.Use(ErrorHandlerMiddleware(false))
	webServer.RegisterRoutesOn(t.Context(), router)
	front := httptest.NewServer(router)
	defer front.Close()

	conn, resp, err := websocket.DefaultDialer.Dial("ws://"+front.Listener.Addr().String()+"/app/", nil)
	require.NoError(t, err)
	defer resp.Body.Close()
	defer conn.Close()
	require.NoError(t, conn.WriteMessage(websocket.TextMessage, []byte("hi")))
	_, text, err := conn.ReadMessage()
	require.NoError(t, err)
	assert.Equal(t, "echo hi", string(text))
}
