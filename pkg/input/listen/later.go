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
	"fmt"
	"sync"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/runstate"
)

// later holds events before they run: delay holds each one, debounce keeps
// only the last event of a burst per key.
type later struct {
	d        *dispatcher
	emit     emitFunc
	delay    time.Duration
	debounce time.Duration
	mu       sync.Mutex
	fire     sync.Mutex // one event runs at a time
	pending  map[string]*pendingEvent
	waiting  []*heldEvent // delay only: arrival order, even if timers fire together
}

// heldEvent is one delayed event. due is set when its timer fires. A later
// arrival that becomes due first stays in waiting until the earlier ones run.
type heldEvent struct {
	ctx   context.Context
	ev    Event
	due   bool
	done  func()
	timer *time.Timer
}

type pendingEvent struct {
	timer *time.Timer
	run   string
	done  func()
}

// newLater returns nil when the listener sets neither delay nor debounce.
func newLater(spec domain.ListenSpec, d *dispatcher, emit emitFunc) (*later, error) {
	l := &later{d: d, emit: emit, pending: map[string]*pendingEvent{}}
	var err error
	if l.delay, err = positive("delay", spec.Delay); err != nil {
		return nil, err
	}
	if l.debounce, err = positive("debounce", spec.Debounce); err != nil {
		return nil, err
	}
	if l.delay == 0 && l.debounce == 0 {
		return nil, nil //nolint:nilnil // no hold: the caller keeps its emit
	}
	return l, nil
}

func positive(name, value string) (time.Duration, error) {
	if value == "" {
		return 0, nil
	}
	v, err := time.ParseDuration(value)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s %q is not a positive duration", name, value)
	}
	return v, nil
}

// schedule holds ev, then emits it. The run stays queued while it waits; an
// idle stop waits for it.
func (l *later) schedule(ctx context.Context, ev Event) error {
	run := runIDFrom(ctx)
	done := runstate.Begin()
	if l.debounce == 0 {
		l.delayOne(ctx, ev, done)
		return nil
	}
	k := ""
	if l.d.key != nil {
		var err error
		if k, err = l.d.key(ev); err != nil {
			done()
			return fmt.Errorf("key: %w", err)
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if old := l.pending[k]; old != nil && old.timer.Stop() {
		l.replaced(old.run, run)
		old.done()
	}
	p := &pendingEvent{run: run, done: done}
	p.timer = time.AfterFunc(l.debounce+l.delay, func() {
		l.mu.Lock()
		if l.pending[k] == p {
			delete(l.pending, k)
		}
		l.mu.Unlock()
		l.fire.Lock()
		l.runOne(ctx, ev, done)
		l.fire.Unlock()
	})
	l.pending[k] = p
	return nil
}

// delayOne holds ev for l.delay. Timers that fire out of order still run in
// the order the events arrived.
func (l *later) delayOne(ctx context.Context, ev Event, done func()) {
	item := &heldEvent{ctx: ctx, ev: ev, done: done}
	l.mu.Lock()
	l.waiting = append(l.waiting, item)
	l.mu.Unlock()
	item.timer = time.AfterFunc(l.delay, func() { l.markDue(item) })
}

func (l *later) markDue(item *heldEvent) {
	l.mu.Lock()
	already := item.due
	item.due = true
	l.mu.Unlock()
	if !already {
		l.releaseDue()
	}
}

// releaseDue runs every delayed event that is due, stopping at the first
// arrival that is still waiting. l.fire is held across the run so a second
// timer cannot pass an earlier event.
func (l *later) releaseDue() {
	l.fire.Lock()
	defer l.fire.Unlock()
	for {
		item := l.popDue()
		if item == nil {
			return
		}
		l.runOne(item.ctx, item.ev, item.done)
	}
}

func (l *later) popDue() *heldEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.waiting) == 0 || !l.waiting[0].due {
		return nil
	}
	item := l.waiting[0]
	l.waiting[0] = nil
	l.waiting = l.waiting[1:]
	return item
}

// runOne emits ev unless the listener has stopped. The caller holds l.fire.
func (l *later) runOne(ctx context.Context, ev Event, done func()) {
	defer done()
	if ctx.Err() != nil {
		return // the listener stopped: a restart fails the queued run
	}
	_ = l.emit(ctx, ev)
}

// replaced ends a held run that a newer event replaced.
func (l *later) replaced(old, by string) {
	opts := l.d.opts
	if old != "" && opts.runs != nil {
		_ = opts.runs.Replace(old, by)
		opts.feeds.finish(old)
	}
	_, _ = fmt.Fprintf(opts.Out, "[listen %s] a newer event replaced a held event (debounce)\n", l.d.id)
}
