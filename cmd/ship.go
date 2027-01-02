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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// The values of kdeps build --to.
const (
	toDocker  = "docker"
	toPackage = "package"
	toBinary  = "binary"
	toISO     = "iso"
	toK8s     = "k8s"
)

// shipTarget is one thing kdeps build makes, and the command that makes it.
type shipTarget struct {
	name       string
	newCommand func() *cobra.Command
}

func shipTargets() []shipTarget {
	return []shipTarget{
		{toDocker, newBuildCmd},
		{toPackage, newPackageCmd},
		{toBinary, newPrePackageCmd},
		{toISO, newExportISOCmd},
		{toK8s, newExportK8sCmd},
	}
}

func shipTargetNames() []string {
	var names []string
	for _, t := range shipTargets() {
		names = append(names, t.name)
	}
	return names
}

// newShipCmd is kdeps build: one command for each form of a project that runs
// on another computer. --to picks the form.
func newShipCmd() *cobra.Command {
	kdeps_debug.Log("enter: newShipCmd")
	c := &cobra.Command{
		Use:   "build [PROJECT]",
		Short: "Make a Docker image, one file, a program, an ISO or Kubernetes files of a project",
		Long: `Make what you need to run a project on another computer. --to picks it:

  docker    a Docker image (the default)
  package   one file (.kdeps, .kagency or .komponent) that kdeps run starts
  binary    a program that runs with no kdeps installed, for your kind of
            computer (--arch for another one)
  iso       an image that starts on bare metal or in a virtual machine
  k8s       the files for Kubernetes

PROJECT is a folder (default: the current one), its workflow.yaml or
agency.yaml, or a package.`,
		Example: `  kdeps build                                  # a Docker image of this project
  kdeps build --tag registry.com/my-agent:v1   # with a name of your own
  kdeps build --to package --output dist/      # one file, in dist/
  kdeps build --to binary --arch linux-amd64   # a program, for Linux
  kdeps build --to iso --format qcow2          # a disk for a virtual machine
  kdeps build --to k8s --output k8s.yaml       # the files for Kubernetes`,
		Args: cobra.MaximumNArgs(1),
		RunE: runShip,
	}
	c.Flags().String("to", toDocker, "What to make: "+strings.Join(shipTargetNames(), ", "))
	addShipFlags(c)
	return c
}

// addShipFlags gives c each flag of the targets. The help says which target a
// flag is for.
func addShipFlags(c *cobra.Command) {
	owners := map[string][]string{}
	flags := map[string]*pflag.Flag{}
	for _, t := range shipTargets() {
		t.newCommand().Flags().VisitAll(func(f *pflag.Flag) {
			owners[f.Name] = append(owners[f.Name], t.name)
			if flags[f.Name] == nil {
				flags[f.Name] = f
			}
		})
	}
	shared := map[string]string{
		"output": "Where to write it: a folder (package, binary) or a file (iso, k8s)",
		"arch":   "The computer it is for: linux-amd64, windows-amd64, all and others (binary), amd64 or arm64 (iso)",
	}
	short := map[string]string{"output": "o", "image": "i"}
	for name, f := range flags {
		usage, value := f.Usage, f.DefValue
		if text := shared[name]; text != "" {
			usage, value = text, ""
		} else {
			usage = strings.TrimSuffix(usage, ".") + " (" + strings.Join(owners[name], ", ") + ")"
		}
		if f.Value.Type() == "bool" {
			c.Flags().Bool(name, false, usage)
			continue
		}
		c.Flags().StringP(name, short[name], value, usage)
	}
	groupFlags(c, "A Docker image", "gpu", "no-cache", "show-dockerfile")
	groupFlags(c, "A file or a program", "include-models", "kdeps-version", "name")
	groupFlags(c, "Kubernetes", "image", "network-policy")
	groupFlags(c, "A machine image (iso)", "api-token-env", "format", "hostname", "show-config", "size")
}

// runShip gives the arguments and the flags to the command of the target.
func runShip(cmd *cobra.Command, args []string) error {
	to, _ := cmd.Flags().GetString("to")
	targets := shipTargets()
	i := slices.IndexFunc(targets, func(t shipTarget) bool { return t.name == to })
	if i < 0 {
		return fmt.Errorf("--to takes %s, not %q%s",
			strings.Join(shipTargetNames(), ", "), to, suggest.Hint(to, shipTargetNames()))
	}
	target := targets[i].newCommand()
	if err := copyShipFlags(cmd, target, to); err != nil {
		return err
	}
	target.SetContext(cmd.Context())
	target.SetIn(cmd.InOrStdin())
	target.SetOut(cmd.OutOrStdout())
	target.SetErr(cmd.ErrOrStderr())
	if to == toBinary {
		packed, cleanup, err := packForBinary(target, orCurrentDir(args)[0])
		if err != nil {
			return err
		}
		defer cleanup()
		args = []string{packed}
	}
	return target.RunE(target, args)
}

// copyShipFlags sets the flags that the person gave on target. A flag of
// another target is a mistake: it would do nothing.
func copyShipFlags(from, target *cobra.Command, to string) error {
	var errs []error
	own := from.LocalNonPersistentFlags()
	from.Flags().Visit(func(f *pflag.Flag) {
		if f.Name == "to" || own.Lookup(f.Name) == nil {
			return
		}
		if target.Flags().Lookup(f.Name) == nil {
			errs = append(errs, fmt.Errorf("--%s does nothing with --to %s: see kdeps build --help", f.Name, to))
			return
		}
		errs = append(errs, target.Flags().Set(f.Name, f.Value.String()))
	})
	return errors.Join(errs...)
}

// packForBinary returns the package that goes into the program: path when it
// is one, else a new package of the project at path, in a folder that the
// returned function removes.
func packForBinary(target *cobra.Command, path string) (string, func(), error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", nil, fmt.Errorf("%s does not exist: give a project folder or a package", path)
	}
	if !info.IsDir() {
		if base := filepath.Base(path); base != manifest.WorkflowYAML && base != manifest.AgencyYAML {
			return path, func() {}, nil
		}
		path = filepath.Dir(path)
	}
	dir, err := os.MkdirTemp("", "kdeps-build-*")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if err = PackageAutoWithFlags(target, []string{path}, &PackageFlags{Output: dir, Quiet: true}); err != nil {
		cleanup()
		return "", nil, err
	}
	for _, ext := range []string{".kdeps", kagencyExtension} {
		if found, _ := filepath.Glob(filepath.Join(dir, "*"+ext)); len(found) == 1 {
			return found[0], cleanup, nil
		}
	}
	cleanup()
	return "", nil, fmt.Errorf("%s is not a workflow or an agency: only those run as a program", path)
}
