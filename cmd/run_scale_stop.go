// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/infra/http"
	"github.com/kdeps/kdeps/v3/pkg/runstate"
)

// The front stops a worker by closing a TCP connection the worker opened to
// it. That works the same on every OS (Windows has no SIGTERM), and a front
// that dies stops its worker too.
//
// On an idle stop the front first writes scaleStopKeep: the worker then
// leaves its model servers up and records them in the scaleModelsEnv file.
// The next worker reuses them, and the front stops them when it exits.
const (
	scaleStopAddrEnv  = "KDEPS_SCALE_STOP_ADDR"
	scaleStopTokenEnv = http.FrontTokenEnv
	scaleModelsEnv    = "KDEPS_SCALE_MODELS_FILE"
	scaleStopKeep     = "keep"
	scaleStateBusy    = "busy" // worker -> front: a run or a queued event is in progress
	scaleStateIdle    = "idle" // worker -> front: nothing is in progress
	scaleStopHello    = 5 * time.Second
)

// stopSignals delivers the front's stop to every channel notifySignals
// registered, as a SIGTERM.
//
//nolint:gochecknoglobals // process-wide signal fan-out
var stopSignals = &signalFanout{}

type signalFanout struct {
	mu      sync.Mutex
	subs    []chan<- os.Signal
	stopped bool
}

// notifySignals is signal.Notify. The channel also gets a SIGTERM when the
// scale front stops this worker.
func notifySignals(c chan<- os.Signal, sig ...os.Signal) {
	signal.Notify(c, sig...)
	stopSignals.add(c)
}

func (s *signalFanout) add(c chan<- os.Signal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs = append(s.subs, c)
	if s.stopped {
		sendStop(c)
	}
}

func (s *signalFanout) stop() {
	s.mu.Lock()
	s.stopped = true
	for _, c := range s.subs {
		sendStop(c)
	}
	s.mu.Unlock()
	llm.SignalShutdown()
}

func sendStop(c chan<- os.Signal) {
	select {
	case c <- syscall.SIGTERM:
	default:
	}
}

// watchScaleStop connects a worker to its front. When the connection ends,
// stop runs. keep is true when the front wrote scaleStopKeep first.
func watchScaleStop(ctx context.Context, addr, token string, stop func(keep bool)) error {
	conn, err := (&net.Dialer{Timeout: scaleStopHello}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("scale to zero: connect to the front: %w", err)
	}
	if _, err = io.WriteString(conn, token+"\n"); err != nil {
		_ = conn.Close()
		return fmt.Errorf("scale to zero: connect to the front: %w", err)
	}
	go reportRunState(conn)
	go func() {
		line, _ := bufio.NewReader(conn).ReadString('\n')
		_ = conn.Close()
		stop(strings.TrimSpace(line) == scaleStopKeep)
	}()
	return nil
}

// reportRunState tells the front each time this worker becomes busy or idle,
// so the front never stops it in the middle of a job.
func reportRunState(conn net.Conn) {
	states := make(chan bool, 1)
	runstate.Watch(func(busy bool) { // runs under the runstate lock: keep only the last state
		select {
		case states <- busy:
		default:
			select {
			case <-states:
			default:
			}
			states <- busy
		}
	})
	for busy := range states {
		line := scaleStateIdle
		if busy {
			line = scaleStateBusy
		}
		if _, err := io.WriteString(conn, line+"\n"); err != nil {
			return
		}
	}
}

// startScaleStopWatch connects this process to its front when the front
// started it.
func startScaleStopWatch(ctx context.Context) {
	addr := os.Getenv(scaleStopAddrEnv)
	if addr == "" {
		return
	}
	stop := func(keep bool) {
		if file := os.Getenv(scaleModelsEnv); keep && file != "" {
			if err := llm.KeepLocalServers(file); err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
			}
		}
		stopSignals.stop()
	}
	if err := watchScaleStop(ctx, addr, os.Getenv(scaleStopTokenEnv), stop); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
	}
}

func newStopToken() string {
	b := make([]byte, 16) //nolint:mnd // 128-bit token
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// stopHub accepts the worker connections and keeps each one by token.
type stopHub struct {
	ln    net.Listener
	mu    sync.Mutex
	conns map[string]net.Conn
	wait  map[string]chan struct{}
	state func(token string, busy bool) // a worker reported busy or idle; nil = ignore
}

// newStopHub listens for worker connections. state gets each busy or idle
// report; nil ignores them.
func newStopHub(ctx context.Context, state func(token string, busy bool)) (*stopHub, error) {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("scale to zero: stop listener: %w", err)
	}
	h := &stopHub{ln: ln, conns: map[string]net.Conn{}, wait: map[string]chan struct{}{}, state: state}
	go h.accept()
	return h, nil
}

func (h *stopHub) addr() string { return h.ln.Addr().String() }

func (h *stopHub) close() {
	_ = h.ln.Close()
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.conns {
		_ = c.Close()
	}
}

func (h *stopHub) accept() {
	for {
		conn, err := h.ln.Accept()
		if err != nil {
			return
		}
		go h.hello(conn)
	}
}

// hello reads the worker token and keeps the connection.
func (h *stopHub) hello(conn net.Conn) {
	_ = conn.SetReadDeadline(time.Now().Add(scaleStopHello))
	r := bufio.NewReader(conn)
	line, err := r.ReadString('\n')
	_ = conn.SetReadDeadline(time.Time{})
	token := strings.TrimSpace(line)
	h.mu.Lock()
	defer h.mu.Unlock()
	ch, ok := h.wait[token]
	if err != nil || !ok {
		_ = conn.Close()
		return
	}
	h.conns[token] = conn
	delete(h.wait, token)
	close(ch)
	go h.readState(token, r)
}

// readState passes each busy or idle line of one worker to h.state.
func (h *stopHub) readState(token string, r *bufio.Reader) {
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		if h.state != nil {
			h.state(token, strings.TrimSpace(line) == scaleStateBusy)
		}
	}
}

// expect registers a token; the returned channel closes when its worker
// connects.
func (h *stopHub) expect(token string) <-chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan struct{})
	h.wait[token] = ch
	return ch
}

// stop closes the worker's connection; with keep, it first tells the worker
// to leave its model servers up. It reports false when the worker never
// connected.
func (h *stopHub) stop(token string, keep bool) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.wait, token)
	conn, ok := h.conns[token]
	if !ok {
		return false
	}
	delete(h.conns, token)
	if keep {
		_ = conn.SetWriteDeadline(time.Now().Add(scaleStopHello))
		_, _ = io.WriteString(conn, scaleStopKeep+"\n")
	}
	_ = conn.Close()
	return true
}
