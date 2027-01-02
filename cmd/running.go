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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/amount"
	"github.com/kdeps/kdeps/v3/pkg/api"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

const (
	// stopPoll is how often kdeps stop looks if an agent ended, stopNotice when
	// it says that it still waits, and stopKill when --now ends the process.
	stopPoll   = 100 * time.Millisecond
	stopNotice = 2 * time.Second
	stopKill   = 20 * time.Second
	// stoppedExit is the exit code of a run that kdeps stop ends before it is
	// ready, as shells report a SIGTERM.
	stoppedExit = 143
	// shownRuns is how many runs in the background an error names.
	shownRuns = 5
)

// runningAgents are the kdeps runs of this computer, the oldest first. A worker
// of deploy.scale is a part of the run that started it.
func runningAgents(ctx context.Context) []api.Endpoint {
	all := slices.DeleteFunc(api.Running(ctx), func(ep api.Endpoint) bool { return ep.Worker })
	slices.SortStableFunc(all, func(a, b api.Endpoint) int { return a.Started.Compare(b.Started) })
	return all
}

// agentFolder is the folder of the project of ep, or its package.
func agentFolder(ep api.Endpoint) string {
	if ep.Project == "" {
		return ep.Dir
	}
	if runsFromPackage(ep.Project) {
		return ep.Project
	}
	return filepath.Dir(ep.Project)
}

func agentName(ep api.Endpoint) string { return cmp.Or(ep.Name, filepath.Base(agentFolder(ep))) }

func agentPort(ep api.Endpoint) string {
	u, err := url.Parse(ep.URL)
	if err != nil || u.Host == "" {
		return ""
	}
	if u.Port() == "" && u.Scheme == "https" {
		return "443"
	}
	return u.Port()
}

// agentNumber names ep when another agent has its name: the port, or the
// process of an agent with no port.
func agentNumber(ep api.Endpoint) string { return cmp.Or(agentPort(ep), strconv.Itoa(ep.PID)) }

// agentRef is how a person names ep in a command.
func agentRef(ep api.Endpoint) string {
	name := agentName(ep)
	for _, other := range runningAgents(processRoot()) {
		if other.PID != ep.PID && strings.EqualFold(agentName(other), name) {
			return agentNumber(ep)
		}
	}
	return shellPath(name)
}

func stopCommand(ep api.Endpoint) string { return "kdeps stop " + agentRef(ep) }

// agentWhere is " at http://localhost:16395", or "" with no address.
func agentWhere(ep api.Endpoint) string {
	if ep.URL == "" {
		return ""
	}
	return " at " + ep.URL
}

// agentOnPort is the running agent whose server has port, or nil.
func agentOnPort(ctx context.Context, port int) *api.Endpoint {
	for _, ep := range runningAgents(ctx) {
		if agentPort(ep) == strconv.Itoa(port) {
			return &ep
		}
	}
	return nil
}

// portHolder is " by your agent NAME" for a port that an agent has, or "".
func portHolder(ctx context.Context, port int) string {
	if ep := agentOnPort(ctx, port); ep != nil {
		return fmt.Sprintf(" by your agent %s (%s)", agentName(*ep), stopCommand(*ep))
	}
	return ""
}

// isPlace reports whether word is a path, such as shop/ or ./shop, to the
// project at path. A word with no separator is a name.
func isPlace(word, path string) bool {
	return (word == "." || strings.Contains(filepath.ToSlash(word), "/")) && projectAt(word) == projectAt(path)
}

// named reports whether word is the name, the folder, the port or the process
// of an agent.
func named(ep api.Endpoint, word string) bool {
	return isPlace(word, agentFolder(ep)) || strings.EqualFold(agentName(ep), word) ||
		strings.EqualFold(filepath.Base(agentFolder(ep)), word) ||
		word == agentPort(ep) || word == strconv.Itoa(ep.PID)
}

func (r *backgroundRun) named(word string) bool {
	return isPlace(word, r.Project) || strings.EqualFold(r.Name, word) ||
		strings.EqualFold(filepath.Base(r.Project), word)
}

