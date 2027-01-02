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

package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/phonehome"
)

// telemetryHome gives the test a home folder with no answer and an address
// for the reports, and returns a host with a terminal or not.
func telemetryHome(t *testing.T, terminal bool, url string) telemetryHost {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	for _, name := range []string{phonehome.Env, phonehome.DoNotTrackEnv, "CI", "KDEPS_OFFLINE_MODE"} {
		t.Setenv(name, "")
	}
	t.Setenv(phonehome.URLEnv, url)
	return telemetryHost{
		terminal:   func() bool { return terminal },
		executable: func() (string, error) { return filepath.Join(dir, "kdeps"), nil },
	}
}

func runTelemetry(t *testing.T, args ...string) (string, error) {
	t.Helper()
	c := newTelemetryCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	c.SilenceUsage = true
	err := c.Execute()
	return out.String(), err
}

func TestTelemetryCmd_ShowsAndChangesTheState(t *testing.T) {
	telemetryHome(t, false, "http://127.0.0.1:1/t")
	out, err := runTelemetry(t)
	require.NoError(t, err)
	assert.Contains(t, out, "Usage reports: off (nobody turned it on)")
	assert.Contains(t, out, `"command": "run"`)
	assert.Contains(t, out, "kdeps telemetry on")
	assert.NotContains(t, out, "Sent to:")

	out, err = runTelemetry(t, "on")
	require.NoError(t, err)
	assert.Contains(t, out, "Usage reports: on (you turned it on)")
	assert.Contains(t, out, "Sent to:       http://127.0.0.1:1/t")
	assert.Contains(t, out, "Install:       "+phonehome.Current().Install)

	out, err = runTelemetry(t, "off")
	require.NoError(t, err)
	assert.Contains(t, out, "Usage reports: off (you turned it off)")

	_, err = runTelemetry(t, "maybe")
	require.Error(t, err)
	_, err = runTelemetry(t, "on", "off")
	require.Error(t, err)
}

func TestTelemetryCmd_SaveFails(t *testing.T) {
	telemetryHome(t, false, "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if phonehome.File() != "" {
		t.Skip("this system finds a home folder in another way")
	}
	_, err := runTelemetry(t, "on")
	require.Error(t, err)
	out, err := runTelemetry(t)
	require.NoError(t, err)
	assert.NotContains(t, out, "Answer kept in")
}

func TestAskTelemetry(t *testing.T) {
	for name, tc := range map[string]struct {
		answer string
		on     bool
		says   string
	}{
		"yes":   {"y\n", true, "The reports are on"},
		"word":  {"YES\n", true, "The reports are on"},
		"no":    {"n\n", false, "The reports stay off"},
		"enter": {"\n", false, "The reports stay off"},
		"eof":   {"", false, "The reports stay off"},
	} {
		t.Run(name, func(t *testing.T) {
			host := telemetryHome(t, true, "http://127.0.0.1:1/t")
			var out bytes.Buffer
			host.ask("run", strings.NewReader(tc.answer), &out)
			assert.Contains(t, out.String(), "Send the reports? [y/N]")
			assert.Contains(t, out.String(), tc.says)
			st := phonehome.Current()
			assert.Equal(t, tc.on, st.On)
			assert.True(t, st.Asked)

			out.Reset()
			host.ask("run", strings.NewReader("y\n"), &out)
			assert.Empty(t, out.String(), "kdeps asks once")
			assert.Equal(t, tc.on, phonehome.Current().On)
		})
	}
}

func TestAskTelemetry_NotAsked(t *testing.T) {
	t.Run("no terminal", func(t *testing.T) {
		host := telemetryHome(t, false, "http://127.0.0.1:1/t")
		var out bytes.Buffer
		host.ask("run", strings.NewReader("y\n"), &out)
		assert.Empty(t, out.String())
		assert.False(t, phonehome.Current().Asked)
	})
	t.Run("another command", func(t *testing.T) {
		host := telemetryHome(t, true, "http://127.0.0.1:1/t")
		var out bytes.Buffer
		host.ask("validate", strings.NewReader("y\n"), &out)
		assert.Empty(t, out.String())
	})
	t.Run("a CI server", func(t *testing.T) {
		host := telemetryHome(t, true, "http://127.0.0.1:1/t")
		t.Setenv("CI", "true")
		var out bytes.Buffer
		host.ask("run", strings.NewReader("y\n"), &out)
		assert.Empty(t, out.String())
	})
	t.Run("a development build", func(t *testing.T) {
		host := telemetryHome(t, true, "")
		var out bytes.Buffer
		host.ask("run", strings.NewReader("y\n"), &out)
		assert.Empty(t, out.String())
	})
	t.Run("the answer cannot be saved", func(t *testing.T) {
		host := telemetryHome(t, true, "http://127.0.0.1:1/t")
		require.NoError(t, os.WriteFile(filepath.Join(os.Getenv("HOME"), ".kdeps"), []byte("x"), 0o600))
		var out bytes.Buffer
		host.ask("run", strings.NewReader("y\n"), &out)
		assert.NotContains(t, out.String(), "The reports are on")
		assert.False(t, phonehome.Current().Asked)
	})
}

