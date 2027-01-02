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
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/config"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
)

// dotEnvCommands read the project's .env: the commands that run, check or
// configure a project. A nested command of the same name (kdeps model-server run) does not.
//
//nolint:gochecknoglobals // fixed list
var dotEnvCommands = map[string]bool{
	"run": true, "validate": true, "test": true, "env": true, "model": true, "doctor": true, "replay": true,
	"add": true, "compare": true, "alerts": true,
}

// loadProjectDotEnv sets the variables of the project's .env that the shell
// does not set. The project is the folder of the path argument, or the
// current folder. kdeps model, replay, compare and add name their folder with --dir.
// --env-file, or KDEPS_ENV_FILE, names another file to read in place of .env.
func loadProjectDotEnv(cmd *cobra.Command, args []string) error {
	isRoot := !cmd.HasParent()
	isAddOpenAPI := !isRoot && cmd.Name() == "openapi" && cmd.Parent().Name() == "add"
	if !isRoot && !isAddOpenAPI && (!dotEnvCommands[cmd.Name()] || cmd.Parent().HasParent()) {
		return nil
	}
	if file := envFile(cmd); file != "" {
		if abs, err := filepath.Abs(file); err == nil {
			file = abs
		}
		if _, err := config.LoadEnvFile(file); err != nil {
			return fmt.Errorf("--env-file: %w", err)
		}
		return os.Setenv(config.EnvFileEnv, file)
	}
	if slices.Contains([]string{runName, "test", "validate", "env", "doctor"}, cmd.Name()) {
		args = installedAgentArg(args)
	}
	dir := projectDirOf(args)
	if cmd.Name() == "model" || slices.Contains([]string{"replay", "add", "compare"}, cmd.Name()) || isAddOpenAPI {
		if f := cmd.Flags().Lookup("dir"); f != nil && f.Value.String() != "" {
			dir = f.Value.String()
		}
	}
	if _, err := config.LoadProjectDotEnv(dotEnvDirs(dir)...); err != nil {
		kdepslog.Warn("could not read .env", "error", err)
	}
	return nil
}

// envFile is the file to read in place of the project's .env, or "".
func envFile(cmd *cobra.Command) string {
	if f := cmd.Flags().Lookup(envFileFlag); f != nil && f.Value.String() != "" {
		return f.Value.String()
	}
	return os.Getenv(config.EnvFileEnv)
}

const envFileFlag = "env-file"

// addEnvFileFlags adds --env-file to the commands that read the project's .env.
func addEnvFileFlags(root *cobra.Command) {
	for _, c := range root.Commands() {
		if dotEnvCommands[c.Name()] {
			c.Flags().String(envFileFlag, "",
				"Read the variables from this `file` in place of the .env of the project, such as .env.staging")
			_ = c.MarkFlagFilename(envFileFlag)
			if c.Name() == runName {
				groupFlags(c, "Variables", envFileFlag)
			}
		}
	}
}

// dotEnvDirs lists the folders whose .env the project in dir uses, the first
// one wins. An agency uses its own, then those of its agents: they share one
// environment. An agent that runs by itself uses its own first: it can call the
// other agents.
func dotEnvDirs(dir string) []string {
	dirs := []string{dir}
	if manifest.Agency(dir) != "" {
		return append(dirs, manifest.AgencyAgents(dir)...)
	}
	if abs, err := filepath.Abs(dir); err == nil {
		if up := manifest.AgencyAbove(abs); up != "" {
			agency := filepath.Dir(up)
			dirs = append(dirs, agency)
			for _, other := range manifest.AgencyAgents(agency) {
				if other != abs {
					dirs = append(dirs, other)
				}
			}
		}
	}
	return dirs
}

// dotEnvConflicts names each variable that two agents of the agency set to
// different values in their .env. An agency run has one environment, so only
// the first value counts.
func dotEnvConflicts(agencyDir string) []string {
	if os.Getenv(config.EnvFileEnv) != "" {
		return nil // one file gives every agent its values
	}
	first := map[string]string{} // name to value
	from := map[string]string{}  // name to file
	var out []string
	for _, dir := range dotEnvDirs(agencyDir) {
		data, err := os.ReadFile(filepath.Join(dir, config.DotEnvFile))
		if err != nil {
			continue
		}
		file := relPath(agencyDir, filepath.Join(dir, config.DotEnvFile))
		for line := range strings.Lines(string(data)) {
			key, val, ok := config.ParseDotEnvLine(line)
			if !ok {
				continue
			}
			if from[key] == "" {
				first[key], from[key] = val, file
			} else if first[key] != val && from[key] != file && from[key] != config.DotEnvFile {
				out = append(out, fmt.Sprintf(
					"%s has one value in %s and another in %s: every agent gets the first. "+
						"Give the variables different names, or set it in the .env next to agency.yaml",
					key, from[key], file))
			}
		}
	}
	return out
}

// projectDirOf is the folder of the first argument that names a file or a
// folder, else the current folder.
func projectDirOf(args []string) string {
	for _, a := range args {
		info, err := os.Stat(a)
		if err != nil {
			continue
		}
		if info.IsDir() {
			return a
		}
		return filepath.Dir(a)
	}
	return "."
}

// printDotEnvLine names the variables kdeps run took from .env (never their
// values). Variables the shell already set are not listed: the shell wins.
func printDotEnvLine(w io.Writer) {
	if config.LoadedDotEnv == "" {
		return
	}
	name := filepath.Base(config.LoadedDotEnv)
	if len(config.LoadedDotEnvVars) == 0 {
		fmt.Fprintf(w, "  %s: nothing new (the shell already sets its variables)\n", name)
		return
	}
	fmt.Fprintf(w, "  %s: %s\n", name, strings.Join(config.LoadedDotEnvVars, ", "))
}
