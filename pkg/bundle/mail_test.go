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

package bundle_test

import (
	"bytes"
	"encoding/binary"
	"flag"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/bundle"
)

//nolint:gochecknoglobals // go test ./pkg/bundle -update writes testdata/order.msg again
var update = flag.Bool("update", false, "write the test files again")

const savedEmail = "From: =?utf-8?q?Ann_M=C3=BCller?= <ann@example.com>\r\n" +
	"To: bob@example.com\r\n" +
	"Cc: carl@example.com\r\n" +
	"Subject: =?iso-8859-1?Q?Rechnung_12_f=FCr_M=E4rz?=\r\n" +
	"Date: Mon, 14 Dec 2026 10:00:00 +0100\r\n" +
	"Message-ID: <1@example.com>\r\n" +
	"MIME-Version: 1.0\r\n" +
	"Content-Type: multipart/mixed; boundary=\"outer\"\r\n\r\n" +
	"--outer\r\n" +
	"Content-Type: multipart/alternative; boundary=\"inner\"\r\n\r\n" +
	"--inner\r\n" +
	"Content-Type: text/plain; charset=iso-8859-1\r\n" +
	"Content-Transfer-Encoding: quoted-printable\r\n\r\n" +
	"Hallo Bob,\r\ndie Rechnung f=FCr M=E4rz ist im Anhang.\r\n" +
	"--inner\r\n" +
	"Content-Type: text/html; charset=utf-8\r\n\r\n" +
	"<p>Hallo Bob,</p>\r\n" +
	"--inner--\r\n" +
	"--outer\r\n" +
	"Content-Type: text/csv; name=\"orders.csv\"\r\n" +
	"Content-Disposition: attachment; filename=\"orders.csv\"\r\n" +
	"Content-Transfer-Encoding: base64\r\n\r\n" +
	"Y3VzdG9tZXIsdG90YWwKQW5uLDEyLjUK\r\n" +
	"--outer\r\n" +
	"Content-Type: image/png\r\n" +
	"Content-ID: <logo>\r\n" +
	"Content-Transfer-Encoding: base64\r\n\r\n" +
	"iVBORw0KGgo=\r\n" +
	"--outer\r\n" +
	"Content-Type: message/rfc822\r\n\r\n" +
	"From: carl@example.com\r\nSubject: Earlier\r\n\r\nThe first email.\r\n" +
	"--outer--\r\n"

func TestMessages_EML(t *testing.T) {
	assert.Equal(t, bundle.EML, bundle.MailKind("invoice.eml", []byte(savedEmail)))
	assert.Equal(t, bundle.EML, bundle.MailKind("upload", []byte(savedEmail)), "an upload has no extension")
	assert.Empty(t, bundle.MailKind("note.txt", []byte(savedEmail)), "a text file can start like an email")
	assert.Empty(t, bundle.MailKind("upload", []byte("From: me\n\nA note that starts like an email.")))

	messages, err := bundle.Messages("invoice.eml", []byte(savedEmail), bundle.Limits{})
	require.NoError(t, err)
	require.Len(t, messages, 1)
	msg := messages[0]
	assert.Equal(t, "Ann Müller <ann@example.com>", msg.From)
	assert.Equal(t, "bob@example.com", msg.To)
	assert.Equal(t, "carl@example.com", msg.Cc)
	assert.Equal(t, "Rechnung 12 für März", msg.Subject)
	assert.Equal(t, "Mon, 14 Dec 2026 10:00:00 +0100", msg.Date)
	assert.Equal(t, "Hallo Bob,\r\ndie Rechnung für März ist im Anhang.", msg.Text)
	assert.Equal(t, "<p>Hallo Bob,</p>", msg.HTML)
	require.Len(t, msg.Attachments, 3)
	assert.Equal(t, bundle.File{Name: "orders.csv", Data: []byte("customer,total\nAnn,12.5\n")}, msg.Attachments[0])
	assert.Equal(t, "attachment-2", msg.Attachments[1].Name)
	assert.Equal(t, "attachment-3.eml", msg.Attachments[2].Name)
	assert.Contains(t, string(msg.Attachments[2].Data), "The first email.")

	// An email with only text, and one that is not an email.
	plain := []byte("From: a@example.com\nSubject: Hi\n\nJust text.\n")
	messages, err = bundle.Messages("plain.eml", plain, bundle.Limits{})
	require.NoError(t, err)
	assert.Equal(t, "Just text.", messages[0].Text)
	page := "From: a@example.com\nContent-Type: text/html\n\n<html><head><title>T</title><style>p{}</style></head>" +
		"<body><p>Hello  Bob,</p><p>see <a href=\"https://example.com/i/12\">the invoice</a><br>and pay.</p>" +
		"<table><tr><td>Bike</td><td>499</td></tr><tr><td>Total</td><td>499</td></tr></table>" +
		"<ul><li>one</li><li>two</li></ul><script>x()</script></body></html>"
	messages, err = bundle.Messages("page.eml", []byte(page), bundle.Limits{})
	require.NoError(t, err)
	assert.Equal(t, "Hello Bob,\n\nsee the invoice (https://example.com/i/12)\nand pay.\n\n"+
		"Bike 499\nTotal 499\n\none\ntwo", messages[0].Text)
	_, err = bundle.Messages("broken.eml", []byte("no header here"), bundle.Limits{})
	require.ErrorContains(t, err, "eml: ")
	_, err = bundle.Messages("note.txt", []byte("hello"), bundle.Limits{})
	require.ErrorContains(t, err, "not a saved email")
}

