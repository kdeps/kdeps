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

package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	bolt "go.etcd.io/bbolt"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

func normalizeSessionDBPath(dbPath string) string {
	if dbPath == "" {
		return sqliteMemoryDSN
	}
	return dbPath
}

func normalizeSessionID(sessionID string) string {
	if sessionID == "" {
		return newSessionID()
	}
	return sessionID
}

func sessionDBPath(dbPath string) (string, error) {
	if dbPath == sqliteMemoryDSN || dbPath == "" {
		f, err := os.CreateTemp("", processSessionDBPrefix+"*.db")
		if err != nil {
			return "", fmt.Errorf("failed to create temp file: %w", err)
		}
		path := f.Name()
		_ = f.Close()
		return path, nil
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0750); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}
	return dbPath, nil
}

// unexpiringSessionAge is how long an entry with no expiry stays.
const unexpiringSessionAge = 24 * time.Hour

type sessionEntry struct {
	Value      string `json:"value"`
	CreatedAt  int64  `json:"created_at"`
	AccessedAt int64  `json:"accessed_at"`
	ExpiresAt  int64  `json:"expires_at,omitempty"`
}

func decodeStoredValue(valueStr string) interface{} {
	var value interface{}
	if err := json.Unmarshal([]byte(valueStr), &value); err != nil {
		return valueStr
	}
	return value
}

func sessionKey(sessionID, key string) []byte {
	return []byte(sessionID + ":" + key)
}

// NewSessionStorageWithTTL creates a new session storage with TTL.
func NewSessionStorageWithTTL(
	ctx context.Context,
	dbPath string,
	sessionID string,
	defaultTTL time.Duration,
) (*SessionStorage, error) {
	return NewSessionStorageWithClock(ctx, dbPath, sessionID, defaultTTL, time.Now)
}

// NewSessionStorageWithClock is NewSessionStorageWithTTL with an injected clock:
// every expiry check and timestamp reads now() instead of the wall clock.
func NewSessionStorageWithClock(
	ctx context.Context,
	dbPath string,
	sessionID string,
	defaultTTL time.Duration,
	now func() time.Time,
) (*SessionStorage, error) {
	kdeps_debug.Log("enter: NewSessionStorageWithClock")
	return newSessionStorage(ctx, dbPath, sessionID, defaultTTL, defaultCleanupInterval, now)
}

// NewSessionStorageWithCleanup is NewSessionStorageWithTTL with the time
// between two removals of expired entries. 0 keeps the default.
func NewSessionStorageWithCleanup(
	ctx context.Context,
	dbPath string,
	sessionID string,
	defaultTTL time.Duration,
	interval time.Duration,
) (*SessionStorage, error) {
	kdeps_debug.Log("enter: NewSessionStorageWithCleanup")
	if interval <= 0 {
		interval = defaultCleanupInterval
	}
	return newSessionStorage(ctx, dbPath, sessionID, defaultTTL, interval, time.Now)
}

func newSessionStorage(
	ctx context.Context,
	dbPath string,
	sessionID string,
	defaultTTL time.Duration,
	interval time.Duration,
	now func() time.Time,
) (*SessionStorage, error) {
	dbPath = normalizeSessionDBPath(dbPath)
	sessionID = normalizeSessionID(sessionID)

	effectivePath, err := sessionDBPath(dbPath)
	if err != nil {
		return nil, err
	}

	// Share one bolt handle per file, reference-counted: two SessionStorages on
	// the same path (different session IDs) must not open the file twice, which
	// bbolt's exclusive flock would deadlock on. acquireSessionDB also bounds
	// the flock wait so a stale lock fails fast instead of hanging.
	db, err := acquireSessionDB(effectivePath, interval, now)
	if err != nil {
		return nil, err
	}

	return &SessionStorage{
		DB:         db,
		path:       dbPath,
		dbFile:     effectivePath,
		SessionID:  sessionID,
		DefaultTTL: defaultTTL,
		clock:      now,
		ctx:        ctx,
	}, nil
}

// cleanSessionDB removes expired entries of db at each interval until stop
// closes.
func cleanSessionDB(db *bolt.DB, interval time.Duration, clock func() time.Time, stop <-chan struct{}) {
	kdeps_debug.Log("enter: cleanSessionDB")
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			_ = removeExpiredSessions(db, clock())
		}
	}
}

