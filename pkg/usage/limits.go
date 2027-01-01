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
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// LimitCode is the error code of a model call that a limit stopped.
const LimitCode = "USAGE_LIMIT_REACHED"

// LimitError is a model call that did not start, because of deploy.limits.
type LimitError struct {
	Message string
	// Limit is the key that stopped it, such as tokens.day.
	Limit string
	// Until is when calls start again. Zero for the limit of one run.
	Until time.Time
}

func (e *LimitError) Error() string { return e.Message }

// ModelFailure is what a served API answers: 429 when a later call can work,
// 422 when the run itself takes too much.
func (e *LimitError) ModelFailure() (int, string, string, map[string]any) {
	details := map[string]any{"limit": "deploy.limits." + e.Limit}
	if e.Until.IsZero() {
		return http.StatusUnprocessableEntity, LimitCode, e.Message, details
	}
	details["retryAfter"] = int(time.Until(e.Until).Seconds()) + 1
	return http.StatusTooManyRequests, LimitCode, e.Message, details
}

// Allow is nil when the runs of ctx may call model, and else says which limit
// stops it. A call that starts below a limit can end above it.
func Allow(ctx context.Context, model, backend string) error {
	var client string
	for s := scopeOf(ctx); s != nil; s = s.outer {
		if !s.watch {
			client = s.meter.run.Client // the outermost run is the one that a client asked for
		}
	}
	for s := scopeOf(ctx); s != nil; s = s.outer {
		if err := s.meter.allow(client, Call{Model: model, Backend: backend}); err != nil {
			return err
		}
	}
	return nil
}

func (m *Meter) allow(client string, call Call) error {
	limits := m.run.Limits
	if limits == nil || limits.Tokens == nil && limits.Cost == nil {
		return nil
	}
	var tokens domain.UsageLimit[int64]
	var cost domain.UsageLimit[float64]
	if limits.Tokens != nil {
		tokens = *limits.Tokens
	}
	if limits.Cost != nil {
		cost = *limits.Cost
	}
	if cost != (domain.UsageLimit[float64]{}) && pricesOrNone().cost(call) == nil {
		return fmt.Errorf("deploy.limits.cost needs the price of %s. %s", call.Model, PriceHint(call.Model))
	}
	run := m.Total()
	now := time.Now()
	inRun := spent{run.Input + run.Output, run.Cost}
	checks := []check{{"run", "in this run", inRun, tokens.Run, cost.Run, time.Time{}}}
	if limits.NeedsHistory() {
		used, err := m.run.Ledger.used(client, now)
		if err != nil {
			return fmt.Errorf("deploy.limits cannot count the day or the month: %w", err)
		}
		y, month, d := now.Local().Date()
		tomorrow := time.Date(y, month, d+1, 0, 0, 0, 0, time.Local)
		nextMonth := time.Date(y, month+1, 1, 0, 0, 0, 0, time.Local)
		checks = append(checks,
			check{"clientDay", "today for this client", used.clientDay, tokens.ClientDay, cost.ClientDay, tomorrow},
			check{"day", "today", used.day, tokens.Day, cost.Day, tomorrow},
			check{"month", "this month", used.month, tokens.Month, cost.Month, nextMonth})
	}
	for _, c := range checks {
		if err := c.reached(m.run.Agent); err != nil {
			return err
		}
	}
	return nil
}

// spent is what calls took.
type spent struct {
	tokens int64
	usd    float64
}

func (s *spent) add(e Entry) {
	s.tokens += e.Input + e.Output
	if e.Cost != nil {
		s.usd = round(s.usd + *e.Cost)
	}
}

// check compares what was spent in a period with its limits.
type check struct {
	key, when string
	spent     spent
	tokens    int64
	usd       float64
	until     time.Time
}

