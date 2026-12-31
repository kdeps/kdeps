// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package phonehome sends an anonymous usage report of a kdeps command to
// kdeps.io, when the person said yes to it. It is off until then. A report
// holds what Report holds and nothing else: no workflow name, no prompt, no
// path, no host name and no text of an error.
//
// It is not the OpenTelemetry export of pkg/telemetry: those traces go to an
// endpoint that the person sets and runs.
package phonehome

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/events"
	"github.com/kdeps/kdeps/v3/pkg/version"
)

const (
	// Env turns the reports on or off for a process: on, off, 1, 0, true, false.
	Env = "KDEPS_TELEMETRY"
	// URLEnv sends the reports to another address than DefaultURL.
	URLEnv = "KDEPS_TELEMETRY_URL"
	// DoNotTrackEnv is the variable that many tools read: 1 turns the reports off.
	DoNotTrackEnv = "DO_NOT_TRACK"
	// DefaultURL is where kdeps.io takes the reports.
	DefaultURL = "https://kdeps.io/api/v1/telemetry"
	// Schema is the version of the form of a Report.
	Schema = 1

	// AnswerYes and AnswerNo are what the person answered.
	AnswerYes = "yes"
	AnswerNo  = "no"

	sendTimeout = 1500 * time.Millisecond
	idBytes     = 16
	dirMode     = 0o700
	fileMode    = 0o600

	exampleMS    = 5210
	exampleSteps = 2

	outcomeOK        = "ok"
	outcomeError     = "error"
	outcomeCancelled = "cancelled"
)

// Report is all that one command sends.
type Report struct {
	Schema int `json:"schema"`
	// Install is a random number of this computer. It is made when the person
	// says yes and deleted when the person says no.
	Install    string `json:"install"`
	Version    string `json:"version"`
	OS         string `json:"os"`
	Arch       string `json:"arch"`
	Command    string `json:"command"`
	DurationMS int64  `json:"duration_ms"`
	// Outcome is ok, error or cancelled.
	Outcome string `json:"outcome"`
	// Failure is the class of the error, one of the fixed names of
	// pkg/events, never its text.
	Failure string `json:"failure,omitempty"`
	// Runs and FailedRuns count the workflow runs of the command.
	Runs       int `json:"runs,omitempty"`
	FailedRuns int `json:"failed_runs,omitempty"`
	// Steps counts the steps of those workflows by type (chat, httpClient).
	Steps map[string]int `json:"steps,omitempty"`
}

// saved is the file ~/.kdeps/telemetry.json.
type saved struct {
	Answer  string `json:"answer"`
	Install string `json:"install,omitempty"`
	Asked   string `json:"asked,omitempty"`
}

// State says whether this process sends reports, and why.
type State struct {
	On bool
	// Why is one sentence for kdeps telemetry.
	Why string
	// Asked is false when the person has not answered yet.
	Asked   bool
	Install string
	URL     string
}

// File is the path of the answer of the person, or "" with no home folder.
func File() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".kdeps", "telemetry.json")
}

func load() saved {
	var s saved
	data, err := os.ReadFile(File())
	if err != nil {
		return saved{}
	}
	if json.Unmarshal(data, &s) != nil || (s.Answer != AnswerYes && s.Answer != AnswerNo) {
		return saved{}
	}
	if s.Answer == AnswerYes && !validInstall(s.Install) {
		return saved{}
	}
	return s
}

func validInstall(id string) bool {
	raw, err := hex.DecodeString(id)
	return err == nil && len(raw) == idBytes
}

// Save writes the answer of the person. Yes makes the install number; no
// deletes it.
func Save(yes bool) error {
	path := File()
	if path == "" {
		return errors.New("there is no home folder to keep the answer in")
	}
	s := saved{Answer: AnswerNo, Asked: time.Now().UTC().Format(time.DateOnly)}
	if yes {
		s.Answer = AnswerYes
		s.Install = load().Install
		if s.Install == "" {
			raw := make([]byte, idBytes)
			if _, err := rand.Read(raw); err != nil {
				return err
			}
			s.Install = hex.EncodeToString(raw)
		}
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if mkErr := os.MkdirAll(filepath.Dir(path), dirMode); mkErr != nil {
		return mkErr
	}
	return os.WriteFile(path, append(data, '\n'), fileMode)
}

// envAnswer reads a variable that turns the reports on or off: "" when it
// says neither.
func envAnswer(name string) string {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "on", "1", "true", AnswerYes:
		return AnswerYes
	case "off", "0", "false", AnswerNo:
		return AnswerNo
	}
	return ""
}

// devBuild reports whether this kdeps is not a release: a build in a checkout
// or a test. It sends only to an address that URLEnv sets.
func devBuild() bool {
	return strings.Contains(version.Version, "dev")
}