// ref is how a person names r in a command: its name, or its folder when
// another agent has that name.
func (r *backgroundRun) ref(running []api.Endpoint) string {
	other := func(name, project string) bool {
		return strings.EqualFold(name, r.Name) && projectAt(project) != r.Project
	}
	if slices.ContainsFunc(running, func(ep api.Endpoint) bool { return other(agentName(ep), agentFolder(ep)) }) ||
		slices.ContainsFunc(backgroundRuns(), func(b backgroundRun) bool { return other(b.Name, b.Project) }) {
		return shellPath(r.Project)
	}
	return shellPath(r.Name)
}

// holdsThisFolder reports whether the current folder is in the folder of the
// project at path, or next to the package at path.
func holdsThisFolder(path string) bool {
	here := projectAt(".")
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		path = filepath.Dir(path)
	}
	path = projectAt(path)
	rel, err := filepath.Rel(path, here)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// pastRuns are the runs in the background that do not run now, those that nobody
// stopped first. One whose project is gone cannot start again, so it is not here.
func pastRuns(running []api.Endpoint) []backgroundRun {
	past := slices.DeleteFunc(backgroundRuns(), func(r backgroundRun) bool {
		_, err := os.Stat(r.Project)
		return errors.Is(err, os.ErrNotExist) ||
			slices.ContainsFunc(running, func(ep api.Endpoint) bool { return ep.Log == r.log() })
	})
	slices.SortStableFunc(past, func(a, b backgroundRun) int {
		if a.Stopped != b.Stopped {
			if b.Stopped {
				return -1
			}
			return 1
		}
		return b.Started.Compare(a.Started)
	})
	return past
}

// endedRuns are the runs in the background that ended and that nobody stopped.
func endedRuns(running []api.Endpoint) []backgroundRun {
	return slices.DeleteFunc(pastRuns(running), func(r backgroundRun) bool { return r.Stopped })
}

