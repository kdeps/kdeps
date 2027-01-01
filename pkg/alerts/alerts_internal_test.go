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

package alerts

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/approvalmail"
)

// desk is a watcher with a clock and a mailbox of the test.
type desk struct {
	*Watcher

	t     *testing.T
	clock time.Time
	mu    sync.Mutex
	got   []Message
	fail  int // how many sends fail
}

func newDesk(t *testing.T, opts Options) *desk {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	d := &desk{t: t, clock: time.Date(2027, 1, 4, 8, 0, 0, 0, time.UTC)}
	d.open(opts)
	return d
}

func (d *desk) open(opts Options) {
	opts.Agent = "digest"
	opts.Logger = slog.New(slog.DiscardHandler)
	opts.Root = d.t.Context
	if opts.Settings.To == nil {
		opts.Settings.To = []Target{{kind: kindSlack}}
	}
	d.Watcher = Open(opts)
	d.now = func() time.Time { d.mu.Lock(); defer d.mu.Unlock(); return d.clock }
	d.gather, d.retries = time.Hour, []time.Duration{0}
	d.send = func(_ context.Context, _ Target, m Message) error {
		d.mu.Lock()
		defer d.mu.Unlock()
		if d.fail > 0 {
			d.fail--
			return errors.New("no answer")
		}
		d.got = append(d.got, m)
		return nil
	}
}

func (d *desk) pass(t time.Duration) { d.mu.Lock(); d.clock = d.clock.Add(t); d.mu.Unlock() }

// titles sends what waits, and returns the titles since the last call.
func (d *desk) titles() []string {
	d.Close()
	var out []string
	for _, m := range d.got {
		out = append(out, m.Title)
	}
	d.got = nil
	return out
}

func morning() Source    { return Source{Kind: KindListener, Name: "morning"} }
func check() Source      { return Source{Kind: KindRoute, Name: "GET /check"} }
func oneFails() []string { return []string{"digest: listener morning fails"} }

func refused() Failure {
	return Failure{What: "Step fetch failed.", Error: "step fetch failed: secret-data", RequestID: "r1"}
}

func TestWatcher_OneMessageAtTheStartAndOneAtTheEnd(t *testing.T) {
	d := newDesk(t, Options{})
	d.Worked(morning())
	assert.Empty(t, d.titles())
	d.Failed(morning(), refused())
	d.pass(time.Minute)
	d.Failed(morning(), refused())
	assert.Equal(t, oneFails(), d.titles())

	problems, err := Problems(File("digest"))
	require.NoError(t, err)
	require.Len(t, problems, 1)
	assert.Equal(t, 2, problems[0].Failures)
	assert.Contains(t, problems[0].Error, "secret-data")

	// Another process goes on with what the first one knew.
	d.open(Options{})
	d.pass(25 * time.Hour)
	d.Failed(morning(), refused())
	d.pass(time.Minute)
	d.Worked(morning())
	d.Worked(morning())
	d.Close()
	require.Len(t, d.got, 1)
	m := d.got[0]
	assert.Equal(t, "digest: listener morning still fails (and 1 more)", m.Title)
	assert.Contains(t, m.Text(), "listener morning works again\nIt failed 3 times, from ")
	assert.Contains(t, m.Text(), "Request: r1")
	assert.NotContains(t, m.Text(), "secret-data")

	d.pass(8 * 24 * time.Hour)
	d.refresh()
	problems, err = Problems(File("digest"))
	require.NoError(t, err)
	assert.Empty(t, problems, "what works for a week is forgotten")
}

func TestWatcher_FailsAndWorksInTurns(t *testing.T) {
	d := newDesk(t, Options{})
	d.Failed(morning(), refused())
	d.pass(time.Minute)
	d.Worked(morning())
	assert.Equal(t, []string{"digest: listener morning fails (and 1 more)"}, d.titles())
	d.pass(time.Minute)
	d.Failed(morning(), refused()) // within the hour: it waits
	d.look()
	assert.Empty(t, d.titles())
	d.pass(time.Hour)
	d.look()
	d.look()
	assert.Equal(t, oneFails(), d.titles())
	d.pass(time.Minute)
	d.Worked(morning())
	d.pass(time.Minute)
	d.Failed(morning(), refused())
	d.Worked(morning()) // nobody heard of this failure
	assert.Equal(t, []string{"digest: listener morning works again"}, d.titles())
}

