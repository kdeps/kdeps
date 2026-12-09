package iso

import (
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// GenerateConfig creates a LinuxKit configuration from a workflow and image name.
func GenerateConfig(
	imageName, hostname, arch string,
	workflow *domain.Workflow,
) (*LinuxKitConfig, error) {
	kdeps_debug.Log("enter: GenerateConfig")
	return GenerateConfigExtended(imageName, hostname, arch, workflow, false)
}
