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

//nolint:mnd // default TTLs and cleanup intervals are intentional
package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	bolt "go.etcd.io/bbolt"
	bolterrors "go.etcd.io/bbolt/errors"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

const (
	sqliteMemoryDSN = ":memory:"
	// processSessionDBPrefix starts the file name of a store with no path.
	processSessionDBPrefix = "kdeps-session-"
)

//nolint:gochecknoglobals // one is for tests, the other counts for the process
var (
	// defaultCleanupInterval is shorter in tests.
	defaultCleanupInterval = 5 * time.Minute
	// sessionIDCounter tells apart the ids that newSessionID makes in one tick.
	sessionIDCounter atomic.Int64
)

// newSessionID returns a unique session id. time.Now().UnixNano() alone can
// collide on platforms with coarse wall-clock resolution (Windows ticks in
// ~15ms increments), so a monotonic counter is appended to guarantee
// uniqueness even when two ids are generated within the same tick.
func newSessionID() string {
	return fmt.Sprintf("session-%d-%d", time.Now().UnixNano(), sessionIDCounter.Add(1))
}

// sessionOpenTimeout bounds how long a session-store bolt.Open waits for the
// file's exclusive lock before failing, so a contended or stale lock cannot hang
// the process indefinitely.
const sessionOpenTimeout = 10 * time.Second

// Session bolt handles are shared per file, reference-counted. bbolt takes an
// exclusive flock per file, so two SessionStorages on the same path (different
// session IDs share one DB, namespaced by session id) must reuse a single
// handle — opening twice deadlocks. This mirrors the memory store's openStores.
//
//nolint:gochecknoglobals // singleton cache for bbolt handle sharing
var (
	sessionStoresMu sync.Mutex
	sessionStores   = map[string]*sharedSessionDB{}
	// processSessionDBPath is the store behind ProcessSessionDBPath, made on
	// first use.
	processSessionDBPath = sync.OnceValues(func() (string, error) {
		return sessionDBPath(sqliteMemoryDSN)
	})
)

type sharedSessionDB struct {
	db   *bolt.DB
	refs int
	stop chan struct{} // closed with the last reference; ends the cleanup
}

// ProcessSessionDBPath is the path of the one session store that every request
// of this process shares and that a restart starts empty: "session: type:
// memory", and a workflow with no session: block.
func ProcessSessionDBPath() (string, error) {
	return processSessionDBPath()
}

// isProcessSessionDB reports whether path is a store that must not outlive the
// process.
func isProcessSessionDB(path string) bool {
	return strings.HasPrefix(filepath.Base(path), processSessionDBPrefix) &&
		filepath.Dir(path) == filepath.Clean(os.TempDir())
}

// acquireSessionDB returns the shared *bolt.DB for path, opening it (and its
// bucket) on first use and taking a reference otherwise. One cleanup runs per
// file, at the interval and on the clock of its first holder.
func acquireSessionDB(path string, interval time.Duration, clock func() time.Time) (*bolt.DB, error) {
	sessionStoresMu.Lock()
	defer sessionStoresMu.Unlock()

	if shared, ok := sessionStores[path]; ok {
		shared.refs++
		return shared.db, nil
	}

	db, err := boltOpen(path, 0600, &bolt.Options{Timeout: sessionOpenTimeout}) //nolint:mnd // DB file permissions
	if errors.Is(err, bolterrors.ErrTimeout) {
		return nil, fmt.Errorf(
			"another process holds the session file %s: stop it, or set session.path to another file: %w", path, err)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	if bucketErr := db.Update(func(tx *bolt.Tx) error {
		_, cerr := tx.CreateBucketIfNotExists(SessionsBucket)
		return cerr
	}); bucketErr != nil {
		_ = db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", bucketErr)
	}
	if isProcessSessionDB(path) {
		// Nothing reads this file after the process: skip the disk syncs, and
		// drop its name now so that no exit leaves it behind (Windows refuses
		// to remove an open file and keeps it).
		db.NoSync = true
		_ = os.Remove(path)
	}
	shared := &sharedSessionDB{db: db, refs: 1, stop: make(chan struct{})}
	sessionStores[path] = shared
	go cleanSessionDB(db, interval, clock, shared.stop)
	return db, nil
}

// releaseSessionDB drops one reference to path's shared handle, closing it only
// when the last holder releases.
func releaseSessionDB(path string, db *bolt.DB) error {
	sessionStoresMu.Lock()
	shared, ok := sessionStores[path]
	if !ok {
		sessionStoresMu.Unlock()
		return db.Close() // not shared (defensive): close directly
	}
	if shared.refs > 1 {
		shared.refs--
		sessionStoresMu.Unlock()
		return nil
	}
	delete(sessionStores, path)
	close(shared.stop)
	sessionStoresMu.Unlock()
	// Close outside the lock: bbolt Close blocks until in-flight transactions
	// finish, and holding the lock across it would freeze other open/close.
	return shared.db.Close()
}

//nolint:gochecknoglobals // bbolt bucket name, exported for test access
var SessionsBucket = []byte("sessions")

// SessionStorage provides per-session key-value storage using bbolt.
type SessionStorage struct {
	DB         *bolt.DB
	mu         sync.RWMutex
	path       string
	dbFile     string // resolved bolt file path; the shared-handle cache key
	SessionID  string
	DefaultTTL time.Duration
	clock      func() time.Time // source of "now" for every expiry check
	ctx        context.Context
}

// NewSessionStorage creates a new session storage.
func NewSessionStorage(ctx context.Context, dbPath string, sessionID string) (*SessionStorage, error) {
	kdeps_debug.Log("enter: NewSessionStorage")
	return NewSessionStorageWithTTL(ctx, dbPath, sessionID, 30*time.Minute)
}
