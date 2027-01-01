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

// Package main provides the entry point for the KDeps CLI application.
package main

import (
	"fmt"
	"os"
	"strings"
	_ "time/tzdata" // time zones, for a computer or an image without them

	"github.com/kdeps/kdeps/v3/cmd"
	"github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/fileerr"
	"github.com/kdeps/kdeps/v3/pkg/netenv"
	"github.com/kdeps/kdeps/v3/pkg/version"
)

// AppConfig holds the application configuration variables.
type AppConfig struct {
	// Version is set during build.
	Version string
	// Commit is set during build.
	Commit string
	// OsExit allows mocking os.Exit for testing.
	OsExit func(int)
	// ExecuteCmd allows mocking cmd.Execute for testing.
	ExecuteCmd func(string, string) error
}

// NewAppConfig creates a new application configuration with default values.
func NewAppConfig() *AppConfig {
	return &AppConfig{
		Version:    version.Version,
		Commit:     version.Commit,
		OsExit:     os.Exit,
		ExecuteCmd: cmd.Execute,
	}
}

// tryRunEmbeddedPackageHook is overridable in tests to exercise main() embedded paths.
//
//nolint:gochecknoglobals // test-replaceable hook
var tryRunEmbeddedPackageHook = tryRunEmbeddedPackage

// osExecutableMain is overridable in tests for tryRunEmbeddedPackage error paths.
//
//nolint:gochecknoglobals // test-replaceable hook
var osExecutableMain = os.Executable

// osExitMain is overridable in tests to capture main() exit calls.
//
//nolint:gochecknoglobals // test-replaceable hook
var osExitMain = os.Exit

// runEmbeddedPackageFunc is overridable in tests for embedded package execution paths.
//
//nolint:gochecknoglobals // test-replaceable hook
var runEmbeddedPackageFunc = cmd.RunEmbeddedPackage

func main() {
	version.UseBuildInfo()
	agent.InstallStagePermission()
	if !isModelGuardCall(os.Args) {
		runEmbeddedOrMain()
		return
	}
	runMain(NewAppConfig())
}

// isModelGuardCall reports whether kdeps started this binary as the guard of
// a model server. A packaged binary then runs the guard, not its workflow.
func isModelGuardCall(args []string) bool {
	return len(args) > 1 && args[1] == "model-guard"
}

func runEmbeddedOrMain() {
	if exitCode, handled := tryRunEmbeddedPackageHook(); handled {
		if exitCode != 0 {
			osExitMain(exitCode)
		}
		return
	}
	runMain(NewAppConfig())
}

// tryRunEmbeddedPackage detects a prepackaged workflow appended to this binary and runs it.
func tryRunEmbeddedPackage() (int, bool) {
	execPath, err := osExecutableMain()
	if err != nil || !cmd.HasEmbeddedPackage(execPath) {
		return 0, false
	}
	return runEmbeddedPackageFunc(version.Version, version.Commit, execPath), true
}

func runMain(config *AppConfig) {
	exitCode := RunMainWithConfig(config)
	if exitCode != 0 {
		config.OsExit(exitCode)
	}
}

// RunMainWithConfig executes the main application logic with the given config and returns exit code.
func RunMainWithConfig(config *AppConfig) int {
	if err := config.ExecuteCmd(config.Version, config.Commit); err != nil {
		// The message as written: a log record would quote it and escape its
		// newlines (a validation error lists one problem per line).
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		for _, advice := range []string{netenv.Advice(err), fileerr.Advice(err)} {
			if advice != "" && !strings.Contains(err.Error(), advice) {
				fmt.Fprintln(os.Stderr, advice)
			}
		}
		return 1
	}
	return 0
}
