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
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/datadir"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/infra/filelock"
)

// backgroundHome is an empty home folder, and a project folder "shop" in which
// the test runs.
func backgroundHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KDEPS_DATA_DIR", "")
	shop := filepath.Join(t.TempDir(), "shop")
	require.NoError(t, os.Mkdir(shop, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(shop, "workflow.yaml"), []byte("kind: Workflow\n"), 0o600))
	t.Chdir(shop)
	return projectAt(".")
}

// runHere makes this process a running agent with a stop of its own.
func runHere(t *testing.T, change func(ep *api.Endpoint)) chan bool {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	s, err := api.Start(ctx, "", "")
	require.NoError(t, err)
	withdraw, err := api.Advertise(ctx, s, ".")
	require.NoError(t, err)
	end := func() { withdraw(); cancel() }
	t.Cleanup(end)
	stopped := make(chan bool, 1)
	s.OnStop(func(now bool) { stopped <- now; end() })
	require.NoError(t, api.Describe(change))
	return stopped
}

func ranBefore(t *testing.T, project, log string) *backgroundRun {
	t.Helper()
	run := &backgroundRun{
		Name: filepath.Base(project), Project: project, Dir: project, Args: []string{"run", "."},
		Started: time.Now(), folder: datadir.File(project, backgroundFolder),
	}
	require.NoError(t, os.MkdirAll(run.folder, 0o700))
	require.NoError(t, os.WriteFile(run.log(), []byte(log), 0o600))
	require.NoError(t, run.save())
	return run
}

func runCmd(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := createRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.ExecuteContext(t.Context())
	return out.String(), err
}

func TestRunning_AnAgentWithAnAddress(t *testing.T) {
	shop := backgroundHome(t)
	run := ranBefore(t, shop, "one\ntwo\nthree\n")
	stopped := runHere(t, func(ep *api.Endpoint) {
		ep.Name, ep.Project, ep.URL = "My shop", filepath.Join(shop, "workflow.yaml"), "http://localhost:16999"
		ep.Ready, ep.Log = true, run.log()
	})

	out, err := runCmd(t, "running")
	require.NoError(t, err)
	assert.Contains(t, out, "http://localhost:16999")
	assert.Contains(t, out, "background")
	assert.Contains(t, out, shop)
	assert.NotContains(t, out, "nobody stopped it")

	out, err = runCmd(t, "running", "--format", "json")
	require.NoError(t, err)
	var shown []shownAgent
	require.NoError(t, json.Unmarshal([]byte(out), &shown))
	require.Len(t, shown, 1)
	assert.Equal(t, "running", shown[0].Status)
	assert.Equal(t, os.Getpid(), shown[0].PID)

	assert.Contains(t, portHolder(t.Context(), 16999), `kdeps stop "My shop"`)
	assert.Empty(t, portHolder(t.Context(), 16998))
	assert.Contains(t, strings.Join(runningNames(newStopCmd(), ""), ","), "My shop\thttp://localhost:16999")

	out, err = runCmd(t, "logs", "16999", "--lines", "2")
	require.NoError(t, err)
	assert.Equal(t, "two\nthree\n", out)

	out, err = runCmd(t, "stop", "--now")
	require.NoError(t, err)
	assert.Contains(t, out, "Stopped My shop at http://localhost:16999")
	assert.True(t, <-stopped)
	assert.Empty(t, endedRuns(nil), "a person stopped it")
}

func TestRunning_AnAgentThatEnded(t *testing.T) {
	shop := backgroundHome(t)
	ranBefore(t, shop, "last words\n")

	out, err := runCmd(t, "running")
	require.NoError(t, err)
	assert.Contains(t, out, "nobody stopped it: shop")
	assert.Contains(t, out, "kdeps logs shop")
	out, err = runCmd(t, "running", "--format", "json")
	require.NoError(t, err)
	assert.Contains(t, out, `"ended"`)

	// --follow ends with the agent.
	out, err = runCmd(t, "logs", "--follow")
	require.NoError(t, err)
	assert.Contains(t, out, "last words\nshop does not run any more")

	out, err = runCmd(t, "stop")
	require.NoError(t, err)
	assert.Contains(t, out, "did not run any more")
	out, err = runCmd(t, "running")
	require.NoError(t, err)
	assert.NotContains(t, out, "nobody stopped it")
}

