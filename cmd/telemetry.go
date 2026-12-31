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

package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/phonehome"
)

const (
	telemetryOn  = "on"
	telemetryOff = "off"
)

func newTelemetryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "telemetry [on|off]",
		Short: "Show or change whether kdeps sends anonymous usage reports to kdeps.io",
		Long: `Show or change whether kdeps sends anonymous usage reports to kdeps.io.

The reports are off until you turn them on. With no argument, the command
shows the state, the reason for it and an example of a report. A report holds
the kdeps version, the operating system, the name of the command, how long it
took, how it ended and the types of the steps of the workflow. It holds no
workflow name, no prompt, no answer, no path and no host name.

` + phonehome.Env + `=off or ` + phonehome.DoNotTrackEnv + `=1 turns the reports off for a process. kdeps sends
none from a CI server. These reports are not the OpenTelemetry traces: those
go to the endpoint that you set in OTEL_EXPORTER_OTLP_ENDPOINT.`,
		Example: `  kdeps telemetry
  kdeps telemetry on
  kdeps telemetry off`,
		Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
		ValidArgs: []string{telemetryOn, telemetryOff},
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if len(args) == 1 {
				if err := phonehome.Save(args[0] == telemetryOn); err != nil {
					return err
				}
			}
			return printTelemetryState(out)
		},
	}
}

func printTelemetryState(out io.Writer) error {
	st := phonehome.Current()
	state := telemetryOff
	if st.On {
		state = telemetryOn
	}
	fmt.Fprintf(out, "Usage reports: %s (%s)\n", state, st.Why)
	if st.On {
		fmt.Fprintf(out, "Sent to:       %s\n", st.URL)
		fmt.Fprintf(out, "Install:       %s\n", st.Install)
	}
	if file := phonehome.File(); file != "" {
		fmt.Fprintf(out, "Answer kept in %s\n", file)
	}
	fmt.Fprintln(out, "\nA report of one command, in full:")
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	if err := enc.Encode(phonehome.Example()); err != nil {
		return err
	}
	fmt.Fprintln(out, "\n"+notices.Text("telemetry.change"))
	return nil
}

// telemetryAskCommands are the commands that put the question, once: the
// ones a person starts with.
//
//nolint:gochecknoglobals // a fixed list
var telemetryAskCommands = map[string]bool{"new": true, "run": true}

//nolint:gochecknoglobals // replaced in tests
var telemetryIsTerminal = func() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd()))
}

// askTelemetry puts the question to a person at a terminal who has not
// answered it, before command runs. An empty answer is no.
func askTelemetry(command string, in io.Reader, out io.Writer) {
	if !telemetryAskCommands[command] || !phonehome.CanAsk() || !telemetryIsTerminal() {
		return
	}
	fmt.Fprint(out, notices.Text("telemetry.ask")+" ")
	line, _ := bufio.NewReader(in).ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	yes := answer == "y" || answer == "yes"
	if err := phonehome.Save(yes); err != nil {
		return // the question comes again at the next command
	}
	if yes {
		fmt.Fprintln(out, notices.Text("telemetry.thanks"))
	} else {
		fmt.Fprintln(out, notices.Text("telemetry.declined"))
	}
	fmt.Fprintln(out)
}

//nolint:gochecknoglobals // replaced in tests
var telemetryExecutable = os.Executable

// telemetryCommand is the name of c in the command tree, without "kdeps":
// "run", "registry install". It is "" for a command that sends no report:
// a hidden one, shell completion and kdeps telemetry itself.
func telemetryCommand(c *cobra.Command) string {
	if c == nil {
		return ""
	}
	for p := c; p != nil; p = p.Parent() {
		if p.Hidden || p.Name() == "completion" || p.Name() == "telemetry" || strings.HasPrefix(p.Name(), "__") {
			return ""
		}
	}
	if !c.HasParent() {
		return "run" // kdeps [path] runs a workflow
	}
	return strings.TrimPrefix(c.CommandPath(), c.Root().Name()+" ")
}

// startTelemetry asks the question when it is time to, and starts the report
// of this process. The returned func sends it.
func startTelemetry(root *cobra.Command, args []string) func(context.Context, *cobra.Command, error) {
	if exe, err := telemetryExecutable(); err == nil && HasEmbeddedPackage(exe) {
		// A program made by kdeps build --to binary: its users are not ours.
		return func(context.Context, *cobra.Command, error) {}
	}
	if target, _, err := root.Find(args); err == nil {
		askTelemetry(telemetryCommand(target), os.Stdin, os.Stderr)
	}
	phonehome.Begin()
	return func(ctx context.Context, ran *cobra.Command, err error) {
		phonehome.Send(ctx, telemetryCommand(ran), err)
	}
}
