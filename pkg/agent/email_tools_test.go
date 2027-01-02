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
	"bufio"
	"cmp"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/secrets"
)

// mailServer is an SMTP and an IMAP server with one mailbox.
type mailServer struct {
	mu   sync.Mutex
	sent []string // the messages that came in over SMTP
	cmds []string // the IMAP commands
	// box is the mailbox when a test does not want the two emails of mailWithFile and mailHTML.
	box map[string]string
	// saved are the messages that came in with APPEND.
	saved []string
	// folders is the answer to LIST.
	folders string
	noMove  bool
}

func (m *mailServer) log(to *[]string, line string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	*to = append(*to, line)
}

// set changes what the server answers from its next connection on.
func (m *mailServer) set(change func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	change()
}

func (m *mailServer) all(of *[]string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return strings.Join(*of, "\n")
}

// serve answers each connection with session and returns the address.
func serve(t *testing.T, session func(r *bufio.Reader, say func(string))) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, acceptErr := l.Accept()
			if acceptErr != nil {
				return
			}
			go func() {
				defer c.Close()
				session(bufio.NewReader(c), func(s string) { _, _ = io.WriteString(c, s+"\r\n") })
			}()
		}
	}()
	return l.Addr().String()
}

func (m *mailServer) smtp(r *bufio.Reader, say func(string)) {
	say("220 ready")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		switch verb, rest, _ := strings.Cut(strings.TrimSpace(line), " "); strings.ToUpper(verb) {
		case "EHLO":
			say("250-mail\r\n250 AUTH PLAIN")
		case "AUTH":
			_, code, _ := strings.Cut(rest, " ")
			if plain, _ := base64.StdEncoding.DecodeString(code); strings.HasSuffix(string(plain), "\x00good") {
				say("235 ok")
			} else {
				say("535 not accepted")
			}
		case "RCPT":
			if strings.Contains(rest, "gone@") {
				say("550 no such user")
			} else {
				say("250 ok")
			}
		case "DATA":
			say("354 go")
			m.log(&m.sent, message(r))
			say("250 ok")
		case "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

// message reads one message, up to the line with a dot.
func message(r *bufio.Reader) string {
	var b strings.Builder
	for {
		line, err := r.ReadString('\n')
		if err != nil || line == ".\r\n" {
			return b.String()
		}
		b.WriteString(line)
	}
}

const (
	mailHTML = "From: Ann Lee <ann@shop.example>\r\nTo: me@test.example\r\nSubject: =?utf-8?q?Gr=C3=B6=C3=9Fe?=\r\n" +
		"Date: Wed, 02 Dec 2026 10:00:00 +0100\r\nMessage-ID: <m2@shop.example>\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: text/html; charset=utf-8\r\n\r\n<style>p{}</style><p>Hello <b>you</b></p><p>Bye</p>\r\n"
	mailWithFile = "From: bob@x.example\r\nTo: me@test.example\r\nSubject: Invoice\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: multipart/mixed; boundary=B\r\n\r\n--B\r\nContent-Type: text/plain\r\n\r\nSee the file\r\n" +
		"--B\r\nContent-Type: application/pdf\r\nContent-Disposition: attachment; filename=\"../../in.pdf\"\r\n\r\n" +
		"DATA\r\n--B--\r\n"
)

func (m *mailServer) imap(r *bufio.Reader, say func(string)) {
	say("* OK ready")
	m.mu.Lock()
	box, folders, noMove := m.box, m.folders, m.noMove
	m.mu.Unlock()
	if box == nil {
		box = map[string]string{"1": mailWithFile, "2": mailHTML}
	}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		tag, cmd, _ := strings.Cut(strings.TrimSpace(line), " ")
		m.log(&m.cmds, cmd)
		status := "OK done"
		switch f := strings.Fields(cmd); {
		case strings.HasPrefix(cmd, "CAPABILITY"):
			if noMove {
				say("* CAPABILITY IMAP4rev1 UIDPLUS")
			} else {
				say("* CAPABILITY IMAP4rev1 MOVE")
			}
		case strings.HasPrefix(cmd, "APPEND"):
			m.append(r, say, cmd)
		case strings.HasPrefix(cmd, "LOGIN") && !strings.Contains(cmd, "good"):
			status = "NO invalid credentials"
		case strings.HasPrefix(cmd, "LIST"):
			say(cmp.Or(folders, `* LIST (\HasNoChildren) "/" "INBOX"`+"\r\n"+`* LIST () "/" "Old Mail"`))
		case strings.Contains(cmd, `"Nope"`):
			status = "NO no such mailbox"
		case strings.HasPrefix(cmd, "SELECT"), strings.HasPrefix(cmd, "EXAMINE"):
			say("* 2 EXISTS\r\n* OK [UIDVALIDITY 77] ok")
		case strings.HasPrefix(cmd, "UID SEARCH"):
			say("* SEARCH " + strings.Join(slices.Sorted(maps.Keys(box)), " "))
		case strings.Contains(cmd, "(UID INTERNALDATE)"):
			for _, id := range slices.Sorted(maps.Keys(box)) {
				say(fmt.Sprintf(`* %s FETCH (UID %s INTERNALDATE "0%s-Dec-2026 10:00:00 +0000")`, id, id, id))
			}
		case strings.HasPrefix(cmd, "UID FETCH"):
			say(fmt.Sprintf("* %s FETCH (UID %s FLAGS () BODY[] {%d}\r\n%s)", f[2], f[2], len(box[f[2]]), box[f[2]]))
		case strings.HasPrefix(cmd, "LOGOUT"):
			say("* BYE")
		}
		say(tag + " " + status)
	}
}

// append takes the message of an APPEND command, whose size is at its end.
func (m *mailServer) append(r *bufio.Reader, say func(string), cmd string) {
	size, _ := strconv.Atoi(strings.Trim(cmd[strings.LastIndex(cmd, "{"):], "{}"))
	say("+ go")
	data := make([]byte, size)
	_, _ = io.ReadFull(r, data)
	_, _ = r.ReadString('\n')
	m.log(&m.saved, string(data))
}

// mailbox starts the servers and sets the account that the tools use.
func mailbox(t *testing.T) *mailServer {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(secrets.EnvPassword, "")
	t.Setenv(secrets.EnvPasswordFile, "")
	secrets.UseProject("")
	m := &mailServer{}
	t.Setenv("SMTP_HOST", serve(t, m.smtp))
	t.Setenv("IMAP_HOST", serve(t, m.imap))
	for name, v := range map[string]string{
		"EMAIL_ADDRESS": "me@test.example", "EMAIL_PASSWORD": "good", "EMAIL_USERNAME": "", "SMTP_PORT": "", "IMAP_PORT": "",
	} {
		t.Setenv(name, v)
	}
	return m
}

func TestEmailSend(t *testing.T) {
	m := mailbox(t)
	file := filepath.Join(t.TempDir(), "report.csv")
	require.NoError(t, os.WriteFile(file, []byte("a,b\n"), 0o600))
	out, err := api.CallTool(t.Context(), "email_send", map[string]any{
		"to": "Ann <ann@x.example>, gone@x.example", "bcc": []any{"boss@x.example"}, "from_name": "Me",
		"subject": "Hi\r\nBcc: evil@x.example", "text": "Hello", "html": "<p>Hello</p>",
		"in_reply_to": "<m1@x.example>", "attachments": []any{file},
	})
	require.NoError(t, err)
	var answer struct {
		MessageID string            `json:"message_id"`
		To        []string          `json:"to"`
		Refused   map[string]string `json:"refused"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &answer))
	assert.Contains(t, answer.MessageID, "@test.example>")
	assert.Equal(t, []string{"ann@x.example", "boss@x.example"}, answer.To)
	assert.Equal(t, map[string]string{"gone@x.example": "no such user"}, answer.Refused)
	sent := m.all(&m.sent)
	for _, part := range []string{
		"From: Me <me@test.example>\r\n", "Subject: Hi Bcc: evil@x.example\r\n", "In-Reply-To: <m1@x.example>\r\n",
		"text/plain", "text/html", `filename="report.csv"`,
	} {
		assert.Contains(t, sent, part)
	}
	assert.NotContains(t, sent, "\r\nBcc:", "neither the bcc input nor a line break in the subject makes a header")
	assert.NotContains(t, sent, "boss@")
}

// An invitation is a version of the message, with its method, so that mail
// programs show buttons. A calendar without a method is a file only.
func TestEmailSend_Invitation(t *testing.T) {
	m := mailbox(t)
	dir := t.TempDir()
	invite, plain := filepath.Join(dir, "invite.ics"), filepath.Join(dir, "plain.ics")
	require.NoError(t, os.WriteFile(plain, []byte("BEGIN:VCALENDAR\r\nEND:VCALENDAR\r\n"), 0o600))
	_, err := api.CallTool(t.Context(), "calendar_write", map[string]any{
		"calendar": filepath.Join(dir, "own.ics"), "title": "Größe", "start": "2027-01-04T10:00",
		"attendees": "ann@x.example", "invite": invite,
	})
	require.NoError(t, err)
	args := map[string]any{"to": "ann@x.example", "subject": "s", "text": "t", "attachments": []any{plain}}
	_, err = api.CallTool(t.Context(), "email_send", args)
	require.NoError(t, err)
	assert.NotContains(t, m.all(&m.sent), "text/calendar")
	args["attachments"] = []any{plain, invite}
	_, err = api.CallTool(t.Context(), "email_send", args)
	require.NoError(t, err)
	sent := m.all(&m.sent)
	assert.Contains(t, sent, "multipart/alternative")
	assert.Regexp(t, `text/calendar; charset="utf-8"; method="REQUEST"`, sent)
	assert.Contains(t, sent, `filename="invite.ics"`)
}

func TestEmailSend_Errors(t *testing.T) {
	mailbox(t)
	ok := map[string]any{"to": "a@x.example", "subject": "s", "text": "t"}
	for name, tc := range map[string]struct {
		change map[string]any
		env    map[string]string
		want   string
	}{
		"not an address": {map[string]any{"to": "Ann"}, nil, "'Ann' is not an email address"},
		"no message":     {map[string]any{"text": ""}, nil, "the message is empty"},
		"no such file":   {map[string]any{"attachments": []any{"none.x"}}, nil, "attachment"},
		"file is no text": {map[string]any{"attachments": []any{1}}, nil,
			"attachments: each entry is the path of a file"},
		"all refused":    {map[string]any{"to": "gone@x.example"}, nil, "refused every address: gone@x.example: no such user"},
		"wrong password": {nil, map[string]string{"EMAIL_PASSWORD": "x"}, "check EMAIL_ADDRESS and EMAIL_PASSWORD"},
		"unknown server": {nil, map[string]string{"SMTP_HOST": ""}, "set SMTP_HOST to the SMTP server of test.example"},
		"bad port":       {nil, map[string]string{"SMTP_PORT": "x"}, "SMTP_PORT is not a number"},
		"microsoft": {nil, map[string]string{"SMTP_HOST": "", "EMAIL_ADDRESS": "a@outlook.com"},
			"Microsoft accepts no password for outlook.com"},
	} {
		t.Run(name, func(t *testing.T) {
			args := map[string]any{}
			for k, v := range ok {
				args[k] = v
			}
			for k, v := range tc.change {
				args[k] = v
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			_, err := api.CallTool(t.Context(), "email_send", args)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestEmailRead(t *testing.T) {
	m := mailbox(t)
	read := func(args map[string]any) []map[string]any {
		t.Helper()
		out, err := api.CallTool(t.Context(), "email_read", args)
		require.NoError(t, err)
		var list []map[string]any
		require.NoError(t, json.Unmarshal([]byte(out), &list))
		return list
	}
	dir := filepath.Join(t.TempDir(), "files")
	list := read(map[string]any{
		"unread": true, "from": "a\" OR\r\nx LOGOUT", "since": "2026-12-01", "mark_read": true, "save_to": dir,
	})
	require.Len(t, list, 2)
	assert.Equal(t, "Größe", list[0]["subject"], "the newest first")
	assert.Equal(t, "Ann Lee", list[0]["from_name"])
	assert.Equal(t, "Hello you\nBye", list[0]["text"])
	assert.Equal(t, "2026-12-02T10:00:00+01:00", list[0]["date"])
	assert.Equal(t, true, list[0]["unread"])
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, files, 1, "the name of an attachment does not leave the folder")
	assert.Equal(t, []any{filepath.Join(dir, files[0].Name())}, list[1]["attachments"])
	cmds := m.all(&m.cmds)
	assert.Contains(t, cmds, `UID SEARCH UNSEEN FROM "a\" OR x LOGOUT" SINCE 01-Dec-2026`)
	assert.Contains(t, cmds, `UID STORE 2,1 +FLAGS (\Seen)`)

	m.set(func() { m.cmds = nil })
	assert.Len(t, read(map[string]any{"subject": "größe", "max_chars": 5}), 1)
	assert.Contains(t, m.all(&m.cmds), "EXAMINE", "without mark_read the mailbox does not change")
	assert.Len(t, read(map[string]any{"limit": 1}), 1)

	for want, args := range map[string]map[string]any{
		"there is no folder Nope; the folders are: INBOX, Old Mail": {"folder": "Nope"},
		"is not a date like 2026-12-01":                             {"since": "yesterday"},
		"limit is not a number":                                     {"limit": "many"},
	} {
		_, err = api.CallTool(t.Context(), "email_read", args)
		require.ErrorContains(t, err, want)
	}
	t.Setenv("EMAIL_PASSWORD", "x")
	_, err = api.CallTool(t.Context(), "email_read", nil)
	require.ErrorContains(t, err, "refused the sign-in as me@test.example")
	t.Setenv("EMAIL_PASSWORD", "")
	_, err = api.CallTool(t.Context(), "email_read", nil)
	require.ErrorContains(t, err, "set EMAIL_PASSWORD or the vault secret email_password")
}

// mail is an email with headers h and a text.
func mail(h, text string) string {
	return h + "To: me@test.example\r\nMIME-Version: 1.0\r\n\r\n" + strings.ReplaceAll(text, "\n", "\r\n") + "\r\n"
}

func TestEmailRead_After(t *testing.T) {
	m := mailbox(t)
	m.set(func() {
		m.box = map[string]string{
			"1": mail("From: a@x.example\r\nMessage-ID: <1@x>\r\n", "one"),
			"2": mail("From: a@x.example\r\nMessage-ID: <2@x>\r\nIn-Reply-To: <1@x>\r\n", "two"),
			"3": mail("From: a@x.example\r\nMessage-ID: <3@x>\r\nReferences: <1@x> <2@x>\r\n", "three"),
		}
	})
	for after, want := range map[string][]string{
		"77.1.5":               {"2", "3"}, // a cursor of this folder: the ids after it
		"77.3.5":               {},         // n:* gives the last email too, which is not new
		"5.3.1796205600":       {"3"},      // the server made the folder anew: the time of the cursor counts
		"2026-12-02T10:00:00Z": {"2", "3"},
		"2026-12-02T10:00:01Z": {"3"},
	} {
		t.Run(after, func(t *testing.T) {
			ids := []string{}
			for _, mail := range readMail(t, map[string]any{"after": after}) {
				ids = append(ids, mail["id"].(string))
				assert.Equal(t, "<1@x>", mail["conversation"])
			}
			assert.Equal(t, want, ids, "the oldest first")
		})
	}
	assert.Regexp(t, `^77\.3\.\d+$`, readMail(t, map[string]any{"limit": 1})[0]["cursor"])
	_, err := api.CallTool(t.Context(), "email_read", map[string]any{"after": "yesterday"})
	require.ErrorContains(t, err, "is not the cursor of an email, or a time")
}

func readMail(t *testing.T, args map[string]any) []map[string]any {
	t.Helper()
	out, err := api.CallTool(t.Context(), "email_read", args)
	require.NoError(t, err)
	var list []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &list))
	return list
}

func TestEmailRead_Automatic(t *testing.T) {
	m := mailbox(t)
	m.set(func() { m.box = map[string]string{} })
	heads := []struct {
		head string
		auto bool
	}{
		{"From: ann@x.example\r\n", false},
		{"From: ann@x.example\r\nAuto-Submitted: no\r\n", false},
		{"From: no-reply@shop.example\r\nReply-To: ann@x.example\r\n", false}, // the form of a website
		{"From: ann@x.example\r\nAuto-Submitted: auto-replied\r\n", true},
		{"From: news@x.example\r\nList-Unsubscribe: <http://x>\r\n", true},
		{"From: news@x.example\r\nPrecedence: bulk\r\n", true},
		{"From: x@x.example\r\nReturn-Path: <>\r\n", true},
		{"From: MAILER-DAEMON@x.example\r\n", true},
		{"From: no-reply@x.example\r\n", true},
	}
	for i, h := range heads {
		m.set(func() { m.box[strconv.Itoa(i+1)] = mail(h.head, "x") })
	}
	list := readMail(t, map[string]any{"after": "77.0.0"})
	require.Len(t, list, len(heads))
	for i, h := range heads {
		assert.Equal(t, h.auto, list[i]["automatic"], h.head)
	}
}

func TestEmailRead_NewText(t *testing.T) {
	m := mailbox(t)
	m.set(func() { m.box = map[string]string{} })
	texts := [][2]string{
		{"Yes.\n\nOn Sat, 2 Jan 2027 at 10:00, Me <me@test.example> wrote:\n> Hello\n>\n> Bye", "Yes."},
		{"Yes.\n\nOn Sat, 2 Jan 2027 at 10:00, A long name\n<me@test.example> wrote:\n> Hello", "Yes."},
		{"Ja.\n\nAm 02.01.27 um 10:00 schrieb Shop:\n> Hallo", "Ja."},
		{"Fine.\n\nFrom: Me <me@test.example>\nSent: Saturday\nTo: Ann\nSubject: Re: x\n\nHello", "Fine."},
		{"Fine.\n-----Original Message-----\nFrom: x\nhello", "Fine."},
		{"> open?\nYes\n> on Sunday?\nNo", "> open?\nYes\n> on Sunday?\nNo"},
		{"Order 12:\n- tea\n\nFrom: here\nBye", "Order 12:\n- tea\n\nFrom: here\nBye"},
	}
	for i, x := range texts {
		m.set(func() { m.box[strconv.Itoa(i+1)] = mail("From: a@x.example\r\n", x[0]) })
	}
	list := readMail(t, map[string]any{"after": "77.0.0"})
	require.Len(t, list, len(texts))
	for i, x := range texts {
		assert.Equal(t, x[1], list[i]["new_text"])
		assert.Equal(t, x[0], list[i]["text"])
	}
}

func TestEmailSend_Answer(t *testing.T) {
	m := mailbox(t)
	m.set(func() {
		m.folders = `* LIST (\HasNoChildren \Drafts) "/" "[Gmail]/Entw&APw-rfe"` + "\r\n" + `* LIST () "/" "Sent Items"`
	})
	old := map[string]any{
		"from": "ann@x.example", "reply_to": []any{"help@x.example"}, "subject": "Hours", "message_id": "<2@x>",
		"references": []any{"<1@x>"}, "to": []any{"me@test.example", "bob@x.example"}, "cc": []any{"help@x.example"},
	}
	send := func(more map[string]any) string {
		t.Helper()
		args := map[string]any{"answer": old, "text": "Yes"}
		maps.Copy(args, more)
		out, err := api.CallTool(t.Context(), "email_send", args)
		require.NoError(t, err)
		return out
	}
	out := send(map[string]any{"draft": true})
	assert.Contains(t, out, `"draft": "[Gmail]/Entwürfe"`)
	assert.Empty(t, m.all(&m.sent), "a draft is not sent")
	assert.Contains(t, m.all(&m.cmds), `APPEND "[Gmail]/Entw&APw-rfe" (\Draft)`)
	draft := m.all(&m.saved)
	for _, part := range []string{
		"To: help@x.example\r\n", "Subject: Re: Hours\r\n", "In-Reply-To: <2@x>\r\n", "References: <1@x> <2@x>\r\n",
	} {
		assert.Contains(t, draft, part)
	}
	assert.NotContains(t, draft, "Auto-Submitted", "a person sends the draft")

	old["subject"] = "RE: Hours"
	m.set(func() { m.saved = nil })
	out = send(map[string]any{"reply_all": true, "keep_copy": true})
	assert.Contains(t, out, `"copy": "Sent Items"`)
	sent := m.all(&m.sent)
	assert.Contains(t, sent, "Cc: bob@x.example\r\n", "not the own address, and not the one in To again")
	assert.Contains(t, sent, "Subject: RE: Hours\r\n")
	assert.Contains(t, sent, "Auto-Submitted: auto-replied\r\n")
	assert.Contains(t, m.all(&m.saved), "Subject: RE: Hours")

	// The email is out: a copy that fails does not fail the step.
	t.Setenv("IMAP_HOST", "")
	assert.Contains(t, send(map[string]any{"keep_copy": true}), "set IMAP_HOST to the IMAP server")

	for want, args := range map[string]map[string]any{
		"answer is not an email of email_read": {"answer": map[string]any{"x": 1}, "text": "t"},
		"to has no address":                    {"subject": "s", "text": "t"},
		"subject is empty":                     {"to": "a@x.example", "text": "t"},
	} {
		_, err := api.CallTool(t.Context(), "email_send", args)
		require.ErrorContains(t, err, want)
	}
}

func TestEmailUpdate(t *testing.T) {
	m := mailbox(t)
	m.set(func() { m.folders = `* LIST () "/" "INBOX"` + "\r\n" + `* LIST (\Trash) "/" "Bin"` })
	update := func(args map[string]any) string {
		t.Helper()
		out, err := api.CallTool(t.Context(), "email_update", args)
		require.NoError(t, err)
		return out
	}
	out := update(map[string]any{"id": "1, 2", "move_to": "Büro", "read": true, "flagged": false})
	assert.JSONEq(t, `{"ids": ["1", "2"], "folder": "Büro", "changed": 2}`, out)
	cmds := m.all(&m.cmds)
	for _, want := range []string{
		`UID STORE 1,2 +FLAGS (\Seen)`, `UID STORE 1,2 -FLAGS (\Flagged)`, `CREATE "B&APw-ro"`, `UID MOVE 1,2 "B&APw-ro"`,
	} {
		assert.Contains(t, cmds, want)
	}
	m.set(func() { m.cmds, m.noMove = nil, true })
	assert.Contains(t, update(map[string]any{"id": "1", "move_to": "trash"}), `"folder": "Bin"`)
	cmds = m.all(&m.cmds)
	assert.NotContains(t, cmds, "CREATE")
	assert.Contains(t, cmds, `UID COPY 1 "Bin"`)
	assert.Contains(t, cmds, "UID EXPUNGE 1")
	assert.Contains(t, update(map[string]any{"id": "1", "move_to": "archive"}), `"folder": "Archive"`)

	for want, args := range map[string]map[string]any{
		"no email with the id 7 in INBOX": {"id": "1,7", "read": true},
		"is not the id of an email":       {"id": "<1@x>", "read": true},
		"nothing to do":                   {"id": "1"},
		"id is empty":                     {"id": ",", "read": true},
		"there is no folder Nope":         {"id": "1", "read": true, "folder": "Nope"},
	} {
		_, err := api.CallTool(t.Context(), "email_update", args)
		require.ErrorContains(t, err, want)
	}
}

// Each tool is one file, so the part that signs in is in all three. A change
// must go in each.
func TestEmailTools_SamePart(t *testing.T) {
	part := func(name string) string {
		data, err := os.ReadFile(filepath.Join("..", "..", "assets", "tools", name+".yaml"))
		require.NoError(t, err)
		_, rest, ok := strings.Cut(string(data), "# --- the same in each email tool")
		require.True(t, ok)
		same, _, ok := strings.Cut(rest, "# --- end of the part that is the same")
		require.True(t, ok)
		return same
	}
	assert.Equal(t, part("email_read"), part("email_send"))
	assert.Equal(t, part("email_read"), part("email_update"))
}
