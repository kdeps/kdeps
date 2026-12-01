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

// Package runs keeps the state and the result of each queued run for a
// time, so a caller that got 202 can ask for the run later.
package runs

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	bolt "go.etcd.io/bbolt"
)

// Run states.
const (
	Queued  = "queued"
	Running = "running"
	Waiting = "waiting"
	Done    = "done"
	Failed  = "failed"
)

const (
	openTimeout = 5 * time.Second
	filePerm    = 0o600
	dirPerm     = 0o700
	idBytes     = 16
)

var bucket = []byte("runs") //nolint:gochecknoglobals // bolt bucket name

// Record is one run.
type Record struct {
	ID       string          `json:"id"`
	Listener string          `json:"listener,omitempty"`
	State    string          `json:"state"`
	Queued   time.Time       `json:"queued"`
	Started  *time.Time      `json:"started,omitempty"`
	Finished *time.Time      `json:"finished,omitempty"`
	Result   json.RawMessage `json:"result,omitempty"`
	Error    string          `json:"error,omitempty"`
	// Approval is the approval a waiting run waits for.
	Approval *Approval `json:"approval,omitempty"`
}

// Approval is the approval token a step waits for.
type Approval struct {
	Token   string `json:"token"`
	Name    string `json:"name"`
	Message string `json:"message,omitempty"`
}

type stored struct {
	Record
	Expires time.Time `json:"expires"`
}

// Store keeps runs in one bolt file. Only one process opens a file.
type Store struct {
	db  *bolt.DB
	ttl time.Duration
	now func() time.Time
}

// Open opens the store at path. It drops expired runs, and marks the runs
// that were queued or running as failed: the process that had them is gone.
func Open(path string, ttl time.Duration) (*Store, error) {
	if ttl <= 0 {
		return nil, fmt.Errorf("runs: ttl %s is not positive", ttl)
	}
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return nil, fmt.Errorf("runs: %w", err)
	}
	db, err := bolt.Open(path, filePerm, &bolt.Options{Timeout: openTimeout})
	if err != nil {
		return nil, fmt.Errorf("runs: open %s: %w", path, err)
	}
	s := &Store{db: db, ttl: ttl, now: time.Now}
	if err = s.recover(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the file.
func (s *Store) Close() error { return s.db.Close() }

// NewID returns a random run id that nobody can guess.
func NewID() string {
	b := make([]byte, idBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Queue records a new queued run.
func (s *Store) Queue(id, listener string) error {
	return s.put(Record{ID: id, Listener: listener, State: Queued, Queued: s.now()})
}

// Start marks a run as running.
func (s *Store) Start(id string) error {
	return s.update(id, func(r *Record) {
		now := s.now()
		r.State, r.Started = Running, &now
	})
}

// Wait marks a run as waiting for an approval.
func (s *Store) Wait(id string, a Approval) error {
	return s.update(id, func(r *Record) {
		r.State, r.Approval = Waiting, &a
	})
}

// Resume marks a waiting run as running again; the approval stays recorded.
func (s *Store) Resume(id string) error {
	return s.update(id, func(r *Record) {
		if r.State == Waiting {
			r.State = Running
		}
	})
}

// Finish records the result, or the error, of a run.
func (s *Store) Finish(id string, result any, runErr error) error {
	raw, mErr := json.Marshal(result)
	return s.update(id, func(r *Record) {
		now := s.now()
		r.Finished = &now
		switch {
		case runErr != nil:
			r.State, r.Error = Failed, runErr.Error()
		case mErr != nil:
			r.State, r.Error = Failed, "result: "+mErr.Error()
		default:
			r.State, r.Result = Done, raw
		}
	})
}

// Get returns a run that has not expired.
func (s *Store) Get(id string) (Record, bool) {
	var (
		r  stored
		ok bool
	)
	_ = s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		if b == nil {
			return nil
		}
		raw := b.Get([]byte(id))
		ok = raw != nil && json.Unmarshal(raw, &r) == nil && s.now().Before(r.Expires)
		return nil
	})
	return r.Record, ok
}

func (s *Store) put(r Record) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		return putRecord(b, r, s.now().Add(s.ttl))
	})
}

func (s *Store) update(id string, change func(*Record)) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		var r stored
		if raw := b.Get([]byte(id)); raw == nil || json.Unmarshal(raw, &r) != nil {
			return fmt.Errorf("runs: no run %s", id)
		}
		change(&r.Record)
		return putRecord(b, r.Record, s.now().Add(s.ttl))
	})
}

func putRecord(b *bolt.Bucket, r Record, expires time.Time) error {
	raw, err := json.Marshal(stored{Record: r, Expires: expires})
	if err != nil {
		return err
	}
	return b.Put([]byte(r.ID), raw)
}

// recover drops expired runs and fails the runs a stopped process left.
func (s *Store) recover() error {
	now := s.now()
	return s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		var drop [][]byte
		var lost []Record
		cErr := b.ForEach(func(k, raw []byte) error {
			var r stored
			switch {
			case json.Unmarshal(raw, &r) != nil || !now.Before(r.Expires):
				drop = append(drop, append([]byte(nil), k...))
			case r.State == Queued || r.State == Running || r.State == Waiting:
				r.State, r.Error, r.Finished = Failed, "kdeps stopped before the run ended", &now
				lost = append(lost, r.Record)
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
		for _, r := range lost {
			if pErr := putRecord(b, r, now.Add(s.ttl)); pErr != nil {
				return pErr
			}
		}
		return nil
	})
}
