package exec

import kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

// NewExecutorWithRunner creates a new exec executor with custom command runner.
func NewExecutorWithRunner(runner CommandRunner) *Executor {
	kdeps_debug.Log("enter: NewExecutorWithRunner")
	return &Executor{
		commandRunner: runner,
	}
}
