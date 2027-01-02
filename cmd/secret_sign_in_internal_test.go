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

package cmd

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/secrets"
	"github.com/kdeps/kdeps/v3/pkg/signin"
	"github.com/kdeps/kdeps/v3/tests/signintest"
)

type signInTest struct {
	mail      *signintest.Mail
	microsoft *signintest.Microsoft
	vault     string
}

// outlook makes an empty computer in an empty folder, with servers that stand
// in for those of Microsoft.
func outlook(t *testing.T) signInTest {
	t.Helper()
	home := t.TempDir()
	t.Chdir(t.TempDir())
	s := signInTest{mail: signintest.StartMail(t), microsoft: signintest.Start(t)}
	t.Cleanup(secrets.SetWorkFactorForTesting(2))
	for name, v := range map[string]string{
		"HOME": home, "USERPROFILE": home, secrets.EnvPassword: "pw", secrets.EnvPasswordFile: "",
		"IMAP_HOST": s.mail.IMAP, "SMTP_HOST": s.mail.SMTP, "IMAP_PORT": "", "SMTP_PORT": "",
		"EMAIL_ADDRESS": "", "EMAIL_PASSWORD": "", "SSH_CONNECTION": "", "DISPLAY": ":0",
	} {
		t.Setenv(name, v)
	}
	path, err := secrets.GlobalPath()
	require.NoError(t, err)
	s.vault = path
	return s
}

func (s signInTest) run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := newSecretCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetArgs(append([]string{"sign-in"}, args...))
	err := cmd.ExecuteContext(signin.WithLoginURL(t.Context(), s.microsoft.URL))
	return out.String(), err
}

func (s signInTest) kept(t *testing.T) (map[string]string, signin.SignIn) {
	t.Helper()
	vault, err := secrets.Read(s.vault, "pw")
	require.NoError(t, err)
	in, err := signin.Parse(vault[signin.SecretName])
	require.NoError(t, err)
	return vault, in
}

