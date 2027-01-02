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
	"path/filepath"
	"strings"
)

// embeddedMode is what a prepackaged binary was asked to do.
type embeddedMode int

const (
	embeddedRun embeddedMode = iota
	embeddedHelp
	embeddedVersion
	embeddedToken
)

// embeddedUsageExit is the exit code of a prepackaged binary given a
// command or a path.
// embeddedTokenFlag prints the API token, as kdeps config --token does.
const embeddedTokenFlag = "--token"

const embeddedUsageExit = 2

// takesValue reports whether a kdeps run flag takes its value in the next
// argument when it is not given with =.
func takesValue(flag string) bool {
	switch flag {
	case "--port", "--file", "--prompt", "--skill", "--event", "--listener", "--tick", "--" + envFileFlag:
		return true
	}
	return false
}

// parseEmbeddedArgs reads the arguments of a prepackaged binary: --help and
// --version answer at once; the flags of kdeps run pass through; a command
// or a path is an error, since the binary runs only its own package.
func parseEmbeddedArgs(args []string) (embeddedMode, []string, error) {
	// The scale-to-zero front starts its worker as "<binary> run <package>
	// flags...": run the packaged workflow with those flags.
	if len(args) >= 2 && args[0] == "run" {
		return embeddedRun, args[2:], nil
	}
	for _, a := range args {
		switch a {
		case "--help", "-h", helpWord:
			return embeddedHelp, nil, nil
		case "--version", "version":
			return embeddedVersion, nil, nil
		case embeddedTokenFlag:
			return embeddedToken, nil, nil
		}
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			return embeddedRun, nil, fmt.Errorf(
				"this binary runs the workflow packaged in it and takes no command or path (got %q); "+
					"its flags are those of kdeps run: see --help", a)
		}
		if takesValue(a) {
			i++ // the flag's value
		}
	}
	return embeddedRun, args, nil
}

// printEmbeddedHelp prints how to run a prepackaged binary.
func printEmbeddedHelp(w io.Writer, exe, ver string) {
	name := filepath.Base(exe)
	fmt.Fprintf(w, "%s runs the workflow packaged in it, with kdeps %s built in.\n\n", name, ver)
	fmt.Fprintf(w, "Usage:\n  %s [flags]\n\n", name)
	fmt.Fprintln(w, "Flags (the flags of kdeps run):")
	fmt.Fprintln(w, "  --port N          serve on port N, in place of the port in workflow.yaml")
	fmt.Fprintln(w, "  --dev             on your own computer: make the API token by itself")
	fmt.Fprintln(w, "  --plan            show what it would start, and start nothing")
	fmt.Fprintln(w, "  --mcp | --a2a     serve the routes as MCP tools or A2A skills on stdin and stdout")
	fmt.Fprintln(w, "  --debug           debug logging")
	fmt.Fprintln(w, "  --token           print the API token that --dev made")
	fmt.Fprintln(w, "  --version         print the kdeps version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Environment:")
	fmt.Fprintln(w, "  KDEPS_API_AUTH_TOKEN     the Bearer token of the API routes")
	fmt.Fprintln(w, "  KDEPS_SECRET_<NAME>      the value of secret('NAME'), for example KDEPS_SECRET_SHOP_KEY")
}