func newRunningCmd() *cobra.Command {
	kdeps_debug.Log("enter: newRunningCmd")
	format := formatText
	cmd := &cobra.Command{
		Use:   "running",
		Short: "Show the agents that run on this computer, with their addresses",
		Long: `Show the agents that run on this computer: the address of each, how long it
runs, and its project folder.

You see each kdeps run of your account, in a terminal, in the background or
started by the system. An agent in a container or on another computer is not in
the list. The list also names an agent in the background that ended by itself.`,
		Example: `  kdeps running
  kdeps stop my-agent
  kdeps running --format json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			running := runningAgents(processParent(cmd.Context()))
			switch format {
			case formatText:
				printRunning(cmd.OutOrStdout(), running, endedRuns(running))
				return nil
			case usageFormatJSON:
				return printRunningJSON(cmd.OutOrStdout(), running, endedRuns(running))
			}
			return fmt.Errorf("--format has no %q: use text or json", format)
		},
	}
	cmd.Flags().StringVar(&format, "format", formatText, "Output format: text | json")
	_ = cmd.RegisterFlagCompletionFunc("format",
		cobra.FixedCompletions([]string{formatText, usageFormatJSON}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func printRunning(w io.Writer, running []api.Endpoint, ended []backgroundRun) {
	if len(running) == 0 {
		fmt.Fprintln(w, notices.Text("running.none"))
	} else {
		const padding = 2
		next := "running.next"
		tw := tabwriter.NewWriter(w, 0, 0, padding, ' ', 0)
		fmt.Fprintln(tw, "NAME\tADDRESS\tSTARTED\tHOW\tFOLDER")
		for _, ep := range running {
			started, _ := amount.Ago(-time.Since(ep.Started), "")
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n",
				agentName(ep), shownAddress(ep), started, howStarted(ep), agentFolder(ep))
			if ep.Log != "" {
				next = "running.next_logs"
			}
		}
		_ = tw.Flush()
		fmt.Fprintln(w, "\n"+notices.Text(next))
	}
	for _, r := range ended {
		ref := r.ref(running)
		fmt.Fprintln(w, "\n"+notices.Text("running.ended", "name", r.Name, "folder", r.Project))
		fmt.Fprintln(w, notices.Text("running.ended_next", "logs", "kdeps logs "+ref, "restart", "kdeps restart "+ref))
	}
}

func shownAddress(ep api.Endpoint) string {
	switch {
	case ep.URL != "":
		return ep.URL
	case ep.Ready:
		return "(waits for events)"
	case ep.Name == "" || ep.Mode == api.ModeApp || ep.Mode == api.ModeTask || ep.Mode == api.ModeChat:
		return "-"
	}
	return "(starts)"
}

func howStarted(ep api.Endpoint) string {
	switch ep.Mode {
	case api.ModeApp:
		return "by an app"
	case api.ModeTask:
		return "one task"
	case api.ModeChat:
		return "chat"
	}
	how := "kdeps run"
	if ep.Log != "" {
		how = "background"
	}
	if ep.Mode == api.ModeDev {
		how += " --dev"
	}
	return how
}

// shownAgent is one agent of kdeps running --format json.
type shownAgent struct {
	Name    string    `json:"name"`
	Status  string    `json:"status"` // running, starting or ended
	URL     string    `json:"url,omitempty"`
	Folder  string    `json:"folder"`
	PID     int       `json:"pid,omitempty"`
	Started time.Time `json:"started"`
	Log     string    `json:"log,omitempty"`
}

func printRunningJSON(w io.Writer, running []api.Endpoint, ended []backgroundRun) error {
	out := make([]shownAgent, 0, len(running)+len(ended))
	for _, ep := range running {
		status := "running"
		if shownAddress(ep) == "(starts)" {
			status = "starting"
		}
		out = append(out, shownAgent{
			Name: agentName(ep), Status: status, URL: ep.URL, Folder: agentFolder(ep), PID: ep.PID,
			Started: ep.Started, Log: ep.Log,
		})
	}
	for _, r := range ended {
		out = append(out, shownAgent{
			Name: r.Name, Status: "ended", Folder: r.Project, Started: r.Started, Log: r.log(),
		})
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func newStopCmd() *cobra.Command {
	kdeps_debug.Log("enter: newStopCmd")
	var all, now bool
	cmd := &cobra.Command{
		Use:   "stop [NAME...]",
		Short: "Stop an agent that runs on this computer",
		Long: `Stop an agent that runs on this computer, in this terminal, another one or the
background.

NAME is a name, a port or a folder of kdeps running. With no NAME, kdeps stop
stops the agent of the project in the current folder.

The agent takes no new requests, and finishes those in progress first: at most
the time of deploy.limits.drain, 60 seconds by default. kdeps stop waits for it.

A service manager can start the agent again: stop such an agent there.`,
		Example: `  kdeps stop               # the agent of this folder
  kdeps stop my-agent
  kdeps stop 16396         # the one on this port
  kdeps stop --all --now   # all of them, with no wait for the requests in progress`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && len(args) > 0 {
				return errors.New("--all stops every agent: leave out the names")
			}
			return stopAgents(processParent(cmd.Context()), cmd.OutOrStdout(), args, all, now)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Stop every agent")
	cmd.Flags().BoolVar(&now, "now", false, "End the requests in progress")
	return cmd
}

func stopAgents(ctx context.Context, out io.Writer, names []string, all, now bool) error {
	running := runningAgents(ctx)
	past := pastRuns(running)
	if all {
		past = endedRuns(running)
	}
	chosen, ended, err := chooseAgents(running, past, names, all)
	if err != nil {
		return err
	}
	for i := range ended {
		if ended[i].Stopped {
			fmt.Fprintln(out, notices.Text("stop.stopped", "name", ended[i].Name,
				"restart", "kdeps restart "+ended[i].ref(running)))
			continue
		}
		ended[i].Stopped = true
		if err = ended[i].save(); err != nil {
			return err
		}
		fmt.Fprintln(out, notices.Text("stop.not_running", "name", ended[i].Name))
	}
	if all && len(chosen)+len(ended) == 0 {
		fmt.Fprintln(out, notices.Text("stop.none"))
	}
	var errs []error
	for _, ep := range chosen { // ask all of them first: they finish at the same time
		errs = append(errs, askStop(ctx, ep, now))
	}
	for i, ep := range chosen {
		if errs[i] == nil {
			errs[i] = awaitStop(ctx, out, ep, now)
		}
	}
	err = errors.Join(errs...)
	if err == nil && !all && len(chosen) == 1 {
		tellRestart(ctx, out, chosen[0])
	}
	return err
}

