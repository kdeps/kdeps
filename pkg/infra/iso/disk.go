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
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/afero"
	"github.com/spf13/fileflow"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// DiskAssembleFunc writes a disk image of format (raw or qcow2) to outputPath
// from a kernel and a squashfs root filesystem.
type DiskAssembleFunc func(ctx context.Context, kernelPath, rootPath, arch, format, outputPath string) error

// IsDiskFormat reports whether format is a disk image, not an ISO.
func IsDiskFormat(format string) bool {
	return format == FormatRaw || format == FormatQcow2
}

// CheckArch refuses a processor that is not the one of this computer. The
// Docker image inside has the programs for the processor that built it.
func CheckArch(arch string) error {
	if arch == "" || arch == runtime.GOARCH {
		return nil
	}
	return fmt.Errorf("--arch %s needs a computer with an %s processor: this one is %s, and so is the Docker image "+
		"that goes inside. Run the same command there, or on a GitHub runner (ubuntu-24.04-arm is arm64)",
		arch, arch, runtime.GOARCH)
}

// BuildDisk makes a disk image from the LinuxKit config at configPath, in
// buildDir, and returns its path. LinuxKit makes the kernel and the root
// filesystem. kdeps puts them on a disk that starts with BIOS and with UEFI.
// The root filesystem stays on the disk: in an initrd, as in the disk formats
// of LinuxKit, the whole agent would have to fit in the memory.
func BuildDisk(
	ctx context.Context,
	runner LinuxKitRunner,
	assemble DiskAssembleFunc,
	configPath, format, arch, buildDir string,
) (string, error) {
	kdeps_debug.Log("enter: BuildDisk")
	if assemble == nil {
		assemble = assembleDisk
	}
	if err := runner.Build(ctx, configPath, "kernel+squashfs", arch, buildDir, ""); err != nil {
		return "", fmt.Errorf("linuxkit could not make the kernel and the root filesystem: %w", err)
	}
	kernel, err := findBySuffix(buildDir, "-kernel")
	if err != nil {
		return "", err
	}
	root, err := findBySuffix(buildDir, "-squashfs.img")
	if err != nil {
		return "", err
	}
	out := filepath.Join(buildDir, "disk"+GetFormatExtension(format))
	if err = assemble(ctx, kernel, root, arch, format, out); err != nil {
		return "", err
	}
	return out, nil
}

// findBySuffix returns the file in dir whose name ends with suffix.
func findBySuffix(dir, suffix string) (string, error) {
	entries, err := afero.ReadDir(AppFS, dir)
	if err != nil {
		return "", fmt.Errorf("failed to read build directory: %w", err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), suffix) {
			return filepath.Join(dir, entry.Name()), nil
		}
	}
	return "", fmt.Errorf("linuxkit made no *%s file in %s", suffix, dir)
}

// createDiskWorkDir makes a folder in the home directory: Docker Desktop
// shares it with containers, but not every temporary folder.
func createDiskWorkDir() (string, error) {
	home, err := osUserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	cacheDir := filepath.Join(home, ".cache", "kdeps")
	if mkdirErr := AppFS.MkdirAll(cacheDir, 0o750); mkdirErr != nil {
		return "", fmt.Errorf("failed to create cache directory: %w", mkdirErr)
	}
	workDir, err := osMkdirTemp(cacheDir, "disk-*")
	if err != nil {
		return "", fmt.Errorf("failed to create work directory: %w", err)
	}
	return workDir, nil
}

// assembleDisk runs the disk script in a container: the computer of the
// person needs Docker only.
func assembleDisk(ctx context.Context, kernelPath, rootPath, arch, format, outputPath string) error {
	kdeps_debug.Log("enter: assembleDisk")
	workDir, err := createDiskWorkDir()
	if err != nil {
		return err
	}
	defer AppFS.RemoveAll(workDir) //nolint:errcheck // cleanup-only deferred call

	for name, src := range map[string]string{"kernel": kernelPath, "root.img": rootPath} {
		if moveErr := moveFile(src, filepath.Join(workDir, name)); moveErr != nil {
			return fmt.Errorf("failed to move %s: %w", filepath.Base(src), moveErr)
		}
	}
	script := filepath.Join(workDir, "disk.sh")
	if writeErr := afero.WriteFile(AppFS, script, []byte(diskScript), 0o600); writeErr != nil {
		return fmt.Errorf("failed to write the disk script: %w", writeErr)
	}

	fmt.Fprintln(os.Stdout, "Making the disk image...")
	cmd := execCommandContext(ctx, "docker", "run", "--rm",
		"-v", workDir+":/work",
		"-e", "ARCH="+arch, "-e", "FORMAT="+format, "-e", "CMDLINE="+KernelCmdline(arch),
		"--entrypoint", "sh", diskToolsImage, "/work/disk.sh")
	log, runErr := cmd.CombinedOutput()
	if runErr != nil {
		return fmt.Errorf("could not make the disk image: %w\n%s", runErr, log)
	}
	if moveErr := moveFile(filepath.Join(workDir, "disk"), outputPath); moveErr != nil {
		return fmt.Errorf("failed to move the disk image: %w", moveErr)
	}
	return nil
}

// moveFile renames src to dst, or copies it when they are on two disks.
func moveFile(src, dst string) error {
	if _, err := fileflow.Replace(src, dst); err != nil {
		return err
	}
	return nil
}
