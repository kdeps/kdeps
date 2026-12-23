package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestBestMatchingPattern(t *testing.T) {
	t.Parallel()
	routes := map[string]stdhttp.HandlerFunc{"/api/:id": nil, "/api/:id/detail": nil, "/*": nil}
	best, found := bestMatchingPattern(routes, "/api/123/detail")
	assert.True(t, found)
	assert.Equal(t, "/api/:id/detail", best)
	best, _ = bestMatchingPattern(routes, "/x/y")
	assert.Equal(t, "/*", best)
	_, found = bestMatchingPattern(map[string]stdhttp.HandlerFunc{"/api": nil}, "/x")
	assert.False(t, found)
}

func TestPathRegisteredInRoutes_ExactMatch(t *testing.T) {
	t.Parallel()
	noop := func(stdhttp.ResponseWriter, *stdhttp.Request) {}
	routes := map[string]stdhttp.HandlerFunc{"/exact": noop}
	assert.True(t, pathRegisteredInRoutes(routes, "/exact"))
}

func TestPathRegisteredInRoutes_PatternMatch(t *testing.T) {
	t.Parallel()
	noop := func(stdhttp.ResponseWriter, *stdhttp.Request) {}
	routes := map[string]stdhttp.HandlerFunc{"/api/:id": noop}
	assert.True(t, pathRegisteredInRoutes(routes, "/api/456"))
	assert.False(t, pathRegisteredInRoutes(routes, "/other"))
}

func TestRouter_PathParameters(t *testing.T) {
	t.Parallel()
	server := &Server{Workflow: &domain.Workflow{}}
	var got map[string]string
	router := NewRouter()
	router.GET("/users/:id/posts/:post", func(_ stdhttp.ResponseWriter, r *stdhttp.Request) {
		got = server.ParseRequest(r, nil).Query
	})
	router.ServeHTTP(httptest.NewRecorder(),
		httptest.NewRequest(stdhttp.MethodGet, "/users/a%20b/posts/9?id=other&page=2", nil))
	assert.Equal(t, map[string]string{"id": "a b", "post": "9", "page": "2"}, got)
}
