// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPeerIPFromAddr_NoPort(t *testing.T) {
	assert.Equal(t, "192.168.1.1", peerIPFromAddr("192.168.1.1"))
}

func TestPeerIPFromAddr_WithPort(t *testing.T) {
	assert.Equal(t, "192.168.1.1", peerIPFromAddr("192.168.1.1:8080"))
}

func TestPeerIPFromAddr_IPv6(t *testing.T) {
	assert.Equal(t, "2001:db8::1", peerIPFromAddr("[2001:db8::1]:443"))
}

func TestExtractClientIP_ignoresForwardedWithoutTrustedProxy(t *testing.T) {
	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.10:443"
	req.Header.Set("X-Forwarded-For", "198.51.100.5")
	req.Header.Set("X-Real-IP", "198.51.100.9")

	assert.Equal(t, "203.0.113.10", extractClientIP(req, nil))
}

func TestExtractClientIP_honorsForwardedFromTrustedProxy(t *testing.T) {
	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.5:443"
	req.Header.Set("X-Forwarded-For", "198.51.100.5, 10.0.0.5")

	got := extractClientIP(req, []string{"10.0.0.0/8"})
	assert.Equal(t, "198.51.100.5", got)
}

func TestExtractClientIP_honorsXRealIPFromTrustedProxy(t *testing.T) {
	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.RemoteAddr = "172.16.0.2:80"
	req.Header.Set("X-Real-IP", "198.51.100.7")

	got := extractClientIP(req, []string{"172.16.0.0/12"})
	assert.Equal(t, "198.51.100.7", got)
}

func TestExtractClientIP_fallsBackToPeerWhenForwardedInvalid(t *testing.T) {
	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.5:443"
	req.Header.Set("X-Forwarded-For", "not-an-ip")

	got := extractClientIP(req, []string{"10.0.0.5"})
	assert.Equal(t, "10.0.0.5", got)
}

func TestIsTrustedPeer_CIDRAndExactIP(t *testing.T) {
	assert.True(t, isTrustedPeer("10.1.2.3", []string{"10.0.0.0/8"}))
	assert.True(t, isTrustedPeer("192.168.1.1", []string{"192.168.1.1"}))
	assert.False(t, isTrustedPeer("203.0.113.1", []string{"10.0.0.0/8"}))
}

func TestPeerIPFromRequest_IPv6(t *testing.T) {
	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.RemoteAddr = "[2001:db8::1]:443"
	assert.Equal(t, "2001:db8::1", peerIPFromRequest(req))
}

func TestInvalidTrustedProxyEntries(t *testing.T) {
	invalid := invalidTrustedProxyEntries([]string{"10.0.0.0/8", "not-an-ip", "192.168.0.0/16", "10.0.0.0/99", "  "})
	assert.Equal(t, []string{"not-an-ip", "10.0.0.0/99"}, invalid)
}

func TestPeerIPFromRequest_NoPort(t *testing.T) {
	req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1"
	assert.Equal(t, "10.0.0.1", peerIPFromRequest(req))
}

func TestPeerIPFromAddr_IPv4WithPort(t *testing.T) {
	assert.Equal(t, "192.0.2.1", peerIPFromAddr("192.0.2.1:443"))
}

func TestIsTrustedPeer_edgeCases(t *testing.T) {
	assert.False(t, isTrustedPeer("10.0.0.1", nil))
	assert.False(t, isTrustedPeer("not-an-ip", []string{"10.0.0.0/8"}))
	assert.False(t, isTrustedPeer("10.0.0.1", []string{" ", "10.0.0.0/99"}))
}

func TestExtractClientIP_ForwardedChain(t *testing.T) {
	for name, tc := range map[string]struct{ forwarded, want string }{
		"caller sends a false entry": {"1.1.1.1, 198.51.100.5", "198.51.100.5"},
		"two trusted proxies":        {"1.1.1.1, 198.51.100.5, 10.0.0.9", "198.51.100.5"},
		"only trusted entries":       {"10.0.0.7, 10.0.0.9", "10.0.0.7"},
		"entry with a port":          {"198.51.100.5:4711", "198.51.100.5"},
		"IPv6 entry with a port":     {"[2001:db8::1]:4711", "2001:db8::1"},
		"text before a proxy":        {"nonsense, 10.0.0.9", "10.0.0.9"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(stdhttp.MethodGet, "/", nil)
			req.RemoteAddr = "10.0.0.5:443"
			req.Header.Set("X-Forwarded-For", tc.forwarded)
			assert.Equal(t, tc.want, extractClientIP(req, []string{"10.0.0.0/8"}))
		})
	}
}
