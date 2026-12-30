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
	"os"
	"os/exec"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/formulas"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/config"
)

func newEditCmd() *cobra.Command {
	kdeps_debug.Log("enter: newEditCmd")
	return &cobra.Command{
		Use: "edit NAME...",
		Example: `  kdeps edit invoice-extractor
  kdeps edit acme/tools/scraper`,
		Short: "Open a formula in your editor",
		Long: `Open each formula NAME (name or owner/repo/name) in your editor, in the
local copy of its registry under ~/.kdeps/registries. kdeps install reads the
changed formula at once, so you can test it. kdeps upgrade --check replaces the copy;
publish the change on GitHub (kdeps prints the link).

The editor is $KDEPS_EDITOR, $VISUAL, $EDITOR, then vi. kdeps config --edit
opens ~/.kdeps/config.yaml.`,
		Args: cobra.MinimumNArgs(1),
		RunE: runEdit,
	}
}

func runEdit(cmd *cobra.Command, args []string) error {
	kdeps_debug.Log("enter: runEdit")
	for _, ref := range args {
		f, err := findFormula(processParent(cmd.Context()), ref)
		if err != nil {
			return err
		}
		root, err := formulas.Root()
		if err != nil {
			return err
		}
		if err = launchEditorFunc(formulas.File(root, f.Registry, f.Name)); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "To publish the change, edit https://github.com/%s/blob/HEAD/formulas/%s.yaml\n",
			f.Registry, f.Name)
	}
	return nil
}

// editConfig opens ~/.kdeps/config.yaml (kdeps config --edit), and checks it
// when the editor closes.
func editConfig(w io.Writer) error {
	path, err := prepareConfigForEdit()
	if err != nil {
		return err
	}
	if err = launchEditorFunc(path); err != nil {
		return err
	}
	cfg, err := config.LoadStruct()
	if err != nil {
		return fmt.Errorf("no setting applies until you correct the file: %w", err)
	}
	for _, warning := range cfg.Validate("") {
		fmt.Fprintf(w, "Warning: %s\n", warning)
	}
	return nil
}

// configScaffoldFunc is overridable in tests for prepareConfigForEdit error paths.
//
//nolint:gochecknoglobals // test-replaceable hook
var configScaffoldFunc = config.Scaffold

// configPathFunc is overridable in tests for prepareConfigForEdit error paths.
//
//nolint:gochecknoglobals // test-replaceable hook
var configPathFunc = config.Path

// prepareConfigForEdit ensures the config file exists and returns its path.
func prepareConfigForEdit() (string, error) {
	if err := configScaffoldFunc(); err != nil {
		return "", fmt.Errorf("create config: %w", err)
	}
	path, err := configPathFunc()
	if err != nil {
		return "", fmt.Errorf("locate config: %w", err)
	}
	return path, nil
}

// launchEditorFunc opens path in the user's preferred editor (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var launchEditorFunc = launchEditor

// launchEditor opens path in the user's preferred editor.
func launchEditor(path string) error {
	editor := editorCommand(resolveEditor())
	program, err := exec.LookPath(editor[0])
	if err != nil {
		return fmt.Errorf("cannot start the editor %q: set KDEPS_EDITOR to one that you have, "+
			"for example nano, or open the file yourself: %s", editor[0], path)
	}
	cmd := exec.CommandContext(processRoot(), program, append(editor[1:], path)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// editorCommand splits an editor such as "code --wait" into the program and
// its arguments. A path with spaces is one program when it exists, and a part
// in double quotes stays together.
func editorCommand(editor string) []string {
	if _, err := exec.LookPath(editor); err == nil {
		return []string{editor}
	}
	quoted := false
	parts := strings.FieldsFunc(editor, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return r == ' ' && !quoted
	})
	for i, part := range parts {
		parts[i] = strings.ReplaceAll(part, `"`, "")
	}
	if len(parts) == 0 {
		return []string{editor}
	}
	return parts
}

// resolveEditor picks the editor command to use.
func resolveEditor() string {
	for _, env := range []string{"KDEPS_EDITOR", "VISUAL", "EDITOR"} {
		if v := os.Getenv(env); v != "" {
			return v
		}
	}
	return "vi"
}
