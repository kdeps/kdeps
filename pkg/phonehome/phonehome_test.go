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

package phonehome_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/phonehome"
)

// home gives the test a home folder of its own and an environment in which
// nothing decides about the reports.
func home(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	for _, name := range []string{phonehome.Env, phonehome.URLEnv, phonehome.DoNotTrackEnv, "CI", "KDEPS_OFFLINE_MODE"} {
		t.Setenv(name, "")
	}
	return dir
}

// server takes the reports of a test.
func server(t *testing.T, status int) (*httptest.Server, func() []map[string]any) {
	t.Helper()
	var mu sync.Mutex
	var got []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var report map[string]any
		_ = json.Unmarshal(body, &report)
		mu.Lock()
		got = append(got, report)
		mu.Unlock()
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []map[string]any {
		mu.Lock()
		defer mu.Unlock()
		return got
	}
}

func TestCurrent_OffUntilThePersonSaysYes(t *testing.T) {
	home(t)
	t.Setenv(phonehome.URLEnv, "http://127.0.0.1:1/t")
	st := phonehome.Current()
	assert.False(t, st.On)
	assert.False(t, st.Asked)
	assert.Equal(t, "nobody turned it on", st.Why)
	assert.True(t, phonehome.CanAsk())

	require.NoError(t, phonehome.Save(true))
	st = phonehome.Current()
	assert.True(t, st.On)
	assert.True(t, st.Asked)
	assert.Len(t, st.Install, 32)
	assert.Equal(t, "http://127.0.0.1:1/t", st.URL)
	assert.False(t, phonehome.CanAsk(), "the question comes once")

	first := st.Install
	require.NoError(t, phonehome.Save(true))
	assert.Equal(t, first, phonehome.Current().Install, "yes again keeps the number")

	require.NoError(t, phonehome.Save(false))
	st = phonehome.Current()
	assert.False(t, st.On)
	assert.Empty(t, st.Install, "no deletes the number")
	assert.Equal(t, "you turned it off", st.Why)
	assert.False(t, phonehome.CanAsk())

	info, err := os.Stat(phonehome.File())
	require.NoError(t, err)
	if runtime.GOOS != "windows" { // Windows has no such bits: Go shows 0666 for a file
		assert.Zero(t, info.Mode().Perm()&0o077, "only the person reads the file")
	}
}

func TestCurrent_ADevelopmentBuildSendsOnlyToAnAddressThatIsSet(t *testing.T) {
	home(t)
	require.NoError(t, phonehome.Save(true))
	st := phonehome.Current()
	assert.False(t, st.On)
	assert.Equal(t, "this kdeps is a development build", st.Why)
	assert.Equal(t, phonehome.DefaultURL, st.URL)
	assert.False(t, phonehome.CanAsk())
}

func TestCurrent_TheEnvironmentWinsOverYes(t *testing.T) {
	for name, tc := range map[string]struct{ env, value, why string }{
		"do not track": {phonehome.DoNotTrackEnv, "1", "DO_NOT_TRACK is set"},
		"off":          {phonehome.Env, "off", "KDEPS_TELEMETRY turns it off"},
		"zero":         {phonehome.Env, "0", "KDEPS_TELEMETRY turns it off"},
		"offline":      {"KDEPS_OFFLINE_MODE", "true", "KDEPS_OFFLINE_MODE is set"},
		"ci":           {"CI", "true", "this is a CI server"},
	} {
		t.Run(name, func(t *testing.T) {
			home(t)
			t.Setenv(phonehome.URLEnv, "http://127.0.0.1:1/t")
			require.NoError(t, phonehome.Save(true))
			t.Setenv(tc.env, tc.value)
			st := phonehome.Current()
			assert.False(t, st.On)
			assert.Equal(t, tc.why, st.Why)
		})
	}
}

func TestCurrent_OnACIServerOnlyTheVariableTurnsItOn(t *testing.T) {
	home(t)
	t.Setenv(phonehome.URLEnv, "http://127.0.0.1:1/t")
	require.NoError(t, phonehome.Save(true))
	t.Setenv("CI", "true")
	t.Setenv(phonehome.Env, "on")
	assert.True(t, phonehome.Current().On)
	assert.False(t, phonehome.CanAsk())
}

func TestCanAsk_NotWhenTheEnvironmentDecides(t *testing.T) {
	for _, tc := range [][2]string{{"CI", "1"}, {phonehome.DoNotTrackEnv, "1"}, {phonehome.Env, "off"}, {phonehome.Env, "on"}} {
		home(t)
		t.Setenv(phonehome.URLEnv, "http://127.0.0.1:1/t")
		t.Setenv(tc[0], tc[1])
		assert.Falsef(t, phonehome.CanAsk(), "%s=%s", tc[0], tc[1])
	}
}

func TestCurrent_ABrokenFileIsNoAnswer(t *testing.T) {
	dir := home(t)
	t.Setenv(phonehome.URLEnv, "http://127.0.0.1:1/t")
	path := filepath.Join(dir, ".kdeps", "telemetry.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	for _, text := range []string{"{", `{"answer":"maybe"}`, `{"answer":"yes","install":"me@example.com"}`, `{"answer":"yes"}`} {
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
		st := phonehome.Current()
		assert.Falsef(t, st.On, "%s", text)
		assert.Falsef(t, st.Asked, "%s", text)
	}
}

func TestSave_NeedsAHomeFolder(t *testing.T) {
	home(t)
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if phonehome.File() != "" {
		t.Skip("this system finds a home folder in another way")
	}
	require.Error(t, phonehome.Save(true))
	assert.False(t, phonehome.CanAsk())
}

func TestSave_FailsWhenTheFolderIsAFile(t *testing.T) {
	dir := home(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".kdeps"), []byte("x"), 0o600))
	require.Error(t, phonehome.Save(false))
}

