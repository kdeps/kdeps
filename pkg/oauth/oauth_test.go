// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package oauth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tokenServer answers the token endpoint: each call gives a new token that
// expires after expiresIn seconds.
func tokenServer(t *testing.T, expiresIn int) (*httptest.Server, *atomic.Int32, *[]string) {
	t.Helper()
	var calls atomic.Int32
	var grants []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		n := calls.Add(1)
		grants = append(grants, r.Form.Get("grant_type")+":"+r.Form.Get("refresh_token"))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": fmt.Sprintf("tok-%d", n), "token_type": "Bearer", "expires_in": expiresIn,
		})
	}))
	t.Cleanup(srv.Close)
	return srv, &calls, &grants
}

func TestToken_ClientCredentialsIsCached(t *testing.T) {
	srv, calls, grants := tokenServer(t, 3600)
	g := Grant{TokenURL: srv.URL, ClientID: "id", ClientSecret: "s", Scopes: []string{"read"}}
	for range 3 {
		tok, err := Token(t.Context(), nil, g)
		require.NoError(t, err)
		assert.Equal(t, "tok-1", tok)
	}
	assert.Equal(t, int32(1), calls.Load(), "one token request for three calls")
	assert.Equal(t, []string{"client_credentials:"}, *grants)

	Forget(g)
	tok, err := Token(t.Context(), nil, g)
	require.NoError(t, err)
	assert.Equal(t, "tok-2", tok, "after Forget, a new token")
}

func TestToken_RefreshGrantGetsANewTokenWhenExpired(t *testing.T) {
	srv, calls, grants := tokenServer(t, 1) // expires within the oauth2 expiry margin
	g := Grant{TokenURL: srv.URL, ClientID: "id", RefreshToken: "r-1"}
	first, err := Token(t.Context(), nil, g)
	require.NoError(t, err)
	second, err := Token(t.Context(), nil, g)
	require.NoError(t, err)
	assert.NotEqual(t, first, second, "an expired token is refreshed")
	assert.Equal(t, int32(2), calls.Load())
	assert.Equal(t, "refresh_token:r-1", (*grants)[0])
}

func TestToken_NeedsTokenURL(t *testing.T) {
	_, err := Token(t.Context(), nil, Grant{ClientID: "id"})
	require.ErrorContains(t, err, "tokenUrl is required")
}

func TestForget_KeepsARotatedRefreshToken(t *testing.T) {
	var seen []string
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		seen = append(seen, r.Form.Get("refresh_token"))
		i := n.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": fmt.Sprintf("a-%d", i), "token_type": "Bearer", "expires_in": 3600,
			"refresh_token": fmt.Sprintf("r-%d", i+1), // the server rotates the refresh token
		})
	}))
	defer srv.Close()
	g := Grant{TokenURL: srv.URL, ClientID: "rot", RefreshToken: "r-1"}
	_, err := Token(t.Context(), nil, g)
	require.NoError(t, err)
	Forget(g)
	tok, err := Token(t.Context(), nil, g)
	require.NoError(t, err)
	assert.Equal(t, "a-2", tok)
	assert.Equal(t, []string{"r-1", "r-2"}, seen, "the second refresh uses the rotated token")
}

func TestRotated_InParams(t *testing.T) {
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization")+r.PostFormValue("client_id"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"a","refresh_token":"newer","token_type":"Bearer","expires_in":3600}`))
	}))
	defer srv.Close()
	g := Grant{TokenURL: srv.URL, ClientID: "app", RefreshToken: "old", InParams: true}
	assert.Empty(t, Rotated(g), "no token yet")
	_, err := Token(t.Context(), nil, g)
	require.NoError(t, err)
	assert.Equal(t, "newer", Rotated(g))
	assert.Equal(t, []string{"app"}, auth, "one request, with no Authorization header")
}

func TestToken_OwnClientAndRefusal(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
	}))
	defer srv.Close()
	g := Grant{TokenURL: srv.URL, ClientID: "refused", ClientSecret: "s"}
	Forget(g) // nothing is kept yet
	_, err := Token(t.Context(), srv.Client(), g)
	require.ErrorContains(t, err, "invalid_client", "the given client trusts the server")
	assert.Empty(t, Rotated(g))
}

// A service account signs the request with its key and sends no secret.
func TestToken_ServiceAccount(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	der, err := x509.MarshalPKCS8PrivateKey(private)
	require.NoError(t, err)
	srv, calls, grants := tokenServer(t, 3600)
	g := Grant{
		TokenURL: srv.URL, ClientID: "agent@example.com", PrivateKeyID: "k1", Scopes: []string{"read"},
		PrivateKey: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	}
	for range 2 {
		tok, tokenErr := Token(t.Context(), nil, g)
		require.NoError(t, tokenErr)
		assert.Equal(t, "tok-1", tok)
	}
	assert.Equal(t, int32(1), calls.Load())
	assert.Equal(t, []string{"urn:ietf:params:oauth:grant-type:jwt-bearer:"}, *grants)
}
