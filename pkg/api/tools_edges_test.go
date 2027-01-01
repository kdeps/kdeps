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

package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/later"
)

func TestLater_WrongArguments(t *testing.T) {
	t.Cleanup(later.InMemory())
	ctx := WithCaller(t.Context(), Caller{Name: "shop", Later: []string{"jobs"}})
	for want, args := range map[string]map[string]any{
		"timezone":       {"at": "in 1 hour", "text": "a", "timezone": "Mars/Base"},
		"until: ":        {"at": "in 1 hour", "text": "a", "repeat": "daily", "until": "someday"},
		"the most is":    {"at": "in 1 hour", "text": strings.Repeat("a", laterTextMax+1)},
		"give text or e": {"at": "in 1 hour"},
	} {
		_, err := LaterAdd(ctx, args)
		require.ErrorContains(t, err, want)
	}
	_, err := LaterList(ctx, map[string]any{"timezone": "Mars/Base"})
	require.ErrorContains(t, err, "Mars/Base")
	_, err = LaterCancel(t.Context(), map[string]any{"id": "x"})
	require.ErrorContains(t, err, "only a step or a chat")

	// A time of the day that is over is the one of tomorrow.
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	out, err := laterAdd(ctx, map[string]any{"at": "09:00", "text": "a", "timezone": "UTC"}, now)
	require.NoError(t, err)
	assert.Contains(t, out["at"], "2027-01-02T09:00")
	out, err = laterAdd(ctx, map[string]any{"at": "13:00", "text": "a", "repeat": "daily"}, now)
	require.NoError(t, err)
	assert.NotContains(t, out, "until")

	// A conversation has a most.
	chat := WithChat(ctx, "ann")
	for i := range laterChatMost {
		_, err = LaterAdd(chat, map[string]any{"at": "in 1 hour", "id": strconv.Itoa(i)})
		require.NoError(t, err)
	}
	_, err = LaterAdd(chat, map[string]any{"at": "in 1 hour", "text": "one more"})
	require.ErrorContains(t, err, "cancel one first")
	_, err = LaterAdd(WithChat(ctx, "bob"), map[string]any{"at": "in 1 hour", "text": "a"})
	require.NoError(t, err, "another conversation has its own number")

	assert.Equal(t, []string{"listen-0", "b"}, laterListeners(&domain.Workflow{Settings: domain.WorkflowSettings{
		Input: &domain.InputConfig{
			Listen: []domain.ListenSpec{
				{Later: &domain.ListenLaterSpec{}},
				{ID: "b", Later: &domain.ListenLaterSpec{}},
			},
		},
	}}))
}

// Jobs that cannot be read are not replaced.
func TestLater_DamagedFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := later.Dir()
	if dir == "" {
		t.Skip("the jobs of a test are in memory")
	}
	ctx := WithChat(WithCaller(t.Context(), Caller{Name: "damaged shop", Later: []string{"jobs"}}), "ann")
	_, err := LaterAdd(ctx, map[string]any{"at": "in 1 hour", "text": "a", "id": "x"})
	require.NoError(t, err)
	files, err := filepath.Glob(filepath.Join(dir, "damaged*"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		require.NoError(t, os.WriteFile(file, []byte("{{{"), 0o600))
		t.Cleanup(func() { _ = os.Remove(file) })
	}
	for name, call := range map[string]func(context.Context, map[string]any) (string, error){
		"add": LaterAdd, "list": LaterList, "cancel": LaterCancel,
	} {
		_, err = call(ctx, map[string]any{"at": "in 1 hour", "text": "a", "id": "x"})
		require.Error(t, err, name)
	}
	_, err = LaterAdd(WithCaller(t.Context(), Caller{Name: "damaged shop", Later: []string{"jobs"}}),
		map[string]any{"at": "in 1 hour", "text": "a"})
	require.Error(t, err)
	text, err := os.ReadFile(files[0])
	require.NoError(t, err)
	assert.Equal(t, "{{{", string(text))
}