func TestWatcher_After(t *testing.T) {
	d := newDesk(t, Options{After: 3})
	d.Failed(morning(), refused())
	d.Failed(morning(), refused())
	d.Worked(morning())
	d.Failed(morning(), refused())
	d.Failed(morning(), refused())
	assert.Empty(t, d.titles())
	d.Failed(morning(), refused())
	assert.Equal(t, oneFails(), d.titles())
	d.Failed(Source{Kind: KindAgent}, refused())
	assert.Equal(t, []string{"digest: kdeps run stops with an error"}, d.titles(), "a start does not wait for more")
}

func TestWatcher_Route(t *testing.T) {
	d := newDesk(t, Options{})
	d.Failed(check(), refused())
	for range routeGood - 1 {
		d.Worked(check())
	}
	assert.Equal(t, []string{"digest: GET /check fails"}, d.titles())
	d.Worked(check())
	assert.Equal(t, []string{"digest: GET /check works again"}, d.titles())
	d.pass(2 * time.Hour)
	d.Failed(check(), refused())
	d.pass(routeQuiet)
	d.Worked(check())
	d.Close()
	require.Len(t, d.got, 1)
	assert.Contains(t, d.got[0].Text(), "It failed one time")
}

func TestWatcher_Events(t *testing.T) {
	d := newDesk(t, Options{})
	events := Source{Kind: KindEvents, Name: "inbox"}
	d.Failed(events, refused())
	d.pass(time.Minute)
	d.Worked(events)
	d.Failed(events, refused())
	assert.Empty(t, d.titles(), "a connection that drops is normal")
	d.pass(eventsAfter)
	d.look()
	assert.Equal(t, []string{"digest: listener inbox gets no events"}, d.titles())
}

func TestWatcher_MessageThatDoesNotArrive(t *testing.T) {
	d := newDesk(t, Options{})
	d.fail = 1
	d.Failed(morning(), refused())
	assert.Equal(t, oneFails(), d.titles(), "it tries again")
	assert.Empty(t, Delivery(d.path))
	d.fail = 9
	d.Failed(check(), refused())
	assert.Empty(t, d.titles())
	assert.Contains(t, Delivery(d.path), "no answer")
	n, err := Clear(d.path)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.Empty(t, Delivery(d.path))
}

func TestWatcher_SendsByItself(t *testing.T) {
	d := newDesk(t, Options{})
	d.gather = time.Millisecond
	d.Failed(morning(), refused())
	require.Eventually(t, func() bool { d.mu.Lock(); defer d.mu.Unlock(); return len(d.got) == 1 },
		10*time.Second, 5*time.Millisecond)
	d.Close()
}

func TestWatcher_DeliverStops(t *testing.T) {
	d := newDesk(t, Options{})
	d.fail = 9
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.Error(t, d.deliver(ctx, Target{kind: kindSlack}, Message{}, []time.Duration{time.Hour}))
}

func TestWatcher_Nil(_ *testing.T) {
	var w *Watcher
	w.Failed(morning(), refused())
	w.Worked(morning())
	w.Serve()()
	w.Close()
}

func TestWatcher_DamagedFile(t *testing.T) {
	d := newDesk(t, Options{})
	require.NoError(t, os.MkdirAll(Dir(), 0o700))
	require.NoError(t, os.WriteFile(d.path, []byte("{"), 0o600))
	d.open(Options{})
	d.Failed(morning(), refused())
	_, err := Problems(d.path)
	require.Error(t, err)
	_, err = Clear(d.path)
	require.Error(t, err)
	require.NoError(t, os.WriteFile(d.path, []byte(`{"problem listener morning": "x"}`), 0o600))
	problems, err := Problems(d.path)
	require.NoError(t, err)
	assert.Empty(t, problems)
}

