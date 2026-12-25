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
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/fileflow"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

	"github.com/kdeps/kdeps/v3/pkg/nethosts"
)

const linuxkitExecutableMode = 0o700

//nolint:gochecknoglobals // test-replaceable
var httpClientDo = (&http.Client{Transport: nethosts.Own{}}).Do

//nolint:gochecknoglobals // test-replaceable
var execCommandContext = exec.CommandContext

//nolint:gochecknoglobals // test-replaceable
var execLookPath = exec.LookPath

//nolint:gochecknoglobals // test-replaceable
var (
	osUserHomeDir = os.UserHomeDir
	osChmod       = os.Chmod
)

const (
	linuxkitVersion = "v1.8.2"
	linuxkitBaseURL = "https://github.com/linuxkit/linuxkit/releases/download"
)

// LinuxKitRunner executes linuxkit CLI commands.
type LinuxKitRunner interface {
	Build(ctx context.Context, configPath, format, arch, outputDir, size string) error
	CacheImport(ctx context.Context, tarPath string) error
}

// DefaultLinuxKitRunner runs the actual linuxkit binary.
type DefaultLinuxKitRunner struct {
	BinaryPath string
}

func (r *DefaultLinuxKitRunner) runCommand(ctx context.Context, op string, args ...string) error {
	cmd := execCommandContext(ctx, r.BinaryPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Fprintf(os.Stdout, "Running: linuxkit %v\n", args)

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("linuxkit %s failed: %w", op, err)
	}
	return nil
}

// Build runs "linuxkit build" with the given config, format, architecture, and output directory.
// Images must be pre-imported into linuxkit's cache via CacheImport before building.
// Standard LinuxKit images (kernel, init, etc.) are pulled from Docker Hub automatically.
// If size is non-empty it is passed as --size (e.g. "4096M") to override the default 1024M.
func (r *DefaultLinuxKitRunner) Build(
	ctx context.Context,
	configPath, format, arch, outputDir, size string,
) error {
	kdeps_debug.Log("enter: Build")
	args := []string{"build", "--docker", "--format", format, "--arch", arch, "--dir", outputDir}
	if size != "" {
		args = append(args, "--size", size)
	}
	args = append(args, configPath)
	return r.runCommand(ctx, "build", args...)
}

// CacheImport imports a Docker image tar into linuxkit's local cache.
func (r *DefaultLinuxKitRunner) CacheImport(ctx context.Context, tarPath string) error {
	kdeps_debug.Log("enter: CacheImport")
	return r.runCommand(ctx, "cache import", "cache", "import", tarPath)
}

// EnsureLinuxKit locates or downloads the linuxkit binary.
// Search order: PATH → cache dir → download from GitHub releases.
func EnsureLinuxKit(ctx context.Context) (string, error) {
	kdeps_debug.Log("enter: EnsureLinuxKit")
	if path, err := execLookPath("linuxkit"); err == nil {
		return path, nil
	}

	cacheDir, err := linuxkitCacheDir()
	if err != nil {
		return "", err
	}

	cachedBinary := filepath.Join(cacheDir, fmt.Sprintf("linuxkit-%s", linuxkitVersion))
	if info, statErr := os.Stat(cachedBinary); statErr == nil && !info.IsDir() {
		return cachedBinary, nil
	}

	return downloadLinuxKit(ctx, cacheDir, cachedBinary)
}

func downloadLinuxKit(ctx context.Context, cacheDir, cachedBinary string) (string, error) {
	fmt.Fprintf(os.Stdout, "Downloading linuxkit %s...\n", linuxkitVersion)

	downloadURL := LinuxKitDownloadURL()

	if mkdirErr := os.MkdirAll(cacheDir, 0750); mkdirErr != nil {
		return "", fmt.Errorf("failed to create cache directory: %w", mkdirErr)
	}

	if dlErr := downloadFile(ctx, downloadURL, cachedBinary); dlErr != nil {
		return "", fmt.Errorf(
			"failed to download linuxkit: %w\nInstall manually: go install github.com/linuxkit/linuxkit/src/cmd/linuxkit@latest",
			dlErr,
		)
	}

	if chmodErr := osChmod(cachedBinary, linuxkitExecutableMode); chmodErr != nil {
		return "", fmt.Errorf("failed to make linuxkit executable: %w", chmodErr)
	}

	fmt.Fprintf(os.Stdout, "LinuxKit %s installed to %s\n", linuxkitVersion, cachedBinary)
	return cachedBinary, nil
}

func linuxkitCacheDir() (string, error) {
	kdeps_debug.Log("enter: linuxkitCacheDir")
	home, err := osUserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	return filepath.Join(home, ".cache", "kdeps", "linuxkit"), nil
}

// LinuxKitDownloadURL returns the download URL for the linuxkit binary.
func LinuxKitDownloadURL() string {
	kdeps_debug.Log("enter: LinuxKitDownloadURL")
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	return fmt.Sprintf("%s/%s/linuxkit-%s-%s", linuxkitBaseURL, linuxkitVersion, goos, goarch)
}

func downloadFile(ctx context.Context, url, dest string) error {
	kdeps_debug.Log("enter: downloadFile")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := httpClientDo(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed: HTTP %d from %s", resp.StatusCode, url)
	}

	tmpFile := dest + ".tmp"

	out, err := os.Create(tmpFile)
	if err != nil {
		return err
	}

	_, err = io.Copy(out, resp.Body)
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		_ = os.Remove(tmpFile)
		return err
	}

	if _, renameErr := fileflow.Replace(tmpFile, dest); renameErr != nil {
		_ = os.Remove(tmpFile)
		return renameErr
	}

	return nil
}
