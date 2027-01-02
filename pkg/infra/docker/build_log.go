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

package docker

import (
	"context"
	"fmt"
	"io"
	"strings"

	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
)

const (
	// buildLogTail is how many lines of a failed build a person sees.
	buildLogTail = 30
	// buildStepWidth cuts the command of a step, which can be very long.
	buildStepWidth = 100
)

// buildLog shows the output of a Docker build: one line for each step, and
// after a failure the last lines. --verbose shows each line as it comes.
type buildLog struct {
	out  io.Writer
	all  bool
	tail []string
}

func newBuildLog(ctx context.Context, out io.Writer) *buildLog {
	return &buildLog{out: out, all: kdepslog.Detailed(ctx)}
}

func (l *buildLog) add(text string) {
	if l.all {
		_, _ = fmt.Fprint(l.out, text)
		return
	}
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}
		l.tail = append(l.tail, line)
		if len(l.tail) > buildLogTail {
			l.tail = l.tail[1:]
		}
		if strings.HasPrefix(line, "Step ") {
			_, _ = fmt.Fprintln(l.out, "  "+shortStep(line))
		}
	}
}

// printTail writes the last lines of a build that failed.
func (l *buildLog) printTail(w io.Writer) {
	if len(l.tail) > 0 {
		_, _ = fmt.Fprintln(w, "\n"+strings.Join(l.tail, "\n"))
	}
}

func shortStep(line string) string {
	runes := []rune(line)
	if len(runes) <= buildStepWidth {
		return line
	}
	return string(runes[:buildStepWidth]) + "..."
}
