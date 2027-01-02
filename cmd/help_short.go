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
	"cmp"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// shortHelp is what kdeps, kdeps help and kdeps --help print: the few commands
// that take a new user from nothing to an agent that runs. A person keeps about
// five things in mind, so a new command goes into commandSections, not here.
// helpWord is the name of the command and the flag that show help.
const helpWord = "help"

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
		{
			"Build a project",
			[]string{"new", runName, "add", "edit", "copy", "rename", "remove", "model", "undo", "history"},
		},
		{"Check a project", []string{"test", "validate", "replay", "compare", "env", "instrument"}},
		{"Look something up", []string{"commands", "map", "explain", "eval", "schema"}},
		{"Ship it", []string{"build", "export"}},
		{
			"Look after a running agent",
			[]string{"running", "stop", "restart", "logs", "alerts", "approve", "reject", "later"},
		},
		{"See how an agent answers", []string{"ask", "chats", "feedback", "measure", "usage"}},
		{"Use packages of other people", []string{
			"search", "info", "install", "list", "upgrade", "uninstall", "store",
		}},
		{"Publish a package", []string{"publish"}},
		{"Look after this computer", []string{
			"doctor", "config", "secret", "allow", "mirror", "clean", "forget", "backup", "restore",
			"telemetry",
		}},
		{"Model servers and notes", []string{serverGroup, "worker", "knowledge"}},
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

const (
	// maxHelpExamples is how many example calls the short help of a command has.
	maxHelpExamples = 3
	// maxHelpFlags is how many flags it has. A command with more puts those that
	// a person needs less often below a heading (groupFlags).
	maxHelpFlags = 5
	// maxHelpList is how many lines a list in it has.
	maxHelpList = 6
)

// commandHelp is the short help of c, for kdeps help NAME and -h: what c does,
// its subcommands, a few examples and the flags with no heading. --help has everything.
func commandHelp(c *cobra.Command) string {
	parts := []string{helpSummary(c)}
	if list := helpSubcommands(c); list != "" {
		if strings.Contains(c.Use, " ") { // kdeps explain takes words of its own too
			parts = append(parts, "Usage:\n  "+c.UseLine())
		}
		parts = append(parts, "Commands:\n"+list)
	} else {
		parts = append(parts, "Usage:\n  "+c.UseLine())
	}
	if calls := helpExamples(c); calls != "" {
		parts = append(parts, "Examples:\n"+calls)
	}
	if flags := helpFlags(c); flags != "" {
		parts = append(parts, "Flags:\n"+flags)
	}
	return strings.Join(append(parts, notices.Text("help.full", "command", c.CommandPath())), "\n\n") + "\n"
}

// helpSummary is the first paragraph of the help of c, and the list after it
// when the paragraph ends in a colon and the list is short.
func helpSummary(c *cobra.Command) string {
	paragraphs := strings.Split(strings.TrimSpace(cmp.Or(c.Long, c.Short)), "\n\n")
	intro, colon := strings.CutSuffix(paragraphs[0], ":")
	switch {
	case !colon || len(paragraphs) == 1:
		return paragraphs[0]
	case strings.Count(paragraphs[1], "\n") < maxHelpList:
		return paragraphs[0] + "\n\n" + paragraphs[1]
	}
	return intro + "."
}

// helpSubcommands are the commands of a group with their summaries.
func helpSubcommands(c *cobra.Command) string {
	var lines []string
	for _, sub := range c.Commands() {
		if sub.IsAvailableCommand() {
			lines = append(lines, fmt.Sprintf("  %-*s  %s", sub.NamePadding(), sub.Name(), sub.Short))
		}
	}
	return strings.Join(lines, "\n")
}

// helpExamples are the first example calls of c with their comments.
func helpExamples(c *cobra.Command) string {
	text := c.Example
	if text == "" {
		_, text, _ = strings.Cut(c.Long, "\nExamples:\n")
	}
	var out, comment []string
	calls := 0
	for _, line := range strings.Split(text, "\n") {
		if line != "" && !strings.HasPrefix(line, " ") {
			break // the text after the examples
		}
		call := strings.TrimSpace(line)
		if call == "" || strings.HasPrefix(call, "#") {
			comment = append(comment, line)
			continue
		}
		if len(out) == 0 || !strings.HasSuffix(out[len(out)-1], "\\") {
			calls++ // not the rest of the call on the line before
		}
		if calls > maxHelpExamples {
			break
		}
		out = append(append(out, comment...), line)
		comment = nil
	}
	return strings.Trim(strings.Join(out, "\n"), "\n")
}

// helpFlags are the flags of c with no heading, each with its first sentence.
func helpFlags(c *cobra.Command) string {
	set := pflag.NewFlagSet(c.Name(), pflag.ContinueOnError)
	count := 0
	c.NonInheritedFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == helpWord || len(f.Annotations[flagGroupKey]) > 0 || count == maxHelpFlags {
			return
		}
		count++
		short := *f
		short.Usage, _, _ = strings.Cut(strings.TrimSuffix(f.Usage, "."), ". ")
		set.AddFlag(&short)
	})
	return strings.TrimRight(plainBoolFlags(set.FlagUsages()), " \n")
}

