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

package fileserver_test

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/fileserver"
	"github.com/kdeps/kdeps/v3/pkg/nethosts"
	"github.com/kdeps/kdeps/v3/pkg/testcert"
)

// ftpFake is an FTP server for ann with the password pw over a folder.
type ftpFake struct {
	refuse     string // the answer to every password
	implicit   bool   // encrypted from the first word
	dir        string
	tls        *tls.Config
	keepsFiles bool // a new name that another file has is an error
	noNewNames bool // no file gets another name
}

func startFTP(t *testing.T, fake *ftpFake) fileserver.Account {
	t.Helper()
	fake.dir = t.TempDir()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}
			go fake.serve(conn)
		}
	}()
	return fileserver.Account{URL: "ftp://ann@" + listener.Addr().String(), Password: "pw"}
}

func (f *ftpFake) disk(name string) string {
	return filepath.Join(f.dir, filepath.FromSlash(path.Clean("/"+name)))
}

// ftpTalk is one client of the fake.
type ftpTalk struct {
	*ftpFake

	conn        net.Conn
	lines       *bufio.Reader
	data        net.Listener
	from        string
	isProtected bool // after PROT P
}

func (f *ftpFake) serve(conn net.Conn) {
	if f.implicit {
		conn = tls.Server(conn, f.tls)
	}
	talk := &ftpTalk{ftpFake: f, conn: conn, lines: bufio.NewReader(conn)}
	defer func() { _ = talk.conn.Close() }()
	commands := map[string]func(arg string){
		"AUTH": talk.auth,
		"PROT": func(arg string) { talk.isProtected = arg == "P"; talk.say("200 ok") },
		"PASS": talk.pass,
		"EPSV": talk.epsv,
		"MLSD": talk.list,
		"RETR": talk.read,
		"STOR": talk.write,
		"RNTO": talk.rename,
		"USER": func(string) { talk.say("331 password") },
		"FEAT": func(string) { talk.say("211-Features\r\n MLST type*;size*;modify*;\r\n UTF8\r\n211 End") },
		"MKD":  func(arg string) { talk.done("257 made", os.Mkdir(f.disk(arg), 0o700)) },
		"DELE": func(arg string) { talk.done("250 ok", os.Remove(f.disk(arg))) },
		"RNFR": func(arg string) { talk.from = arg; talk.say("350 to") },
	}
	talk.say("220 hello")
	for {
		line, err := talk.lines.ReadString('\n')
		if err != nil {
			return
		}
		command, arg, _ := strings.Cut(strings.TrimSpace(line), " ")
		if run := commands[command]; run != nil {
			run(arg)
			continue
		}
		talk.say("200 ok") // QUIT too: the client closes the connection
	}
}

func (f *ftpTalk) say(text string) { _, _ = io.WriteString(f.conn, text+"\r\n") }

func (f *ftpTalk) done(text string, err error) {
	if err != nil {
		text = "550 no"
	}
	f.say(text)
}

func (f *ftpTalk) auth(string) {
	if f.tls == nil {
		f.say("502 no")
		return
	}
	f.say("234 go")
	f.conn = tls.Server(f.conn, f.tls)
	f.lines = bufio.NewReader(f.conn)
}

func (f *ftpTalk) pass(password string) {
	if f.refuse != "" {
		f.say(f.refuse)
		return
	}
	if password != "pw" && password != "anonymous" {
		f.say("530 no")
		return
	}
	f.say("230 in")
}

func (f *ftpTalk) epsv(string) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		f.say("425 no")
		return
	}
	f.data = listener
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	f.say("229 go (|||" + port + "|)")
}

// transfer gives the connection for a file to use, or says that there is none.
func (f *ftpTalk) transfer(problem error, use func(io.ReadWriter)) {
	defer func() { _ = f.data.Close() }()
	if f.tls != nil && !f.isProtected {
		f.say("522 Data connections must be encrypted.") // as vsftpd
		return
	}
	if problem != nil {
		f.say("550 no")
		return
	}
	f.say("150 go")
	conn, err := f.data.Accept()
	if err != nil {
		return
	}
	if f.tls != nil {
		conn = tls.Server(conn, f.tls)
	}
	use(conn)
	_ = conn.Close()
	f.say("226 done")
}

func (f *ftpTalk) list(folder string) {
	entries, err := os.ReadDir(f.disk(folder))
	f.transfer(err, func(to io.ReadWriter) {
		_, _ = io.WriteString(to, "type=cdir;modify=20260101000000; .\r\n")
		for _, one := range entries {
			info, infoErr := one.Info()
			if infoErr != nil {
				continue
			}
			kind := "file"
			if one.IsDir() {
				kind = "dir"
			}
			_, _ = fmt.Fprintf(to, "type=%s;size=%d;modify=%s; %s\r\n",
				kind, info.Size(), info.ModTime().UTC().Format("20060102150405"), one.Name())
		}
	})
}

