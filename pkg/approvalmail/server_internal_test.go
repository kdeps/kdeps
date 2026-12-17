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

package approvalmail

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func withServer(t *testing.T, workflow string, port int) {
	t.Helper()
	SetServer(workflow, port)
	t.Cleanup(func() { SetServer("", 0) })
}

func TestCompose_PortPlaceholder(t *testing.T) {
	withServer(t, "demo", 16396)
	s := Settings{To: []string{"a@b.c"}, From: "k@b.c", LinkURL: "http://localhost:{port}"}
	_, body := decodeBody(t, Compose(s, Notice{TokenID: "apt-1", Name: "x", Asked: time.Now()}))
	assert.Contains(t, body, Link("http://localhost:16396", "apt-1"))
	assert.NotContains(t, body, "{port}")
}

func TestLinkBase_NoServerKeepsPlaceholder(t *testing.T) {
	withServer(t, "", 0)
	assert.Equal(t, "http://h:{port}", linkBase("http://h:{port}"))
	assert.Equal(t, "https://agent.example.com", linkBase("https://agent.example.com"))
}

func TestLinkWarning(t *testing.T) {
	withServer(t, "demo", 16396)
	for _, tc := range []struct {
		link string
		warn bool
	}{
		{"http://localhost:16395", true},
		{"http://127.0.0.1:16395", true},
		{"http://localhost:16396", false},
		{"http://localhost:{port}", false},
		{"https://agent.example.com:8443", false}, // a public URL can sit behind a proxy
		{"http://localhost", false},
		{"", false},
	} {
		got := LinkWarning(Settings{LinkURL: tc.link})
		if tc.warn {
			assert.Contains(t, got, "port 16396", tc.link)
			assert.Contains(t, got, "{port}", tc.link)
		} else {
			assert.Empty(t, got, tc.link)
		}
	}
	withServer(t, "demo", 0)
	assert.Empty(t, LinkWarning(Settings{LinkURL: "http://localhost:1"}), "no served port: nothing to compare")
}

func TestCompose_NamesWorkflowAndMachine(t *testing.T) {
	withServer(t, "deploy\r\nBcc: x@y.z", 16395)
	head, body := decodeBody(t, Compose(Settings{To: []string{"a@b.c"}, From: "k@b.c", Machine: "build-01"},
		Notice{TokenID: "apt-1", Name: "write_file", Asked: time.Now()}))
	assert.Contains(t, head, "Subject: kdeps deploy Bcc: x@y.z: approve write_file?")
	assert.NotContains(t, head, "\r\nBcc:")
	assert.Contains(t, body, "Workflow: deploy Bcc: x@y.z\r\n")
	assert.Contains(t, body, "Machine: build-01\r\n")
	assert.Contains(t, body, "Approval: write_file\r\n")
}

func TestCompose_NoWorkflowKeepsSubject(t *testing.T) {
	withServer(t, "", 0)
	head, body := decodeBody(t, Compose(Settings{To: []string{"a@b.c"}, From: "k@b.c"},
		Notice{TokenID: "apt-1", Name: "x", Asked: time.Now()}))
	assert.Contains(t, head, "Subject: kdeps: approve x?")
	assert.NotContains(t, body, "Workflow:")
}

func TestLoad_NamesThisMachine(t *testing.T) {
	t.Setenv(EnvHost, "smtp.example.com")
	t.Setenv(EnvTo, "a@b.c")
	host, _ := os.Hostname()
	s, ok := Load()
	assert.True(t, ok)
	assert.Equal(t, host, s.Machine)
}
