// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llm

import (
	"bufio"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamLineError(t *testing.T) {
	cases := map[string]string{
		`data: {"error":{"message":"Provider returned error","code":503,"metadata":{"raw":"{\"error\":{\"message\":\"busy\"}}"}}}`: "the provider stopped the stream with error 503: Provider returned error: busy",
		`data: {"error":{"message":"rate limited","code":"rate_limit"}}`:                                                           "the provider stopped the stream with error rate_limit: rate limited",
		`data: {"error":{"message":"down"}}`:                                                                                       "the provider stopped the stream with an error: down",
		`data: {"error":{"code":429,"message":"rate limited"}}`:                                                                    "the provider stopped the stream with error 429: rate limited",
		`data: {"error":{"code":503}}`:                                                                                             "the provider stopped the stream with error 503: ",
		`data: {"error":{"message":"x","metadata":{"raw":"upstream text"}}}`:                                                       "the provider stopped the stream with an error: x: upstream text",
		`data: {"error":{"message":"same","metadata":{"raw":"same"}}}`:                                                             "the provider stopped the stream with an error: same",
		`data: {"choices":[{"delta":{"content":"\"error\""}}]}`:                                                                    "",
		`data: {"error": "not an object"}`:                                                                                         "",
		`data: {"error":null}`:                                                                                                     "",
		`data: [DONE]`:                                                                                                             "",
		`: OPENROUTER PROCESSING`:                                                                                                  "",
		``:                                                                                                                         "",
	}
	for line, want := range cases {
		err := streamLineError([]byte(line + "\n"))
		if want == "" {
			assert.NoError(t, err, line)
			continue
		}
		require.Error(t, err, line)
		assert.Equal(t, want, err.Error(), line)
	}
}

func TestStreamErrorTransport(t *testing.T) {
	stream := ": keep\n\ndata: {\"choices\":[]}\n\ndata: [DONE]\n\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sse":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, stream)
		case "/sse-error":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: {\"choices\":[]}\n\ndata: {\"error\":{\"message\":\"down\"}}\n\n")
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"error":{"message":"json body stays"}}`)
		}
	}))
	defer srv.Close()
	client := &http.Client{Transport: &streamErrorTransport{base: http.DefaultTransport}}
	get := func(path string) (string, error) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+path, nil)
		require.NoError(t, err)
		resp, err := client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		return string(data), err
	}

	body, err := get("/sse")
	require.NoError(t, err)
	assert.Equal(t, stream, body, "a stream with no error passes as sent")

	body, err = get("/sse-error")
	require.Error(t, err)
	assert.Equal(t, "the provider stopped the stream with an error: down", err.Error())
	assert.Equal(t, "data: {\"choices\":[]}\n\n", body, "the lines before the error pass")
	_, again := (&streamErrorBody{err: err}).Read(make([]byte, 1))
	assert.Equal(t, err, again, "the error stays")

	body, err = get("/json")
	require.NoError(t, err)
	assert.Equal(t, `{"error":{"message":"json body stays"}}`, body, "a JSON body is not read as a stream")

	_, err = (&streamErrorTransport{base: failingTransport{}}).RoundTrip(
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil))
	require.Error(t, err)

	small := &streamErrorBody{r: bufioReader("abc\n"), c: io.NopCloser(nil)}
	buf := make([]byte, 2)
	n, err := small.Read(buf)
	require.NoError(t, err)
	assert.Equal(t, "ab", string(buf[:n]), "a short buffer gets the line in parts")
	require.NoError(t, small.Close())
}

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("no network")
}

func bufioReader(s string) *bufio.Reader { return bufio.NewReader(strings.NewReader(s)) }

// Streams that run at the same time each keep their own result: one fails,
// the others answer.
func TestStreamErrorTransport_Parallel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		if r.URL.Query().Get("fail") == "1" {
			_, _ = io.WriteString(w, "data: {\"error\":{\"message\":\"down\"}}\n\n")
			return
		}
		_, _ = io.WriteString(w, "data: {\"choices\":[]}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	client := &http.Client{Transport: &streamErrorTransport{base: http.DefaultTransport}}
	errs := make(chan error, 8)
	for i := range 8 {
		go func() {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"?fail="+strconv.Itoa(i%2), nil)
			if err != nil {
				errs <- err
				return
			}
			resp, err := client.Do(req)
			if err != nil {
				errs <- err
				return
			}
			defer resp.Body.Close()
			_, err = io.ReadAll(resp.Body)
			errs <- err
		}()
	}
	failed := 0
	for range 8 {
		if err := <-errs; err != nil {
			assert.Contains(t, err.Error(), "down")
			failed++
		}
	}
	assert.Equal(t, 4, failed)
}
