// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"context"
	"io"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/input/listen"
	"github.com/kdeps/kdeps/v3/pkg/runstate"
	"github.com/kdeps/kdeps/v3/pkg/testcert"
)

// TestScaleWorkerHelper is the fake worker the front tests start. It serves
// "hello" on KDEPS_BIND_PORT and "hook" on each KDEPS_WEBHOOK_ADDRS target
// until the front stops it, or exits at once with "fail". With "port-taken"
// another program has the port of the first start.
func TestScaleWorkerHelper(_ *testing.T) {
	mode := os.Getenv("KDEPS_SCALE_HELPER")
	if mode == "" {
		return
	}
	if mode == "fail" {
		os.Exit(3)
	}
	if mode == "serve-api-check" && os.Getenv("KDEPS_API_LISTEN") != "" {
		os.Exit(6)
	}
	if starts := os.Getenv("KDEPS_SCALE_HELPER_STARTS"); starts != "" {
		if f, err := os.OpenFile(starts, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = f.WriteString("start\n")
			_ = f.Close()
		}
	}
	if mark := os.Getenv("KDEPS_SCALE_HELPER_MARK"); mode == "fail-once" && mark != "" {
		if _, err := os.Stat(mark); err != nil {
			_ = os.WriteFile(mark, nil, 0o600)
			os.Exit(4) // as a port another process took first
		}
	}
	if err := startScaleStopWatch(context.Background()); err != nil {
		os.Exit(8)
	}
	switch mode {
	case "port-taken":
		loseThePortOnce(os.Getenv("KDEPS_SCALE_HELPER_MARK"))
	case "slow":
		time.Sleep(1500 * time.Millisecond) // as a first start that downloads the model
	}
	for pair := range strings.SplitSeq(os.Getenv(listen.WebhookAddrsEnv), ",") {
		if _, to, ok := strings.Cut(pair, "="); ok {
			hook, err := net.Listen("tcp", to)
			if err != nil {
				os.Exit(5)
			}
			runstate.Listening(hook.Addr().String())
			go func() {
				_ = stdhttp.Serve(hook, stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
					_, _ = io.WriteString(w, "hook")
				}))
			}()
		}
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+os.Getenv("KDEPS_BIND_PORT"))
	if err != nil {
		os.Exit(4)
	}
	runstate.Listening(ln.Addr().String())
	sig := make(chan os.Signal, 1)
	notifySignals(sig, syscall.SIGTERM, os.Interrupt)
	go func() {
		<-sig
		os.Exit(0)
	}()
	_ = stdhttp.Serve(ln, stdhttp.HandlerFunc(helloOrCrash))
	os.Exit(0)
}

// loseThePortOnce is a first start whose port another program took: each
// request gets "foreign" for a moment, and then the worker stops. mark is the
// file that says the first start is over.
func loseThePortOnce(mark string) {
	if _, err := os.Stat(mark); err == nil {
		return
	}
	_ = os.WriteFile(mark, nil, 0o600)
	ln, err := net.Listen("tcp", "127.0.0.1:"+os.Getenv("KDEPS_BIND_PORT"))
	if err != nil {
		os.Exit(9)
	}
	go func() {
		_ = stdhttp.Serve(ln, stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
			_, _ = io.WriteString(w, "foreign")
		}))
	}()
	time.Sleep(time.Second)
	os.Exit(4) // the address is in use
}

// helloOrCrash is the API of the fake worker.
func helloOrCrash(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if r.URL.Path == "/crash" {
		os.Exit(7)
	}
	_, _ = io.WriteString(w, "hello")
}

// freeLocalPort is one port that nothing uses.
func freeLocalPort(ctx context.Context) (int, error) {
	ports, err := freeLocalPorts(ctx, 1)
	if err != nil {
		return 0, err
	}
	return ports[0], nil
}

