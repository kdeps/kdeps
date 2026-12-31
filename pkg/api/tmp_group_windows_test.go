//go:build windows

package api

import (
	"fmt"
	"os/exec"
)

func tmpGroupState(cmd *exec.Cmd) string {
	processGroups.Lock()
	defer processGroups.Unlock()
	job, has := processGroups.jobs[cmd]
	return fmt.Sprintf("job object tracked: %v handle %v; all: %d", has, job, len(processGroups.jobs))
}
