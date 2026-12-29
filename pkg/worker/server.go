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

package worker

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	headerTimeout  = 10 * time.Second
	aliveEvery     = 10 * time.Second
	contentJSON    = "application/json"
	headerContent  = "Content-Type"
	headerAuth     = "Authorization"
	bearer         = "Bearer "
	contentNDJSON  = "application/x-ndjson"
	stopGraceLimit = 30 * time.Second
)

// Server runs up to a number of tasks at the same time. It refuses a task when
// it is full, so that the caller asks another worker.
type Server struct {
	run   Runner
	key   [sha256.Size]byte
	slots chan struct{}
}

// NewServer is a server for parallel tasks at the same time. A task runs
// commands on this computer, so there is no server without a key.
func NewServer(run Runner, key string, parallel int) (*Server, error) {
	if key == "" {
		return nil, errors.New(
			"set " + KeyEnv + " to a long random key: whoever has it can run commands on this computer",
		)
	}
	if parallel < 1 {
		return nil, errors.New("a worker needs room for at least 1 task")
	}
	return &Server{run: run, key: sha256.Sum256([]byte(key)), slots: make(chan struct{}, parallel)}, nil
}

// Serve answers on listener until ctx ends, and then stops the tasks.
func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
	srv := &http.Server{
		Handler: s.Handler(), ReadHeaderTimeout: headerTimeout,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	stopped := make(chan error, 1)
	go func() { stopped <- srv.Serve(listener) }()
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		end, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopGraceLimit)
		defer cancel()
		return srv.Shutdown(end)
	}
}

// Handler is the HTTP API of a worker.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(headerContent, contentJSON)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "running": len(s.slots), "parallel": cap(s.slots)})
	})
	mux.HandleFunc("POST "+tasksPath, s.task)
	return mux
}

func (s *Server) task(w http.ResponseWriter, r *http.Request) {
	got := sha256.Sum256([]byte(strings.TrimPrefix(r.Header.Get(headerAuth), bearer)))
	if subtle.ConstantTimeCompare(s.key[:], got[:]) != 1 {
		http.Error(w, "the key is missing or wrong: set "+KeyEnv+" to the key of the worker", http.StatusUnauthorized)
		return
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		http.Error(w, "the worker is full", http.StatusServiceUnavailable)
		return
	}
	var task Task
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxTask)).Decode(&task); err != nil {
		http.Error(w, "the task is not valid: "+err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set(headerContent, contentNDJSON)
	var mu sync.Mutex
	out, flush := json.NewEncoder(w), http.NewResponseController(w)
	send := func(e event) {
		mu.Lock()
		defer mu.Unlock()
		_ = out.Encode(e)
		_ = flush.Flush()
	}
	send(event{}) // the task has started: the caller must not send it again
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	var alive sync.WaitGroup
	alive.Go(func() {
		tick := time.NewTicker(aliveEvery)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				send(event{})
			case <-ctx.Done():
				return
			}
		}
	})
	res := s.run(ctx, task, func(c Call) { send(event{Call: &c}) })
	cancel()
	alive.Wait()
	send(event{Result: &res})
}