func newTestFront(ctx context.Context, idle time.Duration) *scaleFront {
	f := &scaleFront{
		ctx:          ctx,
		exe:          os.Args[0],
		args:         []string{"-test.run=^TestScaleWorkerHelper$"},
		idle:         idle,
		startTimeout: 20 * time.Second,
		stopGrace:    10 * time.Second,
	}
	hub, err := newStopHub(context.WithoutCancel(ctx), f.workerState)
	if err != nil {
		panic(err)
	}
	f.stops = hub // serve makes its own
	return f
}

func startTestFront(ctx context.Context, t *testing.T, f *scaleFront) (string, <-chan error) {
	t.Helper()
	port, err := freeLocalPort(ctx)
	require.NoError(t, err)
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	if len(f.ports) == 0 {
		f.ports = []frontPort{{addr: addr}}
	}
	done := make(chan error, 1)
	go func() { done <- f.serve(ctx) }()
	return addr, done
}

func get(t *testing.T, addr string) string {
	t.Helper()
	require.Eventually(t, func() bool {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			_ = conn.Close()
		}
		return err == nil
	}, 20*time.Second, 20*time.Millisecond)
	req, err := stdhttp.NewRequestWithContext(t.Context(), stdhttp.MethodGet, "http://"+addr+"/", nil)
	require.NoError(t, err)
	resp, err := stdhttp.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(body)
}

func (f *scaleFront) running() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.worker != nil
}

func TestScaleFront_WakeIdleWake(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "serve")
	ctx, cancel := context.WithCancel(t.Context())
	f := newTestFront(ctx, 300*time.Millisecond)
	addr, done := startTestFront(ctx, t, f)

	// The front starts the worker once at launch.
	require.Eventually(t, func() bool {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			_ = conn.Close()
		}
		return err == nil
	}, 20*time.Second, 20*time.Millisecond)
	assert.Equal(t, "hello", get(t, addr))

	require.Eventually(t, func() bool { return !f.running() }, 10*time.Second, 50*time.Millisecond,
		"idle stops the worker")
	assert.Equal(t, "hello", get(t, addr), "a request starts it again")
	assert.True(t, f.running())

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(20 * time.Second):
		t.Fatal("the front did not stop")
	}
	assert.False(t, f.running())
}

// Requests that arrive together while the workflow starts again share one
// worker start, and each gets its answer.
func TestScaleFront_OverlappingRequestsDuringAWake(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "slow")
	starts := filepath.Join(t.TempDir(), "starts")
	t.Setenv("KDEPS_SCALE_HELPER_STARTS", starts)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := newTestFront(ctx, 300*time.Millisecond)
	addr, _ := startTestFront(ctx, t, f)
	assert.Equal(t, "hello", get(t, addr))
	require.Eventually(t, func() bool { return !f.running() }, 10*time.Second, 50*time.Millisecond,
		"idle stops the worker")

	const n = 8
	answers := make(chan string, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			req, err := stdhttp.NewRequestWithContext(t.Context(), stdhttp.MethodGet, "http://"+addr+"/", nil)
			if err != nil {
				answers <- err.Error()
				return
			}
			resp, err := stdhttp.DefaultClient.Do(req)
			if err != nil {
				answers <- err.Error()
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			answers <- string(body)
		})
	}
	wg.Wait()
	close(answers)
	for a := range answers {
		assert.Equal(t, "hello", a)
	}
	data, err := os.ReadFile(starts)
	require.NoError(t, err)
	assert.Equal(t, 2, strings.Count(string(data), "start"), "one start at launch and one for the wake")
}

func TestScaleFront_InFlightKeepsWorker(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "serve")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := newTestFront(ctx, time.Millisecond)
	_, err := f.acquire(ctx)
	require.NoError(t, err)
	f.reap(time.Now().Add(time.Hour))
	assert.True(t, f.running(), "a request in flight keeps the worker")
	f.release()
	f.reap(time.Now().Add(time.Hour))
	assert.False(t, f.running())
}

