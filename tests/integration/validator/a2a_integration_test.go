// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package validator_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// TestA2AIntegration_ParseAndValidate parses apiServer.a2a from workflow.yaml
// and validates it: a POST route makes it valid; the MCP path is refused.
func TestA2AIntegration_ParseAndValidate(t *testing.T) {
	schemaValidator, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	parser := yaml.NewParser(schemaValidator, expression.NewParser())
	wv := validator.NewWorkflowValidator(schemaValidator)
	write := func(a2a string) string {
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "resources"), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "reply.yaml"), []byte(`actionId: reply
name: Reply
apiResponse:
  success: true
  response: {ok: true}
`), 0o644))
		wf := `apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: triage, version: "1.0.0", targetActionId: reply}
deploy:
  apiServer:
    routes:
      - {path: /triage, methods: [POST]}
    mcp: {}
    a2a: ` + a2a + "\n"
		path := filepath.Join(dir, "workflow.yaml")
		require.NoError(t, os.WriteFile(path, []byte(wf), 0o644))
		return path
	}

	wf, err := parser.ParseWorkflow(write("{}"))
	require.NoError(t, err)
	require.NotNil(t, wf.Settings.APIServer.A2A)
	assert.Equal(t, "/a2a", wf.Settings.APIServer.A2A.PathOrDefault())
	require.NoError(t, wv.Validate(wf))

	wf, err = parser.ParseWorkflow(write("{path: /mcp}"))
	require.NoError(t, err)
	require.ErrorContains(t, wv.Validate(wf), "is also the MCP path")
}
