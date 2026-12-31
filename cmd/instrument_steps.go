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

package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/instrument"
)

// stepValueWidth is the most characters of one value in the steps view. The
// full value is in events.ndjson.
const stepValueWidth = 300

// stepsLineBytes is the longest line of events.ndjson that the steps view
// reads: an event holds a few fields of at most 64 KiB each.
const stepsLineBytes = 4 << 20

// stepEvent is the fields of an event that the steps view reads.
type stepEvent struct {
	Kind       string          `json:"kind"`
	TS         string          `json:"ts"`
	Event      string          `json:"event"`
	ActionID   string          `json:"actionId"`
	Component  string          `json:"component"`
	Inputs     json.RawMessage `json:"inputs"`
	Output     json.RawMessage `json:"output"`
	Messages   json.RawMessage `json:"messages"`
	Prompt     string          `json:"prompt"`
	Model      string          `json:"model"`
	Content    json.RawMessage `json:"content"`
	Name       string          `json:"name"`
	Arguments  json.RawMessage `json:"arguments"`
	Result     json.RawMessage `json:"result"`
	Error      json.RawMessage `json:"error"`
	Detail     json.RawMessage `json:"detail"`
	DurationMs *int64          `json:"durationMs"`
}

// stepsView prints the events of a session as a list for a person: each
// request, each step in it, and what the step received and returned.
type stepsView struct {
	w        io.Writer
	requests int
	inRun    int // the lines of the request that is open
	cut      bool
}

// printSessionSteps prints the steps view of the session in dir.
func printSessionSteps(w io.Writer, name, dir string) error {
	f, err := os.Open(filepath.Join(dir, instrument.EventsFile))
	if err != nil {
		return err
	}
	defer f.Close()
	view := &stepsView{w: w}
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), stepsLineBytes)
	for scanner.Scan() {
		var ev stepEvent
		if json.Unmarshal(scanner.Bytes(), &ev) == nil {
			view.event(ev)
		}
	}
	if err = scanner.Err(); err != nil {
		return err
	}
	view.endRequest()
	if view.requests == 0 {
		fmt.Fprintf(w, "The session %s has no step yet: send a request to the agent, then run this again.\n", name)
		return nil
	}
	if view.cut {
		fmt.Fprintf(w, "\nLong values are cut. Every value in full: kdeps instrument show %s\n", name)
	}
	return nil
}

// event prints the lines of one event; most kinds print nothing.
func (v *stepsView) event(ev stepEvent) {
	switch ev.Kind {
	case "workflow":
		v.workflowEvent(ev)
	case "step_input":
		v.line("received", ev.Inputs)
	case "step_output":
		v.line("returned", ev.Output)
	case "model_request":
		if asked := lastUserMessage(ev.Messages, ev.Prompt); asked != "" {
			v.text("asked", fmt.Sprintf("%s (model %s)", v.short(asked), ev.Model))
		}
	case "model_response":
		if len(ev.Error) > 0 {
			v.line("failed", ev.Error)
			return
		}
		v.line("answered", ev.Content)
	case "tool_call":
		v.text("tool", fmt.Sprintf("%s %s -> %s", ev.Name, v.short(rawText(ev.Arguments)), v.short(rawText(ev.Result))))
	}
}

// workflowEvent prints the start of a request, the name of a step when it
// starts, and its time or its error when it ends.
func (v *stepsView) workflowEvent(ev stepEvent) {
	switch ev.Event {
	case "workflow.started":
		v.endRequest()
		v.requests++
		if v.requests > 1 {
			fmt.Fprintln(v.w)
		}
		at := ""
		if ts, err := time.Parse(time.RFC3339Nano, ev.TS); err == nil {
			at = ", " + ts.Local().Format("15:04:05")
		}
		fmt.Fprintf(v.w, "Request %d%s\n", v.requests, at)
	case "resource.started":
		fmt.Fprintf(v.w, "  %s\n", ev.ActionID)
		v.inRun++
	case "resource.completed":
		if ev.DurationMs != nil {
			v.text("took", fmt.Sprintf("%d ms", *ev.DurationMs))
		}
	case "resource.failed":
		v.line("failed", ev.Detail)
	}
}

// line prints a JSON value under a label, cut to stepValueWidth.
func (v *stepsView) line(label string, raw json.RawMessage) {
	if len(raw) == 0 {
		return
	}
	v.text(label, v.short(rawText(raw)))
}

// text prints one "label  value" line of a step.
func (v *stepsView) text(label, value string) {
	fmt.Fprintf(v.w, "    %-9s %s\n", label, value)
	v.inRun++
}

// endRequest closes the request that is open: one that printed no step says
// so, as a request that a validation refused runs none.
func (v *stepsView) endRequest() {
	if v.requests > 0 && v.inRun == 0 {
		fmt.Fprintln(v.w, "  No step ran: the request was refused before the first step, or it did not end yet.")
	}
	v.inRun = 0
}

// short is s on one line, cut to stepValueWidth characters.
func (v *stepsView) short(s string) string {
	s = strings.Join(strings.Fields(htmlMarks(s)), " ")
	runes := []rune(s)
	if len(runes) <= stepValueWidth {
		return s
	}
	v.cut = true
	return string(runes[:stepValueWidth]) + "..."
}

// htmlMarks puts back the characters that JSON in events.ndjson writes as
// \u003c, \u003e and \u0026.
func htmlMarks(s string) string {
	return strings.NewReplacer(`\u003c`, "<", `\u003e`, ">", `\u0026`, "&").Replace(s)
}

// rawText is a JSON value as text: a string without its quotes, any other
// value as its JSON.
func rawText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return string(raw)
}

// lastUserMessage is the text of the last user message of a model request,
// or its prompt.
func lastUserMessage(messages json.RawMessage, prompt string) string {
	var list []struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	}
	if json.Unmarshal(messages, &list) == nil {
		for i := len(list) - 1; i >= 0; i-- {
			if list[i].Role == "user" {
				return rawText(list[i].Content)
			}
		}
	}
	return prompt
}
