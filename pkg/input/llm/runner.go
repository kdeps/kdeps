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

// Package llm provides the interactive LLM input runner for KDeps workflows.
//
// Two execution types are supported:
//
//	stdin     — interactive REPL loop: reads messages line-by-line from stdin,
//	            executes the workflow for each turn, and prints the LLM response
//	            to stdout. A consistent session ID is used across turns so the LLM
//	            retains multi-turn conversation context.
//
//	            Slash commands give direct access to resources, tools, and components:
//	              /run <actionId> [key=value ...]  — execute a resource directly
//	              /list                            — list available resources/components
//	              /help                            — show available commands
//	              /new                             — start a new conversation
//	              /quit  /exit                     — exit the REPL
//
//	apiServer — delegates to the HTTP API server so that REST clients can drive
//	            the LLM workflow (handled in cmd/run.go via StartHTTPServer).
package llm

import (
	"context"
	"os"
	"os/signal"
	"strings"

	"github.com/chzyer/readline"
	"golang.org/x/term"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
)

const (
	defaultPrompt    = "> "
	defaultSessionID = "llm-repl-session"
	replHistoryLimit = 500
	interruptBuffer  = 2
)

//nolint:gochecknoglobals // test-replaceable
var isStdinTerminal = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

//nolint:gochecknoglobals // test-replaceable
var readlineNewEx = readline.NewEx

// askApproval asks y/N on the prompt's own line reader: the REPL is not
// reading while the workflow runs. Anything but y or yes is a no; Ctrl+C or Ctrl+D is an
// error.
func askApproval(rl readlineReader, prompt, name, message string) (bool, error) {
	defer rl.SetPrompt(prompt)
	q := name
	if message != "" {
		q = message
	}
	rl.SetPrompt("Approve " + q + " [y/N] ")
	line, err := rl.Readline()
	if err != nil {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes", nil
}

//nolint:gochecknoglobals // test-replaceable
var readlineStepFunc = (*chat).readlineStep

// AtTerminal reports whether Run reads from a terminal. Ctrl+C then stops the
// running turn, not kdeps.
func AtTerminal() bool { return isStdinTerminal() }

// Options are what Run needs besides the workflow.
type Options struct {
	// Dir is the project folder: the prompt keeps its history and its
	// conversation for it. "" keeps nothing.
	Dir string
	// Reload returns the workflow after a change of its files, nil when
	// nothing changed (kdeps run --dev). Nil: the workflow never changes.
	Reload func() *domain.Workflow
}

// Run opens the prompt at the terminal. Each line typed by the user is
// forwarded to the workflow as input("message"); the target resource output is
// printed back to the user.
//
// readline gives arrow keys, history (up/down), and Ctrl+R reverse search.
// When stdin is not a terminal, Run answers its lines: see RunPipe.
//
// The loop runs until EOF (Ctrl+D), Ctrl+C on an empty line, /quit or /exit, or
// the end of ctx. Ctrl+C while a turn runs stops that turn.
// newReadlineConfig is the prompt's readline setup: its history and completion.
func newReadlineConfig(workflow *domain.Workflow, settings replSettings, state promptState) *readline.Config {
	return &readline.Config{
		Prompt:          settings.prompt,
		HistoryFile:     state.historyFile(),
		HistoryLimit:    replHistoryLimit,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
		AutoComplete:    commandCompleter(workflow),
	}
}

func Run(ctx context.Context, workflow *domain.Workflow, engine *executor.Engine, opts Options) error {
	kdeps_debug.Log("enter: llm.Run")

	if !isStdinTerminal() {
		return RunPipe(ctx, workflow, engine, os.Stdin, os.Stdout, os.Stderr)
	}

	settings := resolveREPLSettings(workflow)
	state := newPromptState(opts.Dir)
	cfg := newReadlineConfig(workflow, settings, state)
	defer usePasteMode(cfg)()
	if cfg.Stdin == nil {
		cfg.Stdin = readline.NewCancelableStdin(os.Stdin)
	}
	stdin := newStartedReader(cfg.Stdin)
	cfg.Stdin = stdin
	rl, err := readlineNewEx(cfg)
	if err != nil {
		_ = stdin.Close()
		// Fall back to a plain prompt if readline init fails.
		return RunWithIO(ctx, workflow, engine, nil, os.Stdin, os.Stdout)
	}
	closeRL := func() {
		// readline reads its stdin only after a kick; see startedReader.
		rl.Terminal.KickRead()
		stdin.waitStarted(readlineStartWait)
		// readline wraps stdin and closes only its wrapper; close ours so
		// the pending read returns.
		_ = stdin.Close()
		_ = rl.Close()
	}
	defer closeRL()
	defer context.AfterFunc(ctx, closeRL)()

	c := &chat{
		w: os.Stdout, workflow: workflow, engine: engine, settings: settings, state: state,
		sessionID: state.session(settings.sessionID), reload: opts.Reload,
		root:       func() context.Context { return ctx },
		interrupts: make(chan os.Signal, interruptBuffer),
		ask: func(name, message string) (bool, error) {
			rl.HistoryDisable() // a y is not a line to repeat
			defer rl.HistoryEnable()
			return askApproval(rl, settings.prompt, name, message)
		},
	}
	// Outside a turn the terminal gives Ctrl+C to readline, not as a signal.
	signal.Notify(c.interrupts, os.Interrupt)
	defer signal.Stop(c.interrupts)

	for ctx.Err() == nil {
		done, stepErr := readlineStepFunc(c, rl)
		if ctx.Err() != nil {
			return nil
		}
		if stepErr != nil {
			return stepErr
		}
		if done {
			return nil
		}
	}
	return nil
}
