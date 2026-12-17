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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/secrets"
)

// The secret('NAME') names a workflow reads, from workflow.yaml, resources/
// and components/, sorted and once each.
func TestWorkflowSecretNames(t *testing.T) {
	dir := t.TempDir()
	wf := filepath.Join(dir, "workflow.yaml")
	require.NoError(t, os.WriteFile(wf, []byte(`x: "{{ secret('B') }}"`), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "resources"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "r.yaml"),
		[]byte("a: \"{{ secret(\"A\") }} {{ secret('B') }}\"\n# b: \"{{ secret('COMMENTED') }}\"\n"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "components", "c"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "components", "c", "component.yaml"),
		[]byte(`k: "{{ secret( 'C' ) }}"`), 0o600))
	assert.Equal(t, []string{"A", "B", "C"}, workflowSecretNames(wf))

	// No secret(): nothing to check, no vault opened.
	empty := filepath.Join(t.TempDir(), "workflow.yaml")
	require.NoError(t, os.WriteFile(empty, []byte("x: 1\n"), 0o600))
	warning, err := checkWorkflowSecrets(empty, true)
	require.NoError(t, err)
	assert.Empty(t, warning)
	assert.Equal(t, "secret('A'), secret('B')", secretRefs([]string{"A", "B"}))
}

// checkWorkflowSecrets: every name in a vault passes; a missing name is an
// error with a did-you-mean and the command that adds it; a locked vault is
// an error for kdeps run and a warning for kdeps validate. Each case has its
// own folder: kdeps opens a vault once per process.
func TestCheckWorkflowSecrets(t *testing.T) {
	secretEnv(t)
	project := func(ref string) string {
		dir := t.TempDir()
		vault := filepath.Join(dir, secrets.FileName)
		require.NoError(t, secrets.Write(vault, "pw", map[string]string{"MY_TOKEN": "t"}))
		wf := filepath.Join(dir, "workflow.yaml")
		require.NoError(t, os.WriteFile(wf, []byte(`x: "{{ secret('`+ref+`') }}"`), 0o600))
		return wf
	}

	warning, err := checkWorkflowSecrets(project("MY_TOKEN"), false)
	require.NoError(t, err)
	assert.Empty(t, warning)

	_, err = checkWorkflowSecrets(project("MY_TOKN"), false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no vault holds secret('MY_TOKN')")
	assert.Contains(t, err.Error(), `"MY_TOKEN"`)
	assert.Contains(t, err.Error(), "kdeps secret set MY_TOKN")

	t.Setenv(secrets.EnvPassword, "")
	warning, err = checkWorkflowSecrets(project("MY_TOKEN"), false)
	require.NoError(t, err)
	assert.Contains(t, warning, "the names were not checked")
	_, err = checkWorkflowSecrets(project("MY_TOKEN"), true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "the vault is locked")

	t.Setenv(secrets.EnvPassword, "wrong")
	_, err = checkWorkflowSecrets(project("MY_TOKEN"), false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "secret('MY_TOKEN'): ")
}