// kdeps logs --follow in one terminal, kdeps restart in another.
func TestLogs_FollowGoesOnAfterARestart(t *testing.T) {
	shop := backgroundHome(t)
	run := ranBefore(t, shop, "version 1\n")
	runHere(t, func(ep *api.Endpoint) { ep.Name, ep.Ready, ep.Log = "shop", true, run.log() })
	log, err := filelock.Open(run.log())
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	out, write := io.Pipe()
	ended := make(chan error, 1)
	go func() { ended <- followLog(ctx, write, log, run, 5) }()
	lines := bufio.NewScanner(out)
	next := func() string {
		require.True(t, lines.Scan())
		return lines.Text()
	}
	assert.Equal(t, "version 1", next())

	again, err := newRunLog(run.folder) // on Windows it must move a log that is read
	require.NoError(t, err)
	defer again.Close()
	_, _ = again.WriteString("version 1\n") // as long as the log before it
	assert.Empty(t, next())
	assert.Equal(t, "shop started again:", next())
	assert.Equal(t, "version 1", next())
	cancel()
	require.NoError(t, <-ended)
}

// A server that opens its port late is ready then. --background waits for it.
func TestAnnounceServer_OpensLate(t *testing.T) {
	backgroundHome(t)
	runHere(t, func(ep *api.Endpoint) { ep.Name = "shop" })
	port := mustFreePort(t)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ready := func() bool {
		all := runningAgents(t.Context())
		return len(all) == 1 && all[0].Ready
	}
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	announceServer(ended, &domain.Workflow{}, addr)
	assert.False(t, ready(), "the run ended before the server was open")

	done := make(chan struct{})
	go func() { announceServer(t.Context(), &domain.Workflow{}, addr); close(done) }()
	time.Sleep(2 * scaleOpenInterval)
	ln, err := net.Listen("tcp", addr)
	require.NoError(t, err)
	defer ln.Close()
	<-done
	assert.True(t, ready())
}

func TestStop_Mistakes(t *testing.T) {
	shop := backgroundHome(t)
	_, err := runCmd(t, "stop")
	require.ErrorContains(t, err, "No agent runs")
	out, err := runCmd(t, "stop", "--all")
	require.NoError(t, err)
	assert.Contains(t, out, "No agent runs")
	_, err = runCmd(t, "stop", "shop", "--all")
	require.ErrorContains(t, err, "leave out the names")
	_, err = runCmd(t, "running", "--format", "xml")
	require.ErrorContains(t, err, "text or json")

	runHere(t, func(ep *api.Endpoint) { ep.Name, ep.Project = "shop", filepath.Join(shop, "workflow.yaml") })
	_, err = runCmd(t, "stop", "shpo")
	require.ErrorContains(t, err, `did you mean "shop"?`)
	_, err = runCmd(t, "restart")
	require.ErrorContains(t, err, "does not run in the background")
	_, err = runCmd(t, "logs")
	require.ErrorContains(t, err, "in the terminal where you started it")
	t.Chdir(t.TempDir())
	_, err = runCmd(t, "stop")
	require.ErrorContains(t, err, "kdeps stop shop, or kdeps stop --all")
}

func TestChooseAgents_TwoWithOneName(t *testing.T) {
	a := api.Endpoint{PID: 11, Name: "shop", Project: "/a/shop/workflow.yaml", URL: "http://localhost:16395"}
	b := api.Endpoint{PID: 12, Name: "shop", Project: "/b/shop.kdeps"}
	both := []api.Endpoint{a, b}
	_, _, err := chooseAgents(both, nil, []string{"shop"}, false)
	require.ErrorContains(t, err, "kdeps stop 16395")
	require.ErrorContains(t, err, "kdeps stop 12 (/b/shop.kdeps)")
	chosen, _, err := chooseAgents(both, nil, []string{"16395", "11"}, false)
	require.NoError(t, err)
	assert.Equal(t, []api.Endpoint{a}, chosen, "named two times, stopped one time")
	chosen, _, err = chooseAgents(both, nil, nil, true)
	require.NoError(t, err)
	assert.Len(t, chosen, 2)
}

// A path, as Tab writes it, names the agent as its name does.
func TestStop_ByFolderAndAfterAStop(t *testing.T) {
	shop := backgroundHome(t)
	run := ranBefore(t, shop, "")
	stopped := runHere(t, func(ep *api.Endpoint) {
		ep.Name, ep.Project, ep.Log = "shop", filepath.Join(shop, "workflow.yaml"), run.log()
	})
	t.Chdir(filepath.Dir(shop))
	out, err := runCmd(t, "stop", "shop/", "--now")
	require.NoError(t, err)
	<-stopped
	assert.Contains(t, out, "Start it again: kdeps restart shop")

	for _, name := range []string{"shop", "./shop", shop} {
		out, err = runCmd(t, "stop", name)
		require.NoError(t, err, name)
		assert.Contains(t, out, "shop does not run. Start it again: kdeps restart shop")
	}
	out, err = runCmd(t, "restart", "--all")
	require.NoError(t, err)
	assert.Contains(t, out, "No agent runs in the background", "a person stopped it")
	_, err = runCmd(t, "restart", "--all", "shop")
	require.ErrorContains(t, err, "leave out the names")

	// Another project with that name: its folder says which one.
	other := filepath.Join(t.TempDir(), "shop")
	require.NoError(t, os.Mkdir(other, 0o755))
	second := ranBefore(t, projectAt(other), "")
	assert.Equal(t, shellPath(second.Project), second.ref(nil))
	require.NoError(t, os.Remove(other))
	assert.Empty(t, endedRuns(nil), "its project is gone")
}