func TestServe_CrashPingAndStart(t *testing.T) {
	var pings sync.Map
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		pings.Store(r.Method, true)
	}))
	defer server.Close()
	d := newDesk(t, Options{})
	d.Settings.Ping = server.URL
	d.settle, d.beat = time.Millisecond, time.Millisecond
	d.Failed(Source{Kind: KindAgent}, refused())
	stop := d.Serve()
	require.Eventually(t, func() bool { _, ok := pings.Load(http.MethodGet); return ok },
		10*time.Second, 5*time.Millisecond)
	stop()
	assert.Equal(t, []string{"digest: kdeps run stops with an error (and 1 more)"}, d.titles(),
		"it runs again: the failed start is over")
	d.Serve()()
	assert.Empty(t, d.titles(), "a normal stop")

	// A process that ended without a stop leaves its sign of life.
	d.save(keyRunning, func(any) any { return sign{At: d.now()} })
	d.settle = time.Hour
	stop = d.Serve()
	assert.Equal(t, []string{"digest: it stopped by itself, and runs again"}, d.titles())
	second := Open(d.Options)
	second.Serve()() // another copy of the agent: no crash, and the sign stays
	_, there, err := d.store.Get(keyRunning)
	require.NoError(t, err)
	assert.True(t, there)
	stop()

	d.save(keyRunning, func(any) any { return sign{At: d.now()} })
	d.Serve()()
	assert.Empty(t, d.titles(), "one message in an hour")
	d.pass(time.Hour)
	d.save(keyRunning, func(any) any { return sign{At: d.now()} })
	d.Serve()()
	d.Close()
	require.Len(t, d.got, 1)
	assert.Contains(t, d.got[0].Text(), "This happened 3 times since")
}

func TestServe_PingFails(t *testing.T) {
	d := newDesk(t, Options{})
	d.Settings.Ping = "http://127.0.0.1:1/"
	d.settle = time.Millisecond
	stop := d.Serve()
	time.Sleep(50 * time.Millisecond)
	stop()
	assert.Empty(t, d.titles())
}

func TestLoad(t *testing.T) {
	t.Setenv(approvalmail.EnvHost, "")
	t.Setenv(EnvTo, "https://hooks.slack.com/services/T/B/x, https://discord.com/api/webhooks/1/x,"+
		"https://chat.googleapis.com/v1/spaces/x https://ntfy.sh/abc,https://x.logic.azure.com/w,"+
		"https://api.telegram.org/botT/sendMessage?chat_id=5,https://example.com/hook?key=secret")
	t.Setenv(EnvPing, "https://hc-ping.com/secret")
	s, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "Slack, Discord, Google Chat, ntfy, Microsoft Teams, Telegram, a webhook on example.com, "+
		"a sign of life to hc-ping.com", s.Summary())
	assert.Equal(t, "nowhere", Settings{}.Summary())

	for value, want := range map[string]string{
		"hooks.slack.com/secret":                 "entry 1: not an email address",
		"ftp://example.com/secret":               "begins with https://",
		"https://api.telegram.org/botsecret":     "chat_id",
		"me@example.com":                         approvalmail.EnvHost,
		"https://api.telegram.org/b/sendMessage": "chat_id",
	} {
		t.Setenv(EnvTo, value)
		_, err = Load()
		require.ErrorContains(t, err, want)
		assert.NotContains(t, err.Error(), "secret")
	}
	t.Setenv(EnvTo, "")
	t.Setenv(EnvPing, "secret")
	_, err = Load()
	require.ErrorContains(t, err, EnvPing)
	t.Setenv(EnvPing, "")
	t.Setenv(EnvTo, "me@example.com")
	t.Setenv(approvalmail.EnvHost, "127.0.0.1")
	t.Setenv(approvalmail.EnvPort, "1")
	s, err = Load()
	require.NoError(t, err)
	assert.Equal(t, "email to me@example.com", s.Summary())
	assert.False(t, s.SendTest(t.Context(), "digest", func(_ string, sendErr error) { require.Error(t, sendErr) }))
}

