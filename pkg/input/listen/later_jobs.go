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

package listen

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	jobs "github.com/kdeps/kdeps/v3/pkg/later"
)

const (
	kindLater = "later"

	eventTime = "time"
	eventText = "text"
	eventJob  = "job"
	eventFrom = "from"
	jobClaim  = "claim" // names the run for laterExec; a workflow does not see it

	laterLook = time.Second
	laterBeat = 20 * time.Second
	// laterQueue is the longest time that a run waits in the queue. After it, the
	// process with the queue may be gone, and the job starts again.
	laterQueue = time.Hour
	// laterLate is when a job counts as late: kdeps was stopped at its time.
	laterLate = time.Minute
)

// laterSource starts the jobs that later_add made, each at its time.
type laterSource struct {
	id     string
	store  *jobs.Store
	tries  int
	ttl    time.Duration
	logger *slog.Logger
	out    io.Writer
	// queued are the claims of the runs that may wait in a queue, with the time
	// of each one.
	queued map[string]time.Time
	held   time.Time // when hold last ran
}

func newLaterSource(
	spec domain.ListenSpec, id, workflow string, logger *slog.Logger, out io.Writer,
) (*laterSource, error) {
	ttl, err := positive("ttl", spec.TTL)
	if err != nil {
		return nil, fmt.Errorf("listen %s: %w", id, err)
	}
	return &laterSource{id: id, store: jobs.Open(workflow), tries: spec.Later.Tries, ttl: ttl, logger: logger, out: out,
		queued: map[string]time.Time{}}, nil
}

