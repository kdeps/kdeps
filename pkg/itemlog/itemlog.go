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

// Package itemlog keeps the results of the items of a list (flow.items with
// flow.resume) on disk, one line for each item, so that a run that stopped
// goes on from there. A line is written as soon as its item is done.
package itemlog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/infra/filelock"
	"github.com/kdeps/kdeps/v3/pkg/infra/storage"
)

const (
	// Ext ends the name of a file with results.
	Ext = ".jsonl"

	dirPerm  = 0o700 // a result can be about a person
	filePerm = 0o600
	lockWait = 5 * time.Second
	lockPoll = 5 * time.Millisecond
	// spareLines is how many lines that no run reads again a file can have
	// before it is written new.
	spareLines = 200
)

// Result is what one item gave.
type Result struct {
	// Item names the item, and Step what the step was and read. A result
	// counts only for the same item in the same step.
	Item string `json:"item"`
	Step string `json:"step"`
	// Reads are the parts of Step, to say what changed since.
	Reads map[string]string `json:"reads,omitempty"`
	// Before names the values that the step had from the items before this one.
	Before string `json:"before,omitempty"`

	Value json.RawMessage `json:"value"`
	// Set are the values that the item saved with set(), null for one that it
	// removed.
	Set map[string]json.RawMessage `json:"set,omitempty"`
	// Files are the files that Value names. Without them, it counts no more.
	Files []string  `json:"files,omitempty"`
	At    time.Time `json:"at"`
}

type key struct{ item, step string }

// Results are the results of one step, by item and step.
type Results struct {
	byKey  map[key]Result
	byItem map[string]Result
}

// Find returns the result of an item in a step.
func (r Results) Find(item, step string) (Result, bool) {
	found, ok := r.byKey[key{item, step}]
	return found, ok
}

// Older returns the last result of an item, whatever the step was.
func (r Results) Older(item string) (Result, bool) {
	found, ok := r.byItem[item]
	return found, ok
}

// Store has the results of one step of one workflow.
type Store struct {
	path string
	now  func() time.Time
}

// Dir is the folder with a folder for each workflow, or "" without a home.
func Dir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".kdeps", "items")
}

// Open is the store of a step. It makes no file.
func Open(workflow, step string) (*Store, error) {
	dir := Dir()
	if dir == "" {
		return nil, errors.New("flow.resume needs a home folder")
	}
	path := filepath.Join(dir, storage.FileName(workflow), storage.FileName(step)+Ext)
	return &Store{path: path, now: time.Now}, nil
}

// Load reads the results that are not older than keep.
func (s *Store) Load(keep time.Duration) (Results, error) {
	out := Results{byKey: map[key]Result{}, byItem: map[string]Result{}}
	if _, err := os.Stat(s.path); errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	unlock, err := s.lock()
	if err != nil {
		return out, err
	}
	defer unlock()
	all, lines, err := s.read(keep)
	if err != nil {
		return out, err
	}
	for _, r := range all {
		out.byKey[key{r.Item, r.Step}] = r
		out.byItem[r.Item] = r
	}
	if lines-len(all) > spareLines {
		err = s.write(all)
	}
	return out, err
}

// Add keeps the result of an item.
func (s *Store) Add(r Result) error {
	r.At = s.now()
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(s.path), dirPerm); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_RDWR|os.O_APPEND, filePerm)
	if err != nil {
		return err
	}
	// A process that was killed can leave a part of a line, with no end.
	if info, statErr := f.Stat(); statErr == nil && info.Size() > 0 {
		last := make([]byte, 1)
		if _, readErr := f.ReadAt(last, info.Size()-1); readErr == nil && last[0] != '\n' {
			line = append([]byte{'\n'}, line...)
		}
	}
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}

// Remove removes the results of these items in a step. The results of other
// lists stay.
func (s *Store) Remove(items []string, step string) error {
	if _, err := os.Stat(s.path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	all, _, err := s.read(0)
	if err != nil {
		return err
	}
	gone := make(map[key]bool, len(items))
	for _, item := range items {
		gone[key{item, step}] = true
	}
	kept := all[:0]
	for _, r := range all {
		if !gone[key{r.Item, r.Step}] {
			kept = append(kept, r)
		}
	}
	return s.write(kept)
}

func (s *Store) lock() (func(), error) {
	return filelock.Take(s.path+".lock", lockWait, lockPoll)
}

// read gives the last result of each item in each step, in the order of the
// file, and the count of the lines. keep 0 reads results of any age.
func (s *Store) read(keep time.Duration) ([]Result, int, error) {
	f, err := os.Open(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = f.Close() }()
	var all []Result
	place := map[key]int{}
	lines, in := 0, bufio.NewReader(f)
	for {
		line, readErr := in.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			lines++
			var r Result
			// A line that is not whole is of an item that was not done.
			if json.Unmarshal(line, &r) == nil && (keep <= 0 || s.now().Sub(r.At) <= keep) {
				if at, again := place[key{r.Item, r.Step}]; again {
					all[at] = r
				} else {
					place[key{r.Item, r.Step}] = len(all)
					all = append(all, r)
				}
			}
		}
		if errors.Is(readErr, io.EOF) {
			return all, lines, nil
		}
		if readErr != nil {
			return nil, 0, readErr
		}
	}
}

// write replaces the file in one step: a crash leaves the old or the new one.
// With no results there is no file.
func (s *Store) write(all []Result) error {
	if len(all) == 0 {
		return filelock.Remove(s.path)
	}
	var buf bytes.Buffer
	for _, r := range all {
		line, err := json.Marshal(r)
		if err != nil {
			return err
		}
		buf.Write(line)
		buf.WriteByte('\n')
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), filePerm); err != nil {
		return fmt.Errorf("results of items: %w", err)
	}
	return filelock.Rename(tmp, s.path)
}
