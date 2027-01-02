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

package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/replay"
)

const replayWorkflow = `apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: shop, version: "1.0.0", targetActionId: answer}
resources:
  - actionId: fetch
    component: {name: http_request, with: {url: "https://example.com"}}
  - actionId: ask
    flow: {requires: [fetch]}
    chat: {model: {name: pybot}, context: {prompt: hi}}
  - actionId: points
    flow: {requires: [ask]}
    chat: {model: {name: pybot}, context: {prompt: hi}, harness: {output: {summary: true}}}
  - actionId: answer
    flow: {requires: [points]}
    apiResponse: {statusCode: 201, response: ok}
`

func raw(t *testing.T, v any) json.RawMessage {
	t.Helper()
	out, err := json.Marshal(v)
	require.NoError(t, err)
	return out
}

// replayProject is a project with one kept request.
func replayProject(t *testing.T, request replay.Request) (*replayRun, *domain.Workflow, *replay.Record) {
	t.Helper()
	cleanHome(t)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"), []byte(replayWorkflow), 0o600))
	workflow, err := ParseWorkflowFile(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)
	store := replay.Open(dir)
	r := store.New("shop", request)
	for id, output := range map[string]any{
		"fetch": map[string]any{"statusCode": 200}, "ask": map[string]any{"message": map[string]any{"content": "hello"}},
		"points": map[string]any{"text": "a"},
	} {
		r.Put(replay.Step{ID: id, Outputs: map[string]json.RawMessage{id: raw(t, output)}})
	}
	r.Put(replay.Step{ID: "old", Skipped: true})
	r.Put(replay.Step{ID: "big", TooLarge: true})
	require.NoError(t, store.Save(r))
	return &replayRun{dir: dir, ref: "1"}, workflow, r
}

func TestReplay_ListAndShow(t *testing.T) {
	ask, _, r := replayProject(t, replay.Request{
		Method: "POST",
		Path:   "/x",
		Body:   json.RawMessage(`{"q":"tea"}`),
		Files:  []replay.File{{Name: "a.pdf", FieldName: "cv"}},
	})
	r.Failed, r.Error = "answer", "step answer failed: "+string(bytes.Repeat([]byte("x"), stepValueWidth))
	store, err := ask.store()
	require.NoError(t, err)
	require.NoError(t, store.Save(r))

	var out bytes.Buffer
	require.NoError(t, ask.list(&out))
	assert.Regexp(t, `^1  \S+ ?\S*  POST /x  failed in step answer\n$`, out.String())
	out.Reset()
	require.NoError(t, ask.show(&out))
	for _, want := range []string{
		`body      {"q":"tea"}`, "a.pdf (cv)", `returned  {"statusCode":200}`, "skipped", "too large to keep",
		"failed    step answer failed", store.File(r),
	} {
		assert.Contains(t, out.String(), want)
	}
	ask.ref = "7"
	require.ErrorContains(t, ask.show(&out), `no kept request "7"`)

	cmd := newReplayCmd()
	require.NoError(t, cmd.Flags().Set("dir", ask.dir))
	assert.Equal(t, []string{described("1", "POST /x, failed in step answer")}, requestNames(cmd, ""))
	for _, flag := range []string{"--list", "--show"} {
		one := newReplayCmd()
		out.Reset()
		one.SetOut(&out)
		one.SetArgs([]string{flag, "--dir", ask.dir})
		require.NoError(t, one.Execute())
		assert.Contains(t, out.String(), "POST /x")
	}

	empty := &replayRun{dir: t.TempDir(), ref: "1"}
	require.Error(t, empty.list(&out))
	require.NoError(t, cmd.Flags().Set("dir", empty.dir))
	assert.Empty(t, requestNames(cmd, ""))
	require.NoError(t, os.WriteFile(filepath.Join(empty.dir, "workflow.yaml"), []byte(replayWorkflow), 0o600))
	require.ErrorContains(t, empty.list(&out), "kdeps run --dev")
	require.ErrorContains(t, empty.show(&out), "kdeps run --dev")
}

