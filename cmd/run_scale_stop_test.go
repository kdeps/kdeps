// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/runstate"
)

func TestStopHub_ClosingTheConnectionStopsTheWorker(t *testing.T) {
	hub, err := newStopHub(t.Context(), nil)
	require.NoError(t, err)
	defer hub.close()
	token := newStopToken()
	connected := hub.expect(token)
	stopped := make(chan bool, 1)
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token, func(keep bool) { stopped <- keep }, func() {}))
	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker did not connect")
	}
	assert.True(t, hub.stop(token, false))
	select {
	case keep := <-stopped:
		assert.False(t, keep, "a plain stop stops the model servers too")
	case <-time.After(5 * time.Second):
		t.Fatal("the front did not stop the worker")
	}
	assert.False(t, hub.stop(token, false), "a stopped worker has no connection")
}

func TestStopHub_IdleStopKeepsTheModels(t *testing.T) {
	hub, err := newStopHub(t.Context(), nil)
	require.NoError(t, err)
	defer hub.close()
	token := newStopToken()
	connected := hub.expect(token)
	stopped := make(chan bool, 1)
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token, func(keep bool) { stopped <- keep }, func() {}))
	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker did not connect")
	}
	assert.True(t, hub.stop(token, true))
	select {
	case keep := <-stopped:
		assert.True(t, keep, "an idle stop leaves the model servers up")
	case <-time.After(5 * time.Second):
		t.Fatal("the idle stop did not stop the worker")
	}
}

func TestStopHub_UnknownTokenAndNoWorker(t *testing.T) {
	hub, err := newStopHub(t.Context(), nil)
	require.NoError(t, err)
	defer hub.close()
	assert.False(t, hub.stop("never", false), "a worker that never connected gets a signal instead")

	stopped := make(chan struct{})
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), "unknown", func(bool) { close(stopped) }, func() {}))
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("the hub kept a connection with an unknown token")
	}
}

func TestStopHub_WorkerReportsItsAddresses(t *testing.T) {
	hub, err := newStopHub(t.Context(), nil)
	require.NoError(t, err)
	defer hub.close()
	token := newStopToken()
	addr := "127.0.0.1:7/" + token // the process remembers each address
	connected := hub.expect(token)
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token, func(bool) {}, func() {}))
	<-connected
	assert.False(t, hub.isOpen(token, addr))
	runstate.Listening(addr)
	require.Eventually(t, func() bool { return hub.isOpen(token, addr) }, 5*time.Second, time.Millisecond)
	assert.False(t, hub.isOpen("other", addr), "the address belongs to one worker")
	hub.stop(token, false)
	hub.end(token)
	require.Eventually(t, func() bool { return !hub.isOpen(token, addr) }, 5*time.Second, time.Millisecond,
		"a worker that is gone holds nothing")
}

func TestWatchScaleStop_NoFront(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	require.ErrorContains(t, watchScaleStop(t.Context(), addr, "x", func(bool) {}, func() {}), "connect to the front")
	t.Setenv(scaleStopAddrEnv, "")
	require.NoError(t, startScaleStopWatch(t.Context())) // not a worker: nothing happens
}

func TestSignalFanout_StopAndStopNow(t *testing.T) {
	fan := &signalFanout{}
	before := make(chan os.Signal, 2)
	fan.add(before)
	fan.stop(frontStop)
	assert.Equal(t, frontStop, <-before)
	after := make(chan os.Signal, 2)
	fan.add(after)
	assert.Equal(t, frontStop, <-after, "a channel added after the stop gets it too")
	fan.stopNow()
	fan.stopNow() // one time only
	assert.Equal(t, frontStopNow, <-before)
	assert.Equal(t, frontStopNow, <-after)
	assert.Empty(t, before)
	late := make(chan os.Signal, 2)
	fan.add(late)
	assert.Equal(t, frontStop, <-late)
	assert.Equal(t, frontStopNow, <-late)
	assert.Equal(t, "stop now", frontStopNow.String())
}

func TestStopHub_EndStopsTheRunsNow(t *testing.T) {
	hub, err := newStopHub(t.Context(), nil)
	require.NoError(t, err)
	defer hub.close()
	token := newStopToken()
	connected := hub.expect(token)
	stopped, now := make(chan struct{}), make(chan struct{})
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token,
		func(bool) { close(stopped) }, func() { close(now) }))
	<-connected
	require.True(t, hub.stop(token, false))
	waitClosed(t, stopped, "the worker did not get the stop")
	select {
	case <-now:
		t.Fatal("the first stop lets the runs finish")
	case <-time.After(50 * time.Millisecond):
	}
	hub.end(token)
	waitClosed(t, now, "the end of the connection did not end the runs")
	hub.end(token) // a second end does nothing
}

func TestWatchScaleStop_FrontDiedLetsTheRunsFinish(t *testing.T) {
	hub, err := newStopHub(t.Context(), nil)
	require.NoError(t, err)
	token := newStopToken()
	connected := hub.expect(token)
	stopped := make(chan struct{})
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token,
		func(bool) { close(stopped) }, func() { t.Error("a front that died does not end the runs") }))
	<-connected
	hub.close()
	waitClosed(t, stopped, "the worker did not stop with its front")
	time.Sleep(50 * time.Millisecond)
}

func waitClosed(t *testing.T, c <-chan struct{}, message string) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(5 * time.Second):
		t.Fatal(message)
	}
}

func TestStopHub_WorkerReportsBusyAndIdle(t *testing.T) {
	states := make(chan bool, 8)
	hub, err := newStopHub(t.Context(), func(_ string, busy bool) { states <- busy })
	require.NoError(t, err)
	defer hub.close()
	token := newStopToken()
	connected := hub.expect(token)
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token, func(bool) {}, func() {}))
	<-connected
	next := func() bool {
		select {
		case busy := <-states:
			return busy
		case <-time.After(5 * time.Second):
			t.Fatal("no state report")
			return false
		}
	}
	assert.False(t, next(), "the worker reports its state when it connects")
	end := runstate.Begin()
	assert.True(t, next(), "a run in progress: busy")
	end()
	assert.False(t, next(), "the run finished: idle")
	hub.stop(token, false)
}

func TestScaleFront_ReapSkipsABusyWorker(t *testing.T) {
	f := &scaleFront{idle: time.Millisecond}
	w := &scaleWorker{token: "w", ready: make(chan struct{})}
	close(w.ready)
	f.worker = w
	f.workerState("w", true)
	f.last = time.Now().Add(-time.Hour)
	f.reap(time.Now())
	assert.Same(t, w, f.worker, "a worker with a job in progress is not stopped")

	before := time.Now()
	f.workerState("other", false) // another worker's report changes nothing
	assert.True(t, w.busy)
	f.workerState("w", false)
	assert.False(t, w.busy)
	assert.False(t, f.last.Before(before), "idle counts from the end of the last run")
}
