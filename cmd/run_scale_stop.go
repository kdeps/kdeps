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
	"slices"
	"strings"
	"sync"
	"sync/atomic"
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
//
// On any other stop the front writes scaleStopDrain: the worker finishes its
// runs. When the connection ends after that, the worker ends its runs at
// once.
const (
	scaleStopAddrEnv  = "KDEPS_SCALE_STOP_ADDR"
	scaleStopTokenEnv = http.FrontTokenEnv
	scaleModelsEnv    = "KDEPS_SCALE_MODELS_FILE"
	// scaleNotRunningEnv names the file where a worker writes the local models
	// that did not start, one on each line. The front prints "Server ready!",
	// so it is the front that names them there.
	scaleNotRunningEnv = "KDEPS_SCALE_NOT_RUNNING_FILE"
	scaleStopKeep      = "keep"
	scaleStopDrain     = "stop"
	scaleStateBusy     = "busy" // worker -> front: a run or a queued event is in progress
	scaleStateIdle     = "idle" // worker -> front: nothing is in progress
	scaleStateOpen     = "open" // worker -> front: "open ADDR", the worker holds ADDR
	scaleStopHello     = 5 * time.Second
)

// frontSignal is a stop that the front sends to its worker.
type frontSignal string

func (s frontSignal) String() string { return string(s) }
func (frontSignal) Signal()          {}

const (
	// frontStop is the first stop. It never counts as a second signal: a
	// Ctrl+C in a terminal reaches the front and the worker.
	frontStop frontSignal = "stop from the port holder"
	// frontStopNow ends the runs in progress.
	frontStopNow frontSignal = "stop now"
	// personStop is the first stop of kdeps stop.
	personStop frontSignal = "kdeps stop"
	// personStopNow is kdeps stop --now.
	personStopNow frontSignal = "kdeps stop --now"
)

// stopSignals delivers the front's stop to every channel notifySignals
// registered.
//
//nolint:gochecknoglobals // process-wide signal fan-out
var stopSignals = &signalFanout{}

type signalFanout struct {
	mu      sync.Mutex
	subs    []chan<- os.Signal
	stopped bool
	now     bool // a stop at once: a channel that is added later gets it too
}

// openPrompt is what the servers next to the interactive prompt know of it.
//
//nolint:gochecknoglobals // process-wide, like the signal
var openPrompt struct {
	// ownsInterrupt is set while the prompt runs at a terminal: Ctrl+C stops
	// the running answer, and kdeps itself stops at /quit.
	ownsInterrupt atomic.Bool
	// server gets the address of the server that the prompt waits for.
	server atomic.Pointer[chan string]
}

// notifySignals is signal.Notify. The channel also gets frontStop when the
// scale front stops this worker.
func notifySignals(c chan<- os.Signal, sig ...os.Signal) {
	if openPrompt.ownsInterrupt.Load() {
		sig = slices.DeleteFunc(slices.Clone(sig), func(s os.Signal) bool { return s == os.Interrupt })
	}
	llm.OwnSignals()
	signal.Notify(c, sig...)
	stopSignals.add(c)
}

// heard reports whether a part of this process waits for a stop.
func (s *signalFanout) heard() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.subs) > 0
}

func (s *signalFanout) add(c chan<- os.Signal) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs = append(s.subs, c)
	if s.stopped {
		sendSignal(c, frontStop)
	}
	if s.now {
		sendSignal(c, frontStopNow)
	}
}

// stopNow ends the runs in progress of every subscriber.
func (s *signalFanout) stopNow() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.now {
		return
	}
	s.now = true
	for _, c := range s.subs {
		sendSignal(c, frontStopNow)
	}
}

// stop sends sig, a stop that waits for the runs in progress.
func (s *signalFanout) stop(sig frontSignal) {
	s.mu.Lock()
	s.stopped = true
	for _, c := range s.subs {
		sendSignal(c, sig)
	}
	s.mu.Unlock()
	llm.SignalShutdown()
}