func (f *ftpTalk) read(name string) {
	text, err := os.ReadFile(f.disk(name))
	f.transfer(err, func(to io.ReadWriter) { _, _ = to.Write(text) })
}

func (f *ftpTalk) write(name string) {
	_, err := os.Stat(filepath.Dir(f.disk(name)))
	f.transfer(err, func(from io.ReadWriter) {
		text, _ := io.ReadAll(from)
		_ = os.WriteFile(f.disk(name), text, 0o600)
	})
}

func (f *ftpTalk) rename(to string) {
	if _, err := os.Stat(f.disk(to)); f.noNewNames || (f.keepsFiles && err == nil) {
		f.say("553 no")
		return
	}
	f.done("250 ok", os.Rename(f.disk(f.from), f.disk(to)))
}

func TestFTP_Encryption(t *testing.T) {
	dir := t.TempDir()
	transport, isUsual := testcert.Write(t, dir, time.Now().Add(time.Hour)).Transport.(*http.Transport)
	require.True(t, isUsual)
	certificate, err := tls.LoadX509KeyPair(filepath.Join(dir, "crt.pem"), filepath.Join(dir, "key.pem"))
	require.NoError(t, err)
	nethosts.TrustCertificates(transport.TLSClientConfig.RootCAs)
	t.Cleanup(func() { nethosts.TrustCertificates(nil) })
	account := startFTP(t, &ftpFake{tls: &tls.Config{
		Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12,
	}})
	account.URL = strings.Replace(account.URL, "ftp://", "ftps://", 1)
	server, err := fileserver.Open(t.Context(), account)
	require.NoError(t, err)
	put(t, server, "in/a.txt", "x")
	put(t, server, "in/empty.txt", "")
	require.Equal(t, []string{"in/a.txt", "in/empty.txt"}, find(t, server, "in", false))
	require.NoError(t, server.Close())

	// Port 990: encrypted from the first word, and the files only after PROT P.
	implicit := startFTP(t, &ftpFake{implicit: true, tls: &tls.Config{
		Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12,
	}})
	implicit.URL = strings.Replace(implicit.URL, "ftp://", "ftps://", 1)
	fileserver.SetImplicitPort(t, implicit.URL[strings.LastIndex(implicit.URL, ":")+1:])
	server, err = fileserver.Open(t.Context(), implicit)
	require.NoError(t, err)
	put(t, server, "in/a.txt", "x")
	require.Equal(t, []string{"in/a.txt"}, find(t, server, "in", false))
	require.NoError(t, server.Close())

	nethosts.TrustCertificates(nil)
	_, err = fileserver.Open(t.Context(), account)
	require.ErrorContains(t, err, "network.ca_file")
}

// The words of Pure-FTPd, vsftpd and ProFTPD for a sign-in without encryption.
func TestFTP_ServerWantsEncryption(t *testing.T) {
	for _, refuse := range []string{
		"421 Sorry, cleartext sessions and weak ciphers are not accepted on this server.",
		"530 Non-anonymous sessions must use encryption.",
		"550 SSL/TLS required on the control channel",
	} {
		account := startFTP(t, &ftpFake{refuse: refuse})
		_, err := fileserver.Open(t.Context(), account)
		require.ErrorContains(t, err, "takes only encrypted connections: write ftps:// in FILE_SERVER_URL", refuse)
	}
}

func TestFTP_Errors(t *testing.T) {
	account := startFTP(t, &ftpFake{})
	account.Password = "x"
	_, err := fileserver.Open(t.Context(), account)
	require.ErrorContains(t, err, `refused the sign-in as "ann"`)
	account.URL = strings.Replace(account.URL, "ftp://", "ftps://", 1)
	_, err = fileserver.Open(t.Context(), account)
	require.ErrorContains(t, err, "says: 502")

	// No name and no password is the sign-in for everybody.
	account = startFTP(t, &ftpFake{})
	server, err := fileserver.Open(t.Context(), fileserver.Account{
		URL: strings.Replace(account.URL, "ann@", "", 1) + "/pub",
	})
	require.NoError(t, err)
	defer server.Close()
	_, err = server.List(t.Context(), "", false)
	require.ErrorIs(t, err, fileserver.ErrNotFound)
	require.ErrorContains(t, server.Delete(t.Context(), "a"), "the server says: 550")
}

func TestFTP_FolderThatOnlyTakesFiles(t *testing.T) {
	server, err := fileserver.Open(t.Context(), startFTP(t, &ftpFake{noNewNames: true}))
	require.NoError(t, err)
	defer server.Close()
	put(t, server, "in/a.txt", "whole")
	require.Equal(t, "whole", read(t, server, "in/a.txt"))
	require.Equal(t, []string{"in/a.txt"}, find(t, server, "in", false))
}