// tellRestart says how to start ep again, which was stopped, when it ran in the
// background.
func tellRestart(ctx context.Context, out io.Writer, ep api.Endpoint) {
	running := runningAgents(ctx)
	for _, r := range pastRuns(running) {
		if r.log() == ep.Log {
			fmt.Fprintln(out, notices.Text("stop.restart", "restart", "kdeps restart "+r.ref(running)))
		}
	}
}

// chooseAgents finds the agents that names mean: those that run, and those that
// ended by themselves.
func chooseAgents(
	running []api.Endpoint, ended []backgroundRun, names []string, all bool,
) ([]api.Endpoint, []backgroundRun, error) {
	if all {
		return running, ended, nil
	}
	if len(names) == 0 {
		return agentsHere(running, ended)
	}
	var chosen []api.Endpoint
	var gone []backgroundRun
	for _, name := range names {
		var found []api.Endpoint
		for _, ep := range running {
			if named(ep, name) {
				found = append(found, ep)
			}
		}
		if len(found) > 1 {
			return nil, nil, severalError("stop", found)
		}
		if len(found) == 1 {
			if !slices.ContainsFunc(chosen, func(ep api.Endpoint) bool { return ep.PID == found[0].PID }) {
				chosen = append(chosen, found[0])
			}
			continue
		}
		at := slices.IndexFunc(ended, func(r backgroundRun) bool { return r.named(name) })
		if at < 0 {
			return nil, nil, errors.New(notices.Text("stop.unknown",
				"name", name, "hint", suggest.Hint(name, namesOf(running))))
		}
		gone = append(gone, ended[at])
	}
	return chosen, gone, nil
}

// agentsHere finds the agent of the current folder.
func agentsHere(running []api.Endpoint, ended []backgroundRun) ([]api.Endpoint, []backgroundRun, error) {
	here := slices.DeleteFunc(slices.Clone(running), func(ep api.Endpoint) bool {
		return !holdsThisFolder(agentFolder(ep))
	})
	if len(here) > 1 {
		return nil, nil, severalError("stop", here)
	}
	if len(here) == 1 {
		return here, nil, nil
	}
	for _, r := range ended {
		if holdsThisFolder(r.Project) {
			return nil, []backgroundRun{r}, nil
		}
	}
	if len(running) == 0 {
		return nil, nil, errors.New(notices.Text("stop.none"))
	}
	return nil, nil, errors.New(notices.Text("stop.not_here", "names", agentList("stop", running, agentRef)))
}

// severalError says that found have one name or one folder, and gives the command
// for each. verb is stop, restart or logs.
func severalError(verb string, found []api.Endpoint) error {
	return errors.New(notices.Text("stop.several",
		"name", agentName(found[0]), "names", agentList(verb, found, agentNumber)))
}

// agentList is "kdeps stop A, kdeps stop B" for the verb stop.
func agentList(verb string, agents []api.Endpoint, ref func(api.Endpoint) string) string {
	commands := make([]string, len(agents))
	for i, ep := range agents {
		commands[i] = "kdeps " + verb + " " + ref(ep)
		if folder := agentFolder(ep); len(agents) > 1 {
			commands[i] += " (" + folder + ")"
		}
	}
	return strings.Join(commands, ", ")
}

func namesOf(agents []api.Endpoint) []string {
	names := make([]string, len(agents))
	for i, ep := range agents {
		names[i] = agentName(ep)
	}
	return names
}

// askStop asks ep to stop, and records that a person did.
func askStop(ctx context.Context, ep api.Endpoint, now bool) error {
	for _, r := range backgroundRuns() {
		if r.log() == ep.Log {
			r.Stopped = true
			if err := r.save(); err != nil {
				return err
			}
		}
	}
	err := ep.Stop(ctx, now)
	if errors.Is(err, api.ErrNoStop) {
		// A kdeps of 3.49.0 or older. Windows has no such signal.
		proc, findErr := os.FindProcess(ep.PID)
		if findErr != nil || proc.Signal(syscall.SIGTERM) != nil {
			return errors.New(notices.Text("stop.older", "name", agentName(ep)))
		}
		return nil
	}
	if err != nil && !ep.Gone(ctx) && !now { // with now, a process that does not answer is ended
		return fmt.Errorf("stop %s: %w", agentName(ep), err)
	}
	return nil
}