func TestTelemetryCommand_NamesComeFromTheCommandTree(t *testing.T) {
	root := NewRootCmd()
	find := func(args ...string) string {
		c, _, err := root.Find(args)
		require.NoError(t, err)
		return telemetryCommand(c)
	}
	assert.Equal(t, "run", find("run", "/home/me/secret/workflow.yaml"))
	assert.Equal(t, "run", find("/home/me/secret/workflow.yaml"), "kdeps [path] is a run")
	assert.Equal(t, "new", find("new", "my-secret-agent"))
	assert.Equal(t, "store license", find("store", "license"))
	assert.Empty(t, find("telemetry", "on"))
	assert.Empty(t, find("completion", "bash"))
	assert.Empty(t, find("model-guard"))
	assert.Empty(t, telemetryCommand(nil))
}

func TestTelemetryRuns(t *testing.T) {
	root := NewRootCmd()
	for line, want := range map[string]bool{
		"":                      false, // the help
		"--version":             false,
		"-v":                    false,
		"--help":                false,
		"--upgrade":             false,
		"new --help":            false,
		"new my-agent":          true,
		"run":                   true,
		"run --dev":             true,
		"run -- --help":         true,
		"./workflow.yaml --dev": true,
	} {
		target, rest, err := root.Find(strings.Fields(line))
		require.NoError(t, err)
		assert.Equal(t, want, telemetryRuns(target, rest), "kdeps "+line)
	}
}

func TestStartTelemetry_SendsOneReportOfTheCommand(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	host := telemetryHome(t, false, srv.URL)
	require.NoError(t, phonehome.Save(true))

	root := NewRootCmd()
	ctx := phonehome.NewContext(context.Background())
	send := host.start(ctx, root, []string{"validate", "/home/me/secret/workflow.yaml"})
	ran, _, err := root.Find([]string{"validate", "/home/me/secret/workflow.yaml"})
	require.NoError(t, err)
	send(ran, nil)

	require.Len(t, bodies, 1)
	var report map[string]any
	require.NoError(t, json.Unmarshal([]byte(bodies[0]), &report))
	assert.Equal(t, "validate", report["command"])
	assert.NotContains(t, bodies[0], "secret")

	// kdeps telemetry itself, and an unknown command, send none.
	tel, _, err := root.Find([]string{"telemetry"})
	require.NoError(t, err)
	host.start(ctx, root, []string{"telemetry"})(tel, nil)
	host.start(ctx, root, []string{"--no-such-flag"})(nil, nil)
	host.start(context.Background(), root, []string{"validate"})(ran, nil) // no Recorder
	assert.Len(t, bodies, 1)
}

func TestStartTelemetry_AProgramMadeByKdepsBuildSendsNone(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))
	defer srv.Close()
	host := telemetryHome(t, true, srv.URL)
	require.NoError(t, phonehome.Save(true))
	host.executable = func() (string, error) { return writeEmbeddedTestBinary(t, t.TempDir()), nil }

	root := NewRootCmd()
	ran, _, err := root.Find([]string{"run"})
	require.NoError(t, err)
	host.start(phonehome.NewContext(context.Background()), root, []string{"run"})(ran, nil)
	assert.Zero(t, calls)
}

func TestProcessTelemetryHost(t *testing.T) {
	host := processTelemetryHost()
	assert.False(t, host.terminal(), "a test has no terminal")
	exe, err := host.executable()
	require.NoError(t, err)
	assert.NotEmpty(t, exe)
	assert.NotNil(t, phonehome.From(processRoot()), "the process has a Recorder")
}
