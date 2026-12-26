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

package listen

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// watchRig polls a fake tool with a watch, one look at a time.
type watchRig struct {
	t      *testing.T
	src    *pollSource
	emit   emitFunc
	events []Event
	fail   bool
	out    *syncBuf
	fails  pollFailures
}

func newWatchRig(t *testing.T, spec domain.ListenSpec, dir string, replies ...string) *watchRig {
	t.Helper()
	t.Setenv("KDEPS_DATA_DIR", filepath.Join(dir, "data"))
	fakeTool(t, replies...)
	r := &watchRig{t: t, out: &syncBuf{}}
	spec.Poll.Tool = "fake_get"
	exec := func(_ context.Context, _ string, ev Event) (any, error) {
		r.events = append(r.events, ev)
		if r.fail {
			return nil, errors.New("alert failed")
		}
		return "ok", nil
	}
	src, emit, err := setupListener(spec, spec, "w", newWebhookHub(), nil,
		Options{ProjectDir: dir, Exec: exec, Out: r.out, Logger: slog.Default()})
	require.NoError(t, err)
	r.src, r.emit = src.(*pollSource), emit
	r.fails = pollFailures{source: r.src}
	return r
}

// look polls once and returns what happened, one text for each event.
func (r *watchRig) look() []string {
	r.t.Helper()
	r.events = nil
	_, err := r.src.pollOnce(r.t.Context(), "", r.emit)
	r.fails.next(r.t.Context(), err, scheduleNow())
	r.src.tellOutage(r.t.Context(), &r.fails, err, r.emit)
	var got []string
	for _, ev := range r.events {
		w := ev[eventWatch].(map[string]any)
		text := w["change"].(string)
		if w["now"] != nil || w["before"] != nil {
			text += " " + shortText(w["before"]) + ">" + shortText(w["now"])
		}
		if w["error"] != nil {
			text += " " + w["error"].(string)
		}
		got = append(got, text)
	}
	return got
}

func pollWatch(items string, w domain.ListenWatchSpec) domain.ListenSpec {
	return domain.ListenSpec{ID: "w", Poll: &domain.ListenPollSpec{Items: items, Watch: &w}}
}

func TestWatch_Value(t *testing.T) {
	dir := t.TempDir()
	spec := pollWatch("", domain.ListenWatchSpec{Value: "data.price"})
	r := newWatchRig(t, spec, dir,
		`{"data":{"price":20,"n":1}}`, `{"data":{"price":20,"n":2}}`, `{"data":{"price":15}}`, `{"data":{"price":15}}`)
	assert.Empty(t, r.look(), "the first look starts no run")
	assert.Contains(t, r.out.String(), "[listen w] first look: 20. A change starts a run")
	assert.Empty(t, r.look())
	assert.Equal(t, []string{"changed 20>15"}, r.look())
	assert.Equal(t, map[string]any{"price": float64(15)}, r.events[0]["data"], "the event has the reply too")
	assert.Empty(t, r.look())

	// A restart knows the last value.
	r = newWatchRig(t, spec, dir, `{"data":{"price":15}}`, `{"data":{"price":null}}`)
	assert.Empty(t, r.look())
	assert.Equal(t, []string{"changed 15>null"}, r.look())

	// Another value to watch is another first look.
	r = newWatchRig(t, pollWatch("", domain.ListenWatchSpec{Value: "data.n"}), dir, `{"data":{"n":1}}`)
	assert.Empty(t, r.look())
	assert.Contains(t, r.out.String(), "first look: 1.")
}

func TestWatch_WholeReplyAndFirstRun(t *testing.T) {
	r := newWatchRig(t, pollWatch("", domain.ListenWatchSpec{First: "run"}), t.TempDir(),
		`{"body":"a","headers":{"Date":"1"}}`, `{"body":"a","headers":{"Date":"2"}}`, "plain text", "plain  text two")
	assert.Equal(t, []string{`new null>{"body":"a"}`}, r.look())
	assert.Empty(t, r.look(), "the headers do not count")
	assert.Equal(t, []string{`changed {"body":"a"}>{"text":"plain text"}`}, r.look())
	assert.Equal(t, "plain text", r.events[0]["text"])
	assert.Len(t, r.look(), 1)
}

