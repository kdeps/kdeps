package cmd

import (
	"github.com/spf13/cobra"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// BuildImage exports the buildImage function for testing.
func BuildImage(cmd *cobra.Command, args []string) error {
	kdeps_debug.Log("enter: BuildImage")
	flags := &BuildFlags{}
	return buildImageInternal(cmd, args, flags)
}

// StartHTTPServer starts the HTTP API server (exported for testing).
func StartHTTPServer(
	workflow *domain.Workflow,
	workflowPath string,
	devMode bool,
	debugMode bool,
) error {
	kdeps_debug.Log("enter: StartHTTPServer")
	engine := setupEngine(workflow, debugMode)
	return startHTTPServerWithEngine(engine, workflow, workflowPath, devMode, debugMode)
}

// ExecuteSingleRun executes workflow once and exits.
func ExecuteSingleRun(workflow *domain.Workflow) error {
	kdeps_debug.Log("enter: ExecuteSingleRun")
	engine := setupEngine(workflow, false)

	output, err := engine.Execute(workflow, nil)
	if err != nil {
		return err
	}
	printSingleRunOutput(output)
	return nil
}

func StartBothServers(
	workflow *domain.Workflow,
	workflowPath string,
	devMode bool,
	debugMode bool,
) error {
	kdeps_debug.Log("enter: StartBothServers")
	engine := setupEngine(workflow, debugMode)
	return startBothServersWithEngine(engine, workflow, workflowPath, devMode, debugMode)
}