func TestScaleFront_StartFails(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "fail")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := newTestFront(ctx, time.Minute)
	_, done := startTestFront(ctx, t, f)
	select {
	case err := <-done:
		require.ErrorContains(t, err, "stopped before it opened its port")
	case <-time.After(30 * time.Second):
		t.Fatal("the front did not report the failed start")
	}
}

// A worker that stops before it opens its ports is started again on new
// ports: a free port the front picked can be taken before the worker binds
// it. CI saw it on a first start and on a wake after an idle stop.
func TestScaleFront_RestartsAWorkerThatStopsWhileItStarts(t *testing.T) {
	for name, started := range map[string]bool{"first start": false, "wake": true} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("KDEPS_SCALE_HELPER", "fail-once")
			t.Setenv("KDEPS_SCALE_HELPER_MARK", filepath.Join(t.TempDir(), "failed"))
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			f := newTestFront(ctx, time.Minute)
			f.started.Store(started)
			addr, _ := startTestFront(ctx, t, f)
			assert.Equal(t, "hello", get(t, addr))
		})
	}
}

// Another program can take the free port that the front picked. Its answers
// must not reach the caller: the front waits for the word of its own worker.
func TestScaleFront_AnotherProgramOnTheWorkerPort(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "port-taken")
	t.Setenv("KDEPS_SCALE_HELPER_MARK", filepath.Join(t.TempDir(), "taken"))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	addr, _ := startTestFront(ctx, t, newTestFront(ctx, time.Minute))
	assert.Equal(t, "hello", get(t, addr))
}

func TestFreeLocalPorts_Distinct(t *testing.T) {
	ports, err := freeLocalPorts(t.Context(), 8)
	require.NoError(t, err)
	seen := map[int]bool{}
	for _, p := range ports {
		assert.False(t, seen[p], "port %d picked twice", p)
		seen[p] = true
	}
	assert.Len(t, seen, 8)
}

func TestScaleFront_ServeHTTPStartError(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := newTestFront(ctx, time.Minute)
	f.exe = "/no/such/kdeps"
	rec := &recorder{header: stdhttp.Header{}}
	f.handler(0).ServeHTTP(rec, httptest.NewRequestWithContext(ctx, stdhttp.MethodGet, "/x", nil))
	assert.Equal(t, stdhttp.StatusServiceUnavailable, rec.code)
	assert.Equal(t, "5", rec.header.Get("Retry-After"))
	assert.Equal(t, "application/json", rec.header.Get("Content-Type"))
	assert.False(t, f.running(), "the next request starts again")
	assert.Zero(t, f.active)
}

type recorder struct {
	header stdhttp.Header
	code   int
}

func (r *recorder) Header() stdhttp.Header      { return r.header }
func (r *recorder) Write(b []byte) (int, error) { return len(b), nil }
func (r *recorder) WriteHeader(code int)        { r.code = code }

// frontAPI is a front with one API port, its worker not started.
func frontAPI(t *testing.T) *scaleFront {
	t.Helper()
	f := newTestFront(t.Context(), time.Hour)
	f.ports = []frontPort{{addr: "127.0.0.1:0"}, {addr: "127.0.0.1:0", webhook: "127.0.0.1:0"}}
	f.workflow = &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "shop"},
		Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{}},
	}
	t.Cleanup(f.stopWorker)
	return f
}

func askAt(f *scaleFront, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	f.handler(0).ServeHTTP(rec, httptest.NewRequest(stdhttp.MethodGet, path, nil))
	return rec
}

