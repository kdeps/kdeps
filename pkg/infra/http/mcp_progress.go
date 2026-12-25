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
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package http

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/events"
)

// progressEvery is how often a client hears that a long step still runs. Many
// clients give up on a call after 60 seconds without a word.
const progressEvery = 10 * time.Second

// callProgress tells an MCP client which step of its call runs.
type callProgress struct {
	send  func(any)
	token json.RawMessage

	mu    sync.Mutex
	count int
	now   string    // what the run does
	since time.Time // since when
	over  bool
}

// withProgress returns ctx with an emitter that sends notifications/progress,
// when the request asks for them with a progressToken. The returned func ends
// them: nothing about a call may come after its answer.
func (c *stdioCalls) withProgress(ctx context.Context, msg rpcMessage) (context.Context, func()) {
	var p struct {
		Meta struct {
			Token json.RawMessage `json:"progressToken"`
		} `json:"_meta"`
	}
	if msg.Method != mcpToolsCall || json.Unmarshal(msg.Params, &p) != nil || len(p.Meta.Token) == 0 {
		return ctx, func() {}
	}
	progress := &callProgress{send: c.send, token: p.Meta.Token, now: "Starting", since: time.Now()}
	go progress.repeat(ctx, progressEvery)
	return events.WithRunEmitter(ctx, progress), progress.end
}

func (p *callProgress) end() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.over = true
}

// Emit implements events.Emitter.
func (p *callProgress) Emit(e events.Event) {
	if e.Event == events.EventResourceStarted {
		p.say("Step " + e.ActionID)
	}
	if e.Event == events.EventApprovalWaiting {
		p.say("Step " + e.ActionID + " waits for a person: kdeps approve " + e.Detail)
	}
}

// Close implements events.Emitter.
func (p *callProgress) Close() {}

func (p *callProgress) say(what string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.now, p.since = what, time.Now()
	p.notify(what)
}

// notify sends one notification, unless the call is over. p.mu is held.
func (p *callProgress) notify(message string) {
	if p.over {
		return
	}
	p.count++
	p.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/progress", "params": map[string]any{
		"progressToken": p.token, "progress": p.count, "message": message,
	}})
}

// repeat says what still runs, until ctx ends with the call.
func (p *callProgress) repeat(ctx context.Context, every time.Duration) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			p.mu.Lock()
			p.notify(fmt.Sprintf("%s (%s)", p.now, time.Since(p.since).Round(time.Second)))
			p.mu.Unlock()
		}
	}
}
