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
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestReadReadmeForComponent_GlobalKomponent(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	compDir := filepath.Join(tmp, ".kdeps", "components")
	require.NoError(t, os.MkdirAll(compDir, 0755))
	archive := filepath.Join(compDir, "mycomp.komponent")
	createKomponentArchive(t, archive, "README.md", "# Hello")
	readme, err := readReadmeForComponent("mycomp")
	require.NoError(t, err)
	assert.Contains(t, readme, "Hello")
}

func TestReadReadmeFromKomponent_NotFound(t *testing.T) {
	_, err := readReadmeFromKomponent("/nonexistent.komponent")
	require.Error(t, err)
}

func TestComponentReadmePaths(t *testing.T) {
	tmp := t.TempDir()
	compDir := filepath.Join(tmp, "components", "localcomp")
	require.NoError(t, os.MkdirAll(compDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(compDir, "README.md"), []byte("# Local"), 0644))
	orig, _ := os.Getwd()
	require.NoError(t, os.Chdir(tmp))
	t.Cleanup(func() { _ = os.Chdir(orig) })
	readme, err := readReadmeForComponent("localcomp")
	require.NoError(t, err)
	assert.Contains(t, readme, "Local")
}

func TestUpdateComponentDir_UpToDate_Complete(t *testing.T) {
	orig := updateComponentFilesFunc
	t.Cleanup(func() { updateComponentFilesFunc = orig })
	updateComponentFilesFunc = func(_ *domain.Component, _ string) (map[string]string, error) {
		return map[string]string{}, nil
	}
	tmp := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "component.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: c
  version: "1"
`), 0644))
	require.NoError(t, updateComponentDir(tmp))
}

func TestExtractKomponent_MkdirError(t *testing.T) {
	orig := osMkdirTempKomponentFunc
	t.Cleanup(func() { osMkdirTempKomponentFunc = orig })
	osMkdirTempKomponentFunc = func(_, _ string) (string, error) {
		return "", errors.New("mkdir fail")
	}
	_, cleanup, err := extractKomponent(filepath.Join(t.TempDir(), "x.komponent"))
	require.Error(t, err)
	cleanup()
}

func TestReadReadmeFromKomponent_NoReadme(t *testing.T) {
	tmp := t.TempDir()
	komp := filepath.Join(tmp, "c.komponent")
	createKomponentArchive(t, komp, "component.yaml", "metadata:\n  name: c\n")
	readme, err := readReadmeFromKomponent(komp)
	require.NoError(t, err)
	assert.Empty(t, readme)
}

func TestReadReadmeFromKomponent_TarNextErr(t *testing.T) {
	tmp := t.TempDir()
	komp := filepath.Join(tmp, "c.komponent")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, err := gz.Write([]byte("bad"))
	require.NoError(t, err)
	require.NoError(t, gz.Close())
	require.NoError(t, os.WriteFile(komp, buf.Bytes(), 0644))
	_, err = readReadmeFromKomponent(komp)
	require.Error(t, err)
}

func TestComponentHooks_FinalCoverage(t *testing.T) {
	origAbs := filepathAbsComponentUpdateFunc
	filepathAbsComponentUpdateFunc = func(_ string) (string, error) { return "", errors.New("abs") }
	require.Error(t, componentUpdateInternal(t.TempDir()))
	filepathAbsComponentUpdateFunc = origAbs

	origUpd := updateComponentFilesFunc
	t.Cleanup(func() { updateComponentFilesFunc = origUpd })
	updateComponentFilesFunc = func(_ *domain.Component, _ string) (map[string]string, error) {
		return nil, errors.New("update")
	}
	tmp := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "component.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: c
  version: "1"
`), 0644))
	require.Error(t, updateComponentDir(tmp))

	updateComponentFilesFunc = func(_ *domain.Component, _ string) (map[string]string, error) {
		return map[string]string{"/tmp/f": "created"}, nil
	}
	require.NoError(t, updateComponentDir(tmp))
}