func TestChooseBackground_TwoWithOneName(t *testing.T) {
	shop := backgroundHome(t)
	run := ranBefore(t, shop, "")
	runHere(t, func(ep *api.Endpoint) { ep.Name, ep.Project, ep.Log = "shop", shop+"/workflow.yaml", run.log() })
	ep := runningAgents(t.Context())[0]
	assert.ErrorContains(t, severalError("restart", []api.Endpoint{ep, ep}), fmt.Sprintf("kdeps restart %d (", ep.PID))
	found, err := chooseBackground(t.Context(), "restart", "shop")
	require.NoError(t, err)
	assert.Equal(t, run.log(), found.log())
}

func TestFlagsOfOtherTools(t *testing.T) {
	backgroundHome(t)
	for want, args := range map[string][]string{
		"Did you mean --background?":          {"run", "--detach"},
		"in -d. Did you mean --background?":   {"run", "-d"},
		"Did you mean --lines?":               {"logs", "--tail", "5"},
		"Did you mean --now?":                 {"stop", "--force"},
		"kdeps run --background --dev":        {"restart", "--dev"},
		"unknown shorthand flag: 'z' in -z":   {"run", "-z"},
		"To start an agent that you stopped:": {"start"},
	} {
		_, err := runCmd(t, args...)
		require.ErrorContains(t, err, want)
	}
}

func TestLogs_Mistakes(t *testing.T) {
	shop := backgroundHome(t)
	_, err := runCmd(t, "logs")
	require.ErrorContains(t, err, "kdeps run --background")
	ranBefore(t, shop, "")
	out, err := runCmd(t, "logs")
	require.NoError(t, err)
	assert.Contains(t, out, "shop printed nothing")
	_, err = runCmd(t, "logs", "--lines=-1")
	require.ErrorContains(t, err, "0 or more")
	_, err = runCmd(t, "logs", "shpo")
	require.ErrorContains(t, err, `did you mean "shop"?`)
	t.Chdir(t.TempDir())
	_, err = runCmd(t, "logs")
	require.ErrorContains(t, err, "Say which one: kdeps logs shop")
	assert.Equal(t, []string{"shop\t" + shop}, backgroundNames(nil, ""))
}

func TestPrintTail(t *testing.T) {
	long := strings.Repeat("x", 70<<10)
	for _, c := range []struct {
		text string
		n    int
		want string
	}{
		{"", 5, ""}, {"a\nb\n", 1, "b\n"}, {"a\nb", 1, "b"}, {"a\nb\n", 9, "a\nb\n"}, {"a\n", 0, ""},
		{"a\n" + long + "\nb\n", 2, long + "\nb\n"}, {"\n\n", 1, "\n"},
	} {
		var out bytes.Buffer
		log := strings.NewReader(c.text)
		require.NoError(t, printTail(&out, log, c.n))
		assert.Equal(t, c.want, out.String())
		assert.Zero(t, log.Len(), "at the end")
	}
}

func TestShortenLog(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, backgroundLog)
	log, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	require.NoError(t, err)
	defer log.Close()
	reader, err := os.Open(path)
	require.NoError(t, err)
	defer reader.Close()
	_, _ = log.WriteString("0123456789\n")
	var seen bytes.Buffer
	require.NoError(t, printNew(&seen, reader))
	require.NoError(t, shortenLog(path, 100))
	assert.NoFileExists(t, filepath.Join(dir, backgroundOldLog))

	require.NoError(t, shortenLog(path, 5))
	_, _ = log.WriteString("new\n")
	require.NoError(t, printNew(&seen, reader))
	assert.Equal(t, "0123456789\nnew\n", seen.String(), "kdeps logs --follow goes on")
	now, _ := os.ReadFile(path)
	assert.Equal(t, "new\n", string(now))
	old, _ := os.ReadFile(filepath.Join(dir, backgroundOldLog))
	assert.Equal(t, "0123456789\n", string(old))
	require.Error(t, shortenLog(filepath.Join(dir, "none"), 5))
}