// removeExpiredSessions deletes the entries of db that expired before now. An
// entry with no expiry stays for unexpiringSessionAge.
func removeExpiredSessions(db *bolt.DB, now time.Time) error {
	cutoff := now.Add(-unexpiringSessionAge).UnixMilli()
	return db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(SessionsBucket)
		var expired [][]byte
		err := b.ForEach(func(k, v []byte) error {
			var entry sessionEntry
			// An entry that is not valid JSON stays.
			if valid := json.Unmarshal(v, &entry) == nil; !valid {
				return nil
			}
			if (entry.ExpiresAt > 0 && now.UnixMilli() > entry.ExpiresAt) ||
				(entry.ExpiresAt == 0 && entry.CreatedAt < cutoff) {
				expired = append(expired, bytes.Clone(k))
			}
			return nil
		})
		if err != nil {
			return err
		}
		for _, k := range expired {
			if err = b.Delete(k); err != nil {
				return err
			}
		}
		return nil
	})
}

// Get retrieves a value from session storage.
func (s *SessionStorage) Get(key string) (interface{}, bool) {
	kdeps_debug.Log("enter: Get")
	s.mu.RLock()
	var valueStr string
	var expiresAt int64
	now := s.clock().UnixMilli()

	_ = s.DB.View(func(tx *bolt.Tx) error {
		data := tx.Bucket(SessionsBucket).Get(sessionKey(s.SessionID, key))
		if data == nil {
			return nil
		}
		var entry sessionEntry
		if json.Unmarshal(data, &entry) != nil {
			return nil //nolint:nilerr // corrupt/invalid entry, skip
		}
		if entry.ExpiresAt > 0 && now > entry.ExpiresAt {
			return nil
		}
		valueStr = entry.Value
		expiresAt = entry.ExpiresAt
		return nil
	})
	s.mu.RUnlock()

	if valueStr == "" {
		return nil, false
	}

	if s.DefaultTTL > 0 {
		_ = s.Touch(key)
	}

	_ = expiresAt // keep for interface compat
	return decodeStoredValue(valueStr), true
}

// Set stores a value in session storage.
func (s *SessionStorage) Set(key string, value interface{}) error {
	kdeps_debug.Log("enter: Set")
	return s.SetWithTTL(key, value, s.DefaultTTL)
}

// SetWithTTL stores a value with a specific TTL.
func (s *SessionStorage) SetWithTTL(key string, value interface{}, ttl time.Duration) error {
	kdeps_debug.Log("enter: SetWithTTL")
	s.mu.Lock()
	defer s.mu.Unlock()

	valueBytes, jsonErr := json.Marshal(value)
	if jsonErr != nil {
		return fmt.Errorf("failed to marshal value: %w", jsonErr)
	}

	now := s.clock().UnixMilli()
	entry := sessionEntry{
		Value:      string(valueBytes),
		CreatedAt:  now,
		AccessedAt: now,
	}
	if ttl > 0 {
		entry.ExpiresAt = s.clock().Add(ttl).UnixMilli()
	}

	// Preserve CreatedAt for existing entries.
	sk := sessionKey(s.SessionID, key)
	_ = s.DB.View(func(tx *bolt.Tx) error {
		if data := tx.Bucket(SessionsBucket).Get(sk); data != nil {
			var old sessionEntry
			if json.Unmarshal(data, &old) == nil && old.CreatedAt > 0 {
				entry.CreatedAt = old.CreatedAt
			}
		}
		return nil
	})

	entryBytes, jsonErr := json.Marshal(entry)
	if jsonErr != nil {
		return fmt.Errorf("failed to marshal entry: %w", jsonErr)
	}

	return s.DB.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(SessionsBucket).Put(sk, entryBytes)
	})
}

// Touch updates the accessed_at timestamp and extends expiration.
func (s *SessionStorage) Touch(key string) error {
	kdeps_debug.Log("enter: Touch")
	return s.TouchWithTTL(key, s.DefaultTTL)
}