func (c check) reached(agent string) error {
	var used, key string
	switch {
	case c.tokens > 0 && c.spent.tokens >= c.tokens:
		key = "tokens." + c.key
		used = fmt.Sprintf("%d of %d tokens", c.spent.tokens, c.tokens)
	case c.usd > 0 && c.spent.usd >= c.usd:
		key = "cost." + c.key
		used = fmt.Sprintf("$%s of $%s", usdText(c.spent.usd), usdText(c.usd))
	default:
		return nil
	}
	text := fmt.Sprintf("%s used %s %s (deploy.limits.%s)", agent, used, c.when, key)
	if !c.until.IsZero() {
		text += ". It calls the model again from " + c.until.Format("2006-01-02 15:04 MST")
	}
	return &LimitError{Message: text, Limit: key, Until: c.until}
}

func usdText(usd float64) string { return strconv.FormatFloat(usd, 'f', -1, 64) }

// Ledger adds up what an agent used today and this month, from the history.
// It reads only what is new, so other processes that write there count too.
type Ledger struct {
	agent string
	mu    sync.Mutex
	month string
	read  map[string]int64 // bytes read of each file
	total spent
	days  map[string]map[string]spent // day, client
}

// NewLedger is the ledger of the agent.
func NewLedger(agent string) *Ledger { return &Ledger{agent: agent} }

// periods is what was used in each period that has a limit.
type periods struct{ clientDay, day, month spent }

func (l *Ledger) used(client string, now time.Time) (periods, error) {
	if l == nil || os.Getenv(DirEnv) == "" || HistoryDir() == "" {
		return periods{}, errors.New("there is no usage history (" + DirEnv + " is off)")
	}
	dir := HistoryDir()
	// A history that cannot be written would count nothing.
	f, err := openDay(dir, now)
	if err != nil {
		return periods{}, err
	}
	if err = f.Close(); err != nil {
		return periods{}, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err = l.update(dir, now); err != nil {
		return periods{}, err
	}
	out := periods{month: l.total}
	for name, s := range l.days[now.Local().Format(time.DateOnly)] {
		out.day.tokens += s.tokens
		out.day.usd = round(out.day.usd + s.usd)
		if name == client {
			out.clientDay = s
		}
	}
	return out, nil
}

// update reads the new lines of this month.
func (l *Ledger) update(dir string, now time.Time) error {
	y, m, _ := now.Local().Date()
	start := time.Date(y, m, 1, 0, 0, 0, 0, time.Local)
	if month := dir + start.Format(time.DateOnly); l.month != month {
		l.month, l.read, l.total, l.days = month, map[string]int64{}, spent{}, map[string]map[string]spent{}
	}
	prices := pricesOrNone()
	for day := start.UTC().Truncate(hoursPerDay * time.Hour); !day.After(now); day = day.AddDate(0, 0, 1) {
		file := dayFile(dir, day)
		err := l.readNew(file, func(e Entry) {
			if e.Time.Before(start) || !e.by(l.agent) {
				return
			}
			if e.Cost == nil {
				e.Cost = prices.cost(e.call())
			}
			l.total.add(e)
			key := e.Time.Local().Format(time.DateOnly)
			if l.days[key] == nil {
				l.days[key] = map[string]spent{}
			}
			s := l.days[key][e.Client]
			s.add(e)
			l.days[key][e.Client] = s
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// readNew gives add each whole line of file that was not read before.
func (l *Ledger) readNew(file string, add func(Entry)) error {
	info, err := os.Stat(file)
	if errors.Is(err, fs.ErrNotExist) || err == nil && info.Size() == l.read[file] {
		return nil
	}
	if err != nil {
		return err
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err = f.Seek(l.read[file], io.SeekStart); err != nil {
		return err
	}
	lines := bufio.NewReader(f)
	for {
		line, readErr := lines.ReadBytes('\n')
		if errors.Is(readErr, io.EOF) {
			return nil // another process still writes the rest of this line
		}
		if readErr != nil {
			return readErr
		}
		l.read[file] += int64(len(line))
		var e Entry
		if json.Unmarshal(line, &e) == nil {
			add(e)
		}
	}
}