// setShortHelp makes the root help the short list. For a subcommand, kdeps help
// NAME and -h are short, and --help is the full cobra help. A command group
// lists its subcommands in both, and an old name shows all that it can do.
func setShortHelp(root *cobra.Command) {
	cobra.AddTemplateFunc("plainBoolFlags", plainBoolFlags)
	cobra.AddTemplateFunc("groupedFlags", groupedFlags)
	usage := strings.ReplaceAll(root.UsageTemplate(),
		"Flags:\n{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}", "{{groupedFlags .LocalFlags}}")
	root.SetUsageTemplate(strings.ReplaceAll(usage, ".FlagUsages |", ".FlagUsages | plainBoolFlags |"))
	cobraHelp := root.HelpFunc()
	root.SetHelpFunc(func(c *cobra.Command, args []string) {
		switch {
		case c == root:
			fmt.Fprint(c.OutOrStdout(), shortHelp)
		case c.Hidden, slices.Contains(args, "--help"):
			cobraHelp(c, args)
		default:
			fmt.Fprint(c.OutOrStdout(), commandHelp(c))
		}
	})
}

// newCommandsCmd is kdeps commands: the names of the commands by task, so
// that the list fits a screen. --verbose has the summary of each, and a word
// finds the commands for it.
func newCommandsCmd() *cobra.Command {
	kdeps_debug.Log("enter: newCommandsCmd")
	return &cobra.Command{
		Use:   "commands [WORD]",
		Short: "List the kdeps commands by task, or find one by a word",
		Long: `List the names of the kdeps commands, by task.

With a word, list the commands that have the word in their name, their summary
or their task, each with its summary, and the flags that have it in their name.
--verbose lists every command with its summary.`,
		Example: `  kdeps commands             # the names, by task
  kdeps commands backup      # the commands for a word, with what each does
  kdeps commands --verbose   # every command with what it does`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			w, root := cmd.OutOrStdout(), cmd.Root()
			verbose, _ := cmd.Flags().GetBool("verbose")
			switch {
			case len(args) == 1:
				return findCommands(w, root, args[0])
			case verbose:
				printCommands(w, root, nil)
			default:
				printCommandNames(w)
			}
			return nil
		},
	}
}

// printCommandNames is the short list: two lines for each task.
func printCommandNames(w io.Writer) {
	for _, section := range commandSections() {
		fmt.Fprintf(w, "%s:\n  %s\n", section.title, strings.Join(section.names, ", "))
	}
	fmt.Fprint(w, `
What one does: kdeps help NAME
Find one by a word: kdeps commands WORD
Each with its summary: kdeps commands --verbose
`)
}

// findCommands lists the commands that have word in their name or summary,
// and all commands of a task that has it in its title.
func findCommands(w io.Writer, root *cobra.Command, word string) error {
	word = strings.ToLower(word)
	found := printCommands(w, root, func(section commandSection, name, short string) bool {
		return strings.Contains(strings.ToLower(section.title), word) ||
			strings.Contains(name, word) || strings.Contains(strings.ToLower(short), word)
	})
	flags := findFlags(root, word, found == 0)
	if found == 0 && len(flags) == 0 {
		text := fmt.Sprintf("no kdeps command has %q in its name or summary", word)
		if hint := everydayHint(word); hint != "" {
			text += "\n" + hint
		}
		return errors.New(text + "\nSee all of them: kdeps commands")
	}
	if len(flags) > 0 {
		if found > 0 {
			fmt.Fprintln(w)
		}
		fmt.Fprintf(w, "Flags:\n%s\n", strings.Join(flags, "\n"))
	}
	return nil
}

// findFlags lists the flags of the commands that have word as a part of their
// name, such as --share. With inText, the description counts too.
func findFlags(root *cobra.Command, word string, inText bool) []string {
	var out []string
	for _, section := range commandSections() {
		for _, name := range section.names {
			c, _, err := root.Find([]string{name})
			if err != nil || c.Name() != name {
				continue
			}
			c.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
				_, usage := pflag.UnquoteUsage(f)
				if !f.Hidden && (slices.Contains(strings.Split(f.Name, "-"), word) ||
					inText && strings.Contains(strings.ToLower(usage), word)) {
					first, _, _ := strings.Cut(usage, ". ")
					out = append(out, fmt.Sprintf("kdeps %s --%s  %s", name, f.Name, strings.TrimSuffix(first, ".")))
				}
			})
		}
	}
	return out
}

// printCommands lists the commands that keep takes (nil: all) with their
// summaries, below their tasks, and returns how many it listed.
func printCommands(
	w io.Writer, root *cobra.Command, keep func(section commandSection, name, short string) bool,
) int {
	short := map[string]string{}
	for _, c := range root.Commands() {
		short[c.Name()] = strings.TrimSuffix(c.Short, ".")
	}
	found := 0
	for _, section := range commandSections() {
		var lines []string
		for _, name := range section.names {
			if keep == nil || keep(section, name, short[name]) {
				lines = append(lines, fmt.Sprintf("%-12s %s\n", name, short[name]))
			}
		}
		if len(lines) == 0 {
			continue
		}
		if found > 0 {
			fmt.Fprintln(w)
		}
		found += len(lines)
		fmt.Fprintf(w, "%s:\n%s", section.title, strings.Join(lines, ""))
	}
	return found
}
