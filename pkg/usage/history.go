// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package usage

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
)

// DirEnv is the folder of the history. "off" keeps none.
const DirEnv = "KDEPS_USAGE_DIR"

const (
	historyOff  = "off"
	historyExt  = ".jsonl"
	keepDays    = 400 // more than a year, so a month compares with a year ago
	hoursPerDay = 24
	dirMode     = 0o700
	fileMode    = 0o600
	maxLine     = 1 << 20
)

// Run says whose calls a meter counts, for the history.
type Run struct {
	Agent  string `json:"agent"`
	Client string `json:"client,omitempty"`
	ID     string `json:"run,omitempty"`
	// Limits stop the model calls of the run, and Ledger knows what the agent
	// used before it.
	Limits *domain.LimitsConfig `json:"-"`
	Ledger *Ledger              `json:"-"`
}

// Entry is one model call in the history. It holds no text of the call.
type Entry struct {
	Time time.Time `json:"time"`
	Run
	// Inside is the agents that the run called, down to the one that made the
	// call.
	Inside    []string `json:"inside,omitempty"`
	Step      string   `json:"step,omitempty"`
	Model     string   `json:"model"`
	Backend   string   `json:"backend,omitempty"`
	Input     int64    `json:"input"`
	Cached    int64    `json:"cached,omitempty"`
	Output    int64    `json:"output"`
	Estimated bool     `json:"estimated,omitempty"`
	// Cost is in USD, nil when the model had no price at that time.
	Cost *float64 `json:"cost,omitempty"`
}

// by reports whether agent made the call, in a run of its own or for another
// agent.
func (e Entry) by(agent string) bool {
	return e.Agent == agent || slices.Contains(e.Inside, agent)
}

func (e Entry) call() Call {
	return Call{
		Model: e.Model, Backend: e.Backend,
		Input: e.Input, Cached: e.Cached, Output: e.Output, Estimated: e.Estimated,
	}
}

// HistoryDir is the folder of the history, or "" when kdeps keeps none.
func HistoryDir() string {
	dir := strings.TrimSpace(os.Getenv(DirEnv))
	if strings.EqualFold(dir, historyOff) {
		return ""
	}
	if dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".kdeps", "usage")
}

// KeepHistory makes this process, and the processes that it starts, write each
// call of a run to HistoryDir, in a file for each day.
func KeepHistory() error {
	if dir := HistoryDir(); dir != "" {
		return os.Setenv(DirEnv, dir)
	}
	return nil
}

// remember adds e to the history. A history that cannot be written does not
// stop a run: kdeps says so once for each run.
func (m *Meter) remember(e Entry) {
	if os.Getenv(DirEnv) == "" {
		return // KeepHistory was not called
	}
	dir := HistoryDir()
	if dir == "" {
		return
	}
	if err := appendEntry(dir, e); err != nil {
		m.unsaved.Do(func() {
			kdepslog.Warn("the token usage is not saved, so kdeps usage does not show it", "error", err.Error())
		})
	}
}

// openDay opens the file of the day of now, to add to it. The first call of a
// day takes old days away.
func openDay(dir string, now time.Time) (*os.File, error) {
	file := dayFile(dir, now.UTC())
	if _, err := os.Stat(file); errors.Is(err, fs.ErrNotExist) {
		if err = os.MkdirAll(dir, dirMode); err != nil {
			return nil, err
		}
		dropOld(dir, now)
	}
	return os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, fileMode)
}

func appendEntry(dir string, e Entry) error {
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	f, err := openDay(dir, e.Time)
	if err != nil {
		return err
	}
	// One write, so that the lines of two processes do not mix.
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}

// historyDays is the days that dir has a file of, in order.
func historyDays(dir string) ([]time.Time, error) {
	files, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var days []time.Time
	for _, f := range files {
		name, ok := strings.CutSuffix(f.Name(), historyExt)
		if day, parseErr := time.Parse(time.DateOnly, name); ok && parseErr == nil {
			days = append(days, day)
		}
	}
	slices.SortFunc(days, time.Time.Compare)
	return days, nil
}

func dayFile(dir string, day time.Time) string {
	return filepath.Join(dir, day.Format(time.DateOnly)+historyExt)
}

func dropOld(dir string, now time.Time) {
	days, _ := historyDays(dir)
	for _, day := range days {
		if now.Sub(day) > keepDays*hoursPerDay*time.Hour {
			_ = os.Remove(dayFile(dir, day))
		}
	}
}

// History is the calls in dir since then, in order. A call with no cost gets
// one when its model has a price now.
func History(dir string, since time.Time) ([]Entry, error) {
	days, err := historyDays(dir)
	if err != nil {
		return nil, err
	}
	prices, changed := pricesOrNone(), renames(dir)
	var all []Entry
	for _, day := range days {
		if !day.Add(hoursPerDay * time.Hour).After(since) {
			continue
		}
		entries, readErr := readDay(dayFile(dir, day), since)
		if readErr != nil {
			return nil, readErr
		}
		for _, e := range entries {
			named(&e, changed)
			if e.Cost == nil {
				e.Cost = prices.cost(e.call())
			}
			all = append(all, e)
		}
	}
	return all, nil
}

func readDay(file string, since time.Time) ([]Entry, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var entries []Entry
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, maxLine)
	for lines.Scan() {
		var e Entry
		if json.Unmarshal(lines.Bytes(), &e) == nil && !e.Time.Before(since) { // a crash can cut a line off
			entries = append(entries, e)
		}
	}
	return entries, lines.Err()
}
