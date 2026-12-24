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

package selftest

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestRun_Event(t *testing.T) {
	event := map[string]any{"id": 42}
	yes := true
	var got map[string]any
	run := func(ctx context.Context, listener string, ev map[string]any) (any, error) {
		if listener == "" { // not in the case that times out: its run goes on
			got = ev
		}
		if listener == "slow" {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		if listener == "bad" {
			return nil, errors.New("step failed")
		}
		steps := domain.StepLogFrom(ctx)
		steps.Ran("reply")
		steps.Called("reply", map[string]any{"text": "hi", "n": "42", "list": []any{"a", 1.0}}, nil)
		return "done", nil
	}
	tests := []domain.TestCase{
		{Name: "ok", Event: &event, Assert: domain.TestAssert{
			Body: &domain.TestBodyAssert{Equals: "done"},
			Steps: map[string]domain.TestStepAssert{
				"reply": {Ran: &yes, With: map[string]any{"text": "hi", "n": 42, "list": []any{"a", 1}}},
			},
		}},
		{Name: "error", Event: &event, Listener: "bad"},
		{Name: "slow", Event: &event, Listener: "slow", Timeout: "20ms"},
		{Name: "step", Event: &event, Listener: "chat", Assert: domain.TestAssert{
			Steps: map[string]domain.TestStepAssert{"llm": {Ran: &yes}},
		}},
	}
	res := Run(t.Context(), nil, tests, Options{Event: run})
	require.NoError(t, res[0].Err)
	assert.Zero(t, res[0].Status)
	assert.InDelta(t, 42.0, got["id"], 0, "a number is a JSON number, as from a service")
	require.EqualError(t, res[1].Err, "step failed")
	require.ErrorContains(t, res[2].Err, "20ms")
	require.EqualError(t, res[3].Err, "step llm: it did not run")

	res = Run(t.Context(), nil, tests[:1], Options{})
	require.ErrorContains(t, res[0].Err, "no listener")
}

func TestOutputText(t *testing.T) {
	for want, in := range map[string]any{"": nil, "a": "a", `{"a":1}`: map[string]any{"a": 1}} {
		got, err := outputText(in)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
	_, err := outputText(make(chan int))
	require.Error(t, err)
	_, err = asJSON(map[string]any{"a": make(chan int)})
	require.Error(t, err)
}

func TestCheckSteps(t *testing.T) {
	log := domain.NewStepLog()
	log.Ran("reply")
	log.Called("reply", map[string]any{"body": map[string]any{"text": "one"}, "list": []any{"a"}}, nil)
	log.Called("reply", map[string]any{"body": map[string]any{"text": "two"}, "list": []any{"a"}}, nil)
	log.Ran("broken")
	log.Called("broken", nil, errors.New("bad expression"))
	with := func(v map[string]any) domain.TestStepAssert { return domain.TestStepAssert{With: v} }
	no := false
	require.NoError(t, checkSteps(log, map[string]domain.TestStepAssert{
		"reply": with(map[string]any{"body": map[string]any{"text": "one"}}), "llm": {Ran: &no},
	}))
	for want, c := range map[string]struct {
		id   string
		step domain.TestStepAssert
	}{
		"step reply: it ran, expected ran: false":                    {"reply", domain.TestStepAssert{Ran: &no}},
		"step llm: it did not run":                                   {"llm", with(map[string]any{"a": 1})},
		"step broken: bad expression":                                {"broken", with(map[string]any{"a": 1})},
		"step reply: with.body.text: expected three, got two":        {"reply", with(map[string]any{"body": map[string]any{"text": "three"}})},
		"step reply: with.x: not set, expected 1":                    {"reply", with(map[string]any{"x": 1})},
		"step reply: with.list: expected [\"a\",\"b\"], got [\"a\"]": {"reply", with(map[string]any{"list": []any{"a", "b"}})},
		"step reply: with.list[0]: expected b, got a":                {"reply", with(map[string]any{"list": []any{"b"}})},
		"step reply: with.list: expected {\"a\":1}, got [\"a\"]":     {"reply", with(map[string]any{"list": map[string]any{"a": 1}})},
	} {
		require.EqualError(t, checkSteps(log, map[string]domain.TestStepAssert{c.id: c.step}), want)
	}
}