// awaitStop waits until ep ended.
func awaitStop(ctx context.Context, out io.Writer, ep api.Endpoint, now bool) error {
	start, told := time.Now(), false
	for !ep.Gone(ctx) {
		waited := time.Since(start)
		if now && waited > stopKill {
			proc, err := os.FindProcess(ep.PID)
			if err == nil {
				err = proc.Kill()
			}
			if err != nil {
				return fmt.Errorf("stop %s: %w", agentName(ep), err)
			}
			fmt.Fprintln(out, notices.Text("stop.killed", "name", agentName(ep), "where", agentWhere(ep)))
			return nil
		}
		if !now && !told && ep.Ready && waited > stopNotice {
			told = true
			fmt.Fprintln(out, notices.Text("stop.waiting", "name", agentName(ep), "command", stopCommand(ep)+" --now"))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(stopPoll):
		}
	}
	fmt.Fprintln(out, notices.Text("stop.done", "name", agentName(ep), "where", agentWhere(ep)))
	return nil
}

// stopThisRun is what kdeps stop does in the process that it stops: the same as
// a SIGTERM, which Windows does not have. now does not wait for the requests
// in progress.
func stopThisRun(now bool) {
	if !stopSignals.heard() { // it still starts, or it runs one task: nothing waits for a signal
		llm.SignalShutdown()
		os.Exit(stoppedExit)
	}
	if !now {
		stopSignals.stop(personStop)
		return
	}
	stopSignals.stop(personStopNow)
	stopSignals.stopNow()
}

func newRestartCmd() *cobra.Command {
	kdeps_debug.Log("enter: newRestartCmd")
	var all bool
	cmd := &cobra.Command{
		Use:   "restart [NAME...]",
		Short: "Start an agent in the background again, after a change or a stop",
		Long: `Start an agent in the background again, with the same flags: after a change of the
project, after kdeps stop, or when it ended.

NAME is a name, a port or a folder of kdeps running. With no NAME, kdeps restart
starts the agent of the project in the current folder. --all starts each agent in
the background again, but not one that you stopped.

kdeps checks the project first: with a mistake in it, the agent that runs goes on
as it is. Then that agent finishes its requests in progress, and the new one starts.`,
		Example: `  kdeps restart
  kdeps restart my-agent
  kdeps restart --all`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if all && len(args) > 0 {
				return errors.New("--all restarts every agent: leave out the names")
			}
			ctx := processParent(cmd.Context())
			if all {
				return restartAll(ctx, cmd)
			}
			if len(args) == 0 {
				args = []string{""}
			}
			var runs []*backgroundRun
			for _, name := range args { // find all of them before the first one stops
				run, err := chooseBackground(ctx, "restart", name)
				if err != nil {
					return err
				}
				if !slices.ContainsFunc(runs, func(r *backgroundRun) bool { return r.folder == run.folder }) {
					runs = append(runs, run)
				}
			}
			return restartRuns(ctx, cmd, runs)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "Restart every agent in the background")
	return cmd
}

// restartAll restarts the agents in the background: those that run, and those
// that ended by themselves.
func restartAll(ctx context.Context, cmd *cobra.Command) error {
	var runs []*backgroundRun
	for _, r := range backgroundRuns() {
		if runningFrom(ctx, r.log()) != nil {
			runs = append(runs, &r)
		}
	}
	for _, r := range endedRuns(runningAgents(ctx)) {
		runs = append(runs, &r)
	}
	if len(runs) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), notices.Text("restart.none"))
	}
	return restartRuns(ctx, cmd, runs)
}

func restartRuns(ctx context.Context, cmd *cobra.Command, runs []*backgroundRun) error {
	var errs []error
	for _, run := range runs {
		if ctx.Err() != nil {
			break
		}
		errs = append(errs, restartRun(ctx, cmd, run))
	}
	return errors.Join(errs...)
}

