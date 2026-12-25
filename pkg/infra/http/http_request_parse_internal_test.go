// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Windows PowerShell puts a UTF-8 byte order mark in front of a body it pipes
// into curl.exe. The JSON still parses, and the raw body stays as received.
func TestParseRequestBody_ByteOrderMark(t *testing.T) {
	for name, sent := range map[string]string{
		"plain": `{"q":"Hello!"}`,
		"bom":   "\xef\xbb\xbf{\"q\":\"Hello!\"}\r\n",
	} {
		r := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/chat", strings.NewReader(sent))
		r.Header.Set("Content-Type", "application/json")
		body, raw := parseRequestBody(r)
		assert.Equal(t, "Hello!", body["q"], name)
		assert.Equal(t, sent, raw, name)
	}
}

// TestParseRequestBody_JSONSentAsForm: curl -d '{"q":"Hello!"}' with no
// Content-Type header sends the JSON object as a form; kdeps reads it as
// JSON. A real form body still parses as a form.
func TestParseRequestBody_JSONSentAsForm(t *testing.T) {
	for name, tc := range map[string]struct{ sent, want string }{
		"json object":      {`{"q":"Hello!"}`, "Hello!"},
		"json with spaces": {"  {\"q\": \"Hello!\"}\n", "Hello!"},
		"form":             {"q=Hello%21", "Hello!"},
	} {
		r := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/chat", strings.NewReader(tc.sent))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		body, _ := parseRequestBody(r)
		assert.Equal(t, tc.want, body["q"], name)
	}
	r := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/chat", strings.NewReader(`{"q": broken`))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	body, _ := parseRequestBody(r)
	assert.NotEqual(t, "Hello!", body["q"], "invalid JSON stays a form")
}

// A client on an older system sends its own charset and names it.
func TestParseRequestBody_CharsetOfTheHeader(t *testing.T) {
	for contentType, sent := range map[string]string{
		"application/json; charset=iso-8859-1":                  "{\"q\":\"caf\xe9\"}",
		"application/x-www-form-urlencoded; charset=iso-8859-1": "q=caf%E9",
		"application/x-www-form-urlencoded":                     "q=caf%C3%A9",
	} {
		r := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/chat", strings.NewReader(sent))
		r.Header.Set("Content-Type", contentType)
		body, raw := parseRequestBody(r)
		assert.Equal(t, "café", body["q"], contentType)
		assert.Equal(t, sent, raw, "the raw body stays as it was sent")
	}
}
