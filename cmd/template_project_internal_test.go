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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// templateProject is a project whose files are no YAML before the templates
// run. ext is "" or ".j2".
func templateProject(t *testing.T, ext string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "resources"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "workflow.yaml"+ext), []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: {{ env.R32_NAME | default('shop') }}
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
{% for p in ['/a', '/b'] %}
      - path: {{ p }}
        methods: [GET]
{% endfor %}
`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "answer.yaml"+ext), []byte(`actionId: answer
{% if env.R32_TITLE %}
name: "{{ env.R32_TITLE }}"
{% endif %}
apiResponse:
  response:
    region: "{{ env.R32_REGION }}"
    home: "{{ env.HOME }}"
`), 0o600))
	return dir
}

func TestTemplateProject_DeployFiles(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // Windows has none
	dir := templateProject(t, "")
	pkg, err := LoadWorkflowPackage(dir, LoadWorkflowPackageOpts{})
	require.NoError(t, err)
	defer pkg.Cleanup()
	assert.Equal(t, []string{"R32_REGION"}, deployEnvNames(pkg.Workflow))
	assert.Equal(t, []string{"R32_NAME", "R32_TITLE"}, optionalEnvNames(pkg.Workflow), "not the HOME of this computer")

	body := dockerComposeBody(dir, pkg.Workflow)
	assert.Contains(t, body, "      - \"R32_REGION=${R32_REGION:?set R32_REGION}\"\n")
	assert.Contains(t, body, "      - R32_NAME\n      - R32_TITLE\n")

	file := filepath.Join(t.TempDir(), "k8s.yaml")
	require.NoError(t, exportK8sInternal(&cobra.Command{}, []string{dir}, &K8sFlags{Output: file}))
	manifests, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(manifests), "key: R32_NAME\n              optional: true\n")
	assert.Equal(t, []string{"R32_REGION"}, k8sSecretKeys(string(manifests))["shop-env"])

	var warnings []string
	for _, issue := range validator.Deprecations(pkg.Workflow) {
		warnings = append(warnings, issue.File+" "+issue.Message)
	}
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "resources/answer.yaml line 7: {{ env.R32_REGION }} is empty")
}

func TestTemplateProject_OtherCommands(t *testing.T) {
	for _, ext := range []string{"", ".j2"} {
		t.Run("workflow.yaml"+ext, func(t *testing.T) {
			dir := templateProject(t, ext)
			assert.Positive(t, packageContextTokens(dir))
			assert.True(t, isResourceFile(filepath.Join(dir, "resources", "answer.yaml"+ext)))
			assert.NotNil(t, readManifest(filepath.Join(dir, "workflow.yaml"+ext)))

			var out strings.Builder
			require.NoError(t, addStep(&out, dir, "chat", ""))
			assert.Contains(t, out.String(), "Added chat to the requires: of answer")

			t.Chdir(dir)
			assert.Equal(t, "shop-1.0.0.kdeps", packageOfCurrentDir())
		})
	}
}