func TestNewRunLog_KeepsTheOneBefore(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "background")
	for _, text := range []string{"first", "second"} {
		log, err := newRunLog(dir)
		require.NoError(t, err)
		_, _ = log.WriteString(text)
		require.NoError(t, log.Close())
	}
	old, err := os.ReadFile(filepath.Join(dir, backgroundOldLog))
	require.NoError(t, err)
	assert.Equal(t, "first", string(old))
}

func TestBackground_RefusesFlagsThatNeedATerminal(t *testing.T) {
	backgroundHome(t)
	for flag, arg := range map[string]string{
		"plan": "--plan", "mcp": "--mcp", "interactive": "--interactive", "share": "--share", "tick": "--tick=x",
	} {
		_, err := runCmd(t, "run", "--background", arg)
		require.ErrorContains(t, err, "--background does not work with --"+flag)
	}
}

func TestBackgroundArgs(t *testing.T) {
	cmd := newRunCmd()
	require.NoError(t, cmd.ParseFlags([]string{"--background", "--dev", "--port", "17000"}))
	assert.Equal(t, []string{"run", ".", "--dev=true", "--port=17000"}, backgroundArgs(cmd, "."))
}

func TestForgetAndClean_TheOutputOfAnAgent(t *testing.T) {
	shop := backgroundHome(t)
	run := ranBefore(t, shop, "ann@example.com asked\n")
	out, err := runCmd(t, "forget", "ann@example.com", "--yes")
	require.NoError(t, err)
	assert.Contains(t, out, "background/")
	text, err := os.ReadFile(run.log())
	require.NoError(t, err)
	assert.Empty(t, text)

	out, err = runCmd(t, "clean", "background", "--yes")
	require.NoError(t, err, out)
	assert.NoDirExists(t, run.folder)
}

func TestRunMode(t *testing.T) {
	server := &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}}}
	assert.Equal(t, api.ModeDev, runMode(server, &RunFlags{DevMode: true}))
	assert.Empty(t, runMode(server, &RunFlags{}))
	assert.Equal(t, api.ModeApp, runMode(server, &RunFlags{MCP: true}))
	assert.Equal(t, api.ModeChat, runMode(server, &RunFlags{Interactive: true}))
	assert.Equal(t, api.ModeTask, runMode(server, &RunFlags{Tick: "x"}))
	assert.Equal(t, api.ModeTask, runMode(&domain.Workflow{}, &RunFlags{DevMode: true}))
	assert.Equal(t, "one task", howStarted(api.Endpoint{Mode: api.ModeTask}))
	assert.Equal(t, "-", shownAddress(api.Endpoint{Name: "x", Mode: api.ModeApp}))
	assert.Equal(t, "(starts)", shownAddress(api.Endpoint{Name: "x"}))
	assert.Equal(t, "443", agentPort(api.Endpoint{URL: "https://shop.example.com"}))
}

// An agent that is busy, and one of a kdeps that is too old to stop this way.
func TestStop_WaitsForAnAgent(t *testing.T) {
	shop := backgroundHome(t)
	run := ranBefore(t, shop, "")
	status := http.StatusNotFound
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(status)
		}
	}))
	t.Cleanup(server.Close)
	const noProcess = 1 << 30
	ep := api.Endpoint{
		PID: noProcess, Name: "shop", Addr: server.Listener.Addr().String(), Log: run.log(), Ready: true,
	}
	require.ErrorContains(t, askStop(t.Context(), ep, false), "shop")
	assert.True(t, backgroundRuns()[0].Stopped, "a person stopped it")
	status = http.StatusInternalServerError
	require.ErrorContains(t, askStop(t.Context(), ep, false), "stop shop: ")
	require.NoError(t, askStop(t.Context(), ep, true))

	ctx, cancel := context.WithTimeout(t.Context(), stopNotice+time.Second)
	defer cancel()
	var out bytes.Buffer
	require.ErrorIs(t, awaitStop(ctx, &out, ep, false), context.DeadlineExceeded)
	assert.Equal(t, 1, strings.Count(out.String(), "--now"), "it says one time that it waits")
}

func TestPastRuns_ThoseThatNobodyStoppedFirst(t *testing.T) {
	backgroundHome(t)
	folder := t.TempDir()
	for i, name := range []string{"a", "b", "c", "d"} {
		project := filepath.Join(folder, name)
		require.NoError(t, os.Mkdir(project, 0o755))
		run := ranBefore(t, project, "")
		run.Stopped, run.Started = i%2 == 0, run.Started.Add(time.Duration(i)*time.Hour)
		require.NoError(t, run.save())
	}
	var names []string
	for _, run := range pastRuns(nil) {
		names = append(names, run.Name)
	}
	assert.Equal(t, []string{"d", "b", "c", "a"}, names)
}
