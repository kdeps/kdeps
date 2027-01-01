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

package replay

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func open(t *testing.T) *Store {
	t.Helper()
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	return Open(t.TempDir())
}

func TestStore_KeepsTheLastRequests(t *testing.T) {
	s := open(t)
	list, err := s.List()
	require.NoError(t, err)
	assert.Empty(t, list)

	at := time.Now().Add(-8 * 24 * time.Hour)
	s.now = func() time.Time { return at }
	require.NoError(t, s.Save(s.New("shop", Request{ID: "old-one"})))
	at = time.Now()
	for i := range Keep + 2 {
		at = at.Add(time.Second)
		r := s.New("shop", Request{ID: "request-" + strconv.Itoa(i), Method: "POST", Path: "/x"})
		r.Put(Step{ID: "a", Outputs: map[string]json.RawMessage{"a": json.RawMessage("1")}})
		r.Put(Step{ID: "a", Outputs: map[string]json.RawMessage{"a": json.RawMessage("2")}})
		require.NoError(t, s.Save(r))
	}
	list, err = s.List()
	require.NoError(t, err)
	require.Len(t, list, Keep)
	assert.Equal(t, "request-21", list[0].Request.ID)
	require.Len(t, list[0].Steps, 1)
	assert.JSONEq(t, "2", string(list[0].Step("a").Outputs["a"]))
	assert.Nil(t, list[0].Step("b"))
	assert.FileExists(t, s.File(list[0]))

	require.NoError(t, os.WriteFile(s.File(list[0]), []byte("{"), 0o600))
	list, err = s.List()
	require.NoError(t, err)
	assert.Len(t, list, Keep-1, "one that cannot be read is left out")
}

func TestStore_FilesAndLargeBodies(t *testing.T) {
	s := open(t)
	up := filepath.Join(t.TempDir(), "scan.pdf")
	require.NoError(t, os.WriteFile(up, []byte("pdf"), 0o600))
	r := s.New("shop", Request{Files: []File{{Name: "a.pdf", FieldName: "file", Path: up}, {Name: "none"}}})
	require.NoError(t, s.KeepFiles(r))
	require.NoError(t, os.Remove(up))
	data, err := os.ReadFile(r.Request.Files[0].Path)
	require.NoError(t, err)
	assert.Equal(t, "pdf", string(data))
	r.Request.RawBody = string(bytes.Repeat([]byte("x"), MaxValue+1))
	require.ErrorIs(t, s.Save(r), ErrTooLarge)
	assert.NoFileExists(t, r.Request.Files[0].Path)
	r.Request.Files[0].Path = up
	assert.Error(t, s.KeepFiles(r))
}

func TestFind(t *testing.T) {
	list := []*Record{{Request: Request{ID: "3d6343b8-1"}}, {Request: Request{ID: "99ab"}}}
	for ref, want := range map[string]int{"1": 0, "2": 1, "3d63": 0, "99ab": 1} {
		r, err := Find(list, ref)
		require.NoError(t, err, ref)
		assert.Same(t, list[want], r, ref)
	}
	for _, ref := range []string{"0", "3", "3d", "nothing"} {
		_, err := Find(list, ref)
		assert.ErrorContains(t, err, "kdeps replay --list", ref)
	}
}

func TestRecord_InWords(t *testing.T) {
	for want, r := range map[string]Record{
		"one run, completed":                    {Request: Request{Empty: true}},
		"event of bot, failed in step a":        {Request: Request{Event: true, Path: "/listen/bot"}, Failed: "a", Error: "x"},
		"POST /x, failed before its first step": {Request: Request{Method: "POST", Path: "/x"}, Error: "x"},
		"POST /x, ran until step a":             {Request: Request{Method: "POST", Path: "/x"}, Until: "a"},
	} {
		assert.Equal(t, want, r.Title()+", "+r.Result())
	}
}

func TestOffAndSafeHeaders(t *testing.T) {
	for value, off := range map[string]bool{"": false, "true": false, "false": true, "0": true, "x": false} {
		t.Setenv(OffEnv, value)
		assert.Equal(t, off, Off(), value)
	}
	assert.Equal(t, map[string]string{"X-Trace": "a"},
		SafeHeaders(map[string]string{"X-Trace": "a", "Authorization": "b", "Cookie": "c", "X-Api-Key": "d"}))
}
