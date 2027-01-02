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
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/config"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/version"
)

const configLong = `Show what kdeps uses: its version and platform, the LLM backend and models
from ~/.kdeps/config.yaml, the folders it keeps assets, models and registries
in, the asset profile, and each registry with when it was last downloaded.
Below them is each setting that has a value, and where the value is from: a
variable of the environment, the profile of an agent, or config.yaml. A secret
shows as "(set)".

--agent NAME shows the settings of one agent: its profile (agents.NAME) on top
of the rest. It works with --set and --token too.

--set NAME=VALUE changes one setting and keeps the comments of the file. Use it
again for more settings. NAME= takes the setting away.

--edit opens ~/.kdeps/config.yaml in your editor ($KDEPS_EDITOR, $VISUAL,
$EDITOR, then vi), and checks the file when you close it.

--token prints the apiServer auth token (KDEPS_API_AUTH_TOKEN, else
api_auth_token in config.yaml) and nothing else, so a command can use it:
  curl -H "Authorization: Bearer $(kdeps config --token)" ...

--add-client makes a token for one user or program, saves it under api_clients
in config.yaml, and prints it. Each client has its own rate limit, and steps
read its name with info('client'). Remove its line to take the token away.
Restart kdeps run after a change.`

// newConfigCmd is "kdeps config": where kdeps keeps things and what it uses.
func newConfigCmd() *cobra.Command {
	kdeps_debug.Log("enter: newConfigCmd")
	var edit, token bool
	var client, agentName string
	var set []string
	c := &cobra.Command{
		Use:   "config",
		Short: "Show the kdeps setup: version, backend, model, folders and registries",
		Long:  configLong,
		Example: `  kdeps config                                            # the setup and the settings
  kdeps config --set resource_defaults.http.timeout=20s   # change a setting
  kdeps config --token                                    # the API token, for a curl command
  kdeps config --set llm.models=llama3.2,qwen3.5
  kdeps config --agent shop --set defaults.permission_mode=read-only
  kdeps config --add-client billing-app`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if edit {
				return editConfig(cmd.OutOrStdout())
			}
			if cmd.Flags().Changed("add-client") {
				tok, err := config.AddAPIClient(client)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), tok)
				return nil
			}
			if token {
				return printAPIToken(cmd.OutOrStdout(), agentName)
			}
			if len(set) > 0 {
				lines, err := config.SetSettings(agentName, set)
				if err != nil {
					return err
				}
				fmt.Fprintln(cmd.OutOrStdout(), strings.Join(lines, "\n"))
				return nil
			}
			return printConfig(cmd.OutOrStdout(), agentName)
		},
	}
	c.Flags().BoolVar(&edit, "edit", false, "open ~/.kdeps/config.yaml in your editor")
	c.Flags().BoolVar(&token, "token", false, "print the apiServer auth token only")
	c.Flags().StringVar(&client, "add-client", "", "make an API token for the client `NAME`, save it and print it")
	c.Flags().StringArrayVar(&set, "set", nil, "change one setting, `NAME=VALUE`, for example llm.backend=openai")
	c.Flags().StringVar(&agentName, "agent", "", "use the profile of the agent `NAME` (agents.NAME)")
	c.MarkFlagsMutuallyExclusive("edit", "token", "add-client", "set")
	c.MarkFlagsMutuallyExclusive("agent", "edit")
	c.MarkFlagsMutuallyExclusive("agent", "add-client")
	return c
}

// printAPIToken writes the apiServer auth token kdeps run uses, with no
// other text, or fails when none is set.
func printAPIToken(w io.Writer, agentName string) error {
	tok, err := config.APIAuthTokenOf(agentName)
	if err != nil {
		return err
	}
	if tok == "" {
		return errors.New("no API token yet: kdeps run --dev makes one for a project with an API")
	}
	fmt.Fprintln(w, tok)
	return nil
}

// printConfig writes the setup, one "Name: value" line each.
func printConfig(w io.Writer, agentName string) error {
	line := func(k, v string) { fmt.Fprintf(w, "%-11s %s\n", k+":", v) }
	line("kdeps", fmt.Sprintf("%s (commit %s) %s/%s", version.Version, version.Commit, runtime.GOOS, runtime.GOARCH))

	path, err := config.Path()
	if err != nil {
		return err
	}
	settings, loadErr := config.SettingsInUse(agentName)
	switch {
	case loadErr != nil:
		line("Config", path+" (cannot read: "+loadErr.Error()+")")
	case fileExists(path):
		line("Config", path)
	default:
		line("Config", path+" (not created yet)")
	}
	backend, models := "file", "(none: a chat with no model runs on pybot)"
	for _, s := range settings {
		switch s.Path {
		case "llm.backend":
			backend = s.Value
		case "llm.models":
			models = s.Value
		}
	}
	line("Backend", backend)
	line("Models", models)

	line("Assets", assets.Root())
	if lock, lockErr := assets.ReadLock(assets.Root()); lockErr == nil && lock.Profile != "" {
		line("Profile", lock.Profile)
	}
	if dir, dirErr := executorLLM.DefaultModelsDir(); dirErr == nil {
		line("Models dir", dir)
	}

	src, srcErr := formulas.Configured()
	if srcErr != nil {
		line("Registries", "("+srcErr.Error()+")")
	} else {
		printRegistries(w, src)
	}
	return printSettings(w, settings, agentName, loadErr)
}

// printRegistries writes each registry and when it was downloaded.
func printRegistries(w io.Writer, src formulas.Source) {
	line := func(k, v string) { fmt.Fprintf(w, "%-11s %s\n", k+":", v) }
	line("Registries", src.Root)
	for _, reg := range src.Registries {
		state := "not downloaded yet"
		if at := formulas.FetchedAt(src.Root, reg); at != "" {
			state = "downloaded " + at
		}
		fmt.Fprintf(w, "  %-28s %s\n", reg, state)
	}
}

// printSettings writes the settings that have a value, with their source.
func printSettings(w io.Writer, settings []config.SettingInUse, agentName string, loadErr error) error {
	if loadErr != nil {
		return nil //nolint:nilerr // the Config line has the error
	}
	title := "Settings"
	if agentName != "" {
		title += " of " + agentName
		found, err := config.HasAgentProfile(agentName)
		if err != nil {
			return err
		}
		if !found {
			title += fmt.Sprintf(" (config.yaml has no agents.%s)", agentName)
		}
	}
	if len(settings) == 0 {
		fmt.Fprintf(w, "%s: none set, so the defaults of kdeps apply\n", title)
		return nil
	}
	fmt.Fprintf(w, "%s:\n", title)
	var pathWidth, valueWidth int
	for _, s := range settings {
		pathWidth = max(pathWidth, len(s.Path))
		if len(s.Value) <= maxValueWidth {
			valueWidth = max(valueWidth, len(s.Value))
		}
	}
	for _, s := range settings {
		fmt.Fprintf(w, "  %-*s  %-*s  %s\n", pathWidth, s.Path, valueWidth, s.Value, s.Source)
	}
	return nil
}

// maxValueWidth is the widest value that sets the width of its column. One
// long value, such as a list of hosts, then does not move the sources of all
// the others off the screen.
const maxValueWidth = 40

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
