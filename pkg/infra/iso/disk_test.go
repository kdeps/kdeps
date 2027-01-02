// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package iso

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// diskRunner writes the named files, as linuxkit does for kernel+squashfs.
type diskRunner struct {
	files  []string
	format string
	err    error
}

func (r *diskRunner) Build(_ context.Context, _, format, _, outputDir, _ string) error {
	r.format = format
	for _, name := range r.files {
		if err := os.WriteFile(filepath.Join(outputDir, name), []byte(name), 0o600); err != nil {
			return err
		}
	}
	return r.err
}

func (r *diskRunner) CacheImport(context.Context, string) error { return nil }

func TestBuild_Disk(t *testing.T) {
	for _, format := range []string{FormatRaw, FormatQcow2} {
		runner := &diskRunner{files: []string{"kdeps-kernel", "kdeps-squashfs.img"}}
		b := NewBuilderWithRunner(runner)
		b.Format = format
		b.AssembleDisk = func(_ context.Context, kernel, root, _, gotFormat, out string) error {
			assert.Equal(t, format, gotFormat)
			assert.Equal(t, "kdeps-kernel", filepath.Base(kernel))
			assert.Equal(t, "kdeps-squashfs.img", filepath.Base(root))
			return os.WriteFile(out, []byte("disk"), 0o600)
		}
		out := filepath.Join(t.TempDir(), "app."+format)
		wf := &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "app"}}
		require.NoError(t, b.Build(t.Context(), "app:1", wf, out, false))
		assert.Equal(t, "kernel+squashfs", runner.format, "the root filesystem is on the disk, not in the memory")
		assert.FileExists(t, out)
	}
}

func TestBuildDisk_Errors(t *testing.T) {
	both := []string{"k-kernel", "k-squashfs.img"}
	failing := func(context.Context, string, string, string, string, string) error { return errors.New("no docker") }
	for name, c := range map[string]struct {
		runner *diskRunner
		want   string
	}{
		"linuxkit fails": {&diskRunner{err: errors.New("no image")}, "no image"},
		"no kernel":      {&diskRunner{files: both[1:]}, "*-kernel"},
		"no root":        {&diskRunner{files: both[:1]}, "*-squashfs.img"},
		"disk fails":     {&diskRunner{files: both}, "no docker"},
	} {
		_, err := BuildDisk(t.Context(), c.runner, failing, "c.yml", FormatRaw, "amd64", t.TempDir())
		require.ErrorContains(t, err, c.want, name)
	}
	_, err := findBySuffix(filepath.Join(t.TempDir(), "gone"), "-kernel")
	require.Error(t, err)
}

// assembleDisk mounts one folder in the container and takes the file "disk".
func TestAssembleDisk(t *testing.T) {
	home, in := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })

	run := func(script string) (string, error) {
		kernel, root := filepath.Join(in, "kernel"), filepath.Join(in, "root")
		require.NoError(t, os.WriteFile(kernel, []byte("k"), 0o600))
		require.NoError(t, os.WriteFile(root, []byte("r"), 0o600))
		execCommandContext = func(ctx context.Context, _ string, args ...string) *exec.Cmd {
			work := args[3][:len(args[3])-len(":/work")]
			assert.Contains(t, args, "FORMAT=qcow2")
			assert.FileExists(t, filepath.Join(work, "disk.sh"))
			cmd := exec.CommandContext(ctx, "sh", "-c", script)
			cmd.Dir = work
			return cmd
		}
		out := filepath.Join(in, "out.qcow2")
		return out, assembleDisk(t.Context(), kernel, root, "amd64", FormatQcow2, out)
	}

	out, err := run("cat kernel root.img > disk")
	require.NoError(t, err)
	data, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Equal(t, "kr", string(data))

	_, err = run("echo no network; exit 1")
	require.ErrorContains(t, err, "no network", "the person sees what the container said")
	_, err = run("true")
	require.ErrorContains(t, err, "failed to move the disk image")

	left, err := os.ReadDir(filepath.Join(home, ".cache", "kdeps"))
	require.NoError(t, err)
	assert.Empty(t, left, "no work folder stays")
}

func TestAssembleDisk_MissingInput(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	gone := filepath.Join(t.TempDir(), "gone")
	require.ErrorContains(t, assembleDisk(t.Context(), gone, gone, "amd64", FormatRaw, gone), "failed to move")
}

func TestCreateDiskWorkDir_Errors(t *testing.T) {
	origHome, origTemp := osUserHomeDir, osMkdirTemp
	t.Cleanup(func() { osUserHomeDir, osMkdirTemp = origHome, origTemp })
	home := t.TempDir()
	osUserHomeDir = func() (string, error) { return home, nil }
	osMkdirTemp = func(string, string) (string, error) { return "", errors.New("full") }
	_, err := createDiskWorkDir()
	require.ErrorContains(t, err, "full")

	file := filepath.Join(home, "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	osUserHomeDir = func() (string, error) { return file, nil }
	_, err = createDiskWorkDir()
	require.ErrorContains(t, err, "cache directory")

	osUserHomeDir = func() (string, error) { return "", errors.New("no home") }
	_, err = createDiskWorkDir()
	require.ErrorContains(t, err, "no home")
}

func TestCheckArch(t *testing.T) {
	require.NoError(t, CheckArch(""))
	require.NoError(t, CheckArch(runtime.GOARCH))
	require.ErrorContains(t, CheckArch("riscv64"), "needs a computer with an riscv64 processor")
}