func TestMessages_Mbox(t *testing.T) {
	box := "From ann@example.com Mon Dec 14 10:00:00 2026\n" +
		"From: ann@example.com\nSubject: One\n\nFirst.\n>From here on it is quoted.\n\n" +
		"From bob@example.com Tue Dec 15 10:00:00 2026\r\n" +
		"From: bob@example.com\r\nSubject: Two\r\n\r\nSecond.\r\n\n" +
		"From carl@example.com Wed Dec 16 10:00:00 2026\n" +
		"From: carl@example.com\nSubject: Three\n\nThird.\n"
	assert.Equal(t, bundle.Mbox, bundle.MailKind("old.mbox", []byte(box)))
	assert.Equal(t, bundle.Mbox, bundle.MailKind("Inbox", []byte(box)), "Thunderbird's files have no extension")
	messages, err := bundle.Messages("old.mbox", []byte(box), bundle.Limits{})
	require.NoError(t, err)
	require.Len(t, messages, 3)
	assert.Equal(t, "First.\nFrom here on it is quoted.", messages[0].Text)
	assert.Equal(t, "Two", messages[1].Subject)
	assert.Equal(t, "Third.", messages[2].Text)

	messages, err = bundle.Messages("old.mbox", []byte(box), bundle.Limits{MaxFiles: 2})
	require.NoError(t, err)
	assert.Len(t, messages, 2)
}

// outlookFile makes the .msg file of the tests: an email with a text file and
// another email attached.
func outlookFile() []byte {
	text := func(prop, value string) *cfbNode { return stream("__substg1.0_"+prop+"001F", utf16Bytes(value)) }
	sent := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	props := make([]byte, 32, 48)
	props = binary.LittleEndian.AppendUint32(props, 0x00390040)
	props = binary.LittleEndian.AppendUint32(props, 6)
	props = binary.LittleEndian.AppendUint64(props, uint64(sent.Unix())*10_000_000+116444736000000000)
	return compoundFile(
		stream("__properties_version1.0", props),
		text("0037", "Bestellung für März"),
		text("0C1A", "Ann Müller"),
		text("5D01", "ann@example.com"),
		text("0E04", "Bob Lee; Carl Roe"),
		text("0E03", "Dana Poe"),
		text("1000", "Hello Bob,\r\n\r\nthe order is attached.\r\n"),
		storage("__attach_version1.0_#00000000",
			text("3707", "order notes.txt"),
			text("3704", "ORDERN~1.TXT"),
			stream("__substg1.0_37010102", []byte(strings.Repeat("Two bikes and four helmets.\n", 147))),
		),
		storage("__attach_version1.0_#00000001",
			text("3001", "Earlier"),
			storage("__substg1.0_3701000D",
				stream("__properties_version1.0", make([]byte, 24)),
				text("0037", "Earlier question"),
				text("0C1A", "Bob Lee"),
				text("1000", "How many helmets?"),
			),
		),
		storage("__recip_version1.0_#00000000", text("3001", "Bob Lee")),
	)
}

func TestMessages_Outlook(t *testing.T) {
	data := outlookFile()
	path := filepath.Join("testdata", "order.msg")
	if *update {
		require.NoError(t, os.MkdirAll("testdata", 0o755))
		require.NoError(t, os.WriteFile(path, data, 0o644)) //nolint:gosec // a test file
	}
	saved, err := os.ReadFile(path)
	require.NoError(t, err)
	require.True(t, bytes.Equal(data, saved), "run go test ./pkg/bundle -update")

	assert.Equal(t, bundle.MSG, bundle.MailKind("order.msg", data))
	assert.Equal(t, bundle.MSG, bundle.MailKind("upload", data))
	assert.Empty(t, bundle.MailKind("old.doc", compoundFile(stream("WordDocument", []byte("x")))))

	messages, err := bundle.Messages("order.msg", data, bundle.Limits{})
	require.NoError(t, err)
	require.Len(t, messages, 1)
	msg := messages[0]
	assert.Equal(t, "Ann Müller <ann@example.com>", msg.From)
	assert.Equal(t, "Bob Lee; Carl Roe", msg.To)
	assert.Equal(t, "Dana Poe", msg.Cc)
	assert.Equal(t, "Bestellung für März", msg.Subject)
	assert.Equal(t, "Mon, 14 Dec 2026 09:00:00 +0000", msg.Date)
	assert.Equal(t, "Hello Bob,\n\nthe order is attached.", msg.Text)
	require.Len(t, msg.Attachments, 2)
	assert.Equal(t, "order notes.txt", msg.Attachments[0].Name)
	assert.True(t, strings.HasPrefix(string(msg.Attachments[0].Data), "Two bikes and four helmets.\n"))

	// The attached email is an .eml file that any reader of emails reads.
	assert.Equal(t, "Earlier question.eml", msg.Attachments[1].Name)
	inner, err := mail.ReadMessage(bytes.NewReader(msg.Attachments[1].Data))
	require.NoError(t, err)
	assert.Equal(t, "Bob Lee", inner.Header.Get("From"))
	again, err := bundle.Messages(msg.Attachments[1].Name, msg.Attachments[1].Data, bundle.Limits{})
	require.NoError(t, err)
	assert.Equal(t, "Earlier question", again[0].Subject)
	assert.Equal(t, "How many helmets?", again[0].Text)

	_, err = bundle.Messages("broken.msg", append(bytes.Clone(data[:600]), make([]byte, 100)...), bundle.Limits{})
	require.Error(t, err)
}