func TestScaleFront_HealthDoesNotWake(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "serve")
	f := frontAPI(t)
	rec := askAt(f, "/health")
	assert.Equal(t, stdhttp.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"name":"shop"`)
	assert.False(t, f.running(), "a health check does not start the workflow")

	assert.Equal(t, "hello", askAt(f, "/x").Body.String())
	f.mu.Lock()
	last := f.last
	f.mu.Unlock()
	assert.Equal(t, "hello", askAt(f, "/health").Body.String(), "a worker that runs answers itself")
	assert.Equal(t, last, f.last, "a health check does not keep the workflow up")
	assert.Zero(t, f.active)
	assert.False(t, f.servesHealth(1), "a webhook address has no /health")
}

func TestScaleFront_HealthTellsABrokenStart(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "fail")
	f := frontAPI(t)
	require.Equal(t, stdhttp.StatusServiceUnavailable, askAt(f, "/x").Code)
	assert.Equal(t, stdhttp.StatusServiceUnavailable, askAt(f, "/health").Code)

	t.Setenv("KDEPS_SCALE_HELPER", "serve") // the project is repaired
	assert.Equal(t, stdhttp.StatusOK, askAt(f, "/health").Code)
}

func TestScaleFront_CrashIsA502AndTheNextRequestStartsAgain(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "serve")
	f := frontAPI(t)
	rec := askAt(f, "/crash")
	assert.Equal(t, stdhttp.StatusBadGateway, rec.Code)
	assert.Contains(t, rec.Body.String(), "the workflow stopped before it answered")
	assert.NotEmpty(t, rec.Header().Get("X-Request-Id"))
	require.Eventually(t, func() bool { return !f.running() }, 5*time.Second, 5*time.Millisecond)
	assert.Equal(t, "hello", askAt(f, "/x").Body.String())
	assert.Contains(t, crashLine(nil), "The next request starts it again")
}

func TestScaleFront_ListenError(t *testing.T) {
	f := &scaleFront{ctx: t.Context(), ports: []frontPort{{addr: "127.0.0.1:0"}, {addr: "256.0.0.1:1"}}}
	require.ErrorContains(t, f.serve(t.Context()), "server cannot start")
}

func TestWaitForPort(t *testing.T) {
	port, err := freeLocalPort(t.Context())
	require.NoError(t, err)
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	no := func() bool { return false }
	require.NoError(t, waitForPort(t.Context(), addr, func() bool { return true }, 0, nil))
	require.ErrorContains(t, waitForPort(t.Context(), addr, no, 100*time.Millisecond, nil), "did not open")
	exited := make(chan struct{})
	close(exited)
	require.ErrorContains(t, waitForPort(t.Context(), addr, no, time.Minute, exited), "stopped before")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, waitForPort(ctx, addr, no, time.Minute, nil), context.Canceled)
}

func TestStopProcessNil(t *testing.T) {
	require.NoError(t, stopProcess(nil))
}

func TestScaleFrontPorts(t *testing.T) {
	t.Setenv(scaleDirectEnv, "")
	api := &domain.APIServerConfig{HostIP: "127.0.0.1", PortNum: 18000 + os.Getpid()%1000}
	wf := func(s domain.WorkflowSettings) *domain.Workflow { return &domain.Workflow{Settings: s} }

	ports, err := scaleFrontPorts(wf(domain.WorkflowSettings{APIServer: api}), &RunFlags{})
	require.NoError(t, err)
	require.Len(t, ports, 1)
	assert.Contains(t, ports[0].addr, "127.0.0.1:")
	assert.Empty(t, ports[0].webhook)

	for name, tc := range map[string]struct {
		settings domain.WorkflowSettings
		flags    RunFlags
	}{
		"dev":       {domain.WorkflowSettings{APIServer: api}, RunFlags{DevMode: true}},
		"file":      {domain.WorkflowSettings{APIServer: api}, RunFlags{FileArg: "x"}},
		"fixed":     {domain.WorkflowSettings{APIServer: api, Scale: &domain.ScaleConfig{Min: 1, Max: 1}}, RunFlags{}},
		"no server": {domain.WorkflowSettings{}, RunFlags{}},
		"listener, no scale": {domain.WorkflowSettings{Input: &domain.InputConfig{Listen: []domain.ListenSpec{
			{Webhook: &domain.ListenWebhookSpec{Path: "/h"}},
		}}}, RunFlags{}},
	} {
		t.Run(name, func(t *testing.T) {
			got, gotErr := scaleFrontPorts(wf(tc.settings), &tc.flags)
			require.NoError(t, gotErr)
			assert.Empty(t, got)
		})
	}

	_, err = scaleFrontPorts(wf(domain.WorkflowSettings{Scale: &domain.ScaleConfig{}}), &RunFlags{})
	require.ErrorContains(t, err, "needs apiServer or webServer")

	hook := domain.ListenSpec{Webhook: &domain.ListenWebhookSpec{Addr: "127.0.0.1:18555", Path: "/h"}}
	ports, err = scaleFrontPorts(wf(domain.WorkflowSettings{
		APIServer: api, Scale: &domain.ScaleConfig{},
		Input: &domain.InputConfig{Listen: []domain.ListenSpec{hook, hook}},
	}), &RunFlags{})
	require.NoError(t, err)
	require.Len(t, ports, 2, "two webhooks on one address share one port")
	assert.Equal(t, frontPort{addr: "127.0.0.1:18555", webhook: "127.0.0.1:18555"}, ports[1])

	sched := domain.ListenSpec{ID: "weekly", Schedule: &domain.ListenScheduleSpec{Every: "1h"}}
	ports, err = scaleFrontPorts(wf(domain.WorkflowSettings{
		APIServer: api, Scale: &domain.ScaleConfig{},
		Input: &domain.InputConfig{Listen: []domain.ListenSpec{sched, hook}},
	}), &RunFlags{})
	require.NoError(t, err)
	require.Len(t, ports, 3, "the API, the webhook, then the schedule")
	assert.Equal(t, "127.0.0.1:18555", ports[1].addr)
	require.NotNil(t, ports[2].tick, "a schedule comes last and holds no front address")
	assert.Empty(t, ports[2].addr)
	assert.Equal(t, "weekly", ports[2].tick.ID)

	ports, err = scaleFrontPorts(wf(domain.WorkflowSettings{
		Scale: &domain.ScaleConfig{}, Input: &domain.InputConfig{Listen: []domain.ListenSpec{sched}},
	}), &RunFlags{})
	require.NoError(t, err)
	require.Len(t, ports, 1, "a schedule alone runs the front")

	_, err = scaleFrontPorts(wf(domain.WorkflowSettings{
		Scale: &domain.ScaleConfig{},
		Input: &domain.InputConfig{Listen: []domain.ListenSpec{{ID: "p", Poll: &domain.ListenPollSpec{Tool: "x"}}}},
	}), &RunFlags{})
	require.ErrorContains(t, err, "cannot wake kdeps from zero")

	t.Setenv(scaleDirectEnv, "1")
	ports, err = scaleFrontPorts(wf(domain.WorkflowSettings{APIServer: api}), &RunFlags{})
	require.NoError(t, err)
	assert.Empty(t, ports)
}

// The front holds the public port, so it is the one that serves HTTPS.
func TestScaleFront_HTTPS(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "serve")
	ctx, cancel := context.WithCancel(t.Context())
	f := newTestFront(ctx, time.Minute)
	dir := t.TempDir()
	client := testcert.Write(t, dir, time.Now().Add(time.Hour))
	f.workflow = &domain.Workflow{Dir: dir, Settings: domain.WorkflowSettings{CertFile: "crt.pem", KeyFile: "key.pem"}}
	addr, done := startTestFront(ctx, t, f)
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		resp, err := client.Get("https://" + addr)
		if !assert.NoError(c, err) {
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		assert.Equal(c, "hello", string(body))
	}, 20*time.Second, 50*time.Millisecond)
	client.CloseIdleConnections()
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(20 * time.Second):
		t.Fatal("the front did not stop")
	}
}

func TestScaleFront_WebhookPort(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "serve")
	ctx, cancel := context.WithCancel(t.Context())
	f := newTestFront(ctx, time.Minute)
	apiPort, err := freeLocalPort(ctx)
	require.NoError(t, err)
	hookPort, err := freeLocalPort(ctx)
	require.NoError(t, err)
	api := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	hook := net.JoinHostPort("127.0.0.1", strconv.Itoa(hookPort))
	f.ports = []frontPort{{addr: api}, {addr: hook, webhook: ":16396"}}
	_, done := startTestFront(ctx, t, f)
	assert.Equal(t, "hello", get(t, api))
	assert.Equal(t, "hook", get(t, hook), "the webhook port goes to the worker's webhook")
	cancel()
	select {
	case doneErr := <-done:
		require.NoError(t, doneErr)
	case <-time.After(20 * time.Second):
		t.Fatal("the front did not stop")
	}
}

func TestScaleIdle(t *testing.T) {
	api := &domain.APIServerConfig{PortNum: 8080}
	idle, err := scaleIdle(&domain.Workflow{Settings: domain.WorkflowSettings{
		APIServer: api, Scale: &domain.ScaleConfig{Idle: "3s"},
	}})
	require.NoError(t, err)
	assert.Equal(t, 3*time.Second, idle)

	idle, err = scaleIdle(&domain.Workflow{Settings: domain.WorkflowSettings{APIServer: api}})
	require.NoError(t, err)
	assert.Positive(t, idle, "the defaults asset sets the idle time")

	_, err = scaleIdle(&domain.Workflow{Settings: domain.WorkflowSettings{
		APIServer: api, Scale: &domain.ScaleConfig{Idle: "soon"},
	}})
	require.Error(t, err)
}

func TestWorkerArgs(t *testing.T) {
	c := &cobra.Command{Use: "run"}
	c.Flags().Bool("events", false, "")
	c.Flags().Bool("dev", false, "")
	c.Flags().String("file", "", "")
	c.Flags().StringSlice("tag", nil, "")
	c.Flags().Int("port", 1, "")
	require.NoError(t, c.Flags().Parse([]string{"--events", "--dev", "--file=x", "--tag=a,b", "--port=9000"}))
	assert.Equal(t, []string{"run", "/w/workflow.yaml", "--events=true", "--tag=a", "--tag=b"},
		workerArgs(c, "/w/workflow.yaml"))
}

func TestRunScaleFront_BadIdle(t *testing.T) {
	c := &cobra.Command{}
	c.SetContext(t.Context())
	err := runScaleFront(c, &domain.Workflow{Settings: domain.WorkflowSettings{
		APIServer: &domain.APIServerConfig{}, Scale: &domain.ScaleConfig{Idle: "soon"},
	}}, "w.yaml", []frontPort{{addr: "127.0.0.1:0"}})
	require.ErrorContains(t, err, "deploy.scale.idle")
}

func TestExecuteWorkflowSteps_ServerStartsFront(t *testing.T) {
	t.Setenv(scaleDirectEnv, "")
	tmp := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "resources"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "workflow.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: front
  version: "1.0.0"
  targetActionId: a
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 18999
    routes:
      - path: /a
        methods: [GET]
`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "resources", "a.yaml"),
		[]byte("actionId: a\nname: A\napiResponse:\n  success: true\n"), 0o644))
	orig := runScaleFrontFn
	t.Cleanup(func() { runScaleFrontFn = orig })
	var gotAddr string
	runScaleFrontFn = func(_ *cobra.Command, _ *domain.Workflow, _ string, ports []frontPort) error {
		gotAddr = ports[0].addr
		return nil
	}
	c := &cobra.Command{}
	c.SetContext(t.Context())
	c.Flags().Bool("debug", false, "")
	require.NoError(t, ExecuteWorkflowStepsWithFlags(c, filepath.Join(tmp, "workflow.yaml"), &RunFlags{}))
	assert.Contains(t, gotAddr, "127.0.0.1:")
}

