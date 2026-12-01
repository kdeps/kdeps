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
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/runs"
)

var errNotWaiting = errors.New("the run waits for no approval")

// approvals holds the saved runs that wait for a person. While kdeps runs,
// each has a watcher: an approval token in this process, so approval_grant
// and approval_revoke work, and a timer for its deadline. The run itself is
// on disk; a restart starts the watchers again.
type approvals struct {
	ctx      context.Context
	store    *runs.Store
	mu       sync.Mutex
	watchers map[string]context.CancelFunc
	resume   map[string]emitFunc // listener id -> its dispatcher
	out      func(format string, args ...any)
}

func newApprovals(ctx context.Context, store *runs.Store, out func(string, ...any)) *approvals {
	return &approvals{
		ctx: ctx, store: store, watchers: map[string]context.CancelFunc{}, resume: map[string]emitFunc{}, out: out,
	}
}

// register makes the dispatcher of listener id the one that resumes its runs.
func (a *approvals) register(id string, emit emitFunc) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.resume[id] = emit
}

// watchSaved starts a watcher for each saved run on disk.
func (a *approvals) watchSaved() {
	for _, id := range a.store.Saved() {
		rec, ok := a.store.Get(id)
		if ok && rec.Approval != nil {
			a.watch(id, rec.Approval.Name, rec.Approval.Message)
		}
	}
}

// watch waits for the approval of saved run id in this process.
func (a *approvals) watch(id, name, message string) {
	cp, ok := a.store.Checkpoint(id)
	if !ok {
		return
	}
	ctx, cancel := context.WithCancel(a.ctx) //nolint:gosec // kept in watchers; decide or the watcher's end calls it
	a.mu.Lock()
	if old := a.watchers[id]; old != nil {
		old()
	}
	a.watchers[id] = cancel
	a.mu.Unlock()
	go func() {
		defer cancel()
		left := time.Until(cp.Deadline)
		if left <= 0 {
			_ = a.decide(id, false, "timed out with no answer")
			return
		}
		err := executor.RequestApproval(
			ctx,
			name,
			message,
			left,
			func(token string) { _ = a.store.SetToken(id, token) },
		)
		switch {
		case err == nil:
			_ = a.decide(id, true, "")
		case ctx.Err() != nil: // decided another way, or kdeps stops: the run stays on disk
		default:
			_ = a.decide(id, false, err.Error())
		}
	}()
}

// cancel ends saved run id as cancelled, once.
func (a *approvals) cancel(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.store.Checkpoint(id); !ok {
		return errNotWaiting
	}
	if stop := a.watchers[id]; stop != nil {
		stop()
		delete(a.watchers, id)
	}
	return a.store.Cancel(id)
}

// decide approves (resumes) or rejects (fails) saved run id, once.
func (a *approvals) decide(id string, approve bool, reason string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	cp, ok := a.store.Checkpoint(id)
	if !ok {
		return errNotWaiting
	}
	if stop := a.watchers[id]; stop != nil {
		stop()
		delete(a.watchers, id)
	}
	rec, _ := a.store.Get(id)
	name := cp.ActionID
	if rec.Approval != nil {
		name = rec.Approval.Name
	}
	if !approve {
		err := fmt.Errorf("approval %s: %s", name, reason)
		a.out("[listen %s] error: %v\n", cp.Listener, err)
		return a.store.Finish(id, nil, err)
	}
	emit := a.resume[cp.Listener]
	if emit == nil {
		return a.store.Finish(id, nil, fmt.Errorf("approval %s: listener %s is gone", name, cp.Listener))
	}
	if err := a.store.Resumed(id); err != nil {
		return err
	}
	// A listener with no key runs the event inline: resume off this call,
	// so an approve request answers at once.
	go func() {
		if err := emit(withResume(withRunID(a.ctx, id), &cp), cp.Event); err != nil {
			_ = a.store.Finish(id, nil, fmt.Errorf("approval %s: resume: %w", name, err))
		}
	}()
	return nil
}

type resumeKey struct{}

func withResume(ctx context.Context, cp *runs.Checkpoint) context.Context {
	return context.WithValue(ctx, resumeKey{}, cp)
}

func resumeFrom(ctx context.Context) *runs.Checkpoint {
	cp, _ := ctx.Value(resumeKey{}).(*runs.Checkpoint)
	return cp
}
