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

package llm

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

//nolint:gochecknoglobals // test-replaceable
var progressOut io.Writer = os.Stderr

const (
	progressBarWidth = 30
	progressPct100   = 100.0
)

// progressReader wraps an io.Reader and prints download progress to progressOut.
// On a terminal it redraws one line at most every 250 ms. Without a terminal
// (a log, a pipe, a coding agent) it prints a new line at most every
// progressLogEvery, so a slow first start shows that it is still working
// without flooding the log. Each line has the percent and an ETA when the
// size is known. When the server sends no size, an expected size from the
// caller stands in for it: the line then says "about" and stays below 100%
// until the download ends. It emits a final newline on EOF.
type progressReader struct {
	r     io.Reader
	total int64
	// estimated is set when total is the caller's expected size, not the
	// server's Content-Length.
	estimated bool
	read      int64
	// resumed is the part of read that an earlier connection brought.
	resumed int64
	name    string
	start   time.Time
	last    time.Time
	out     io.Writer
	ttySet  bool
	tty     bool
	printed bool
}

// progressLogEvery is how often a download prints a line without a terminal.
const progressLogEvery = 5 * time.Second

// progressTTYEvery is how often a download redraws its line on a terminal.
const progressTTYEvery = 250 * time.Millisecond

//nolint:gochecknoglobals // test-replaceable
var progressNow = time.Now

func newProgressReader(r io.Reader, total int64, name string) *progressReader {
	return &progressReader{r: r, total: total, name: name, out: progressOut, start: progressNow()}
}

// from makes the line start at the bytes that are there already.
func (p *progressReader) from(done int64) *progressReader {
	p.read, p.resumed = done, done
	return p
}

// newExpectedProgressReader is newProgressReader for a server that may send
// no size: when total is unknown (zero or less), expected stands in for it.
func newExpectedProgressReader(r io.Reader, total, expected int64, name string) *progressReader {
	p := newProgressReader(r, total, name)
	if total <= 0 && expected > 0 {
		p.total = expected
		p.estimated = true
	}
	return p
}

// progressEstimateCap is the highest percent an expected size shows before
// the download ends, so a low guess never shows 100% early.
const progressEstimateCap = 99.0

func (p *progressReader) isTTY() bool {
	if !p.ttySet {
		f, ok := p.out.(*os.File)
		p.tty = ok && term.IsTerminal(int(f.Fd()))
		p.ttySet = true
	}
	return p.tty
}

func (p *progressReader) Read(buf []byte) (int, error) {
	n, err := p.r.Read(buf)
	p.read += int64(n)
	now := progressNow()
	every := progressLogEvery
	if p.isTTY() {
		every = progressTTYEvery
	}
	if !p.printed || now.Sub(p.last) >= every || err != nil {
		p.printLine(now, err == io.EOF)
		p.last = now
		p.printed = true
	}
	if err != nil && p.isTTY() {
		fmt.Fprintln(p.out)
	}
	return n, err
}

func (p *progressReader) printLine(now time.Time, done bool) {
	line := "  Downloading " + p.name + "  " + fmtBytes(p.read)
	if secs := now.Sub(p.start).Seconds(); secs >= 1 && !done {
		// The server sent no size: show the rate instead of the percent.
		line += fmt.Sprintf(" (%s/s)", fmtBytes(int64(float64(p.read)/secs)))
	}
	if p.total > 0 {
		line = p.sizedLine(now, done)
	}
	if p.isTTY() {
		fmt.Fprint(p.out, "\r\033[K"+line)
		return
	}
	fmt.Fprintln(p.out, line)
}

// sizedLine is the progress line with a bar, the percent and the time left.
func (p *progressReader) sizedLine(now time.Time, done bool) string {
	total, of := p.total, fmtBytes(p.total)
	if p.estimated {
		if done {
			total, of = p.read, fmtBytes(p.read)
		} else {
			of = "about " + of
		}
	}
	pct := float64(p.read) / float64(total) * progressPct100
	if p.estimated && !done {
		pct = min(pct, progressEstimateCap)
	}
	line := fmt.Sprintf("  Downloading %s  [%s] %s / %s (%.0f%%)",
		p.name, makeProgressBar(pct, progressBarWidth), fmtBytes(p.read), of, pct)
	if !done {
		if eta, ok := progressETA(p.read-p.resumed, total-p.resumed, now.Sub(p.start)); ok {
			line += ", about " + eta + " left"
		}
	}
	return line
}

// progressETA estimates the time left from the average rate so far. ok is
// false until some bytes arrived and some time passed.
func progressETA(read, total int64, elapsed time.Duration) (string, bool) {
	if read <= 0 || elapsed <= 0 || read >= total {
		return "", false
	}
	left := time.Duration(float64(elapsed) * float64(total-read) / float64(read))
	return fmtETA(left), true
}

// fmtETA formats d as "45s", "3m10s" or "1h05m".
func fmtETA(d time.Duration) string {
	d = d.Round(time.Second)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm%02ds", int(d/time.Minute), int(d%time.Minute/time.Second))
	default:
		return fmt.Sprintf("%dh%02dm", int(d/time.Hour), int(d%time.Hour/time.Minute))
	}
}

func makeProgressBar(pct float64, width int) string {
	filled := min(int(pct/progressPct100*float64(width)), width)
	return strings.Repeat("#", filled) + strings.Repeat("-", width-filled)
}

func fmtBytes(n int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case n >= gb:
		return fmt.Sprintf("%.2f GB", float64(n)/float64(gb))
	case n >= mb:
		return fmt.Sprintf("%.2f MB", float64(n)/float64(mb))
	case n >= kb:
		return fmt.Sprintf("%.2f KB", float64(n)/float64(kb))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
