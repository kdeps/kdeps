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

// Package usage counts the tokens that the model calls of a run take. A
// counter travels in the context of the run, so a call counts wherever it is
// made: a chat, its tool rounds, judges, subagents, or an agent that a step
// calls.
package usage

import (
	"context"
	"slices"
	"sync"
	"time"
)

// Call is one answered model call.
type Call struct {
	Model   string
	Backend string
	// Input is every token that was sent, Cached the part of it that the
	// provider read from its prompt cache.
	Input  int64
	Cached int64
	Output int64
	// Estimated is set when the provider reported no count.
	Estimated bool
}

// Totals adds up calls.
type Totals struct {
	Calls     int64
	Input     int64
	Cached    int64
	Output    int64
	Estimated bool
	// Model is the model of the last call.
	Model string
	// Cost is in USD, for the calls whose model has a price. NoPrice is set
	// when one had none.
	Cost    float64
	NoPrice bool
}

func (t Totals) plus(c Call, cost *float64) Totals {
	usd := t.Cost
	if cost != nil {
		usd = round(usd + *cost)
	}
	return Totals{
		Calls:     t.Calls + 1,
		Input:     t.Input + c.Input,
		Cached:    t.Cached + c.Cached,
		Output:    t.Output + c.Output,
		Estimated: t.Estimated || c.Estimated,
		Model:     c.Model,
		Cost:      usd,
		NoPrice:   t.NoPrice || cost == nil,
	}
}

// Map is t as an expression reads it, with the names that the usage of a
// chat's output has.
func (t Totals) Map() map[string]any {
	var cost any // nil when it is not known
	if !t.NoPrice {
		cost = t.Cost
	}
	return map[string]any{
		"cost":             cost,
		"calls":            t.Calls,
		"promptTokens":     t.Input,
		"cachedTokens":     t.Cached,
		"completionTokens": t.Output,
		"totalTokens":      t.Input + t.Output,
	}
}

// LogFields is t as key-value pairs for a log line; none without a call.
func (t Totals) LogFields() []any {
	if t.Calls == 0 {
		return nil
	}
	fields := []any{"input_tokens", t.Input, "output_tokens", t.Output}
	if t.Cached > 0 {
		fields = append(fields, "cached_tokens", t.Cached)
	}
	if t.Cost > 0 {
		fields = append(fields, "cost_usd", t.Cost)
	}
	if t.Estimated {
		fields = append(fields, "tokens_estimated", true)
	}
	return fields
}

// Meter counts the calls of one run, in total and for each step.
type Meter struct {
	run     Run // of the outermost meter
	unsaved sync.Once
	mu      sync.Mutex
	total   Totals
	steps   map[string]Totals
}

func (m *Meter) add(step string, c Call, cost *float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.total = m.total.plus(c, cost)
	if m.steps == nil {
		m.steps = map[string]Totals{}
	}
	m.steps[step] = m.steps[step].plus(c, cost)
}

// Total is what the run used so far. A nil meter has counted nothing.
func (m *Meter) Total() Totals {
	if m == nil {
		return Totals{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.total
}

// Step is what the step used so far.
func (m *Meter) Step(id string) Totals {
	if m == nil {
		return Totals{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.steps[id]
}

type scopeKey struct{}

// scope is where a call counts: in a meter, for a step of it, and in the
// scope around it (the run that called this one).
type scope struct {
	meter *Meter
	step  string
	outer *scope
	watch bool // it only looks on: the history starts at the run inside it
}

func scopeOf(ctx context.Context) *scope {
	if ctx == nil {
		return nil
	}
	s, _ := ctx.Value(scopeKey{}).(*scope)
	return s
}

// WithMeter gives ctx a meter of its own. What it counts, the meter around it
// counts too.
func WithMeter(ctx context.Context) (context.Context, *Meter) {
	m := &Meter{}
	return context.WithValue(ctx, scopeKey{}, &scope{meter: m, outer: scopeOf(ctx)}), m
}

// Watch gives ctx a meter that counts the calls of the runs under it. For the
// history and the limits, those runs stay runs of their own.
func Watch(ctx context.Context) (context.Context, *Meter) {
	m := &Meter{}
	return context.WithValue(ctx, scopeKey{}, &scope{meter: m, watch: true, outer: scopeOf(ctx)}), m
}

// WithRun is WithMeter for the run of an agent. The calls of a run that no
// other run started go to the history.
func WithRun(ctx context.Context, run Run) context.Context {
	ctx, meter := WithMeter(ctx)
	meter.run = run
	return ctx
}

// WithStep counts the calls under ctx for the step id, also those of the steps
// that it runs. The outermost step of a run counts.
func WithStep(ctx context.Context, id string) context.Context {
	s := scopeOf(ctx)
	if s == nil || s.step != "" {
		return ctx
	}
	return context.WithValue(ctx, scopeKey{}, &scope{meter: s.meter, step: id, outer: s.outer})
}

// From is the meter of the run that ctx belongs to, or nil.
func From(ctx context.Context) *Meter {
	if s := scopeOf(ctx); s != nil {
		return s.meter
	}
	return nil
}

// Record counts a call that step made in every meter of ctx.
func Record(ctx context.Context, step string, c Call) {
	cost := pricesOrNone().cost(c)
	var inside []string
	for s := scopeOf(ctx); s != nil; s = s.outer {
		id := s.step
		if id == "" {
			id = step
		}
		s.meter.add(id, c, cost)
		step = "" // the id of a step means nothing in the run around it
		switch {
		case s.watch:
		case s.outer != nil && !s.outer.watch:
			if agent := s.meter.run.Agent; agent != "" && !slices.Contains(inside, agent) {
				inside = append([]string{agent}, inside...)
			}
		default:
			s.meter.remember(Entry{
				Time: time.Now().UTC().Truncate(time.Second), Run: s.meter.run, Inside: inside, Step: id,
				Model: c.Model, Backend: c.Backend,
				Input: c.Input, Cached: c.Cached, Output: c.Output, Estimated: c.Estimated, Cost: cost,
			})
		}
	}
}