// run looks for a job that is due each second. It reads the file of the jobs
// only when that changed or a job is due.
func (s *laterSource) run(ctx context.Context, emit emitFunc) error {
	tick := time.NewTicker(laterLook)
	defer tick.Stop()
	seen, next, trouble := "?", time.Time{}, ""
	for {
		s.hold(ctx)
		if now := s.store.Changed(); now != seen || !next.IsZero() && !time.Now().Before(next) {
			var err error
			next, err = s.start(ctx, emit)
			seen = now
			switch {
			case err != nil && err.Error() != trouble:
				trouble = err.Error()
				s.logger.WarnContext(ctx, "listen: cannot read the jobs for later, kdeps tries again",
					"listener", s.id, "err", err)
			case err == nil:
				trouble = ""
			}
			if err != nil {
				seen = "?"
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

// start runs each job that is due, and returns when the next one is.
func (s *laterSource) start(ctx context.Context, emit emitFunc) (time.Time, error) {
	for ctx.Err() == nil {
		job, next, err := s.store.Take(s.id, s.tries)
		if err != nil || job == nil {
			return next, err
		}
		if late := time.Since(job.At); s.ttl > 0 && late > s.ttl {
			_, _ = fmt.Fprintf(s.out, "[listen %s] job %s is %s late, which is more than the ttl %s; it does not run\n",
				s.id, job.ID, late.Round(time.Second), s.ttl)
			if _, err = s.store.Done(job.Claim, nil, s.tries); err != nil {
				return next, err
			}
			continue
		}
		if err = emit(ctx, jobEvent(*job)); err != nil {
			return next, s.store.Release(job.Claim)
		}
		s.queued[job.Claim] = time.Now()
	}
	return time.Time{}, nil
}

// hold tells the store that the runs in the queue are still there, so that no
// other process takes them.
func (s *laterSource) hold(ctx context.Context) {
	if len(s.queued) == 0 || time.Since(s.held) < laterBeat {
		return
	}
	s.held = time.Now()
	maps.DeleteFunc(s.queued, func(_ string, since time.Time) bool { return time.Since(since) > laterQueue })
	held, err := s.store.Hold(slices.Collect(maps.Keys(s.queued)))
	if err != nil {
		s.logger.WarnContext(ctx, "listen: cannot save the jobs for later", "listener", s.id, "err", err)
		return
	}
	maps.DeleteFunc(s.queued, func(claim string, _ time.Time) bool { return !slices.Contains(held, claim) })
}

// jobEvent is the input of the run of a job.
func jobEvent(job jobs.Job) Event {
	ev := Event{}
	maps.Copy(ev, job.Event)
	if job.Text != "" {
		ev[eventText] = job.Text
	}
	ev[eventTime] = job.At.Format(time.RFC3339)
	ev[eventJob] = map[string]any{
		"id": job.ID, "made": job.Made.Format(time.RFC3339), "repeat": job.Repeat,
		"try": max(job.Tries, 1), "late": time.Since(job.At) > laterLate, jobClaim: job.Claim,
	}
	if job.From != nil {
		ev[eventFrom] = job.From
	}
	return ev
}

// laterExec records how the run of a job ends.
func laterExec(exec ExecFunc, store *jobs.Store, tries int, opts Options) ExecFunc {
	return func(ctx context.Context, id string, ev Event) (any, error) {
		about, _ := ev[eventJob].(map[string]any)
		claim, _ := about[jobClaim].(string)
		if claim == "" { // a job from the command line or a test
			return exec(ctx, id, ev)
		}
		if ok, err := store.Beat(claim); err != nil || !ok {
			_, _ = fmt.Fprintf(
				opts.Out,
				"[listen %s] job %v was removed or changed before its run started\n",
				id,
				about["id"],
			)
			return nil, err
		}
		stop := keepBeat(store, claim)
		about = maps.Clone(about)
		delete(about, jobClaim)
		ev = maps.Clone(ev)
		ev[eventJob] = about
		result, runErr := exec(ctx, id, ev)
		stop()
		job, err := store.Done(claim, runErr, tries)
		if err != nil {
			opts.Logger.WarnContext(ctx, "listen: the end of a job is not saved", "listener", id, "err", err)
		}
		tellTry(opts.Out, id, job, runErr, tries)
		return result, runErr
	}
}

// keepBeat says that the run is in progress, until the returned func is called.
func keepBeat(store *jobs.Store, claim string) func() {
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(laterBeat)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				_, _ = store.Beat(claim)
			}
		}
	}()
	return func() { close(done) }
}

// tellTry says what happens after a run that failed.
func tellTry(out io.Writer, id string, job *jobs.Job, runErr error, tries int) {
	switch {
	case runErr == nil || job == nil:
	case job.State == jobs.Failed:
		_, _ = fmt.Fprintf(out, "[listen %s] job %s failed %d times and does not run again by itself. "+
			"Run it: kdeps later run %s\n", id, job.ID, job.Tries, job.ID)
	case job.Tries == 0:
		_, _ = fmt.Fprintf(out, "[listen %s] job %s failed and comes again at %s\n",
			id, job.ID, job.At.Format(time.RFC3339))
	default:
		_, _ = fmt.Fprintf(out, "[listen %s] job %s failed (%d of %d): kdeps tries it again at %s\n",
			id, job.ID, job.Tries, cmp.Or(tries, jobs.DefaultTries), job.Retry.Format(time.TimeOnly))
	}
}

// laterNow is the input of the next job of listener id, which stays in the list.
func laterNow(workflow, id string) (TickResult, error) {
	all, err := jobs.Open(workflow).Jobs()
	if err != nil {
		return TickResult{}, err
	}
	var out TickResult
	for _, job := range all {
		if job.Listener != id {
			continue
		}
		if out.Found++; out.Found > 1 {
			continue
		}
		// The same types as in a real run, which reads the job from its file.
		data, encErr := json.Marshal(jobEvent(job))
		if encErr != nil {
			return out, encErr
		}
		if err = json.Unmarshal(data, &out.Event); err != nil {
			return out, err
		}
		if about, ok := out.Event[eventJob].(map[string]any); ok {
			delete(about, jobClaim)
		}
	}
	return out, nil
}
