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

package agent_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/worker"
	"github.com/kdeps/kdeps/v3/pkg/worktree"
)

// TestWorker_RunsATaskWithARealLoop sends one task through the HTTP API of a
// worker. Its loop calls a tool that the fake model asks for, in a copy of the
// repository, and the changed file comes back.
func TestWorker_RunsATaskWithARealLoop(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reply := `{"name":"bash_exec","arguments":{"command":"echo done > out.txt"}}`
		if strings.Contains(string(body), `"role":"tool"`) {
			reply = "REPORT"
		}
		text, _ := json.Marshal(reply)
		if strings.Contains(string(body), `"stream":true`) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(
				w,
				"data: {\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":%s}}]}\n\n",
				text,
			)
			fmt.Fprint(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],"+
				"\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":2,\"total_tokens\":7}}\n\ndata: [DONE]\n\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(
			w,
			`{"choices":[{"index":0,"message":{"role":"assistant","content":%s},"finish_reason":"stop"}]}`,
			text,
		)
	}))
	defer model.Close()
	t.Setenv("KDEPS_LLM_OVERRIDE_URL", model.URL)

	dir := t.TempDir()
	for _, args := range [][]string{{"init", "--quiet"}, {
		"-c", "user.name=t", "-c", "user.email=t@example.com",
		"commit", "--quiet", "--allow-empty", "-m", "first",
	}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}

	server, err := worker.NewServer(agent.WorkerRunner(func() *executor.Engine {
		return executor.NewEngine(t.Context(), nil)
	}, agent.WorkerModel{Model: "own"}), "key", 1)
	require.NoError(t, err)
	srv := httptest.NewServer(server.Handler())
	defer srv.Close()
	pool, err := worker.NewPool([]string{srv.URL}, "key")
	require.NoError(t, err)
	parcel, err := worktree.Pack(t.Context(), dir)
	require.NoError(t, err)

	var called []string
	res, err := pool.Run(t.Context(), worker.Task{
		Task: "make out.txt", Tools: []string{"bash_exec"}, Mode: "danger-full-access", MaxRounds: 5,
		Bundle: parcel.Bundle, Folder: parcel.Folder, Roots: parcel.Roots,
	}, func(c worker.Call) { called = append(called, c.Tool) })
	require.NoError(t, err)
	require.Empty(t, res.Error)
	assert.Contains(t, res.Report, "REPORT")
	assert.Contains(t, called, "bash_exec")
	assert.Positive(t, res.Usage.Input)
	assert.NoFileExists(t, filepath.Join(dir, "out.txt"))
	done, err := parcel.Finish(t.Context(), res.Bundle, false)
	require.NoError(t, err)
	assert.Equal(t, []string{"out.txt"}, done.Files)
	text, err := os.ReadFile(filepath.Join(dir, "out.txt"))
	require.NoError(t, err)
	assert.Equal(t, "done", strings.TrimSpace(string(text)))
}
