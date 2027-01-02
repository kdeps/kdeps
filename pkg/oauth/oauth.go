// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package oauth gets OAuth 2.0 access tokens for connectors and HTTP
// connections. It caches one token per grant in the process and gets a new
// one when the token expires (RFC 6749: refresh_token, or client_credentials
// when no refresh token is set).
package oauth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
	"golang.org/x/oauth2/jwt"
)

// Grant names how to get a token.
type Grant struct {
	TokenURL     string
	ClientID     string
	ClientSecret string
	// RefreshToken selects the refresh_token grant. Empty: client_credentials.
	RefreshToken string
	// PrivateKey (PEM) selects the grant of a service account: ClientID signs
	// the request with it. PrivateKeyID names the key for the server.
	PrivateKey   string
	PrivateKeyID string
	Scopes       []string
	// InParams sends the client in the form of the request and does not try the
	// Authorization header first. Microsoft needs that for a client with no secret.
	InParams bool
}

func (g Grant) style() oauth2.AuthStyle {
	if g.InParams {
		return oauth2.AuthStyleInParams
	}
	return oauth2.AuthStyleAutoDetect
}

// entry is the cached token source of one grant, with the base context and
// the last token, so a forced refresh keeps a rotated refresh token.
type entry struct {
	base  context.Context
	grant Grant
	src   oauth2.TokenSource
	last  *oauth2.Token
}

//nolint:gochecknoglobals // one token cache per process
var (
	mu      sync.Mutex
	entries = map[string]*entry{}
)

func (g Grant) key() string {
	sum := sha256.Sum256([]byte(strings.Join(
		[]string{
			g.TokenURL,
			g.ClientID,
			g.ClientSecret,
			g.RefreshToken,
			g.PrivateKey,
			strings.Join(g.Scopes, " "),
		},
		"\x00",
	)))
	return hex.EncodeToString(sum[:])
}

// Token returns a valid access token for g. client sends the token request
// (nil: http.DefaultClient). The cache outlives ctx: a later refresh does not
// use a request context that ended.
func Token(ctx context.Context, client *http.Client, g Grant) (string, error) {
	if g.TokenURL == "" {
		return "", errors.New("oauth2: tokenUrl is required")
	}
	mu.Lock()
	e, ok := entries[g.key()]
	if !ok {
		base := context.WithoutCancel(ctx)
		if client != nil {
			base = context.WithValue(base, oauth2.HTTPClient, client)
		}
		e = &entry{base: base, grant: g, src: newSource(base, g)}
		entries[g.key()] = e
	}
	src := e.src
	mu.Unlock()
	tok, err := src.Token()
	if err != nil {
		return "", err
	}
	mu.Lock()
	e.last = tok
	mu.Unlock()
	return tok.AccessToken, nil
}

// Rotated returns the refresh token that the server gave in place of that of g,
// or "" when there is no other one.
func Rotated(g Grant) string {
	mu.Lock()
	defer mu.Unlock()
	e, ok := entries[g.key()]
	if !ok || e.last == nil || e.last.RefreshToken == g.RefreshToken {
		return ""
	}
	return e.last.RefreshToken
}

// Forget drops the cached access token of g, so the next Token gets a new
// one (after the API answered 401). A refresh token the server rotated stays.
func Forget(g Grant) {
	mu.Lock()
	defer mu.Unlock()
	e, ok := entries[g.key()]
	if !ok {
		return
	}
	next := e.grant
	if e.last != nil && e.last.RefreshToken != "" {
		next.RefreshToken = e.last.RefreshToken
	}
	e.src = newSource(e.base, next)
}

func newSource(ctx context.Context, g Grant) oauth2.TokenSource {
	if g.PrivateKey != "" {
		account := jwt.Config{
			Email: g.ClientID, PrivateKey: []byte(g.PrivateKey), PrivateKeyID: g.PrivateKeyID,
			TokenURL: g.TokenURL, Scopes: g.Scopes,
		}
		return account.TokenSource(ctx)
	}
	if g.RefreshToken == "" {
		cc := clientcredentials.Config{
			ClientID: g.ClientID, ClientSecret: g.ClientSecret, TokenURL: g.TokenURL, Scopes: g.Scopes,
			AuthStyle: g.style(),
		}
		return cc.TokenSource(ctx)
	}
	cfg := oauth2.Config{
		ClientID: g.ClientID, ClientSecret: g.ClientSecret, Scopes: g.Scopes,
		Endpoint: oauth2.Endpoint{TokenURL: g.TokenURL, AuthStyle: g.style()},
	}
	// An expired token with the refresh token: the first Token call refreshes.
	return cfg.TokenSource(ctx, &oauth2.Token{RefreshToken: g.RefreshToken})
}
