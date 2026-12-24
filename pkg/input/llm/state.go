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

package llm

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/datadir"
)

const (
	stateDirPerm  = 0o700 // the files hold what the user typed
	stateFilePerm = 0o600
)

// promptState is the folder where the prompt of one project keeps its typed
// lines and the conversation that /new started, in the data folder of the
// project. "" keeps nothing.
type promptState string

func newPromptState(projectDir string) promptState {
	if projectDir == "" {
		return ""
	}
	dir := datadir.File(projectDir, "prompt")
	if os.MkdirAll(dir, stateDirPerm) != nil {
		return ""
	}
	return promptState(dir)
}

// historyFile is where readline keeps the typed lines, or "".
func (s promptState) historyFile() string {
	if s == "" {
		return ""
	}
	path := filepath.Join(string(s), "history")
	// readline makes the file readable by everyone: make it first.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, stateFilePerm)
	if err != nil {
		return ""
	}
	_ = f.Close()
	return path
}

func (s promptState) sessionFile() string { return filepath.Join(string(s), "session") }

// session is the conversation that the prompt continues: the last one that
// /new started, or base. A changed repl.sessionId starts from the new one.
func (s promptState) session(base string) string {
	if s == "" {
		return base
	}
	data, err := os.ReadFile(s.sessionFile())
	if saved := strings.TrimSpace(string(data)); err == nil && strings.HasPrefix(saved, base+newSessionMark) {
		return saved
	}
	return base
}

// newSessionMark is between repl.sessionId and the start time of a
// conversation that /new started.
const newSessionMark = "@"

// startSession begins a conversation and keeps it for the next kdeps run.
func (s promptState) startSession(base string) string {
	id := base + newSessionMark + time.Now().Format("20060102-150405.000")
	if s != "" {
		// Not saved: the next run continues the conversation before this one.
		_ = os.WriteFile(s.sessionFile(), []byte(id+"\n"), stateFilePerm)
	}
	return id
}
