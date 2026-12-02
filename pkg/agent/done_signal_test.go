// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package agent

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// variedNoopCalls is n tool rounds whose arguments differ, so the identical-call
// guard does not end the turn before the done-signal gate.
func variedNoopCalls(n int) []mockStreamResponse {
	out := make([]mockStreamResponse, n)
	for i := range out {
		out[i] = mockStreamResponse{
			toolCalls: []domain.StreamedToolCall{{
				ID: "1", Name: "noop", Arguments: fmt.Sprintf(`{"n":%d}`, i),
			}},
		}
	}
	return out
}

func TestSaysEverythingDone(t *testing.T) {
	yes := []string{
		"OK",
		"ok.",
		"OK!",
		"OK: everything is done",
		"ok: everything is done.",
		"Shipped the change.\nOK: everything is done",
	}
	for _, s := range yes {
		assert.Truef(t, saysEverythingDone(s), "%q", s)
	}
	no := []string{
		"",
		"okay",
		"not ok",
		"The work is OK: everything is done today",
		"I am not done",
		"OK: still working",
	}
	for _, s := range no {
		assert.Falsef(t, saysEverythingDone(s), "%q", s)
	}
}

func TestMarkJobAndTasksFinished(t *testing.T) {
	dir := t.TempDir()
	ms := NewMemoryStore(dir)
	ms.SetCwd(dir)
	require.NoError(t, ms.Set("task:2", "wire the handler"))
	l := makeTestLoop()
	l.memoryStore = ms
	l.openJob("ship the feature")
	var buf bytes.Buffer
	l.markJobAndTasksFinished(&buf)

	assert.True(t, l.job.Finished)
	require.Len(t, l.job.Tasks, 1)
	assert.True(t, l.job.Tasks[0].Finished)
	assert.Contains(t, buf.String(), "job finished: all tasks done")
	got, ok := ms.Get(jobStatusKey)
	require.True(t, ok)
	assert.Equal(t, jobStatusFinished, got.Value)
	task, ok := ms.Get("task:1:status")
	require.True(t, ok)
	assert.Equal(t, jobStatusFinished, task.Value)
	other, ok := ms.Get("task:2")
	require.True(t, ok)
	assert.Equal(t, jobStatusFinished, other.Value)
}

func TestRunStreaming_DoneSignalAfterManyRounds(t *testing.T) {
	responses := variedNoopCalls(doneSignalAfterRounds)
	responses = append(responses,
		mockStreamResponse{content: "Shipped the change."},
		mockStreamResponse{content: "Shipped the change.\nOK: everything is done"},
	)
	ms := &cfgRecordingStreamer{inner: mockStreamer{responses: responses}}
	loop := newStreamingLoop(ms, doneSignalAfterRounds+4)
	var buf bytes.Buffer
	got, err := loop.RunStreaming(t.Context(), "ship it", &buf)
	require.NoError(t, err)

	require.Len(t, ms.cfgs, doneSignalAfterRounds+2)
	assert.Contains(t, ms.cfgs[doneSignalAfterRounds+1].Prompt, "OK: everything is done")
	assert.Contains(t, got, "OK: everything is done")
	assert.Contains(t, got, "job finished: all tasks done")
	assert.NotContains(t, got, "job is not finished")
	assert.True(t, loop.job.Finished)
	require.NotEmpty(t, loop.job.Tasks)
	for _, task := range loop.job.Tasks {
		assert.True(t, task.Finished)
	}
}

func TestRunStreaming_ShortTurnDoesNotNeedDoneSignal(t *testing.T) {
	ms := &cfgRecordingStreamer{inner: mockStreamer{responses: []mockStreamResponse{
		{content: "The answer is 4."},
	}}}
	loop := newStreamingLoop(ms, 6)
	var buf bytes.Buffer
	got, err := loop.RunStreaming(t.Context(), "what is 2+2?", &buf)
	require.NoError(t, err)

	require.Len(t, ms.cfgs, 1)
	assert.Equal(t, "The answer is 4.", got)
	assert.False(t, loop.job.Finished)
	assert.NotContains(t, got, "job is not finished")
}

func TestRunStreaming_ContextBuildsWithTheTask(t *testing.T) {
	responses := variedNoopCalls(3)
	responses = append(responses, mockStreamResponse{content: "Working."})
	ms := &cfgRecordingStreamer{inner: mockStreamer{responses: responses}}
	loop := newStreamingLoop(ms, 6)
	var buf bytes.Buffer
	got, err := loop.RunStreaming(t.Context(), "ship the feature", &buf)
	require.NoError(t, err)
	require.Len(t, ms.cfgs, 4)
	assert.Equal(t, "Working.", got)
	assert.False(t, loop.job.Finished)
	assert.NotContains(t, got, "job is not finished")

	first := ms.cfgs[1].Messages
	assert.Contains(t, first, "Task at hand:")
	assert.Contains(t, first, "ship the feature")
	assert.Contains(t, first, "Context so far:")
	assert.Contains(t, first, "1. noop:")
	assert.NotContains(t, first, "2. noop:")

	second := ms.cfgs[2].Messages
	assert.Contains(t, second, "Task at hand:")
	assert.Contains(t, second, "1. noop:")
	assert.Contains(t, second, "2. noop:")
	assert.NotContains(t, second, "3. noop:")

	third := ms.cfgs[3].Messages
	assert.Contains(t, third, "ship the feature")
	assert.Contains(t, third, "1. noop:")
	assert.Contains(t, third, "2. noop:")
	assert.Contains(t, third, "3. noop:")
}

func TestRunStreaming_SingleStepEndsAfterOneAction(t *testing.T) {
	ms := &cfgRecordingStreamer{inner: mockStreamer{responses: []mockStreamResponse{
		{toolCalls: []domain.StreamedToolCall{{ID: "1", Name: "noop", Arguments: `{"n":0}`}}},
		{content: "Disk is 40% full."},
	}}}
	loop := newStreamingLoop(ms, 6)
	var buf bytes.Buffer
	got, err := loop.RunStreaming(t.Context(), "check disk space on server xyz", &buf)
	require.NoError(t, err)

	require.Len(t, ms.cfgs, 2)
	assert.Equal(t, "Disk is 40% full.", got)
	assert.NotContains(t, got, "job is not finished")
	assert.NotContains(t, got, "job finished: all tasks done")
	assert.False(t, loop.job.Finished)
	assert.Contains(t, ms.cfgs[1].Messages, "Task at hand:")
	assert.Contains(t, ms.cfgs[1].Messages, "check disk space on server xyz")
	assert.Contains(t, ms.cfgs[1].Messages, "1. noop:")
}

func TestRunStreaming_DoneSignalMissingLeavesTheJobOpen(t *testing.T) {
	responses := variedNoopCalls(doneSignalAfterRounds)
	for _, text := range []string{"Not yet.", "Still in prose.", "Almost.", "I stopped."} {
		responses = append(responses, mockStreamResponse{content: text})
	}
	ms := &cfgRecordingStreamer{inner: mockStreamer{responses: responses}}
	loop := newStreamingLoop(ms, doneSignalAfterRounds+8)
	var buf bytes.Buffer
	got, err := loop.RunStreaming(t.Context(), "ship it", &buf)
	require.NoError(t, err)

	last := ms.cfgs[len(ms.cfgs)-1]
	assert.Empty(t, last.Tools)
	assert.Contains(t, last.Prompt, "OK: everything is done")
	assert.Contains(t, got, "job is not finished")
	assert.False(t, loop.job.Finished)
	for _, task := range loop.job.Tasks {
		assert.False(t, task.Finished)
	}
}
