package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRespondPlainHTTPError(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	respondPlainHTTPError(w, "bad request", stdhttp.StatusBadRequest)
	assert.Equal(t, stdhttp.StatusBadRequest, w.Code)
}

func TestRespondWebServerNotFound(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	respondWebServerNotFound(w)
	assert.Equal(t, stdhttp.StatusNotFound, w.Code)
}

func TestRespondWebServerInternalError(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	respondWebServerInternalError(w)
	assert.Equal(t, stdhttp.StatusInternalServerError, w.Code)
}

func TestRespondBadGateway(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	respondBadGateway(w, "upstream error")
	assert.Equal(t, stdhttp.StatusBadGateway, w.Code)
}

func TestRespondRouterMethodNotAllowed(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(stdhttp.MethodDelete, "/api/v1/chat", nil)
	respondRouterMethodNotAllowed(w, req, []string{stdhttp.MethodPost, stdhttp.MethodGet})
	assert.Equal(t, stdhttp.StatusMethodNotAllowed, w.Code)
	assert.Equal(t, "GET, POST", w.Header().Get("Allow"))
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
	assert.Contains(t, w.Body.String(), `"code":"METHOD_NOT_ALLOWED"`)
	assert.Contains(t, w.Body.String(), "/api/v1/chat takes GET, POST, not DELETE")
}

func TestRespondRouterNotFound(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.POST("/api/v1/chat", func(stdhttp.ResponseWriter, *stdhttp.Request) {})
	r.GET("/health", func(stdhttp.ResponseWriter, *stdhttp.Request) {})
	r.POST("/_kdeps/reload", func(stdhttp.ResponseWriter, *stdhttp.Request) {})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(stdhttp.MethodPost, "/api/v1/chta", nil))
	assert.Equal(t, stdhttp.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), `"code":"NOT_FOUND"`)
	assert.Contains(t, w.Body.String(),
		"no route POST /api/v1/chta; this server's routes: POST /api/v1/chat, GET /health\"")
}

func TestWritePreflightOK(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writePreflightOK(w)
	assert.Equal(t, stdhttp.StatusOK, w.Code)
}

func TestSetJSONContentType(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	setJSONContentType(w)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}

func TestWriteJSONResponse(t *testing.T) {
	t.Parallel()
	w := httptest.NewRecorder()
	writeJSONResponse(w, stdhttp.StatusCreated, map[string]string{"key": "val"})
	assert.Equal(t, stdhttp.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "key")
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
}
