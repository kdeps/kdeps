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
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/notices"
)

const (
	// maxArgExamples is how many examples the error for a missing argument shows.
	maxArgExamples = 3
	// maxArgNames is the longest list of names in that error. A person reads a
	// short list; a longer one hides the examples.
	maxArgNames = 10
)

// argCountError explains err of check, the argument count of c. For a missing
// argument it says what c needs, how a call looks, and the names on this
// computer that c takes. For one too many it names the first that c does not use.
func argCountError(c *cobra.Command, args []string, check cobra.PositionalArgs) error {
	path := c.CommandPath()
	for n := len(args) - 1; n >= 0; n-- {
		if check(c, args[:n]) == nil {
			return errors.New(
				notices.Text("args.extra", "command", path, "arg", fmt.Sprintf("%q", args[n]), "usage", c.UseLine()),
			)
		}
	}
	lines := []string{notices.Text("args.missing", "command", path, "needs", missingArgs(c.Use, len(args)))}
	if examples := argExamples(c); len(examples) > 0 {
		lines = append(lines, notices.Text("args.examples"))
		lines = append(lines, examples...)
	}
	if names := argNames(c, args); len(names) > 0 {
		key := "args.names"
		if slices.Contains([]string{"kdeps rename", "kdeps remove"}, path) {
			key = "args.names.steps"
		}
		lines = append(lines, notices.Text(key, "names", strings.Join(names, ", ")))
	}
	return errors.New(strings.Join(append(lines, notices.Text("args.help", "command", path)), "\n"))
}

// missingArgs names the arguments that use needs after the first given ones:
// "NAME" for "set NAME", "ASSET or PACKAGE" for "uninstall <asset | package>...".
func missingArgs(use string, given int) string {
	_, rest, _ := strings.Cut(strings.ReplaceAll(use, " | ", "|"), " ")
	var needs []string
	for _, arg := range strings.Fields(rest) {
		if strings.HasPrefix(arg, "[") {
			break // this one and those after it are optional
		}
		words := strings.Split(strings.Trim(strings.TrimSuffix(arg, "..."), "<>"), "|")
		for i, word := range words {
			if !strings.ContainsAny(word, "[/.") && word != chatKind && word != agentKind {
				words[i] = strings.ToUpper(word) // a word to replace, not one to type
			}
		}
		text := strings.Join(words, ", ")
		if last := len(words) - 1; last > 0 {
			text = strings.Join(words[:last], ", ") + " or " + words[last]
		}
		needs = append(needs, text)
	}
	if given >= len(needs) {
		return "one more argument"
	}
	return strings.Join(needs[given:], " and ")
}

// argExamples are the first example calls of c, from its Example or its Long
// text.
func argExamples(c *cobra.Command) []string {
	calls := []string{c.CommandPath() + " "}
	var out []string
	for _, line := range strings.Split(c.Example+"\n"+c.Long, "\n") {
		call := strings.TrimSpace(line)
		for _, prefix := range calls {
			// A call that goes on in the next line is not one to copy.
			if line != call && strings.HasPrefix(call, prefix) && !strings.HasSuffix(call, `\`) &&
				len(out) < maxArgExamples {
				out = append(out, "  "+call)
			}
		}
	}
	return out
}

// argNames are the names that Tab offers for the next argument of c, or none
// when they are many.
func argNames(c *cobra.Command, args []string) []string {
	if c.ValidArgsFunction == nil {
		return nil
	}
	offered, directive := c.ValidArgsFunction(c, args, "")
	if len(offered) > maxArgNames || directive != cobra.ShellCompDirectiveNoFileComp {
		return nil // many names, or the endings of files
	}
	var out []string
	for _, name := range offered {
		value, _, _ := strings.Cut(name, "\t")
		out = append(out, value)
	}
	return out
}

// requiredFlagError replaces the cobra text for a required flag that the call
// of c did not give. It names the flag and what it takes, and shows a call.
func requiredFlagError(c *cobra.Command, err error) error {
	const start, end = "required flag(s) ", " not set"
	if err == nil || c == nil || !strings.HasPrefix(err.Error(), start) || !strings.HasSuffix(err.Error(), end) {
		return err
	}
	var flags, about []string
	for _, name := range strings.Split(strings.TrimSuffix(strings.TrimPrefix(err.Error(), start), end), ", ") {
		name = strings.Trim(name, `"`)
		flags = append(flags, "--"+name)
		if f := c.Flags().Lookup(name); f != nil && f.Usage != "" {
			about = append(about, "  --"+name+": "+f.Usage)
		}
	}
	path := c.CommandPath()
	lines := []string{notices.Text("args.missing", "command", path, "needs", strings.Join(flags, " and "))}
	lines = append(lines, about...)
	if examples := argExamples(c); len(examples) > 0 {
		lines = append(lines, notices.Text("args.examples"))
		lines = append(lines, examples...)
	}
	return errors.New(strings.Join(append(lines, notices.Text("args.help", "command", path)), "\n"))
}