// A calendar server that fails at the nth request gives an error, and no
// event is there twice.
func TestCalendarServer_FailsOnTheWay(t *testing.T) {
	s := startCalendarServer(t)
	good := os.Getenv("CALDAV_URL")
	write := map[string]any{"calendar": "caldav:Work", "id": "a", "title": "A", "start": "2027-03-21T10:00"}
	for _, tool := range []string{"write", "read"} {
		failed := 0
		for stop := 1; ; stop++ {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if requests++; requests >= stop {
					http.Error(w, "broken", http.StatusInternalServerError)
					return
				}
				s.ServeHTTP(w, r)
			}))
			t.Setenv("CALDAV_URL", server.URL)
			var err error
			if tool == "write" {
				_, err = CalendarWrite(t.Context(), write)
			} else {
				_, err = CalendarRead(t.Context(), map[string]any{"from": "2027-03-20", "to": "2027-04-03"})
			}
			server.Close()
			if err == nil {
				break
			}
			failed++
			require.Less(t, stop, 30)
		}
		assert.Positive(t, failed, tool)
	}
	assert.Len(t, s.files, 1)
	t.Setenv("CALDAV_URL", good)

	// Somebody else is faster, and then the server fails.
	gone := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			s.race = func() {
				s.files["/cal/Work/a.ics"] += "\n"
				t.Setenv("CALDAV_PASSWORD", "pw")
			}
			s.ServeHTTP(w, r)
			s.files = nil
			return
		}
		if s.files == nil {
			http.Error(w, "broken", http.StatusInternalServerError)
			return
		}
		s.ServeHTTP(w, r)
	}))
	t.Cleanup(gone.Close)
	t.Setenv("CALDAV_URL", gone.URL)
	_, err := CalendarWrite(t.Context(), map[string]any{"id": "a", "title": "B"})
	require.Error(t, err)
}

func TestCalendarAddress_Errors(t *testing.T) {
	for _, answer := range []func(http.ResponseWriter){
		func(w http.ResponseWriter) { _, _ = w.Write(make([]byte, calendarMaxBytes+1)) },
		func(w http.ResponseWriter) { w.Header().Set("Content-Length", "99"); _, _ = w.Write([]byte("x")) },
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { answer(w) }))
		_, err := CalendarRead(t.Context(), map[string]any{"calendar": server.URL})
		require.Error(t, err)
		server.Close()
	}
	_, isAddress := calendarAddress("mailto://a")
	assert.False(t, isAddress)
	_, err := CalendarFree(t.Context(), map[string]any{"calendar": "a.ics", "weekdays": []any{1}})
	require.Error(t, err)
}

// Files outside the workspace stay closed for each tool with a path.
func TestTools_OutsideTheWorkspace(t *testing.T) {
	t.Setenv(envWorkspaceRoot, t.TempDir())
	outside := "/proc/outside"
	for name, call := range map[string]func() (string, error){
		"compare": func() (string, error) {
			return CompareFiles(t.Context(), map[string]any{"old_path": outside, "new_path": outside})
		},
		"read": func() (string, error) { return CalendarRead(t.Context(), map[string]any{"calendar": outside + ".ics"}) },
		"write": func() (string, error) {
			return CalendarWrite(t.Context(), map[string]any{"calendar": outside + ".ics", "title": "x", "start": "2027-01-04"})
		},
		"zip": func() (string, error) {
			return ArchiveWrite(t.Context(), map[string]any{"file_path": "a.zip", "sources": outside})
		},
		"code": func() (string, error) { return QRRead(t.Context(), map[string]any{"file_path": outside + ".png"}) },
	} {
		_, err := call()
		require.Error(t, err, name)
	}
}

type fullMemory struct{}

func (fullMemory) Set(string, string) error  { return errors.New("full") }
func (fullMemory) Delete(string) error       { return errors.New("closed") }
func (fullMemory) Search(string) []MemoryHit { return nil }

func TestMemory_Errors(t *testing.T) {
	ctx := WithMemory(t.Context(), MemoryOpts{Store: fullMemory{}})
	_, err := MemoryDelete(ctx, map[string]any{"key": "a"})
	require.ErrorContains(t, err, "closed")
	_, err = MemorySave(ctx, map[string]any{"key": "a", "value": "b"})
	require.ErrorContains(t, err, "full")
	out, err := MemorySearch(ctx, map[string]any{"query": "a"})
	require.NoError(t, err)
	assert.Equal(t, memoryNoneFound, out)
	assert.True(t, strings.HasPrefix(cutMemoryValue("aéé", 2), "a"))
	assert.NotContains(t, cutMemoryValue("aéé", 2), "\xc3")
}

func TestSearchLocal_Folders(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "a.txt"), []byte("needle"), 0o600))
	out, err := SearchLocal(
		WithSearch(t.Context(), SearchOpts{Roots: []string{folder}}),
		map[string]any{"query": "needle"},
	)
	require.NoError(t, err)
	assert.Contains(t, out, "a.txt")
	none := filepath.Join(folder, "none")
	out, err = SearchLocal(
		WithSearch(t.Context(), SearchOpts{Roots: []string{folder, none}}),
		map[string]any{"query": "needle"},
	)
	require.NoError(t, err)
	assert.Contains(t, out, "a.txt")
}