// The front starts its own binary as it is, also a file with no extension
// (a Windows build named kdeps, not kdeps.exe).
func TestScaleFront_ExeWithoutExtension(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "serve")
	dir := t.TempDir()
	exe := filepath.Join(dir, "kdeps")
	data, err := os.ReadFile(os.Args[0])
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(exe, data, 0o755))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := newTestFront(ctx, time.Minute)
	f.exe = exe
	f.ports = []frontPort{{addr: "127.0.0.1:0"}}
	w, err := f.acquire(ctx)
	require.NoError(t, err)
	assert.Len(t, w.proxies, 1)
	f.release()
	f.stopWorker()
}

func TestWorkerEnv(t *testing.T) {
	got := workerEnv([]string{"A=1", "KDEPS_API_LISTEN=127.0.0.1:9", "B=2"}, "KDEPS_API_LISTEN=", "C=3")
	assert.Equal(t, []string{"A=1", "B=2", "KDEPS_API_LISTEN=", "C=3"}, got)
	// boot clears a key, then sets it again: the last value wins.
	got = workerEnv([]string{"S=old"}, "S=", "C=3", "S=addr")
	assert.Equal(t, []string{"C=3", "S=addr"}, got)
}

// The worker never inherits the front's kdeps API address: the front holds it.
func TestScaleFront_WorkerGetsOwnAPIListen(t *testing.T) {
	t.Setenv("KDEPS_API_LISTEN", "127.0.0.1:1")
	t.Setenv("KDEPS_SCALE_HELPER", "serve-api-check")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := newTestFront(ctx, time.Minute)
	f.ports = []frontPort{{addr: "127.0.0.1:0"}}
	_, err := f.acquire(ctx)
	require.NoError(t, err, "the helper exits when KDEPS_API_LISTEN is inherited")
	f.release()
	f.stopWorker()
}