func TestWatch_List(t *testing.T) {
	r := newWatchRig(t, pollWatch("items", domain.ListenWatchSpec{ID: "id"}), t.TempDir(),
		`{"items":[{"id":1,"t":"a"},{"id":2}]}`, `{"items":[{"id":3},{"id":1,"t":"b"}]}`, `{"items":[]}`,
		`{"items":[{"id":2}]}`)
	assert.Empty(t, r.look())
	assert.Contains(t, r.out.String(), "first look: 2 items")
	assert.Equal(t, []string{"new"}, r.look(), "only the new id")
	assert.InDelta(t, 3, r.events[0]["id"], 0)
	assert.Empty(t, r.look())
	assert.Empty(t, r.look(), "an id that comes back is not new")

	r = newWatchRig(t, pollWatch("", domain.ListenWatchSpec{ID: "id", Value: "price"}), t.TempDir(),
		`[{"id":"a","price":1}]`, `[{"id":"a","price":2},{"id":"b","price":9}]`)
	assert.Empty(t, r.look())
	assert.Contains(t, r.out.String(), "first look: 1 item.")
	assert.Equal(t, []string{"changed 1>2", "new null>9"}, r.look())

	r = newWatchRig(t, pollWatch("", domain.ListenWatchSpec{}), t.TempDir(), `["a"]`, `["b","a"]`)
	assert.Empty(t, r.look())
	assert.Equal(t, []string{"new"}, r.look(), "with no id the item is its own name")
	assert.Equal(t, "b", r.events[0]["value"])
}

func TestWatch_Selector(t *testing.T) {
	r := newWatchRig(t, pollWatch("", domain.ListenWatchSpec{Value: "body", Selector: ".price"}), t.TempDir(),
		`{"body":"<p class=price> $20 </p><i>1</i>"}`, `{"body":"<p class=price>$20</p><i>2</i>"}`,
		`{"body":"<p class=price>$15</p>"}`)
	assert.Empty(t, r.look())
	assert.Empty(t, r.look())
	assert.Equal(t, []string{"changed $20>$15"}, r.look())
}

func TestWatch_FailedRunIsTriedAgain(t *testing.T) {
	r := newWatchRig(t, pollWatch("", domain.ListenWatchSpec{Value: "n"}), t.TempDir(), `{"n":1}`, `{"n":2}`)
	assert.Empty(t, r.look())
	r.fail = true
	assert.Len(t, r.look(), 1)
	assert.Contains(t, r.out.String(), "the run failed (1 of 3): the next look tries it again")
	r.fail = false
	assert.Equal(t, []string{"changed 1>2"}, r.look())
	assert.Empty(t, r.look())

	r = newWatchRig(t, pollWatch("", domain.ListenWatchSpec{Value: "n"}), t.TempDir(), `{"n":1}`, `{"n":2}`)
	assert.Empty(t, r.look())
	r.fail = true
	for range 3 {
		assert.Len(t, r.look(), 1)
	}
	assert.Contains(t, r.out.String(), "failed 3 times: kdeps leaves this change out")
	assert.Empty(t, r.look())
}

func TestWatch_Outage(t *testing.T) {
	dir := t.TempDir()
	spec := pollWatch("", domain.ListenWatchSpec{Value: "n", Failures: 2})
	r := newWatchRig(t, spec, dir, "ERR", "ERR", "ERR", `{"n":1}`, `{"n":1}`, "ERR", `{"n":2}`, "ERR", "ERR")
	assert.Empty(t, r.look())
	assert.Equal(t, []string{"failed tool down"}, r.look())
	assert.NotEmpty(t, r.events[0][eventWatch].(map[string]any)["since"])
	assert.Empty(t, r.look(), "an outage is told once")
	assert.Equal(t, []string{"works"}, r.look())
	assert.Empty(t, r.look())
	assert.Empty(t, r.look(), "one failed poll is no outage")
	assert.Equal(t, []string{"changed 1>2"}, r.look())
	assert.Empty(t, r.look())
	assert.Len(t, r.look(), 1)

	// A restart in an outage does not tell it again.
	r = newWatchRig(t, spec, dir, "ERR", "ERR", "ERR", `{"n":2}`)
	for range 3 {
		assert.Empty(t, r.look())
	}
	r.fail = true
	assert.Equal(t, []string{"works"}, r.look())
	r.fail = false
	assert.Equal(t, []string{"works"}, r.look())
}

