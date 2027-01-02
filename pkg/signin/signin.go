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
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

// Package signin signs in to a mailbox of Microsoft (Outlook.com, Microsoft
// 365) with OAuth 2.0, because Microsoft takes no password for IMAP and SMTP.
// The sign-in is one value that the vault keeps; Token makes an access token
// of it.
package signin

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/oauth2"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/oauth"
)

const (
	// SecretName is the vault secret that has the sign-in.
	SecretName = "email_sign_in"
	// Microsoft ends a refresh token 90 days after it gave it. Each use gives a
	// new one, and kdeps writes it in the vault when the old one has this age.
	renewAfter = 7 * 24 * time.Hour

	scopeIMAP = "https://outlook.office.com/IMAP.AccessAsUser.All"
	scopeSMTP = "https://outlook.office.com/SMTP.Send"
	scopeApp  = "https://outlook.office365.com/.default"

	anyAccount      = "common"
	personalAccount = "consumers"
)

// DefaultClientID is the app registration of kdeps at Microsoft. While it is
// empty, a person gives the ID of a registration of their own.
const DefaultClientID = ""

type loginURLKey struct{}

// WithLoginURL returns a context in which another server stands in for the
// sign-in server of Microsoft. Tests use it.
func WithLoginURL(ctx context.Context, address string) context.Context {
	return context.WithValue(ctx, loginURLKey{}, address)
}

// SignIn is what kdeps keeps of a sign-in.
type SignIn struct {
	Address      string `json:"address"`
	ClientID     string `json:"client_id"`
	Tenant       string `json:"tenant"`
	RefreshToken string `json:"refresh_token,omitempty"`
	// ClientSecret is set for an app that signs in as itself, with no person.
	ClientSecret string `json:"client_secret,omitempty"`
	// TokenURL is the address that gives the tokens. Empty: that of Tenant.
	TokenURL string    `json:"token_url,omitempty"`
	Saved    time.Time `json:"saved"`
}

// personalDomain matches the domains of the free mailboxes of Microsoft:
// outlook.com, hotmail.co.uk, live.nl.
var personalDomain = regexp.MustCompile(`^(outlook|hotmail|live|msn|windowslive)\.[a-z]{2,3}(\.[a-z]{2})?$`)

// Personal reports whether address is a free mailbox of Microsoft, and not one
// of a company.
func Personal(address string) bool {
	_, domain, _ := strings.Cut(address, "@")
	return personalDomain.MatchString(strings.ToLower(domain))
}

// TenantFor is the tenant of a sign-in for address when nobody names one.
func TenantFor(address string) string {
	if Personal(address) {
		return personalAccount
	}
	return anyAccount
}

// Encode is the text that the vault keeps.
func (s SignIn) Encode() string {
	b, err := json.Marshal(s)
	if err != nil {
		return "" // only for a time after the year 9999
	}
	return string(b)
}

// Parse reads what Encode wrote.
func Parse(raw string) (SignIn, error) {
	var s SignIn
	if err := json.Unmarshal([]byte(raw), &s); err != nil || s.ClientID == "" || s.RefreshToken+s.ClientSecret == "" {
		return s, errors.New(notices.Text("sign_in.broken"))
	}
	return s, nil
}

func (s SignIn) endpoint(ctx context.Context) oauth2.Endpoint {
	server, ok := ctx.Value(loginURLKey{}).(string)
	if !ok {
		server = "https://login.microsoftonline.com"
	}
	base := server + "/" + url.PathEscape(s.Tenant) + "/oauth2/v2.0/"
	e := oauth2.Endpoint{
		AuthURL: base + "authorize", DeviceAuthURL: base + "devicecode", TokenURL: base + "token",
		AuthStyle: oauth2.AuthStyleInParams,
	}
	if s.TokenURL != "" {
		e.TokenURL = s.TokenURL
	}
	return e
}

func (s SignIn) config(ctx context.Context, redirect string) *oauth2.Config {
	return &oauth2.Config{
		ClientID: s.ClientID, Endpoint: s.endpoint(ctx), RedirectURL: redirect,
		Scopes: []string{scopeIMAP, scopeSMTP, "offline_access"},
	}
}

func (s SignIn) grant(ctx context.Context) oauth.Grant {
	g := oauth.Grant{
		TokenURL: s.endpoint(ctx).TokenURL, ClientID: s.ClientID, ClientSecret: s.ClientSecret,
		RefreshToken: s.RefreshToken, InParams: true,
	}
	if s.RefreshToken == "" {
		g.Scopes = []string{scopeApp}
	}
	return g
}

// Token returns an access token for the sign-in raw (see Encode). When
// Microsoft gave a newer refresh token and the old one has some age, renew gets
// the new text to keep. An error of renew is not one of the call: the token
// that is there still works.
func Token(ctx context.Context, client *http.Client, raw string, renew func(string) error) (string, error) {
	kdeps_debug.Log("enter: signin.Token")
	s, err := Parse(raw)
	if err != nil {
		return "", err
	}
	g := s.grant(ctx)
	token, err := oauth.Token(ctx, client, g)
	if err != nil {
		return "", s.explain(err)
	}
	newer := oauth.Rotated(g)
	if renew != nil && newer != "" && time.Since(s.Saved) > renewAfter {
		s.RefreshToken, s.Saved = newer, time.Now().UTC()
		if renewErr := renew(s.Encode()); renewErr != nil {
			kdeps_debug.Log("signin: the newer sign-in is not saved: " + renewErr.Error())
		}
	}
	return token, nil
}

// hint is what a person can do about an error of Microsoft, or "".
func hint(description string) string {
	_, code, _ := strings.Cut(description, "AADSTS")
	code = code[:len(code)-len(strings.TrimLeft(code, "0123456789"))]
	switch code {
	case "7000218":
		return notices.Text("sign_in.hint.public_client")
	case "53003":
		return notices.Text("sign_in.hint.blocked")
	case "65001", "90094", "90095":
		return notices.Text("sign_in.hint.consent")
	case "50194", "700016":
		return notices.Text("sign_in.hint.tenant")
	case "7000215", "7000222":
		return notices.Text("sign_in.hint.secret")
	}
	return ""
}

// explain says what an error of the sign-in server means.
func (s SignIn) explain(err error) error {
	var said *oauth2.RetrieveError
	if !errors.As(err, &said) {
		return fmt.Errorf("sign-in at Microsoft: %w", err)
	}
	return s.refused(said.ErrorCode, said.ErrorDescription, err)
}

// refused is the error for the answer code with its description.
func (s SignIn) refused(code, description string, err error) error {
	// Microsoft adds lines with trace numbers.
	text, _, _ := strings.Cut(strings.ReplaceAll(description, "\r", "\n"), "\n")
	text, _, _ = strings.Cut(text, " Trace ID:")
	text = cmp.Or(text, code, err.Error())
	help := hint(description)
	if help == "" && code == "invalid_grant" && s.RefreshToken != "" {
		return errors.New(notices.Text("sign_in.ended", "address", s.Address, "text", text))
	}
	return errors.New(notices.Text("sign_in.refused", "text", text, "hint", help))
}
