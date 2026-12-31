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

package docker_test

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/infra/docker"
	"github.com/kdeps/kdeps/v3/pkg/templates"
)

// The workflow's own events/ and harness/ folders go into the image, next to
// resources/, so the container runs with the workflow's limits.
func TestBuilder_ProjectAssetFolders(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, rel), []byte(body), 0o600))
	}
	write("workflow.yaml", "metadata:\n  name: t\n")
	write("events/efficiency-reads.yaml", "name: efficiency-reads\non:\n  rounds: 2\nrun: block\n")
	write("harness/accuracy.yaml", "kind: preamble-section\nbody: x\n")
	// The page of the web server and a connector of the project: a container
	// without them answers 404 on / and does not know the connector.
	write("public/index.html", "<p>hi</p>")
	write("components/crm/tool.yaml", "version: 1.0.0\n")
	t.Chdir(dir)

	wf := &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "t", Version: "1.0.0"}}
	for _, base := range []string{"alpine", "ubuntu"} {
		dockerfile, err := (&docker.Builder{BaseOS: base}).GenerateDockerfile(t.Context(), wf)
		require.NoError(t, err, base)
		assert.Contains(t, dockerfile, "COPY events/ /app/events/", base)
		assert.Contains(t, dockerfile, "COPY harness/ /app/harness/", base)
		assert.Contains(t, dockerfile, "COPY public/ /app/public/", base)
		assert.Contains(t, dockerfile, "COPY components/ /app/components/", base)
		assert.NotContains(t, dockerfile, "COPY presets/", "%s: only folders that exist", base)
	}

	rd, err := (&docker.Builder{BaseOS: "alpine"}).CreateBuildContext(t.Context(), wf, "FROM alpine\n")
	require.NoError(t, err)
	data, err := io.ReadAll(rd)
	require.NoError(t, err)
	var names []string
	tr := tar.NewReader(bytes.NewReader(data))
	for {
		hdr, tarErr := tr.Next()
		if tarErr == io.EOF {
			break
		}
		require.NoError(t, tarErr)
		names = append(names, filepath.ToSlash(hdr.Name))
	}
	assert.Contains(t, names, "events/efficiency-reads.yaml")
	assert.Contains(t, names, "harness/accuracy.yaml")
	assert.Contains(t, names, "public/index.html")
	assert.Contains(t, names, "components/crm/tool.yaml")
}

// A workflow.yaml.j2 goes into the image as workflow.yaml, with its templates.
// A page that kdeps made here from a template does not.
func TestBuilder_TemplateProject(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.MkdirAll("data", 0o750))
	require.NoError(t, os.MkdirAll("parts", 0o750))
	const workflow = "metadata:\n  name: {{ env.NAME }}\n"
	require.NoError(t, os.WriteFile("workflow.yaml.j2", []byte(workflow), 0o600))
	require.NoError(t, os.WriteFile("data/page.html.j2", []byte("{{ env.NAME }}"), 0o600))
	require.NoError(t, os.WriteFile("parts/one.yaml", []byte("a: 1"), 0o600))
	require.NoError(t, templates.PreprocessJ2Files(dir))
	require.FileExists(t, "data/page.html")

	wf := &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "t", Version: "1.0.0"}}
	rd, err := (&docker.Builder{BaseOS: "alpine"}).CreateBuildContext(t.Context(), wf, "FROM alpine\n")
	require.NoError(t, err)
	files := map[string]string{}
	tr := tar.NewReader(rd)
	for {
		hdr, tarErr := tr.Next()
		if tarErr == io.EOF {
			break
		}
		require.NoError(t, tarErr)
		data, readErr := io.ReadAll(tr)
		require.NoError(t, readErr)
		files[filepath.ToSlash(hdr.Name)] = string(data)
	}
	assert.Equal(t, workflow, files["workflow.yaml"])
	assert.Contains(t, files, "data/page.html.j2")
	assert.Contains(t, files, "parts/one.yaml")
	assert.NotContains(t, files, "data/page.html")
}
