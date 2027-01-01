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
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	bolt "go.etcd.io/bbolt"
	bolterrors "go.etcd.io/bbolt/errors"

	"github.com/kdeps/kdeps/v3/pkg/events"
)

// Run states.
const (
	Queued    = "queued"
	Running   = "running"
	Waiting   = "waiting"
	Done      = "done"
	Failed    = "failed"
	Cancelled = "cancelled"
	// Expired is a run that waited in the queue longer than the listener ttl,
	// or a run whose record the store dropped.
	Expired = "expired"
)

const (
	openTimeout = 5 * time.Second
	filePerm    = 0o600
	dirPerm     = 0o700
	idBytes     = 16
)

var (
	bucket      = []byte("runs")    //nolint:gochecknoglobals // bolt bucket name
	batchBucket = []byte("batches") //nolint:gochecknoglobals // bolt bucket name
)

// Batch is one fan-out: the runs one webhook POST started.
type Batch struct {
	ID       string    `json:"id"`
	Listener string    `json:"listener"`
	Runs     []string  `json:"runs"`
	Created  time.Time `json:"created"`
	Expires  time.Time `json:"expires"`
}

// AddBatch records a batch of runs.
func (s *Store) AddBatch(b Batch) error {
	b.Created = s.now()
	b.Expires = b.Created.Add(s.ttl)
	raw, err := json.Marshal(b)
	if err != nil {
		return err
	}
	return s.db.Update(func(tx *bolt.Tx) error {
		bk, bErr := tx.CreateBucketIfNotExists(batchBucket)
		if bErr != nil {
			return bErr
		}
		return bk.Put([]byte(b.ID), raw)
	})
}

// Batch returns a batch that has not expired.
func (s *Store) Batch(id string) (Batch, bool) {
	var b Batch
	ok := false
	_ = s.db.View(func(tx *bolt.Tx) error {
		if bk := tx.Bucket(batchBucket); bk != nil {
			if raw := bk.Get([]byte(id)); raw != nil {
				ok = json.Unmarshal(raw, &b) == nil && s.now().Before(b.Expires)
			}
		}
		return nil
	})
	return b, ok
}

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
	// Progress is how far the last step with a list of items is.
	Progress *events.Progress `json:"progress,omitempty"`
	// ReplayOf is the run whose event this run replays.
	ReplayOf string `json:"replayOf,omitempty"`
}

// Approval is the approval token a step waits for.
type Approval struct {
	Token   string `json:"token"`
	Name    string `json:"name"`
	Message string `json:"message,omitempty"`
}

type stored struct {
	Record
	// Checkpoint is the saved run of a run that waits; never in GET.
	Checkpoint *Checkpoint `json:"checkpoint,omitempty"`
	// Caller is who started the run of a background route; never in GET.
	Caller string `json:"caller,omitempty"`
	// Answer is what the route answered; GET /_kdeps/runs/<id>/result sends it.
	Answer *Answer `json:"answer,omitempty"`
	// Event is the event the run started with, for a replay; never in GET.
	Event   map[string]any `json:"event,omitempty"`
	Expires time.Time      `json:"expires"`
}

// Checkpoint is a saved run that waits for an approval: the event, the
// outputs of the finished steps, and the step that waits.
type Checkpoint struct {
	Listener string         `json:"listener"`
	Event    map[string]any `json:"event"`
	Outputs  map[string]any `json:"outputs"`
	ActionID string         `json:"actionId"`
	Deadline time.Time      `json:"deadline"`
	// Workflow is the hash of the workflow the run started on.
	Workflow string `json:"workflow,omitempty"`
}

// Answer is the HTTP answer of a run on a background route.
type Answer struct {
	Status int                 `json:"status"`
	Header map[string][]string `json:"header,omitempty"`
	Body   []byte              `json:"body,omitempty"`
}

// Accept records a new queued run of a background route. caller is who can
// read it.
func (s *Store) Accept(id, caller string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		if err = s.prune(b); err != nil {
			return err
		}
		r := Record{ID: id, State: Queued, Queued: s.now()}
		return putStored(b, stored{Record: r, Caller: caller, Expires: s.now().Add(s.ttl)})
	})
}

