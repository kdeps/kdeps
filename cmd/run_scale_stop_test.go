// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStopHub_ClosingTheConnectionStopsTheWorker(t *testing.T) {
	hub, err := newStopHub(t.Context())
	require.NoError(t, err)
	defer hub.close()
	token := newStopToken()
	connected := hub.expect(token)
	stopped := make(chan bool, 1)
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token, func(keep bool) { stopped <- keep }))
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
		t.Fatal("closing the connection did not stop the worker")
	}
	assert.False(t, hub.stop(token, false), "a stopped worker has no connection")
}

func TestStopHub_IdleStopKeepsTheModels(t *testing.T) {
	hub, err := newStopHub(t.Context())
	require.NoError(t, err)
	defer hub.close()
	token := newStopToken()
	connected := hub.expect(token)
	stopped := make(chan bool, 1)
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), token, func(keep bool) { stopped <- keep }))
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
	hub, err := newStopHub(t.Context())
	require.NoError(t, err)
	defer hub.close()
	assert.False(t, hub.stop("never", false), "a worker that never connected gets a signal instead")

	stopped := make(chan struct{})
	require.NoError(t, watchScaleStop(t.Context(), hub.addr(), "unknown", func(bool) { close(stopped) }))
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("the hub kept a connection with an unknown token")
	}
}

func TestWatchScaleStop_NoFront(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	require.ErrorContains(t, watchScaleStop(t.Context(), addr, "x", func(bool) {}), "connect to the front")
	t.Setenv(scaleStopAddrEnv, "")
	startScaleStopWatch(t.Context()) // not a worker: nothing happens
}

func TestSignalFanout_StopSendsSIGTERM(t *testing.T) {
	fan := &signalFanout{}
	before := make(chan os.Signal, 1)
	fan.add(before)
	fan.stop()
	assert.Equal(t, syscall.SIGTERM, <-before)
	after := make(chan os.Signal, 1)
	fan.add(after)
	assert.Equal(t, syscall.SIGTERM, <-after, "a channel added after the stop gets it too")
}
