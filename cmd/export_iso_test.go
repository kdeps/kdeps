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
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewExportISOCmd_RunE(t *testing.T) {
	c := newExportISOCmd()
	assert.Equal(t, "iso [PROJECT]", c.Use)
}

func TestExportISOInternal_ParseError(t *testing.T) {
	tmp := t.TempDir()
	kdeps := filepath.Join(tmp, "pkg.kdeps")
	require.NoError(
		t,
		os.WriteFile(kdeps, buildMinimalKdepsArchive(t, "workflow.yaml", "invalid: ["), 0644),
	)
	require.Error(t, exportISOInternal(&cobra.Command{}, []string{kdeps}, &ExportFlags{Format: "iso"}))
}

func TestNewExportISOCmd(t *testing.T) {
	c := newExportISOCmd()
	assert.Equal(t, "iso [PROJECT]", c.Use)
}

func TestExportISOInternal_InvalidWorkflow(t *testing.T) {
	tmp := t.TempDir()
	badKdeps := filepath.Join(tmp, "bad.kdeps")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	badYAML := []byte("bad: [")
	hdr := &tar.Header{Name: "workflow.yaml", Size: int64(len(badYAML)), Mode: 0644}
	require.NoError(t, tw.WriteHeader(hdr))
	_, err := tw.Write(badYAML)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	require.NoError(t, os.WriteFile(badKdeps, buf.Bytes(), 0644))

	require.Error(t, exportISOInternal(&cobra.Command{}, []string{badKdeps}, &ExportFlags{Format: "iso"}))
}
