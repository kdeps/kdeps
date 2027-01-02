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
	"os"
	"os/exec"
	"slices"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/formulas"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

func newEditCmd() *cobra.Command {
	kdeps_debug.Log("enter: newEditCmd")
	var dir string
	var formula bool
	cmd := &cobra.Command{
		Use: "edit [STEP...]",
		Example: `  kdeps edit                     # workflow.yaml of this project
  kdeps edit fetch               # the step fetch
  kdeps edit --formula my-agent  # the entry of a registry`,
		Short: "Open the project or a step in your editor",
		Long: `Open workflow.yaml of the project in your editor, or the file of each STEP.

A ready-made agent of kdeps.io is not a project of yours: kdeps upgrade replaces
its files. Make a project of it first: kdeps new my-NAME --template NAME.

With --formula, or for owner/repo/NAME, kdeps edit opens the entry of a package
in the local copy of its registry under ~/.kdeps/registries. kdeps install reads
the changed formula at once, so you can test it. kdeps upgrade --check replaces
the copy; publish the change on GitHub (kdeps prints the link).

The editor is $KDEPS_EDITOR, $VISUAL, $EDITOR, then vi. kdeps config --edit
opens ~/.kdeps/config.yaml.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if formula && len(args) == 0 {
				return errors.New(notices.Text("edit.no_formula"))
			}
			if formula || slices.ContainsFunc(args, isFormulaRef) {
				return editFormulas(cmd, args)
			}
			return editProject(cmd, dir, args)
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "Project folder")
	cmd.Flags().BoolVar(&formula, "formula", false, "Open the registry entry of each package NAME")
	return cmd
}

// editProject opens the manifest of the project in dir, or the files of its
// steps.
func editProject(cmd *cobra.Command, dir string, steps []string) error {
	if len(steps) == 0 {
		path, _ := manifest.ResolveDirectoryWorkflowFirst(dir)
		if path == "" {
			return errors.New(notices.Text("edit.no_project", "dir", dir))
		}
		return launchEditorFunc(path)
	}
	project, err := loadStepProject(dir)
	var files []string
	for _, step := range steps {
		switch {
		case err == nil && project.has(step):
			files = append(files, cmp.Or(project.steps[step], project.wfPath))
		case isReadyMadeAgent(cmd, step):
			return errors.New(notices.Text("edit.agent", "name", step))
		case err != nil:
			return errors.New(notices.Text("edit.no_project", "dir", dir))
		default:
			return project.noStep(step)
		}
	}
	for _, file := range slices.Compact(files) {
		if err = launchEditorFunc(file); err != nil {
			return err
		}
	}
	return nil
}

// isReadyMadeAgent reports whether name is an installed agent, or a package of
// a registry.
func isReadyMadeAgent(cmd *cobra.Command, name string) bool {
	if installedAgentFolder(name) != name {
		return true
	}
	src, err := formulaSource()
	if err != nil {
		return false
	}
	// Search reads the copy on this computer. Find downloads the registries
	// again for a name that they do not have, such as a mistyped step.
	all, err := src.Search(processParent(cmd.Context()), "")
	return err == nil && slices.ContainsFunc(all, func(f formulas.Formula) bool {
		return f.Name == name && isPublishedPackage(f) && f.Type != pkgTypeComponent && !isAssetPack(f.Type)
	})
}

// editFormulas opens the formula of each ref in the local copy of its registry.
func editFormulas(cmd *cobra.Command, refs []string) error {
	for _, ref := range refs {
		f, err := findFormula(processParent(cmd.Context()), ref)
		if err != nil {
			return withIdeas(processParent(cmd.Context()), err, ref, ideaAgents)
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
