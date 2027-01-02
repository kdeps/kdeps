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

package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	bolt "go.etcd.io/bbolt"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"

	"github.com/spf13/afero"
)

//nolint:gochecknoglobals // afero, bbolt bucket names, and one place for the conversations of the process
var (
	AppFS              afero.Fs               = afero.NewOsFs()
	agentSessionBucket                        = []byte("agent_sessions")
	temporaryChats     atomic.Pointer[string] // the folder of UseTemporaryChats, or nil
)

const (
	sessionDir  = ".kdeps/sessions"
	sessionFile = "sessions.bolt"
)

//nolint:gochecknoglobals // monotonic disambiguator shared by every store's ID generation
var sessionIDCounter atomic.Int64

// unnamedSessionPrefix starts the id of a session that its caller gave no id.
const unnamedSessionPrefix = "session-"

// newSessionID returns a unique session id shared by every store
// implementation (bbolt, SQL, SQLite, MongoDB). time.Now().UnixNano() alone
// can collide: wall-clock resolution is coarse on some platforms (Windows
// ticks in ~15ms increments), so two ids generated in quick succession can
// land on the identical nanosecond value. The monotonic counter guarantees
// uniqueness even then.
func newSessionID() string {
	return fmt.Sprintf(unnamedSessionPrefix+"%d-%d", time.Now().UnixNano(), sessionIDCounter.Add(1))
}