func TestArguments_Forms(t *testing.T) {
	assert.Equal(t, []string{"a"}, stringListArg(map[string]any{"a": []string{"a"}}, "a"))
	assert.Equal(t, map[string]string{"a": "b"}, execEnv(map[string]any{argEnv: map[string]string{"a": "b"}}))
	assert.Empty(t, pagesText(nil))
	assert.Equal(t, "list", kindOf([]any{}))
	assert.Equal(t, dataAnswerBytes+1, jsonSize(make(chan int)))
	assert.NotEmpty(t, compactJSON(make(chan int)))
	assert.Equal(t, 3, outline(3, 1))
	assert.True(t, retryHasAttempts(3))
	assert.Equal(t, 3, textDurations(3))
	assert.Nil(t, resultRows(3))
	format, err := dataFormat("ndjson", "", "")
	require.NoError(t, err)
	assert.Equal(t, formatJSONL, format)
	_, _, err = cropArg(map[string]any{"crop": "text"})
	require.Error(t, err)
	_, err = objectArg[domain.HTTPCacheConfig](map[string]any{"a": map[string]any{"b": make(chan int)}}, "a")
	require.Error(t, err)
	for _, key := range []string{argCache, argTLS} {
		_, err = HTTPRequest(t.Context(), map[string]any{"url": "http://127.0.0.1:1", key: []any{1}})
		require.Error(t, err, key)
	}
	notFolder := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(notFolder, nil, 0o600))
	_, err = RunEmbedding(t.Context(), nil, "index", map[string]any{argDocuments: "[", "text": "a"})
	require.Error(t, err)
	_, err = RunEmbedding(t.Context(), nil, "index", map[string]any{
		argKeep: 3, "text": "a", argRerankTopN: 2, argEmbedDBPath: filepath.Join(notFolder, "a.db"),
	})
	require.Error(t, err)
	_, err = marshalIndent(make(chan int))
	require.Error(t, err)
	folder := t.TempDir()
	assert.Equal(t, folder, inFolder("b", folder))
	assert.Equal(t, filepath.Join("/p", "a"), projectPath(WithCaller(t.Context(), Caller{Dir: "/p"}), "a"))
}

// The error of a tool without its keys names each of them.
func TestEnvUnset(t *testing.T) {
	t.Setenv("KDEPS_TEST_SET", "x")
	err := envUnsetError("my_tool", map[string][]string{
		"a": {"KDEPS_NO_A", "secret:no_a"}, "b": {"KDEPS_TEST_SET"}, "c": {"KDEPS_NO_C"},
	})
	require.ErrorContains(t, err, "set KDEPS_NO_A or the vault secret no_a; and KDEPS_NO_C")
	assert.NotContains(t, err.Error(), "KDEPS_TEST_SET")
	assert.NotContains(t, (&EnvUnsetError{Tool: "x"}).Error(), "set ;")
	assert.Equal(t, []string{"MY_DB"}, DeclaredSpec{SQL: &SQLToolSpec{DSN: "MY_DB"}}.EnvNames())
}

func TestDeclaredAudio_Errors(t *testing.T) {
	const bad = `{{index .args.none 3}}`
	for _, spec := range []AudioSpec{
		{MaxMB: bad}, {MaxSeconds: bad}, {MaxSeconds: "x"}, {Output: bad}, {},
	} {
		spec.Param, spec.Reads = "file", []string{"wav"}
		_, err := spec.run(
			t.Context(),
			declaredRenderer{name: "my_tool", data: map[string]any{"args": map[string]any{}}},
			map[string]any{"file": filepath.Join(t.TempDir(), "none.wav")},
			1,
			nil,
		)
		require.ErrorContains(t, err, "my_tool")
	}
}

func TestDatabaseSetup_Errors(t *testing.T) {
	wf := databaseWorkflow(t, map[string]string{"1.sql": "CREATE TABLE a (b)"})
	db := wf.Databases["main"]
	_, err := setupFiles(wf.Dir, db)
	require.NoError(t, err)
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		file := filepath.Join(wf.Dir, "db", "1.sql")
		require.NoError(t, os.Chmod(file, 0))
		_, err = PrepareDatabases(t.Context(), wf)
		require.ErrorContains(t, err, "1.sql")
		require.Error(t, checkDatabase(t.Context(), wf, "main", nil, nil))
		require.NoError(t, os.Chmod(file, 0o600))
		require.NoError(t, os.Chmod(filepath.Join(wf.Dir, "db"), 0))
		_, err = PrepareDatabases(t.Context(), wf)
		require.Error(t, err)
		require.NoError(t, os.Chmod(filepath.Join(wf.Dir, "db"), 0o700))
	}
	_, _, err = runSetup(t.Context(), "sqlite://"+t.TempDir(), nil)
	require.Error(t, err)
}
