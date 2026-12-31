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

package cmd_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
	"github.com/kdeps/kdeps/v3/pkg/phonehome"
)

// TestTelemetryIntegration_OnOffThroughTheCLI turns the usage reports on and
// off with kdeps telemetry, and checks the file and what a command then sends
// to the reports address.
func TestTelemetryIntegration_OnOffThroughTheCLI(t *testing.T) {
	var mu sync.Mutex
	var reports []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var report map[string]any
		_ = json.Unmarshal(body, &report)
		mu.Lock()
		reports = append(reports, report)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{phonehome.Env, phonehome.DoNotTrackEnv, "CI", "KDEPS_OFFLINE_MODE"} {
		t.Setenv(name, "")
	}
	t.Setenv(phonehome.URLEnv, srv.URL)
	wd, err := os.Getwd()
	require.NoError(t, err)
	t.Setenv("KDEPS_ASSETS_SRC", filepath.Join(wd, "..", "..", "..", "assets"))
	t.Setenv("KDEPS_ASSETS_DIR", t.TempDir())

	run := func(args ...string) string {
		var out bytes.Buffer
		root := cmd.NewRootCmd()
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(args)
		require.NoError(t, root.Execute(), out.String())
		return out.String()
	}
	send := func() {
		rec := phonehome.From(phonehome.NewContext(t.Context()))
		rec.Begin()
		rec.Send(t.Context(), "validate", nil)
	}

	assert.Contains(t, run("telemetry"), "Usage reports: off (nobody turned it on)")
	send()
	assert.Empty(t, reports, "nothing leaves before yes")

	out := run("telemetry", "on")
	assert.Contains(t, out, "Usage reports: on (you turned it on)")
	data, err := os.ReadFile(filepath.Join(home, ".kdeps", "telemetry.json"))
	require.NoError(t, err)
	var saved map[string]string
	require.NoError(t, json.Unmarshal(data, &saved))
	assert.Equal(t, "yes", saved["answer"])
	send()
	require.Len(t, reports, 1)
	assert.Equal(t, saved["install"], reports[0]["install"])
	assert.Equal(t, "validate", reports[0]["command"])

	assert.Contains(t, run("telemetry", "off"), "Usage reports: off (you turned it off)")
	data, err = os.ReadFile(filepath.Join(home, ".kdeps", "telemetry.json"))
	require.NoError(t, err)
	assert.NotContains(t, string(data), saved["install"], "off deletes the install number")
	send()
	assert.Len(t, reports, 1, "nothing leaves after no")
}