func TestReplay_SaveTest(t *testing.T) {
	up := filepath.Join(t.TempDir(), "x1")
	require.NoError(t, os.WriteFile(up, []byte("pdf"), 0o600))
	all := func(string) bool { return true }
	read := func(ask *replayRun, name string) string {
		data, err := os.ReadFile(filepath.Join(ask.dir, "evals", name))
		require.NoError(t, err)
		return string(data)
	}

	ask, workflow, r := replayProject(t, replay.Request{
		Method: "POST",
		Path:   "/shop/12",
		URL:    "http://localhost:1/shop/12?lang=nl",
		Query:  map[string]string{"id": "12", "lang": "nl"},
		Body:   json.RawMessage(`{"who":"Ann"}`),
		Files:  []replay.File{{Name: "a.pdf", FieldName: "cv", Path: up}},
		Headers: map[string]string{
			"User-Agent":      "curl",
			"Accept-Language": "nl",
			"Content-Type":    "application/json",
			"X-Trace":         "a",
			"Sec-Fetch":       "x",
		},
	})
	ask.save = "No price"
	require.NoError(t, ask.saveTest(workflow, r, all))
	assert.Equal(t, `- name: No price
  request:
    method: POST
    path: /shop/12
    query:
      lang: nl
    headers:
      X-Trace: a
    files:
      cv: evals/no_price-files/a.pdf
    body:
      who: Ann
  mock:
    ask: hello
    fetch:
      statusCode: 200
  assert:
    status: 201
`, read(ask, "no_price.yaml"))
	assert.Equal(t, "pdf", read(ask, "no_price-files/a.pdf"))
	saved, err := ParseWorkflowFile(filepath.Join(ask.dir, "workflow.yaml"))
	require.NoError(t, err)
	require.NoError(t, ValidateWorkflow(saved))
	require.ErrorContains(t, ask.saveTest(saved, r, all), "has a test named")
	ask.save = "no price"
	require.ErrorContains(t, ask.saveTest(workflow, r, all), "exists")

	r.Request.Files[0].Path = up + "-gone"
	ask.save = "gone"
	require.Error(t, ask.saveTest(workflow, r, all))

	for name, c := range map[string]struct {
		request replay.Request
		want    string
	}{
		"event": {replay.Request{Event: true, Path: "/listen/bot", Body: json.RawMessage(`{"text":"hi"}`)},
			"  listener: bot\n  event:\n    text: hi\n"},
		"once": {replay.Request{Empty: true}, "  input: {}\n"},
		"raw":  {replay.Request{Method: "POST", Path: "/x", URL: "http://h/x", RawBody: "a b"}, "    rawBody: a b\n"},
	} {
		r.Request, ask.save = c.request, name
		require.NoError(t, ask.saveTest(workflow, r, func(string) bool { return false }))
		got := read(ask, name+".yaml")
		assert.Contains(t, got, c.want)
		assert.NotContains(t, got, "mock")
	}
}

func TestReplay_PlanAndCommand(t *testing.T) {
	_, workflow, r := replayProject(t, replay.Request{Method: "POST", Path: "/x"})
	plan, err := executor.PlanReplay(workflow, r, executor.ReplayOptions{From: "answer"})
	require.NoError(t, err)
	var out bytes.Buffer
	printReplayPlan(&out, plan)
	assert.Equal(t, `  fetch   gives what it gave before
  ask     gives what it gave before
  points  gives what it gave before
  answer  runs: you chose it
`, out.String())
	assert.Len(t, stepsThatRun(workflow, plan).Resources, 1)

	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "my shop"), 0o750))
	assert.Equal(t, "kdeps replay", replayCommand(filepath.Join(dir, "workflow.yaml")))
	assert.Equal(t, `kdeps replay --dir "my shop"`, replayCommand(filepath.Join(dir, "my shop", "workflow.yaml")))
	t.Setenv(replay.OffEnv, "false")
	assert.Empty(t, replayCommand(filepath.Join(dir, "workflow.yaml")))
}

func TestReplay_RunsTheLastStep(t *testing.T) {
	ask, workflow, r := replayProject(t, replay.Request{Method: "POST", Path: "/x", URL: "http://h/x"})
	path := filepath.Join(ask.dir, "workflow.yaml")
	run := func() error {
		cmd := newReplayCmd()
		cmd.SetContext(t.Context())
		return ask.run(cmd, workflow, path, &RunFlags{}, false)
	}
	ask.options = executor.ReplayOptions{From: "answer"}
	ask.save = "again"
	require.NoError(t, run())
	saved, err := os.ReadFile(filepath.Join(ask.dir, "evals", "again.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(saved), "path: /x")
	require.ErrorContains(t, run(), "exists")

	ask.save, ask.options.From = "", "nobody"
	require.ErrorContains(t, run(), "nobody")
	ask.ref = "7"
	require.ErrorContains(t, run(), `no kept request "7"`)
	assert.Equal(t, r.At.Local().AddDate(-1, 0, 0).Format(time.DateTime), requestTime(r.At.AddDate(-1, 0, 0)))
}