func TestWatch_WrongPaths(t *testing.T) {
	cases := []struct {
		watch domain.ListenWatchSpec
		reply string
		want  string
	}{
		{domain.ListenWatchSpec{Value: "data.prise"}, `{"data":{"price":1,"id":2}}`,
			"watch.value: nothing at data.prise; data has: id, price"},
		{domain.ListenWatchSpec{Value: "a.b"}, `{"a":[1]}`, "nothing at a.b; a is a list"},
		{domain.ListenWatchSpec{Value: "a.b"}, `{"a":1}`, "nothing at a.b; a is no object"},
		{domain.ListenWatchSpec{ID: "guid"}, `[{"id":1}]`, "watch.id: nothing at guid; the reply has: id"},
		{domain.ListenWatchSpec{Value: "x"}, `[1]`, "set watch.id"},
		{domain.ListenWatchSpec{ID: "id", Value: "x"}, `[{"id":1}]`, "watch.value: nothing at x"},
		{domain.ListenWatchSpec{Selector: "p"}, `{"body":"<p>"}`, "set watch.value to the field with the HTML"},
		{domain.ListenWatchSpec{Value: "body", Selector: "p"}, `{"body":"<b>x</b>"}`, "no element with text matches p"},
	}
	for _, tc := range cases {
		r := newWatchRig(t, pollWatch("", tc.watch), t.TempDir(), tc.reply)
		_, err := r.src.pollOnce(t.Context(), "", r.emit)
		require.ErrorContains(t, err, tc.want)
	}
	assert.Equal(t, "b", pathOf([]any{"a", "b"}, "1"))
}

func TestPoll_ItemsLeadNowhere(t *testing.T) {
	var log strings.Builder
	r := newWatchRig(t, pollWatch("data.list", domain.ListenWatchSpec{ID: "id"}), t.TempDir(),
		`{"data":{"rows":[]}}`, `{"data":{"rows":[]}}`, `{"data":{"list":null}}`)
	r.src.logger = textLogger(&log)
	for range 3 {
		assert.Empty(t, r.look())
	}
	assert.Equal(t, 1, strings.Count(log.String(), "nothing at data.list; data has: rows"))
}

func TestWatch_KeepsNoEndlessList(t *testing.T) {
	r := newWatchRig(t, pollWatch("", domain.ListenWatchSpec{ID: "id"}), t.TempDir(), `[{"id":"now"}]`)
	assert.Empty(t, r.look())
	for i := range watchKeep + 1 {
		r.src.watch.state.Seen[strings.Repeat("x", i%7)+string(rune(i+1))] = nil
	}
	assert.Empty(t, r.look())
	assert.Equal(t, map[string]any{"now": nil}, r.src.watch.state.Seen)
}

func TestWatch_CannotSave(t *testing.T) {
	r := newWatchRig(t, pollWatch("", domain.ListenWatchSpec{}), t.TempDir(), `{"n":1}`)
	block := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(block, nil, 0o600))
	r.src.watch.path = filepath.Join(block, "w.watch")
	_, err := r.src.pollOnce(t.Context(), "", r.emit)
	require.Error(t, err)
}

func TestNeedTool(t *testing.T) {
	require.NoError(t, needTool("http_request"))
	require.EqualError(t, needTool("http_requst"), `kdeps has no tool "http_requst"; did you mean "http_request"?`)

	old := haveTool
	haveTool = needTool
	t.Cleanup(func() { haveTool = old; assets.SetOnDemand(nil) })
	specs := []domain.ListenSpec{
		{File: &domain.ListenFileSpec{Path: "x"}},
		{ID: "p", Poll: &domain.ListenPollSpec{Tool: "no_such"}},
	}
	require.ErrorContains(t, CheckTools(specs), `listen p: kdeps has no tool "no_such"`)
	specs[1] = domain.ListenSpec{
		Websocket: &domain.ListenWebsocketSpec{Open: &domain.ListenToolCall{Tool: "offline_a"}},
	}
	assets.SetOnDemand(func(string) error { return errors.New("no network") })
	require.NoError(t, CheckTools(specs), "a failed download is no mistake in the workflow")
	require.ErrorContains(t, needTool("offline_b"), "is not installed: no network")
	assets.SetOnDemand(func(string) error { return nil })
	require.NoError(t, CheckTools(specs))
}
