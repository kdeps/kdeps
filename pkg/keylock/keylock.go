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

// Package keylock locks by a name, such as the id of a conversation.
package keylock

import (
	"context"
	"sync"
)

// Locks are locks by name. A name that nobody holds or waits for takes no
// memory.
type Locks struct {
	mu    sync.Mutex
	names map[string]*lock
}

type lock struct {
	held  chan struct{} // has an item while somebody holds the lock
	users int           // who hold it or wait for it
}

// New returns locks that nobody holds.
func New() *Locks { return &Locks{names: map[string]*lock{}} }

// Lock waits for the lock of name, or until ctx ends. Call unlock one time.
func (l *Locks) Lock(ctx context.Context, name string) (func(), error) {
	if ctx == nil {
		ctx = context.Background()
	}
	l.mu.Lock()
	one, ok := l.names[name]
	if !ok {
		one = &lock{held: make(chan struct{}, 1)}
		l.names[name] = one
	}
	one.users++
	l.mu.Unlock()
	select {
	case one.held <- struct{}{}:
		return func() {
			<-one.held
			l.leave(name, one)
		}, nil
	case <-ctx.Done():
		l.leave(name, one)
		return nil, ctx.Err()
	}
}

func (l *Locks) leave(name string, one *lock) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if one.users--; one.users == 0 {
		delete(l.names, name)
	}
}
