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

package exec

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
)

// RuntimeOS is the OS platform string, defaulting to runtime.GOOS.
// Exported so tests can override it without platform dependency.
//
//nolint:gochecknoglobals // test-overridable platform variable
var RuntimeOS = runtime.GOOS

// CommandRunner interface for executing commands (allows mocking for tests).
type CommandRunner interface {
	Run(cmd *exec.Cmd) error
}

// DefaultCommandRunner implements CommandRunner using os/exec.
type DefaultCommandRunner struct{}

func (r *DefaultCommandRunner) Run(cmd *exec.Cmd) error {
	kdeps_debug.Log("enter: Run")
	return cmd.Run()
}

// Executor executes shell commands.
type Executor struct {
	commandRunner CommandRunner
}

// NewExecutor creates a new exec executor with default command runner.
func NewExecutor() *Executor {
	kdeps_debug.Log("enter: NewExecutor")
	return &Executor{
		commandRunner: &DefaultCommandRunner{},
	}
}

// Execute executes a shell command resource.
func (e *Executor) Execute(
	ctx *executor.ExecutionContext,
	config *domain.ExecConfig,
) (interface{}, error) {
	kdeps_debug.Log("enter: Execute")
	if strings.TrimSpace(config.Command) == "" {
		return nil, errors.New("command cannot be empty")
	}

	evaluator := expression.NewEvaluator(ctx.API)

	resolvedConfig, err := e.resolveConfig(evaluator, ctx, config)
	if err != nil {
		return nil, err
	}

	if err = checkConfig(resolvedConfig); err != nil {
		return nil, err
	}

	commandStr, err := e.resolveCommand(evaluator, ctx, resolvedConfig)
	if err != nil {
		return nil, err
	}

	args := e.evaluateArgs(resolvedConfig, evaluator, ctx, commandStr)
	timeout, maxOutputBytes := e.resolveExecutionLimits(resolvedConfig)

	runCtx, cancel := context.WithTimeout(ctx.Ctx, timeout)
	defer cancel()
	cmd, stdout, stderr := e.buildCommand(runCtx, ctx, resolvedConfig, commandStr, args)
	fullCommand := e.formatFullCommand(commandStr, args)

	return e.runCommandWithTimeout(runCtx, cmd, timeout, maxOutputBytes, fullCommand, stdout, stderr)
}

// Run executes an already-resolved config. The kdeps API calls it for the
// exec component: component inputs arrive resolved, and a call route has no
// workflow ExecutionContext to evaluate expressions against.
func (e *Executor) Run(parent context.Context, config *domain.ExecConfig) (interface{}, error) {
	kdeps_debug.Log("enter: Run")
	if strings.TrimSpace(config.Command) == "" {
		return nil, errors.New("command cannot be empty")
	}
	if err := checkConfig(config); err != nil {
		return nil, err
	}

	timeout, maxOutputBytes := e.resolveExecutionLimits(config)
	ctx := &executor.ExecutionContext{Ctx: parent}
	runCtx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	cmd, stdout, stderr := e.buildCommand(runCtx, ctx, config, config.Command, config.Args)
	fullCommand := e.formatFullCommand(config.Command, config.Args)

	return e.runCommandWithTimeout(runCtx, cmd, timeout, maxOutputBytes, fullCommand, stdout, stderr)
}