// watchScaleStop connects a worker to its front. stop runs when the front
// asks for a stop, or when the connection ends with no word (the front
// died). keep is true when the front wrote scaleStopKeep. now runs when the
// connection ends after the front asked for a stop.
func watchScaleStop(ctx context.Context, addr, token string, stop func(keep bool), now func()) error {
	conn, err := (&net.Dialer{Timeout: scaleStopHello}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("scale to zero: connect to the front: %w", err)
	}
	if _, err = io.WriteString(conn, token+"\n"); err != nil {
		_ = conn.Close()
		return fmt.Errorf("scale to zero: connect to the front: %w", err)
	}
	runstate.WatchListening(func(addr string) {
		_, _ = io.WriteString(conn, scaleStateOpen+" "+addr+"\n")
	})
	go reportRunState(conn)
	go func() {
		defer conn.Close()
		r := bufio.NewReader(conn)
		line, readErr := r.ReadString('\n')
		stop(strings.TrimSpace(line) == scaleStopKeep)
		if readErr == nil {
			_, _ = r.ReadString('\n') // until the front closes the connection
			now()
		}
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
// started it. Without that connection the front cannot know which ports this
// worker opens, so the worker must not go on.
func startScaleStopWatch(ctx context.Context) error {
	addr := os.Getenv(scaleStopAddrEnv)
	if addr == "" {
		return nil
	}
	stop := func(keep bool) {
		if file := os.Getenv(scaleModelsEnv); keep && file != "" {
			if err := llm.KeepLocalServers(file); err != nil {
				fmt.Fprintf(os.Stderr, "%v\n", err)
			}
		}
		stopSignals.stop(frontStop)
	}
	return watchScaleStop(ctx, addr, os.Getenv(scaleStopTokenEnv), stop, stopSignals.stopNow)
}

func newStopToken() string {
	b := make([]byte, 16) //nolint:mnd // 128-bit token
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// stopHub accepts the worker connections and keeps each one by token.
type stopHub struct {
	ln     net.Listener
	mu     sync.Mutex
	conns  map[string]net.Conn
	asked  map[string]net.Conn // the workers that were asked to stop
	wait   map[string]chan struct{}
	opened map[string]map[string]bool    // the addresses that each connected worker holds
	state  func(token string, busy bool) // a worker reported busy or idle; nil = ignore
}

// newStopHub listens for worker connections. state gets each busy or idle
// report; nil ignores them.
func newStopHub(ctx context.Context, state func(token string, busy bool)) (*stopHub, error) {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("scale to zero: stop listener: %w", err)
	}
	h := &stopHub{
		ln: ln, state: state,
		conns: map[string]net.Conn{}, asked: map[string]net.Conn{}, wait: map[string]chan struct{}{},
		opened: map[string]map[string]bool{},
	}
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
	for _, c := range h.asked {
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
	h.opened[token] = map[string]bool{}
	delete(h.wait, token)
	close(ch)
	go h.readState(token, r)
}

// isOpen reports whether the worker with token said that it holds addr.
func (h *stopHub) isOpen(token, addr string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.opened[token][addr]
}

// readState records each address that one worker opens, and passes each busy
// or idle line to h.state.
func (h *stopHub) readState(token string, r *bufio.Reader) {
	defer func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.opened, token)
	}()
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimSpace(line)
		if addr, ok := strings.CutPrefix(line, scaleStateOpen+" "); ok {
			h.mu.Lock()
			h.opened[token][addr] = true
			h.mu.Unlock()
			continue
		}
		if h.state != nil {
			h.state(token, line == scaleStateBusy)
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

// stop asks the worker to finish its runs and stop; with keep, the worker
// leaves its model servers up. It reports false when the worker never
// connected. Call end after it.
func (h *stopHub) stop(token string, keep bool) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.wait, token)
	conn, ok := h.conns[token]
	if !ok {
		return false
	}
	delete(h.conns, token)
	h.asked[token] = conn
	line := scaleStopDrain
	if keep {
		line = scaleStopKeep
	}
	_ = conn.SetWriteDeadline(time.Now().Add(scaleStopHello))
	_, _ = io.WriteString(conn, line+"\n")
	return true
}

// end closes the connection of a worker that was asked to stop. A worker that
// still runs ends its runs at once.
func (h *stopHub) end(token string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conn, ok := h.asked[token]; ok {
		delete(h.asked, token)
		_ = conn.Close()
	}
}