func TestSend_TheReportHoldsOnlyTheNamedFields(t *testing.T) {
	rec := phonehome.From(phonehome.NewContext(context.Background()))
	home(t)
	srv, got := server(t, http.StatusNoContent)
	t.Setenv(phonehome.URLEnv, srv.URL)
	require.NoError(t, phonehome.Save(true))

	rec.Begin()
	rec.NoteRun(map[string]int{"chat": 2, "httpClient": 1}, nil)
	rec.NoteRun(map[string]int{"chat": 2, "httpClient": 1}, errors.New("boom"))
	rec.NoteRun(nil, context.Canceled)
	rec.Send(context.Background(), "run", nil)

	reports := got()
	require.Len(t, reports, 1)
	r := reports[0]
	assert.Equal(t, phonehome.Current().Install, r["install"])
	assert.InDelta(t, 1, r["schema"], 0)
	assert.Equal(t, "run", r["command"])
	assert.Equal(t, "ok", r["outcome"])
	assert.InDelta(t, 3, r["runs"], 0)
	assert.InDelta(t, 1, r["failed_runs"], 0)
	assert.Equal(t, map[string]any{"chat": 2.0, "httpClient": 1.0}, r["steps"], "the steps of a server count once")
	allowed := map[string]bool{
		"schema": true, "install": true, "version": true, "os": true, "arch": true, "command": true,
		"duration_ms": true, "outcome": true, "failure": true, "runs": true, "failed_runs": true, "steps": true,
	}
	for key := range r {
		assert.Truef(t, allowed[key], "the report has a field %q that the docs do not name", key)
	}

	rec.Send(context.Background(), "run", nil)
	assert.Len(t, got(), 1, "one report for each Begin")
}

func TestSend_AnErrorSendsItsClassAndNotItsText(t *testing.T) {
	rec := phonehome.From(phonehome.NewContext(context.Background()))
	home(t)
	srv, got := server(t, http.StatusNoContent)
	t.Setenv(phonehome.URLEnv, srv.URL)
	require.NoError(t, phonehome.Save(true))

	rec.Begin()
	rec.Send(context.Background(), "run", errors.New("open /home/joel/secret/workflow.yaml: validation failed"))
	rec.Begin()
	rec.Send(context.Background(), "test", context.Canceled)

	reports := got()
	require.Len(t, reports, 2)
	assert.Equal(t, "error", reports[0]["outcome"])
	assert.NotEmpty(t, reports[0]["failure"])
	raw, err := json.Marshal(reports[0])
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "secret")
	assert.Equal(t, "cancelled", reports[1]["outcome"])
	assert.NotContains(t, reports[1], "failure")
}

func TestSend_NothingWhenOffOrNotBegun(t *testing.T) {
	rec := phonehome.From(phonehome.NewContext(context.Background()))
	home(t)
	srv, got := server(t, http.StatusNoContent)
	t.Setenv(phonehome.URLEnv, srv.URL)

	rec.Begin()
	rec.Send(context.Background(), "run", nil) // nobody said yes
	require.NoError(t, phonehome.Save(true))
	rec.NoteRun(map[string]int{"chat": 1}, nil) // not begun: no panic
	rec.Send(context.Background(), "run", nil)  // not begun
	rec.Begin()
	rec.Send(context.Background(), "", nil) // a command that sends none
	t.Setenv(phonehome.Env, "off")
	rec.Begin()
	rec.Send(context.Background(), "run", nil)
	assert.Empty(t, got())
}

func TestSend_AFailureIsSilent(t *testing.T) {
	rec := phonehome.From(phonehome.NewContext(context.Background()))
	home(t)
	srv, got := server(t, http.StatusInternalServerError)
	t.Setenv(phonehome.URLEnv, srv.URL)
	require.NoError(t, phonehome.Save(true))
	rec.Begin()
	rec.Send(context.Background(), "run", nil)
	assert.Len(t, got(), 1)

	for _, url := range []string{"http://127.0.0.1:1/closed", "://not a url"} {
		t.Setenv(phonehome.URLEnv, url)
		rec.Begin()
		rec.Send(context.Background(), "run", nil)
	}
}

func TestSend_ACancelledProcessStillSends(t *testing.T) {
	rec := phonehome.From(phonehome.NewContext(context.Background()))
	home(t)
	srv, got := server(t, http.StatusNoContent)
	t.Setenv(phonehome.URLEnv, srv.URL)
	require.NoError(t, phonehome.Save(true))
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Ctrl+C ended the command
	rec.Begin()
	rec.Send(ctx, "run", context.Canceled)
	assert.Len(t, got(), 1)
}

func TestExample_IsAReportOfThisKdeps(t *testing.T) {
	ex := phonehome.Example()
	assert.Equal(t, phonehome.Schema, ex.Schema)
	assert.Len(t, ex.Install, 32)
	assert.Equal(t, "run", ex.Command)
}

func TestRecorder_NilRecordsNothing(t *testing.T) {
	var rec *phonehome.Recorder
	rec.Begin()
	rec.NoteRun(map[string]int{"chat": 1}, nil)
	rec.Send(context.Background(), "run", nil)
	assert.Nil(t, phonehome.From(context.Background()))
}