func TestRequest(t *testing.T) {
	m := newMessage("digest", []Notice{{Event: EventFails, Source: check(), What: "Step a <b> failed.", Failures: 1}})
	body := func(kind, to string) (string, map[string]any) {
		address, contentType, data, err := Target{kind: kind, to: to}.request(m)
		require.NoError(t, err)
		assert.Equal(t, "application/json", contentType)
		out := map[string]any{}
		require.NoError(t, json.Unmarshal(data, &out))
		return address, out
	}
	_, got := body(kindSlack, "")
	assert.Contains(t, got["text"], "Step a &lt;b&gt; failed.")
	_, got = body(kindDiscord, "")
	assert.Contains(t, got["content"], "digest: GET /check fails\n")
	address, got := body(kindTelegram, "https://api.telegram.org/botT/sendMessage?chat_id=5")
	assert.Equal(t, "https://api.telegram.org/botT/sendMessage", address)
	assert.Equal(t, "5", got["chat_id"])
	_, got = body(kindTeams, "")
	assert.Equal(t, "message", got["type"])
	_, got = body(kindWebhook, "")
	assert.Equal(t, "digest", got["agent"])
	assert.Len(t, got["alerts"], 1)
	_, contentType, data, err := Target{kind: kindNtfy}.request(m)
	require.NoError(t, err)
	assert.Contains(t, contentType, "text/plain")
	assert.True(t, strings.HasPrefix(string(data), "digest: GET /check fails\n"))
	m.Notices[0].What = strings.Repeat("é", maxText)
	_, _, data, err = Target{kind: kindNtfy}.request(m)
	require.NoError(t, err)
	assert.Len(t, []rune(string(data)), maxText+3)
	_, _, _, err = Target{kind: kindTelegram, to: "x"}.request(m)
	require.Error(t, err)
}

func TestSendTest(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/gone" {
			http.Error(rw, "no_service", http.StatusNotFound)
			return
		}
		data, _ := io.ReadAll(r.Body)
		got += string(data)
	}))
	defer server.Close()
	t.Setenv(EnvTo, server.URL+"/ok")
	t.Setenv(EnvPing, server.URL+"/ping")
	s, err := Load()
	require.NoError(t, err)
	assert.True(t, s.SendTest(t.Context(), "digest", func(_ string, sendErr error) { require.NoError(t, sendErr) }))
	assert.Contains(t, got, "this is a test")
	t.Setenv(EnvTo, server.URL+"/gone?key=secret")
	s, err = Load()
	require.NoError(t, err)
	var said []string
	assert.False(t, s.SendTest(t.Context(), "digest", func(name string, sendErr error) {
		if sendErr != nil {
			said = append(said, name+" "+sendErr.Error())
		}
	}))
	assert.Equal(t, []string{"a webhook on 127.0.0.1 127.0.0.1 answered 404 Not Found no_service"}, said)
	server.Close()
	err = s.To[0].send(t.Context(), newMessage("digest", []Notice{{Event: EventTest}}))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret")
}

func TestTitles(t *testing.T) {
	assert.Equal(t, "the run fails", Notice{Event: EventFails, Source: Source{Kind: KindRun}}.title())
	assert.Equal(t, "listener a, its events", Source{Kind: KindEvents, Name: "a"}.Label())
}

func TestDir_NoHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	assert.Contains(t, filepath.ToSlash(Dir()), "kdeps-alerts")
}

// On a disk that kdeps cannot write to, the message still goes out.
func TestWatcher_NoFile(t *testing.T) {
	d := newDesk(t, Options{})
	require.NoError(t, os.MkdirAll(filepath.Dir(Dir()), 0o700))
	require.NoError(t, os.WriteFile(Dir(), nil, 0o600)) // a file in the place of the folder
	d.Failed(morning(), refused())
	d.look()
	d.Failed(morning(), refused())
	assert.Equal(t, oneFails(), d.titles())
	d.Worked(morning())
	d.Serve()()
	assert.Empty(t, d.titles())
}
