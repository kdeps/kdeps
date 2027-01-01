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

// Package idempotency keeps the result of each keyed request or event for a
// time, so a repeated key gets the first result and does not run again.
package idempotency

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	bolt "go.etcd.io/bbolt"
	bolterrors "go.etcd.io/bbolt/errors"
)

// State is the answer of Begin.
type State int

const (
	// New means no run has the key. The caller runs, then calls Finish or Fail.
	New State = iota
	// Done means a run with the key finished. Begin returns its stored value.
	Done
	// Busy means a run with the key is in progress.
	Busy
	// Mismatch means the key was used with a different body.
	Mismatch
)

const (
	stateRunning = "running"
	stateDone    = "done"
	openTimeout  = 5 * time.Second
	filePerm     = 0o600
	sweepEvery   = time.Hour
)

var bucket = []byte("keys") //nolint:gochecknoglobals // bolt bucket name

type record struct {
	State    string    `json:"state"`
	BodyHash string    `json:"bodyHash,omitempty"`
	Value    []byte    `json:"value,omitempty"`
	Expires  time.Time `json:"expires"`
}

// Store is a key store in one bolt file. Only one process opens a file.
type Store struct {
	db        *bolt.DB
	ttl       time.Duration
	now       func() time.Time
	mu        sync.Mutex
	lastSweep time.Time
}

// Open opens the store at path. It drops expired keys and the keys of runs
// that were in progress: the process that ran them is gone.
func Open(path string, ttl time.Duration) (*Store, error) {
	if ttl <= 0 {
		return nil, fmt.Errorf("idempotency: ttl %s is not positive", ttl)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("idempotency: %w", err)
	}
	db, err := bolt.Open(path, filePerm, &bolt.Options{Timeout: openTimeout})
	if errors.Is(err, bolterrors.ErrTimeout) {
		return nil, fmt.Errorf("idempotency: another kdeps runs this project and uses %s: stop it first", path)
	}
	if err != nil {
		return nil, fmt.Errorf("idempotency: open %s: %w", path, err)
	}
	s := &Store{db: db, ttl: ttl, now: time.Now}
	if err = s.sweep(true); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the file.
func (s *Store) Close() error { return s.db.Close() }

// Hash returns the hex sha256 of data, for a body hash.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func id(scope, key string) []byte {
	sum := sha256.Sum256([]byte(scope + "\x00" + key))
	return sum[:]
}

// Begin claims key in scope for ttl (0: the store's ttl). New marks it in
// progress. Done returns the stored value. An empty bodyHash matches any body.
func (s *Store) Begin(scope, key, bodyHash string, ttl time.Duration) (State, []byte, error) {
	if err := s.maybeSweep(); err != nil {
		return New, nil, err
	}
	now := s.now()
	state, value := New, []byte(nil)
	err := s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		k := id(scope, key)
		if raw := b.Get(k); raw != nil {
			var r record
			if json.Unmarshal(raw, &r) == nil && now.Before(r.Expires) {
				switch {
				case r.State == stateRunning:
					state = Busy
					return nil
				case bodyHash != "" && r.BodyHash != "" && r.BodyHash != bodyHash:
					state = Mismatch
					return nil
				default:
					state, value = Done, r.Value
					return nil
				}
			}
		}
		return put(b, k, record{State: stateRunning, BodyHash: bodyHash, Expires: now.Add(s.keep(ttl))})
	})
	return state, value, err
}

// Finish stores value for key and keeps it for ttl (0: the store's ttl).
func (s *Store) Finish(scope, key, bodyHash string, value []byte, ttl time.Duration) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		return put(b, id(scope, key), record{
			State: stateDone, BodyHash: bodyHash, Value: value, Expires: s.now().Add(s.keep(ttl)),
		})
	})
}

func (s *Store) keep(ttl time.Duration) time.Duration {
	if ttl > 0 {
		return ttl
	}
	return s.ttl
}

// Fail drops key: a run that failed can run again.
func (s *Store) Fail(scope, key string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		if b := tx.Bucket(bucket); b != nil {
			return b.Delete(id(scope, key))
		}
		return nil
	})
}

func put(b *bolt.Bucket, k []byte, r record) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return b.Put(k, raw)
}

func (s *Store) maybeSweep() error {
	s.mu.Lock()
	due := s.now().Sub(s.lastSweep) >= sweepEvery
	s.mu.Unlock()
	if !due {
		return nil
	}
	return s.sweep(false)
}

// sweep drops expired keys, and with running also the keys in progress.
func (s *Store) sweep(running bool) error {
	now := s.now()
	err := s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		var drop [][]byte
		cErr := b.ForEach(func(k, raw []byte) error {
			var r record
			if json.Unmarshal(raw, &r) != nil || !now.Before(r.Expires) || (running && r.State == stateRunning) {
				drop = append(drop, append([]byte(nil), k...))
			}
			return nil
		})
		if cErr != nil {
			return cErr
		}
		for _, k := range drop {
			if dErr := b.Delete(k); dErr != nil {
				return dErr
			}
		}
		return nil
	})
	if err != nil {
		return errors.Join(errors.New("idempotency: sweep"), err)
	}
	s.mu.Lock()
	s.lastSweep = now
	s.mu.Unlock()
	return nil
}
