package http

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsYAMLResourceFile(t *testing.T) {
	t.Parallel()
	assert.True(t, isYAMLResourceFile("resource.yaml"))
	assert.True(t, isYAMLResourceFile("resource.yml"))
	assert.False(t, isYAMLResourceFile("resource.json"))
	assert.False(t, isYAMLResourceFile("script.py"))
}

func TestWorkflowDirFromPath(t *testing.T) {
	t.Parallel()
	workflowPath := filepath.Join("/tmp", "project", "workflow.yaml")
	assert.Equal(t, filepath.Join("/tmp", "project"), workflowDirFromPath(workflowPath))
}

func TestWorkflowResourcesDir(t *testing.T) {
	t.Parallel()
	workflowPath := filepath.Join("/tmp", "project", "workflow.yaml")
	assert.Equal(t, filepath.Join("/tmp", "project", "resources"), workflowResourcesDir(workflowPath))
}