func restartRun(ctx context.Context, cmd *cobra.Command, run *backgroundRun) error {
	if ep := runningFrom(ctx, run.log()); ep != nil {
		if err := stopToRestart(ctx, cmd, run, *ep); err != nil {
			return err
		}
	}
	return startBackground(cmd, run)
}

// stopToRestart stops ep, the agent of run, when run can start again.
func stopToRestart(ctx context.Context, cmd *cobra.Command, run *backgroundRun, ep api.Endpoint) error {
	err := checkStart(cmd, run)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return errors.New(notices.Text("restart.kept", "name", agentName(ep), "where", agentWhere(ep),
			"restart", "kdeps restart "+agentRef(ep)))
	}
	if err = askStop(ctx, ep, false); err != nil {
		return err
	}
	return awaitStop(ctx, cmd.OutOrStdout(), ep, false)
}

// chooseBackground finds the run in the background that name means, or the one
// of the current folder when name is "". verb is the command that asks: restart
// or logs.
func chooseBackground(ctx context.Context, verb, name string) (*backgroundRun, error) {
	runs := backgroundRuns()
	match := func(r backgroundRun) bool { return r.named(name) }
	in := func(ep api.Endpoint) bool { return named(ep, name) }
	if name == "" {
		match = func(r backgroundRun) bool { return holdsThisFolder(r.Project) }
		in = func(ep api.Endpoint) bool { return holdsThisFolder(agentFolder(ep)) }
	}
	// What runs now comes first: a port is a name too, and an old run can have
	// the same name.
	running := runningAgents(ctx)
	var live, inTerminal []api.Endpoint
	for _, ep := range running {
		switch {
		case !in(ep):
		case ep.Log == "":
			inTerminal = append(inTerminal, ep)
		default:
			live = append(live, ep)
		}
	}
	switch {
	case len(live) > 1:
		return nil, severalError(verb, live)
	case len(live) == 1:
		if at := slices.IndexFunc(runs, func(r backgroundRun) bool { return r.log() == live[0].Log }); at >= 0 {
			return &runs[at], nil
		}
		return nil, &inTerminalError{ep: live[0]}
	case len(inTerminal) > 0:
		return nil, &inTerminalError{ep: inTerminal[0]}
	}
	var found []backgroundRun
	for _, r := range runs {
		if match(r) {
			found = append(found, r)
		}
	}
	if len(found) > 0 {
		newest := slices.MaxFunc(found, func(a, b backgroundRun) int { return a.Started.Compare(b.Started) })
		return &newest, nil
	}
	if len(runs) == 0 {
		return nil, errors.New(notices.Text("logs.none"))
	}
	slices.SortStableFunc(runs, func(a, b backgroundRun) int { return b.Started.Compare(a.Started) })
	names, commands := make([]string, len(runs)), make([]string, len(runs))
	for i, r := range runs {
		names[i], commands[i] = r.Name, "kdeps "+verb+" "+r.ref(running)
	}
	newest := strings.Join(commands[:min(len(commands), shownRuns)], ", ")
	if name == "" {
		return nil, errors.New(notices.Text("logs.choose", "names", newest))
	}
	return nil, errors.New(notices.Text("logs.unknown",
		"name", name, "hint", suggest.Hint(name, names), "names", newest))
}

// inTerminalError is an agent that runs, but not in the background.
type inTerminalError struct{ ep api.Endpoint }

func (e *inTerminalError) Error() string {
	return notices.Text("restart.terminal", "name", agentName(e.ep), "stop", stopCommand(e.ep))
}

// runningNames are the agents that kdeps stop can stop, for Tab.
func runningNames(cmd *cobra.Command, _ string) []string {
	ctx, cancel := context.WithTimeout(processParent(cmd.Context()), completionTimeout)
	defer cancel()
	var out []string
	for _, ep := range runningAgents(ctx) {
		out = append(out, agentName(ep)+"\t"+cmp.Or(ep.URL, agentFolder(ep)))
	}
	return out
}

// backgroundNames are the agents that have a log, for Tab.
func backgroundNames(*cobra.Command, string) []string {
	var out []string
	for _, r := range backgroundRuns() {
		out = append(out, r.Name+"\t"+r.Project)
	}
	return out
}
