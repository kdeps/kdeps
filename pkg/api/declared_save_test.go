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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func serveBody(t *testing.T, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestDeclaredHTTP_SavesTheBody(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("TMP", os.Getenv("TMPDIR"))
	registerUnitDeclared(t, "unit_sound", map[string]domain.ToolParam{"out": {Type: "string"}},
		DeclaredSpec{HTTP: &HTTPToolSpec{
			Method: "GET", URL: serveBody(t, "RIFF\x00\x01"),
			Save: &SaveSpec{Path: "{{.args.out}}", Ext: ".wav"},
		}})

	old := filepath.Join(os.TempDir(), mediaDirName, "old.wav")
	require.NoError(t, os.MkdirAll(filepath.Dir(old), 0o750))
	require.NoError(t, os.WriteFile(old, []byte("x"), 0o600))
	require.NoError(t, os.Chtimes(old, time.Now(), time.Now().Add(-2*mediaKeep)))

	path, err := CallTool(t.Context(), "unit_sound", map[string]any{})
	require.NoError(t, err)
	require.Equal(t, ".wav", filepath.Ext(path))
	require.Equal(t, mediaDirName, filepath.Base(filepath.Dir(path)))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "RIFF\x00\x01", string(data))
	require.NoFileExists(t, old)

	named := filepath.Join(t.TempDir(), "new", "a.wav")
	path, err = CallTool(t.Context(), "unit_sound", map[string]any{"out": named})
	require.NoError(t, err)
	require.Equal(t, named, path)
	require.FileExists(t, named)

	t.Setenv(envWorkspaceRoot, t.TempDir())
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	_, err = CallTool(t.Context(), "unit_sound", map[string]any{"out": filepath.Join(home, "a.wav")})
	require.ErrorContains(t, err, "escapes workspace root")
}

func TestDeclaredHTTP_SavesBase64(t *testing.T) {
	out := filepath.Join(t.TempDir(), "a.png")
	picture := func(body string) DeclaredSpec {
		return DeclaredSpec{HTTP: &HTTPToolSpec{
			Method: "GET", URL: serveBody(t, body),
			Save: &SaveSpec{Path: out, Base64: `{{get .response "data" 0 "b64_json"}}`},
		}}
	}
	registerUnitDeclared(t, "unit_picture", nil, picture(`{"data":[{"b64_json":"aGk="}]}`))
	_, err := CallTool(t.Context(), "unit_picture", nil)
	require.NoError(t, err)
	data, err := os.ReadFile(out)
	require.NoError(t, err)
	require.Equal(t, "hi", string(data))

	registerUnitDeclared(t, "unit_no_picture", nil, picture(`{"data":[]}`))
	_, err = CallTool(t.Context(), "unit_no_picture", nil)
	require.ErrorContains(t, err, "sent no content")

	registerUnitDeclared(t, "unit_bad_picture", nil, picture(`{"data":[{"b64_json":"%%"}]}`))
	_, err = CallTool(t.Context(), "unit_bad_picture", nil)
	require.ErrorContains(t, err, "not base64")
}

func TestDeclaredExec_SaveAndHelp(t *testing.T) {
	out := filepath.Join(t.TempDir(), "o.txt")
	params := map[string]domain.ToolParam{"pkg": {Type: "string"}}
	spec := DeclaredSpec{Exec: &ExecToolSpec{
		Command: "go", Args: []string{"list", "-o={{.save}}", "{{.args.pkg}}"},
		Save: &SaveSpec{Path: out},
		Help: []ExecToolHelp{{Match: "flag provided but not defined", Text: "about {{.args.pkg}}"}},
	}}
	require.NoError(t, spec.Exec.Validate())
	registerUnitDeclared(t, "unit_exec_help", params, spec)
	_, err := CallTool(t.Context(), "unit_exec_help", map[string]any{"pkg": "fmt"})
	require.ErrorContains(t, err, "about fmt")

	spec.Exec.Help[0].Replace = true
	registerUnitDeclared(t, "unit_exec_replace", params, spec)
	_, err = CallTool(t.Context(), "unit_exec_replace", map[string]any{"pkg": "fmt"})
	require.EqualError(t, err, "unit_exec_replace: go: exit status 2: about fmt")

	registerUnitDeclared(t, "unit_exec_save", nil, DeclaredSpec{Exec: &ExecToolSpec{
		Command: "go", Args: []string{"version"}, Save: &SaveSpec{Path: out},
	}})
	path, err := CallTool(t.Context(), "unit_exec_save", nil)
	require.NoError(t, err)
	require.Equal(t, out, path)

	noMatch := &ExecToolSpec{Command: "go", Help: []ExecToolHelp{{Text: "x"}}}
	require.ErrorContains(t, noMatch.Validate(), "needs match")
}

func TestDeclaredHTTP_RequireAndEnum(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer srv.Close()
	registerUnitDeclared(t, "unit_require",
		map[string]domain.ToolParam{"backend": {Type: "string", Enum: []string{"a", "b"}, Default: "a"}},
		DeclaredSpec{HTTP: &HTTPToolSpec{
			Method: "GET", URL: srv.URL, Require: `{{if eq .args.backend "a"}}a needs A_KEY{{end}}`,
		}})
	_, err := CallTool(t.Context(), "unit_require", nil)
	require.EqualError(t, err, "unit_require: a needs A_KEY")
	_, err = CallTool(t.Context(), "unit_require", map[string]any{"backend": "c"})
	require.EqualError(t, err, "unit_require: backend must be one of a, b, not c")
	require.False(t, called, "nothing is sent")
	_, err = CallTool(t.Context(), "unit_require", map[string]any{"backend": "b"})
	require.NoError(t, err)
	require.True(t, called)
}

func TestDeclaredExec_FindsTheFilesOfTheProject(t *testing.T) {
	project := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(project, "a.txt"), []byte("x"), 0o600))
	t.Chdir(t.TempDir())
	args := map[string]any{"file": "a.txt", "other": "gone.txt"}
	ctx := WithCaller(t.Context(), Caller{Dir: project})
	require.NoError(t, resolvePaths(ctx, "unit", []string{"file", "other"}, args))
	require.Equal(t, filepath.Join(project, "a.txt"), args["file"])
	require.Equal(t, "gone.txt", args["other"])
}