// TouchWithTTL updates the accessed_at timestamp and extends expiration.
func (s *SessionStorage) TouchWithTTL(key string, ttl time.Duration) error {
	kdeps_debug.Log("enter: TouchWithTTL")
	s.mu.Lock()
	defer s.mu.Unlock()

	sk := sessionKey(s.SessionID, key)
	return s.DB.Update(func(tx *bolt.Tx) error {
		data := tx.Bucket(SessionsBucket).Get(sk)
		if data == nil {
			return nil
		}
		var entry sessionEntry
		if json.Unmarshal(data, &entry) != nil {
			return nil //nolint:nilerr // corrupt/invalid entry, skip
		}
		entry.AccessedAt = s.clock().UnixMilli()
		if ttl > 0 {
			entry.ExpiresAt = s.clock().Add(ttl).UnixMilli()
		}
		entryBytes, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		return tx.Bucket(SessionsBucket).Put(sk, entryBytes)
	})
}

// IsExpired checks if a session key has expired.
func (s *SessionStorage) IsExpired(key string) (bool, error) {
	kdeps_debug.Log("enter: IsExpired")
	s.mu.RLock()
	defer s.mu.RUnlock()

	var expired bool
	viewErr := s.DB.View(func(tx *bolt.Tx) error {
		data := tx.Bucket(SessionsBucket).Get(sessionKey(s.SessionID, key))
		if data == nil {
			expired = true
			return nil
		}
		var entry sessionEntry
		if json.Unmarshal(data, &entry) != nil {
			expired = true
			return nil //nolint:nilerr // corrupt/invalid entry, skip
		}
		if entry.ExpiresAt == 0 {
			expired = false
		} else {
			expired = s.clock().UnixMilli() > entry.ExpiresAt
		}
		return nil
	})
	return expired, viewErr
}

// Delete removes a value from session storage.
func (s *SessionStorage) Delete(key string) error {
	kdeps_debug.Log("enter: Delete")
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.DB.Update(func(tx *bolt.Tx) error {
		return tx.Bucket(SessionsBucket).Delete(sessionKey(s.SessionID, key))
	})
}

// Clear clears all data for this session.
func (s *SessionStorage) Clear() error {
	kdeps_debug.Log("enter: Clear")
	s.mu.Lock()
	defer s.mu.Unlock()

	prefix := []byte(s.SessionID + ":")
	return s.DB.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(SessionsBucket)
		c := b.Cursor()
		for k, _ := c.Seek(prefix); k != nil && len(k) >= len(prefix) && string(k[:len(prefix)]) == string(prefix); k, _ = c.Next() {
			_ = b.Delete(k)
		}
		return nil
	})
}

// ID is the id of the session. Renew changes it.
func (s *SessionStorage) ID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.SessionID
}

// Renew gives the session a new random id and keeps its values. Who knows
// only the old id has an empty session.
func (s *SessionStorage) Renew() error {
	kdeps_debug.Log("enter: Renew")
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.NewString()
	prefix := []byte(s.SessionID + ":")
	err := s.DB.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(SessionsBucket)
		moved := map[string][]byte{}
		c := b.Cursor()
		for k, v := c.Seek(prefix); bytes.HasPrefix(k, prefix); k, v = c.Next() {
			moved[string(k[len(prefix):])] = bytes.Clone(v)
		}
		for key, value := range moved {
			if err := b.Put(sessionKey(id, key), value); err != nil {
				return err
			}
			if err := b.Delete(sessionKey(s.SessionID, key)); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil {
		s.SessionID = id
	}
	return err
}

// GetAll retrieves all key-value pairs for this session.
func (s *SessionStorage) GetAll() (map[string]interface{}, error) {
	kdeps_debug.Log("enter: GetAll")
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := s.clock().UnixMilli()
	prefix := []byte(s.SessionID + ":")
	result := make(map[string]interface{})

	scanErr := s.DB.View(func(tx *bolt.Tx) error {
		b := tx.Bucket(SessionsBucket)
		c := b.Cursor()
		for k, v := c.Seek(prefix); k != nil && len(k) >= len(prefix) && string(k[:len(prefix)]) == string(prefix); k, v = c.Next() {
			var entry sessionEntry
			if json.Unmarshal(v, &entry) != nil {
				return errors.New("failed to scan row")
			}
			if entry.ExpiresAt > 0 && now > entry.ExpiresAt {
				continue
			}
			entryKey := string(k[len(prefix):])
			result[entryKey] = decodeStoredValue(entry.Value)
		}
		return nil
	})
	if scanErr != nil {
		return nil, scanErr
	}

	return result, nil
}

// Close releases the shared handle. The last holder closes the database and
// ends its cleanup.
func (s *SessionStorage) Close() error {
	kdeps_debug.Log("enter: Close")
	return releaseSessionDB(s.dbFile, s.DB)
}