// Answered records the end of a run of a background route: its answer, the
// result in it, and the error of a run that failed.
func (s *Store) Answered(id string, answer Answer, result json.RawMessage, failure string) error {
	return s.change(id, func(st *stored) {
		now := s.now()
		st.Answer, st.Result, st.Finished, st.State = &answer, result, &now, Done
		if failure != "" {
			st.State, st.Error = Failed, failure
		}
	})
}

// Answer returns what the route of run id answered, or nil.
func (s *Store) Answer(id string) *Answer {
	st, _ := s.stored(id)
	return st.Answer
}

// Caller returns who started run id.
func (s *Store) Caller(id string) (string, bool) {
	st, ok := s.stored(id)
	return st.Caller, ok
}

// stored returns the whole record of a run that has not expired.
func (s *Store) stored(id string) (stored, bool) {
	var (
		r  stored
		ok bool
	)
	_ = s.db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket(bucket); b != nil {
			raw := b.Get([]byte(id))
			ok = raw != nil && json.Unmarshal(raw, &r) == nil && s.now().Before(r.Expires)
		}
		return nil
	})
	return r, ok
}

// Store keeps runs in one bolt file. Only one process opens a file.
type Store struct {
	db  *bolt.DB
	ttl time.Duration
	now func() time.Time
	// pruned is when Accept last dropped the expired runs (guarded by the
	// write transaction of db).
	pruned time.Time
}

// pruneEvery is how often Accept drops the expired runs: a server that is up
// for months must not keep each answer it gave.
const pruneEvery = time.Hour

// prune drops the expired runs, at most once in pruneEvery.
func (s *Store) prune(b *bolt.Bucket) error {
	now := s.now()
	if now.Sub(s.pruned) < pruneEvery {
		return nil
	}
	s.pruned = now
	var drop [][]byte
	_ = b.ForEach(func(k, raw []byte) error {
		var r struct {
			Expires time.Time `json:"expires"`
		}
		if json.Unmarshal(raw, &r) != nil || !now.Before(r.Expires) {
			drop = append(drop, bytes.Clone(k))
		}
		return nil
	})
	for _, k := range drop {
		if err := b.Delete(k); err != nil {
			return err
		}
	}
	return nil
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
	if errors.Is(err, bolterrors.ErrTimeout) {
		return nil, fmt.Errorf("runs: another kdeps runs this project and uses %s: stop it first", path)
	}
	if err != nil {
		return nil, fmt.Errorf("runs: open %s: %w", path, err)
	}
	s := &Store{db: db, ttl: ttl, now: time.Now, pruned: time.Now()}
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

// Queue records a new queued run and its event. replayOf names the run it
// replays, or is empty.
func (s *Store) Queue(id, listener string, event map[string]any, replayOf string) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		r := Record{ID: id, Listener: listener, State: Queued, Queued: s.now(), ReplayOf: replayOf}
		return putStored(b, stored{Record: r, Event: event, Expires: s.now().Add(s.ttl)})
	})
}

// Event returns the event run id started with.
func (s *Store) Event(id string) (map[string]any, bool) {
	r, ok := s.stored(id)
	return r.Event, ok && r.Event != nil
}

// Start marks a run as running.
func (s *Store) Start(id string) error {
	return s.update(id, func(r *Record) {
		now := s.now()
		r.State, r.Started = Running, &now
	})
}

// Suspend saves a run that waits for an approval. The run stays until its
// deadline and the ttl after it, so a restart can resume it.
func (s *Store) Suspend(id string, a Approval, cp Checkpoint) error {
	return s.change(id, func(st *stored) {
		st.State, st.Approval, st.Checkpoint = Waiting, &a, &cp
		if keep := cp.Deadline.Add(s.ttl); keep.After(st.Expires) {
			st.Expires = keep
		}
	})
}

