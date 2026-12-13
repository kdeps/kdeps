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