// Current is the state of this process. The order is: DO_NOT_TRACK, the
// KDEPS_TELEMETRY variable, offline mode, a CI server, then the answer in
// the file.
func Current() State {
	s := load()
	st := State{Asked: s.Answer != "", Install: s.Install, URL: DefaultURL}
	if u := strings.TrimSpace(os.Getenv(URLEnv)); u != "" {
		st.URL = u
	} else if devBuild() {
		st.Why = "this kdeps is a development build"
		return st
	}
	switch {
	case envAnswer(DoNotTrackEnv) == AnswerYes:
		st.Why = DoNotTrackEnv + " is set"
	case envAnswer(Env) == AnswerNo:
		st.Why = Env + " turns it off"
	case strings.EqualFold(strings.TrimSpace(os.Getenv("KDEPS_OFFLINE_MODE")), "true"):
		st.Why = "KDEPS_OFFLINE_MODE is set"
	case s.Answer == AnswerYes:
		st.On, st.Why = true, "you turned it on"
	case s.Answer == AnswerNo:
		st.Why = "you turned it off"
	default:
		st.Why = "nobody turned it on"
	}
	if st.On && inCI() && envAnswer(Env) != AnswerYes {
		st.On, st.Why = false, "this is a CI server"
	}
	return st
}

// inCI reports whether a CI server runs this process.
func inCI() bool {
	return strings.TrimSpace(os.Getenv("CI")) != ""
}

// CanAsk reports whether kdeps can put the question to the person: nobody
// answered yet, and nothing in the environment decides it.
func CanAsk() bool {
	if devBuild() && strings.TrimSpace(os.Getenv(URLEnv)) == "" {
		return false
	}
	if inCI() || envAnswer(DoNotTrackEnv) == AnswerYes || envAnswer(Env) != "" || File() == "" {
		return false
	}
	return !Current().Asked
}

// Recorder makes the one report of a process: the process runs one command.
// A nil Recorder records and sends nothing.
type Recorder struct {
	mu      sync.Mutex
	report  *Report
	started time.Time
}

type recorderKey struct{}

// NewContext returns parent with a new Recorder in it.
func NewContext(parent context.Context) context.Context {
	return context.WithValue(parent, recorderKey{}, &Recorder{})
}

// From is the Recorder of ctx, or nil when it has none.
func From(ctx context.Context) *Recorder {
	if ctx == nil {
		return nil
	}
	r, _ := ctx.Value(recorderKey{}).(*Recorder)
	return r
}

// Begin starts the report.
func (rec *Recorder) Begin() {
	if rec == nil {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.started = time.Now()
	rec.report = &Report{Schema: Schema, Version: version.Version, OS: runtime.GOOS, Arch: runtime.GOARCH}
}

// NoteRun counts one workflow run: steps is the number of its steps by type,
// and err is how the run ended.
func (rec *Recorder) NoteRun(steps map[string]int, err error) {
	if rec == nil {
		return
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	current := rec.report
	if current == nil {
		return
	}
	current.Runs++
	if err != nil && !errors.Is(err, context.Canceled) {
		current.FailedRuns++
	}
	if current.Runs > 1 {
		return // a server runs one workflow many times: count its steps once
	}
	current.Steps = map[string]int{}
	for name, n := range steps {
		current.Steps[name] = n
	}
}

// Example is a report as Send makes it, for kdeps telemetry to show.
func Example() Report {
	return Report{
		Schema: Schema, Install: "0123456789abcdef0123456789abcdef", Version: version.Version,
		OS: runtime.GOOS, Arch: runtime.GOARCH, Command: "run", DurationMS: exampleMS,
		Outcome: outcomeOK, Runs: 1, Steps: map[string]int{"chat": 1, "httpClient": exampleSteps},
	}
}

// Send sends the report, when the reports are on. command is the name of
// the command in the command tree ("run", "store license"), never what the
// person typed after it. It waits for the answer for a short time only, and a
// failure is silent: a report is never worth an error.
func (rec *Recorder) Send(ctx context.Context, command string, err error) {
	if rec == nil {
		return
	}
	st := Current()
	rec.mu.Lock()
	r := rec.report
	rec.report = nil
	begin := rec.started
	rec.mu.Unlock()
	if r == nil || !st.On || command == "" {
		return
	}
	r.Install, r.Command = st.Install, command
	r.DurationMS = time.Since(begin).Milliseconds()
	switch {
	case err == nil:
		r.Outcome = outcomeOK
	case errors.Is(err, context.Canceled):
		r.Outcome = outcomeCancelled
	default:
		r.Outcome, r.Failure = outcomeError, string(events.ClassifyError(err))
	}
	_ = post(ctx, st.URL, *r)
}

func post(ctx context.Context, url string, r Report) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "kdeps/"+version.Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("the reports address answered %d", resp.StatusCode)
	}
	return nil
}