func TestProgressOut(t *testing.T) {
	cases := []struct {
		name         string
		direct, stop string
		setStop      bool
		quiet        bool
	}{
		{name: "plain run", quiet: false},
		{name: "kubernetes pod", direct: "1", quiet: false},
		{name: "worker of the front", direct: "1", setStop: true, quiet: true},
		{name: "worker with a stop address", direct: "1", stop: "127.0.0.1:1", setStop: true, quiet: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(scaleDirectEnv, tc.direct)
			if tc.setStop {
				t.Setenv(scaleStopAddrEnv, tc.stop)
			} else {
				t.Setenv(scaleStopAddrEnv, "")
				os.Unsetenv(scaleStopAddrEnv)
			}
			if got := progressOut() == io.Discard; got != tc.quiet {
				t.Fatalf("quiet = %v, want %v", got, tc.quiet)
			}
		})
	}
}

// The first start can download and start the model: it gets firstStart, not
// the short limit of a wake. A later wake keeps the short limit.
func TestScaleFront_FirstStartGetsTheLongerTimeout(t *testing.T) {
	t.Setenv("KDEPS_SCALE_HELPER", "slow")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f := newTestFront(ctx, 300*time.Millisecond)
	f.startTimeout = 500 * time.Millisecond
	f.firstStart = 20 * time.Second
	addr, _ := startTestFront(ctx, t, f)

	assert.Equal(t, "hello", get(t, addr), "the slow first start answers")
	require.Eventually(t, func() bool { return !f.running() }, 10*time.Second, 50*time.Millisecond,
		"idle stops the worker")

	req, err := stdhttp.NewRequestWithContext(t.Context(), stdhttp.MethodGet, "http://"+addr+"/", nil)
	require.NoError(t, err)
	resp, err := stdhttp.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, stdhttp.StatusServiceUnavailable, resp.StatusCode, "a slow wake still hits start_timeout")
}
