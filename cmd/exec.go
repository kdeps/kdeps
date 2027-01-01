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
	"os"
	"path/filepath"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// installedAgentArg returns args with the name of an installed agent replaced by
// its workflow. A file or a folder of that name comes first.
func installedAgentArg(args []string) []string {
	if len(args) != 1 || checkPackageName(args[0]) != nil {
		return args
	}
	if _, err := os.Stat(args[0]); err == nil {
		return args
	}
	agentsDir, err := kdepsAgentsDir()
	if err != nil {
		return args
	}
	path, err := resolveWorkflowInDir(filepath.Join(agentsDir, args[0]))
	if err != nil {
		return args
	}
	return []string{path}
}

// checkRunName fails for a word that is no file, no folder and no installed
// agent, and says what is near.
func checkRunName(args []string) error {
	if len(args) != 1 || strings.ContainsAny(args[0], `/\.`) {
		return nil
	}
	if _, err := os.Stat(args[0]); err == nil {
		return nil
	}
	hint := ""
	if agentsDir, err := kdepsAgentsDir(); err == nil {
		hint = suggest.Hint(args[0], listInstalledAgents(agentsDir))
	}
	return fmt.Errorf("%q does not exist: give a workflow.yaml, its folder, or an installed agent (see kdeps list)%s",
		args[0], hint)
}

// resolveWorkflowInDir searches dir for a workflow or agency manifest.
func resolveWorkflowInDir(dir string) (string, error) {
	kdeps_debug.Log("enter: resolveWorkflowInDir")
	path, _ := manifest.ResolveDirectoryWorkflowFirst(dir)
	if path == "" {
		return "", fmt.Errorf("no workflow or agency manifest found in %s", dir)
	}
	return path, nil
}
