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
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/approvalmail"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/config"
)

func newDoctorCmd() *cobra.Command {
	kdeps_debug.Log("enter: newDoctorCmd")
	return &cobra.Command{
		Use:   "doctor [workflow.yaml | folder | package.kdeps | agency.yaml]",
		Short: "Check this computer and print a fix command for each problem",
		Long: `Run diagnostic health checks for kdeps:

  - Config file existence and validity
  - Config validation warnings (typos, missing keys)
  - Ollama server reachability
  - Python interpreter availability
  - Backend / API key alignment
  - Installed agents
  - Critical environment variables
  - Free disk space for models, total RAM, and the default port (16395)
  - PyBot (python3 on PATH, downloaded or not) and the network
  - The host that local language models download from (huggingface.co)
  - A newer release of kdeps
  - The knowledge vault: its folder and how many notes it has
  - Your own tool policy and budget events in ~/.kdeps

Each check that does not pass prints one fix command. --verbose also lists the
checks that pass. The disk, RAM, port
and network limits are in doctor_checks.yaml in the kdeps source.

Give a workflow, its folder, a .kdeps package or an agency to also check its
MCP servers: kdeps connects to each MCP server that a chat tool names, lists
its tools, and checks that each tool the workflow calls is there. A stdio
server is started for the check and stopped after it.

Exits with code 1 if any check fails.`,
		Example: `  # Check this computer
  kdeps doctor

  # Also check the MCP servers of the project in this folder
  kdeps doctor .
  kdeps doctor workflow.yaml`,
		Args: cobra.MaximumNArgs(1),
		RunE: runDoctor,
	}
}

func runDoctor(cmd *cobra.Command, args []string) error {
	kdeps_debug.Log("enter: runDoctor")

	cfg := loadDoctorConfigFunc()
	ctx := processRoot()
	var out io.Writer = os.Stdout
	if cmd != nil {
		ctx = processParent(cmd.Context())
		out = cmd.OutOrStdout()
	}
	report := runDoctorCheckFunc(ctx, cfg)
	for _, c := range append(doctorSystemChecksFunc(ctx), slices.Concat(knowledgeVaultCheck(), guardChecks(), approvalEmailChecks(ctx, approvalmail.Check))...) {
		report.Checks = append(report.Checks, c)
		if c.Status == config.HealthFail {
			report.Healthy = false
		}
	}
	if !wantsDetail(cmd) {
		report.HidePassed() // not the checks of a workflow below: the person asked for those
	}
	if len(args) == 1 {
		checks, err := doctorWorkflowChecks(ctx, args[0])
		if err != nil {
			return err
		}
		report.Checks = append(report.Checks, checks...)
		for _, c := range checks {
			if c.Status == config.HealthFail {
				report.Healthy = false
			}
		}
	}
	fmt.Fprint(out, report.FormatReport())

	if report.Healthy {
		return nil
	}
	return errors.New("kdeps doctor found a problem: see the [FAIL] lines above")
}

// wantsDetail reports whether --verbose or --debug is on.
func wantsDetail(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	verbose, _ := cmd.Flags().GetBool("verbose")
	debug, _ := cmd.Flags().GetBool("debug")
	return verbose || debug
}

// approvalEmailChecks checks the approval email settings when they are on:
// kdeps connects and logs in to the SMTP server, and sends nothing.
func approvalEmailChecks(
	ctx context.Context,
	check func(context.Context, approvalmail.Settings) error,
) []config.HealthCheck {
	s, on := approvalmail.Load()
	if !on {
		return nil
	}
	checkCtx, cancel := context.WithTimeout(ctx, approvalEmailCheckTimeout)
	defer cancel()
	if err := check(checkCtx, s); err != nil {
		return []config.HealthCheck{{
			Name:    "Approval email",
			Status:  config.HealthFail,
			Message: fmt.Sprintf("%s: %v", approvalmail.Summary(s), err),
			Fix:     "kdeps config --edit (approval_email: smtp_host, smtp_port, smtp_username, smtp_password)",
		}}
	}
	if warn := approvalmail.FromWarning(s); warn != "" {
		return []config.HealthCheck{{
			Name: "Approval email", Status: config.HealthWarn,
			Message: warn,
			Fix:     "kdeps config --edit (approval_email: from)",
		}}
	}
	return []config.HealthCheck{{
		Name: "Approval email", Status: config.HealthPass,
		Message: approvalmail.Summary(s) + " (connected and logged in; no mail sent)",
	}}
}

// approvalEmailCheckTimeout bounds the SMTP check.
const approvalEmailCheckTimeout = 15 * time.Second

// runDoctorCheckFunc runs health checks (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var runDoctorCheckFunc = config.RunDoctor

// doctorSystemChecksFunc runs the disk, RAM, port, PyBot and network checks
// (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var doctorSystemChecksFunc = func(ctx context.Context) []config.HealthCheck {
	return doctorSystemChecks(ctx, newDoctorProbe())
}

// loadDoctorConfigFunc loads config for doctor (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var loadDoctorConfigFunc = loadDoctorConfig

// configLoadStructFunc loads structured config (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var configLoadStructFunc = config.LoadStruct

// loadDoctorConfig loads config for doctor, falling back to an empty config on error.
func loadDoctorConfig() *config.Config {
	cfg, err := configLoadStructFunc()
	if err != nil {
		return &config.Config{}
	}
	return cfg
}
