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

package agent

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/secrets"
	"github.com/kdeps/kdeps/v3/pkg/signin"
	"github.com/kdeps/kdeps/v3/pkg/signin/signintest"
)

// outlookMailbox starts a mail server that takes a token only, and the server
// of Microsoft that gives it.
func outlookMailbox(t *testing.T) (*signintest.Mail, *signintest.Microsoft, signin.SignIn) {
	t.Helper()
	mailbox(t)
	mail, microsoft := signintest.StartMail(t), signintest.Start(t)
	t.Setenv("IMAP_HOST", mail.IMAP)
	t.Setenv("SMTP_HOST", mail.SMTP)
	t.Setenv("EMAIL_ADDRESS", "me@outlook.com")
	t.Setenv("EMAIL_PASSWORD", "")
	return mail, microsoft, signin.SignIn{
		Address: "me@outlook.com", ClientID: t.Name(), Tenant: "consumers", RefreshToken: "old",
		TokenURL: microsoft.URL + "/token",
	}
}

func TestEmailTools_SignIn(t *testing.T) {
	mail, microsoft, s := outlookMailbox(t)
	t.Setenv(secrets.EnvPassword, "pw")
	t.Cleanup(secrets.SetWorkFactorForTesting(2))
	project := t.TempDir()
	secrets.UseProject(project)
	t.Cleanup(func() { secrets.UseProject("") })
	vault := secrets.ProjectPath(project)
	s.Saved = time.Now().Add(-30 * 24 * time.Hour)
	require.NoError(t, secrets.Write(vault, "pw", map[string]string{signin.SecretName: s.Encode()}))

	require.NoError(t, DeclaredToolMissingEnv("email_read"))
	forms, _ := microsoft.Forms()
	assert.Empty(t, forms, "a look at what is set asks for no token")

	email := map[string]any{"to": "ann@x.example", "subject": "Hi", "text": "Hello"}
	out, err := api.CallTool(t.Context(), "email_read", nil)
	require.NoError(t, err)
	assert.JSONEq(t, "[]", out)
	kept, err := secrets.Read(vault, "pw")
	require.NoError(t, err)
	assert.Contains(t, kept[signin.SecretName], "refresh-1", "the vault has the newer sign-in")

	_, err = api.CallTool(t.Context(), "email_send", email)
	require.NoError(t, err)
	t.Setenv("EMAIL_USERNAME", "info@example.com")
	_, err = api.CallTool(t.Context(), "email_update", map[string]any{"id": "1", "read": true})
	require.ErrorContains(t, err, "no email with the id 1", "the sign-in was good")
	assert.Equal(t, []string{"me@outlook.com", "me@outlook.com", "info@example.com"}, mail.Users())

	t.Setenv("EMAIL_USERNAME", "")
	mail.Refuse("5.7.139 SmtpClientAuthentication is disabled for the Mailbox.")
	_, err = api.CallTool(t.Context(), "email_send", email)
	require.ErrorContains(t, err, "Set-CASMailbox -Identity me@outlook.com -SmtpClientAuthenticationDisabled $false")
	assert.NotContains(t, err.Error(), signintest.AccessToken)
	mail.Refuse("User is authenticated but not connected.")
	_, err = api.CallTool(t.Context(), "email_read", nil)
	require.ErrorContains(t, err, "the sign-in worked, and the mailbox did not open")

	t.Setenv("EMAIL_ADDRESS", "me@gmail.com")
	_, err = api.CallTool(t.Context(), "email_read", nil)
	require.ErrorContains(t, err, "the sign-in in the vault is for Microsoft, and me@gmail.com is not")
}

func TestEmailTools_SignInEnded(t *testing.T) {
	_, microsoft, s := outlookMailbox(t)
	microsoft.Refuse("AADSTS700082: expired")
	t.Setenv("EMAIL_SIGN_IN", s.Encode()) // a container gets it so
	_, err := api.CallTool(t.Context(), "email_read", nil)
	require.ErrorContains(t, err, "email_read: the sign-in of me@outlook.com has ended")
}

func TestEmailTools_MicrosoftTakesNoPassword(t *testing.T) {
	outlookMailbox(t)
	err := DeclaredToolMissingEnv("email_read")
	require.ErrorContains(t, err,
		"set EMAIL_PASSWORD or the vault secret email_password or "+
			"kdeps secret sign-in ADDRESS (Outlook, Microsoft 365)")
	t.Setenv("EMAIL_PASSWORD", "x")
	t.Setenv("IMAP_HOST", "")
	for _, address := range []string{"me@outlook.com", "me@hotmail.co.uk"} {
		t.Setenv("EMAIL_ADDRESS", address)
		_, err = api.CallTool(t.Context(), "email_read", nil)
		require.ErrorContains(t, err, "Sign in one time: kdeps secret sign-in "+address)
	}
}