// visit is a person who signs in: the browser comes back with a code.
func visit(ctx context.Context, address string) error {
	u, err := url.Parse(address)
	if err != nil {
		return err
	}
	q := u.Query()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		q.Get("redirect_uri")+"/?code=c&state="+url.QueryEscape(q.Get("state")), nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func TestSecretSignIn_Browser(t *testing.T) {
	s := outlook(t)
	require.NoError(t, secrets.Write(s.vault, "pw", map[string]string{"email_password": "old", "other": "stays"}))
	require.NoError(t, os.WriteFile(".env", []byte("EMAIL_PASSWORD=abc\nEMAIL_ADDRESS=me@outlook.com\n"), 0o600))
	old := openBrowser
	t.Cleanup(func() { openBrowser = old })
	openBrowser = visit
	text, err := s.run(t, "", "me@outlook.com", "--client-id", "app-browser")
	require.NoError(t, err)
	assert.Contains(t, text, "/consumers/oauth2/v2.0/authorize?")
	assert.Contains(t, text, "Signed in. Saved email_address and email_sign_in in "+s.vault)
	assert.Contains(t, text, "Removed email_password from the vault")
	assert.Contains(t, text, "Remove EMAIL_PASSWORD from .env")
	assert.NotContains(t, text, "Remove EMAIL_ADDRESS")
	assert.Contains(t, text, "kdeps can read the mailbox.\nChecked: kdeps can send from it.")
	vault, kept := s.kept(t)
	assert.Equal(t, "me@outlook.com", vault["email_address"])
	assert.Equal(t, "stays", vault["other"])
	assert.NotContains(t, vault, "email_password")
	assert.Equal(t, "app-browser", kept.ClientID)
}

func TestSecretSignIn_DeviceAndAgain(t *testing.T) {
	s := outlook(t)
	t.Setenv("SSH_CONNECTION", "1")
	t.Setenv("EMAIL_ADDRESS", "other@example.com")
	s.mail.Refuse("User is authenticated but not connected.")
	out, err := s.run(t, "", "me@outlook.com", "--client-id", "app-device")
	require.NoError(t, err)
	assert.Contains(t, out, "https://login.example/device")
	assert.Contains(t, out, "ABCD1234")
	assert.Contains(t, out, "Remove EMAIL_ADDRESS from the environment")
	assert.Contains(t, out, "Let devices and apps use IMAP")
	assert.Contains(t, out, "kdeps cannot send from it yet")

	// The app is known from now on; a mailbox of a company is of another tenant.
	out, err = s.run(t, "", "info@example.com", "--device")
	require.NoError(t, err)
	assert.Contains(t, out, "Set-CASMailbox -Identity info@example.com -SmtpClientAuthenticationDisabled $false")
	_, kept := s.kept(t)
	assert.Equal(t, "app-device common", kept.ClientID+" "+kept.Tenant)
	_, err = s.run(t, "", "info@example.com", "--device", "--tenant", "example.com")
	require.NoError(t, err)
	_, err = s.run(t, "", "sales@example.com", "--device")
	require.NoError(t, err)
	_, kept = s.kept(t)
	assert.Equal(t, "example.com", kept.Tenant)
}

func TestSecretSignIn_App(t *testing.T) {
	s := outlook(t)
	_, err := s.run(t, "", "info@example.com", "--client-id", "app", "--app")
	require.ErrorContains(t, err, "--app needs --tenant")
	old := secretStdinIsTerminal
	secretStdinIsTerminal = func() bool { return false }
	t.Cleanup(func() { secretStdinIsTerminal = old })
	itself := []string{"info@example.com", "--client-id", "app-itself", "--tenant", "example.com", "--app"}
	_, err = s.run(t, "", itself...)
	require.ErrorContains(t, err, "the value is empty")
	_, err = s.run(t, "the-secret\n", itself...)
	require.NoError(t, err)
	_, kept := s.kept(t)
	assert.Equal(t, "the-secret", kept.ClientSecret)
	assert.Empty(t, kept.RefreshToken)
}

func TestSecretSignIn_Errors(t *testing.T) {
	s := outlook(t)
	_, err := s.run(t, "", "outlook")
	require.ErrorContains(t, err, `"outlook" is not an email address`)
	_, err = s.run(t, "", "me@outlook.com")
	require.ErrorContains(t, err, "kdeps secret sign-in me@outlook.com --client-id ID")
	s.microsoft.Refuse("AADSTS7000218: no secret")
	_, err = s.run(t, "", "me@outlook.com", "--client-id", "app", "--device")
	require.ErrorContains(t, err, "allow public client flows")
	assert.NoFileExists(t, s.vault, "a sign-in that failed writes nothing")
	_, err = s.run(t, "secret", "me@example.com", "--client-id", "app-refused", "--tenant", "example.com", "--app")
	require.ErrorContains(t, err, "Microsoft refused the sign-in")
	require.NoError(t, os.MkdirAll(s.vault, 0o750)) // no file
	_, err = s.run(t, "", "me@outlook.com", "--client-id", "app")
	require.Error(t, err)
}

func TestSecretSignIn_VaultAndEnv(t *testing.T) {
	s := outlook(t)
	old := openBrowser
	t.Cleanup(func() { openBrowser = old })
	openBrowser = visit
	require.NoError(t, secrets.Write(s.vault, "pw", map[string]string{"other": "stays"}))
	_, err := s.run(t, "", "me@outlook.com")
	require.ErrorContains(t, err, "--client-id ID", "a vault with no sign-in names no app")

	// The sign-in is kept, and then the unreadable .env is named.
	require.NoError(t, os.Mkdir(".env", 0o750))
	_, err = s.run(t, "", "me@outlook.com", "--client-id", "app-env")
	require.Error(t, err)
	_, kept := s.kept(t)
	assert.Equal(t, "app-env", kept.ClientID)

	// A vault that breaks during the sign-in is not written over.
	openBrowser = func(ctx context.Context, address string) error {
		if broken := os.WriteFile(s.vault, []byte("broken"), 0o600); broken != nil {
			return broken
		}
		return visit(ctx, address)
	}
	_, err = s.run(t, "", "me@outlook.com", "--client-id", "app-broken")
	require.Error(t, err)
	left, err := os.ReadFile(s.vault)
	require.NoError(t, err)
	assert.Equal(t, "broken", string(left))
}

func TestSecretSignIn_NoHome(t *testing.T) {
	s := outlook(t)
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if _, err := os.UserHomeDir(); err == nil {
		t.Skip("this platform finds a home folder without HOME")
	}
	_, err := s.run(t, "", "me@outlook.com", "--client-id", "app")
	require.Error(t, err)
}

func TestStartBrowser(t *testing.T) {
	const page = "http://localhost"
	for goos, want := range map[string][]string{
		"windows": {"rundll32", "url.dll,FileProtocolHandler", page},
		"darwin":  {"open", page},
		"linux":   {"xdg-open", page},
	} {
		assert.Equal(t, want, browserCommand(t.Context(), goos, page).Args)
	}
	if runtime.GOOS == "linux" {
		t.Setenv("PATH", t.TempDir())
		require.Error(t, startBrowser(t.Context(), page), "no such command")
	}
}

func TestHasBrowser(t *testing.T) {
	env := func(name string) func(string) string {
		return func(asked string) string {
			if asked == name {
				return "1"
			}
			return ""
		}
	}
	assert.True(t, hasBrowser("darwin", env("")))
	assert.True(t, hasBrowser("windows", env("")))
	assert.True(t, hasBrowser("linux", env("WAYLAND_DISPLAY")))
	assert.False(t, hasBrowser("linux", env("")))
	assert.False(t, hasBrowser("darwin", env("SSH_CONNECTION")))
}