// SessionMetadata holds summary information about a saved session.
type SessionMetadata struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Model       string `json:"model,omitempty"`
	Turns       int    `json:"turns"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
	FirstPrompt string `json:"firstPrompt,omitempty"`
	// Cwd is the project folder the session belongs to.
	Cwd string `json:"cwd,omitempty"`
}

// SessionStore persists conversation sessions in a bbolt database.
// When cwd is set, sessions are stored under basePath/<encoded-cwd>/ for
// isolation between distinct project directories that share one basePath.
//
// The database handle is opened and closed around each operation (see
// withDB) rather than held for the store's lifetime: bbolt takes an
// exclusive file lock for as long as a handle stays open, so a long-lived
// handle would lock a second kdeps instance pointed at the same project
// directory out of its own session file for the entire run. Opening only
// for the duration of one read/write lets multiple instances interleave --
// each one holds the lock only briefly, not for the life of the process.
type SessionStore struct {
	mu       sync.Mutex
	dbMu     sync.Mutex // guards db open/close, independent of mu (mirrors MemoryStore)
	basePath string
	cwd      string
}

// sessionEntry is one entry in a serialized session. The first entry is the
// session_meta header; the rest are message entries.
type sessionEntry struct {
	Type        string `json:"type"`
	Timestamp   int64  `json:"ts"`
	Role        string `json:"role,omitempty"`
	Content     string `json:"content,omitempty"`
	SessionID   string `json:"sessionId,omitempty"`
	Name        string `json:"name,omitempty"`
	Model       string `json:"model,omitempty"`
	Turns       int    `json:"turns,omitempty"`
	CreatedAt   int64  `json:"createdAt,omitempty"`
	UpdatedAt   int64  `json:"updatedAt,omitempty"`
	FirstPrompt string `json:"firstPrompt,omitempty"`
	Cwd         string `json:"cwd,omitempty"`
}

// sessionFirstPromptMax caps the stored preview of a session's opening prompt.
const sessionFirstPromptMax = 120

// firstUserPrompt returns the session's opening user message, collapsed to one
// line and truncated, for the resume picker and /session list.
func firstUserPrompt(session SessionReader) string {
	for _, m := range session.Messages() {
		if m.Role != RoleUser {
			continue
		}
		return truncateOneLine(m.Content, sessionFirstPromptMax)
	}
	return ""
}

// truncateOneLine collapses whitespace runs to single spaces and truncates to
// n runes with an ellipsis.
func truncateOneLine(s string, n int) string {
	s = strings.TrimSpace(strings.Join(strings.Fields(s), " "))
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-3]) + "..."
}

// NewSessionStore creates a session store rooted at basePath.
// If basePath is empty, uses ~/.kdeps/sessions/.
func NewSessionStore(basePath string) *SessionStore {
	if dir := temporaryChats.Load(); basePath == "" && dir != nil {
		basePath = *dir
	}
	if basePath == "" {
		home, _ := os.UserHomeDir()
		if home != "" {
			basePath = filepath.Join(home, sessionDir)
		}
	}
	return &SessionStore{basePath: basePath}
}

// openDB opens a fresh bbolt handle for this store's session file, ensuring
// the bucket exists. Timeout turns another process's concurrent exclusive
// lock into a fast error instead of an unbounded hang. Callers must Close it.
func (s *SessionStore) openDB() (*bolt.DB, error) {
	dir := s.sessionBasePath()
	dbPath := filepath.Join(dir, sessionFile)
	if err := AppFS.MkdirAll(dir, 0750); err != nil {
		return nil, fmt.Errorf("session store: mkdir: %w", err)
	}
	db, err := openCurrent(dbPath, &bolt.Options{Timeout: dbOpenTimeout})
	if err != nil {
		return nil, fmt.Errorf("session store: open db: %w", err)
	}
	if bucketErr := db.Update(func(tx *bolt.Tx) error {
		_, e := tx.CreateBucketIfNotExists(agentSessionBucket)
		return e
	}); bucketErr != nil {
		_ = db.Close()
		return nil, fmt.Errorf("session store: init bucket: %w", bucketErr)
	}
	return db, nil
}

// openCurrent opens the database file at path. While it waits for the lock,
// another kdeps can put a new file there (dropWhere): then the open one is no
// longer the database, and what is written to it is lost, so it opens again.
func openCurrent(path string, options *bolt.Options) (*bolt.DB, error) {
	for {
		before, _ := os.Stat(path)
		db, err := bolt.Open(path, 0o600, options) //nolint:mnd // DB file permissions
		if err != nil {
			return nil, err
		}
		after, _ := os.Stat(path)
		if before == nil || after == nil || os.SameFile(before, after) {
			return db, nil
		}
		_ = db.Close()
	}
}

// withDB opens the database, runs fn, then closes it -- serialized by dbMu so
// concurrent callers from this process never race two exclusive opens on the
// same file. No handle is held between operations, so another kdeps instance
// (or a reload from this one) pointed at the same project directory can
// always open it in turn instead of blocking for the life of this process.
func (s *SessionStore) withDB(fn func(*bolt.DB) error) error {
	s.dbMu.Lock()
	defer s.dbMu.Unlock()
	db, err := s.openDB()
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	return fn(db)
}

// dbOpenTimeout bounds bbolt's exclusive-lock acquisition so an accidental
// concurrent open on the same file fails fast instead of hanging forever.
const dbOpenTimeout = 5 * time.Second

func encodeCwd(cwd string) string {
	clean := strings.TrimLeft(cwd, "/\\")
	clean = strings.NewReplacer("/", "-", "\\", "-", ":", "-").Replace(clean)
	return "--" + clean + "--"
}

func (s *SessionStore) sessionBasePath() string {
	if s.cwd == "" {
		return s.basePath
	}
	return filepath.Join(s.basePath, encodeCwd(s.cwd))
}

// Upsert writes the session under id, minting one when id is empty. An existing
// row keeps its original CreatedAt; UpdatedAt and the message body are always
// refreshed. This is how a resumed-and-continued conversation stays one row
// instead of forking a new session on every save.
func (s *SessionStore) Upsert(id string, session SessionReader, name, model string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()
	if id == "" {
		id = newSessionID()
	}
	createdAt := now
	if existing, metaErr := s.loadMetaLocked(id); metaErr == nil && existing.CreatedAt > 0 {
		createdAt = existing.CreatedAt
	}

	entries := []sessionEntry{{
		Type: "session_meta", Timestamp: now, SessionID: id,
		Name: name, Model: model, Turns: session.TurnCount(),
		CreatedAt: createdAt, UpdatedAt: now, FirstPrompt: firstUserPrompt(session),
		Cwd: s.cwd,
	}}
	for _, m := range session.Messages() {
		entries = append(entries, sessionEntry{
			Type: "message", Timestamp: now, Role: m.Role, Content: m.Content,
		})
	}

	err := s.withDB(func(db *bolt.DB) error {
		return db.Update(func(tx *bolt.Tx) error {
			bucket := tx.Bucket(agentSessionBucket)
			var before []sessionEntry
			if json.Unmarshal(bucket.Get([]byte(id)), &before) == nil {
				sameTimes(before, entries)
			}
			data, jsonErr := json.Marshal(entries)
			if jsonErr != nil {
				return fmt.Errorf("session store: marshal: %w", jsonErr)
			}
			return bucket.Put([]byte(id), data)
		})
	})
	return id, err
}

// Load loads a session from bbolt by ID.
func (s *SessionStore) Load(id string) (*Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session := NewSession(0)
	found := false
	err := s.withDB(func(db *bolt.DB) error {
		return db.View(func(tx *bolt.Tx) error {
			data := tx.Bucket(agentSessionBucket).Get([]byte(id))
			if data == nil {
				return nil
			}
			found = true
			var entries []sessionEntry
			if json.Unmarshal(data, &entries) != nil {
				return nil //nolint:nilerr // corrupt entry in bbolt, skip
			}
			for _, e := range entries {
				if e.Type == "message" && e.Role != "" {
					session.messages = append(session.messages, SessionMessage{Role: e.Role, Content: e.Content})
				}
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("session store: session %q not found", id)
	}
	return session, nil
}

// LoadMeta returns metadata for a single session by ID.
func (s *SessionStore) LoadMeta(id string) (*SessionMetadata, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadMetaLocked(id)
}

func (s *SessionStore) loadMetaLocked(id string) (*SessionMetadata, error) {
	var meta *SessionMetadata
	err := s.withDB(func(db *bolt.DB) error {
		return db.View(func(tx *bolt.Tx) error {
			data := tx.Bucket(agentSessionBucket).Get([]byte(id))
			if data == nil {
				return nil
			}
			var entries []sessionEntry
			if json.Unmarshal(data, &entries) != nil || len(entries) == 0 {
				return nil //nolint:nilerr // corrupt entry in bbolt, skip
			}
			meta = metaFromEntries(entries, id)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	if meta == nil {
		return nil, fmt.Errorf("session store: session %q not found", id)
	}
	return meta, nil
}

// metaFromEntries builds a SessionMetadata from a serialized session, filling
// in fields that pre-dated them: FirstPrompt from the first user message,
// CreatedAt/UpdatedAt from the header timestamp.
func metaFromEntries(entries []sessionEntry, key string) *SessionMetadata {
	e := entries[0]
	if e.Type != "session_meta" {
		return nil
	}
	sid := e.SessionID
	if sid == "" {
		sid = key
	}
	createdAt := e.CreatedAt
	if createdAt == 0 {
		createdAt = e.Timestamp
	}
	updatedAt := e.UpdatedAt
	if updatedAt == 0 {
		updatedAt = e.Timestamp
	}
	firstPrompt := e.FirstPrompt
	if firstPrompt == "" {
		for _, m := range entries[1:] {
			if m.Type == "message" && m.Role == RoleUser {
				firstPrompt = truncateOneLine(m.Content, sessionFirstPromptMax)
				break
			}
		}
	}
	return &SessionMetadata{
		ID: sid, Name: e.Name, Model: e.Model, Turns: e.Turns,
		CreatedAt: createdAt, UpdatedAt: updatedAt, FirstPrompt: firstPrompt,
		Cwd: e.Cwd,
	}
}

// --- Legacy helpers for test compatibility ---

// dropUnnamed removes the conversations that kdeps 3.42 and earlier saved for
// each chat with loop: and no loop.session. Nothing can open them again.
func (s *SessionStore) dropUnnamed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, exists := s.dbFile()
	if !exists {
		return
	}
	err := s.withDB(func(db *bolt.DB) error {
		left, err := deleteRows(db, func(k, _ []byte) bool {
			return bytes.HasPrefix(k, []byte(unnamedSessionPrefix))
		})
		if err != nil || left > 0 {
			return err
		}
		// A database file never gets smaller, and keeps the text of what was
		// deleted. Windows removes no open file: there it stays.
		_ = AppFS.Remove(file)
		return nil
	})
	if err != nil {
		kdepslog.Warn("conversations that nothing can open again are still on the disk", "file", file, "error", err)
	}
}

// dbFile is the database of the store, and whether there is one: opening it
// makes the file.
func (s *SessionStore) dbFile() (string, bool) {
	file := filepath.Join(s.sessionBasePath(), sessionFile)
	_, err := AppFS.Stat(file)
	return file, err == nil
}

// deleteRows removes the conversations that match, and returns how many stay.
func deleteRows(db *bolt.DB, match func(k, v []byte) bool) (int, error) {
	left := 0
	err := db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(agentSessionBucket)
		var drop [][]byte
		_ = b.ForEach(func(k, v []byte) error {
			if match(k, v) {
				drop = append(drop, bytes.Clone(k))
			} else {
				left++
			}
			return nil
		})
		for _, k := range drop {
			if err := b.Delete(k); err != nil {
				return err
			}
		}
		return nil
	})
	return left, err
}

// Talk is a saved conversation of a chat with loop.session.
type Talk struct {
	Agent   string // metadata.name of the workflow
	Session string // the id of loop.session
	Bytes   int64
	Updated time.Time
}

// talkOf reads a row of the store; false when it has no session id.
func talkOf(k, v []byte) (Talk, bool) {
	rest, named := strings.CutPrefix(string(k), loopSessionPrefix)
	if !named {
		return Talk{}, false
	}
	name, session, _ := strings.Cut(rest, ":")
	t := Talk{Agent: name, Session: session, Bytes: int64(len(v))}
	var entries []sessionEntry
	if json.Unmarshal(v, &entries) == nil && len(entries) > 0 {
		t.Updated = time.UnixMilli(entries[0].Timestamp)
	}
	return t, true
}

// Talks lists the saved conversations.
func (s *SessionStore) Talks() ([]Talk, error) {
	return s.TalksWith(func([]byte) bool { return true })
}

// TalksWith lists the saved conversations whose id or text matches.
func (s *SessionStore) TalksWith(match func(text []byte) bool) ([]Talk, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Talk
	if _, exists := s.dbFile(); !exists {
		return out, nil
	}
	err := s.withDB(func(db *bolt.DB) error {
		return db.View(func(tx *bolt.Tx) error {
			return tx.Bucket(agentSessionBucket).ForEach(func(k, v []byte) error {
				if t, named := talkOf(k, v); named && (match(k) || match(v)) {
					out = append(out, t)
				}
				return nil
			})
		})
	})
	return out, err
}

// DropTalks removes the conversations of an agent whose last answer is from
// before the time; the zero time removes them all.
func (s *SessionStore) DropTalks(agent string, before time.Time) error {
	_, err := s.dropWhere(func(t Talk) bool {
		return t.Agent == agent && (before.IsZero() || t.Updated.Before(before))
	})
	return err
}

// DropTalk removes one conversation, and reports whether there was one.
func (s *SessionStore) DropTalk(agent, session string) (bool, error) {
	n, err := s.dropWhere(func(t Talk) bool { return t.Agent == agent && t.Session == session })
	return n > 0, err
}

// DropMeasured removes the conversations of kdeps measure.
func (s *SessionStore) DropMeasured() error {
	_, err := s.dropWhere(func(t Talk) bool { return strings.HasPrefix(t.Session, MeasureSession) })
	return err
}

// ForgetChat deletes the conversation of a workflow with the loop.session id.
func (s *SessionStore) ForgetChat(workflow *domain.Workflow, session string) (bool, error) {
	return s.DropTalk(loopAgentName(workflow), session)
}

// dropWhere removes the conversations that match, and returns their number. It
// writes the file again, because a database keeps the text and the size of
// what it deletes.
func (s *SessionStore) dropWhere(match func(Talk) bool) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	file, exists := s.dbFile()
	if !exists {
		return 0, nil
	}
	small, dropped := file+".new", 0
	// The new file takes the place of the old one while no other process of
	// kdeps can open it, so nothing that one writes gets lost. Windows renames
	// no open file: there the rename waits for the close.
	renamed := false
	err := s.withDB(func(db *bolt.DB) error {
		if _, err := deleteRows(db, func(k, v []byte) bool {
			t, named := talkOf(k, v)
			drop := named && match(t)
			if drop {
				dropped++
			}
			return drop
		}); err != nil || dropped == 0 {
			return err
		}
		if err := CopyDatabase(db, small); err != nil {
			return err
		}
		renamed = AppFS.Rename(small, file) == nil
		return nil
	})
	if err != nil {
		_ = AppFS.Remove(small)
		return 0, err
	}
	if dropped > 0 && !renamed {
		if err = AppFS.Rename(small, file); err != nil {
			_ = AppFS.Remove(small)
			kdepslog.Warn("the text of deleted conversations can still be in the file", "file", file, "error", err)
		}
	}
	return dropped, nil
}

// CopyDatabase writes what db holds to a new file at path.
func CopyDatabase(db *bolt.DB, path string) error {
	const perm = 0o600
	_ = AppFS.Remove(path)
	dst, err := bolt.Open(path, perm, nil)
	if err != nil {
		return err
	}
	return errors.Join(bolt.Compact(dst, db, 0), dst.Close())
}
