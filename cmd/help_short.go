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

package cmd

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// shortHelp is what kdeps, kdeps help and kdeps --help print: the few commands
// that take a new user from nothing to an agent that runs. A person keeps about
// five things in mind, so a new command goes into commandSections, not here.
const shortHelp = `kdeps makes AI agents from YAML files and runs them on your computer.

Start here:
  kdeps new my-agent   Make a project (then: cd my-agent)
  kdeps run --dev      Run it, and load it again each time you save a file
  kdeps add            Add a step: a model, an API call, a script
  kdeps test           Run its tests
  kdeps build          Make a Docker image, one file or a program of it

More:
  kdeps commands       Every command, by task
  kdeps help COMMAND   How to use one command
  kdeps doctor         Find out why something does not work
  https://kdeps.com
`

// commandSection is one task of kdeps commands and the commands for it.
type commandSection struct {
	title string
	names []string
}

// commandSections are the sections of kdeps commands, in the order a project
// needs them. A test fails on a command that is in no section or in two.
func commandSections() []commandSection {
	return []commandSection{
		{"Build a project", []string{"new", runName, "add", "model", "test", "validate", "env"}},
		{"Look something up", []string{"commands", "explain", "functions", "eval", "schema"}},
		{"Ship it", []string{"build", "export"}},
		{"Look after a running agent", []string{"approve", "reject", "usage", "instrument", "worker"}},
		{"Use packages of other people", []string{
			"search", "info", "install", "list", "upgrade", "uninstall", "store", "trust",
		}},
		{"Publish a package", []string{"verify", "publish", "edit"}},
		{"Look after this computer", []string{
			"doctor", "config", "secret", "token", "profile", "mirror", "clean", "forget", "backup", "restore",
		}},
		{"Model servers and notes", []string{serverGroup, "knowledge"}},
	}
}

// boolValueHint is what pflag prints after the name of each true/false flag,
// with the spaces that follow it.
var boolValueHint = regexp.MustCompile(`\[=true\|false\]( |$)`)

// plainBoolFlags removes boolValueHint from the flags of a help screen and
// keeps the descriptions in their column.
func plainBoolFlags(usages string) string {
	return boolValueHint.ReplaceAllString(usages, strings.Repeat(" ", len("[=true|false]"))+"$1")
}

// flagGroupKey is the annotation that names the heading of a flag in the help.
const flagGroupKey = "kdeps_flag_group"

// groupFlags puts the flags names of cmd below the heading title in its help.
func groupFlags(cmd *cobra.Command, title string, names ...string) {
	for _, name := range names {
		if err := cmd.Flags().SetAnnotation(name, flagGroupKey, []string{title}); err != nil {
			panic(err) // a flag that cmd does not have: a mistake in kdeps
		}
	}
}

// groupedFlags is the flag part of a help screen: the flags with no heading of
// their own under "Flags:", then each heading with its flags, from A to Z.
func groupedFlags(flags *pflag.FlagSet) string {
	const plain = "Flags"
	sets := map[string]*pflag.FlagSet{plain: pflag.NewFlagSet(plain, pflag.ContinueOnError)}
	var titles []string
	flags.VisitAll(func(f *pflag.Flag) {
		title := plain
		if group := f.Annotations[flagGroupKey]; len(group) == 1 {
			title = group[0]
		}
		if sets[title] == nil {
			sets[title] = pflag.NewFlagSet(title, pflag.ContinueOnError)
			titles = append(titles, title)
		}
		sets[title].AddFlag(f)
	})
	slices.Sort(titles)
	var parts []string
	for _, title := range append([]string{plain}, titles...) {
		if sets[title].HasAvailableFlags() {
			parts = append(parts, title+":\n"+strings.TrimRight(plainBoolFlags(sets[title].FlagUsages()), " \n"))
		}
	}
	return strings.Join(parts, "\n\n")
}

// setShortHelp makes the root help the short list; subcommands keep the
// full cobra help.
func setShortHelp(root *cobra.Command) {
	cobra.AddTemplateFunc("plainBoolFlags", plainBoolFlags)
	cobra.AddTemplateFunc("groupedFlags", groupedFlags)
	usage := strings.ReplaceAll(root.UsageTemplate(),
		"Flags:\n{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}", "{{groupedFlags .LocalFlags}}")
	root.SetUsageTemplate(strings.ReplaceAll(usage, ".FlagUsages |", ".FlagUsages | plainBoolFlags |"))
	cobraHelp := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		if c != root {
			cobraHelp(c, args)
			return
		}
		fmt.Fprint(c.OutOrStdout(), shortHelp)
	})
}

// newCommandsCmd is kdeps commands: every command with its summary.
func newCommandsCmd() *cobra.Command {
	kdeps_debug.Log("enter: newCommandsCmd")
	return &cobra.Command{
		Use:   "commands",
		Short: "List every kdeps command with its summary, by task",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			printCommands(cmd.OutOrStdout(), cmd.Root())
			return nil
		},
	}
}

func printCommands(w io.Writer, root *cobra.Command) {
	short := map[string]string{}
	for _, c := range root.Commands() {
		short[c.Name()] = strings.TrimSuffix(c.Short, ".")
	}
	for i, section := range commandSections() {
		if i > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "%s:\n", section.title)
		for _, name := range section.names {
			fmt.Fprintf(w, "%-12s %s\n", name, short[name])
		}
	}
}