// Checkpoint returns the saved run of a run that waits.
func (s *Store) Checkpoint(id string) (Checkpoint, bool) {
	var st stored
	_ = s.db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket(bucket); b != nil {
			if raw := b.Get([]byte(id)); raw != nil {
				_ = json.Unmarshal(raw, &st)
			}
		}
		return nil
	})
	if st.Checkpoint == nil || st.State != Waiting {
		return Checkpoint{}, false
	}
	return *st.Checkpoint, true
}

// Resumed marks a saved run as queued again and drops its checkpoint.
func (s *Store) Resumed(id string) error {
	return s.change(id, func(st *stored) {
		st.State, st.Checkpoint = Queued, nil
	})
}

// SetToken records the approval token a waiting run has in this process.
func (s *Store) SetToken(id, token string) error {
	return s.update(id, func(r *Record) {
		if r.Approval != nil {
			r.Approval.Token = token
		}
	})
}

// Saved returns the ids of the saved runs that wait for an approval.
func (s *Store) Saved() []string {
	var ids []string
	_ = s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucket)
		if b == nil {
			return nil
		}
		return b.ForEach(func(k, raw []byte) error {
			var st stored
			if json.Unmarshal(raw, &st) == nil && st.State == Waiting && st.Checkpoint != nil {
				ids = append(ids, string(k))
			}
			return nil
		})
	})
	return ids
}

// Cancel marks a run as cancelled; a saved run loses its checkpoint.
func (s *Store) Cancel(id string) error {
	return s.update(id, func(r *Record) {
		now := s.now()
		r.State, r.Error, r.Finished = Cancelled, "cancelled", &now
	})
}

// Expire marks a queued run as expired: it waited longer than its ttl.
func (s *Store) Expire(id string) error {
	return s.update(id, func(r *Record) {
		now := s.now()
		r.State, r.Error, r.Finished = Expired, "waited in the queue longer than the ttl", &now
	})
}

// Replace marks a queued run as cancelled: run by replaced it (debounce).
func (s *Store) Replace(id, by string) error {
	return s.update(id, func(r *Record) {
		now := s.now()
		r.State, r.Error, r.Finished = Cancelled, "replaced by run "+by, &now
	})
}

// Finished reports whether a state is final.
func Finished(state string) bool {
	return state == Done || state == Failed || state == Cancelled || state == Expired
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

// Progress records how far a step is with its list of items.
func (s *Store) Progress(id string, p events.Progress) error {
	return s.update(id, func(r *Record) { r.Progress = &p })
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
	r, ok := s.stored(id)
	return r.Record, ok
}

func (s *Store) update(id string, change func(*Record)) error {
	return s.change(id, func(st *stored) { change(&st.Record) })
}

// change changes the stored run id. A run keeps the later of its expiry and
// now plus the ttl.
func (s *Store) change(id string, change func(*stored)) error {
	return s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		var st stored
		if raw := b.Get([]byte(id)); raw == nil || json.Unmarshal(raw, &st) != nil {
			return fmt.Errorf("runs: no run %s", id)
		}
		if keep := s.now().Add(s.ttl); keep.After(st.Expires) {
			st.Expires = keep
		}
		change(&st)
		if Finished(st.State) {
			st.Checkpoint = nil
		}
		return putStored(b, st)
	})
}

func putStored(b *bolt.Bucket, st stored) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return b.Put([]byte(st.ID), raw)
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
		var lost []stored
		cErr := b.ForEach(func(k, raw []byte) error {
			var r stored
			switch {
			case json.Unmarshal(raw, &r) != nil || !now.Before(r.Expires):
				drop = append(drop, append([]byte(nil), k...))
			case r.State == Waiting && r.Checkpoint != nil:
				// A saved run waits on disk: the next start resumes it.
			case r.State == Queued || r.State == Running || r.State == Waiting:
				// The event stays: a replay can run it again.
				r.State, r.Error, r.Finished, r.Expires = Failed, "kdeps stopped before the run ended", &now, now.Add(
					s.ttl,
				)
				lost = append(lost, r)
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
			if pErr := putStored(b, r); pErr != nil {
				return pErr
			}
		}
		return nil
	})
}
