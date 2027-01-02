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
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/version"

	"github.com/kdeps/kdeps/v3/pkg/nethosts"
)

// PrePackageFlags holds the configuration flags for the prepackage command.
type PrePackageFlags struct {
	Output        string
	Arch          string
	KdepsVersion  string
	IncludeModels bool
}

// archTarget represents a GOOS/GOARCH combination to build a prepackaged binary for.
type archTarget struct {
	GOOS   string
	GOARCH string
}

// allArchTargets lists every OS/arch combination that goreleaser produces.
//
//nolint:gochecknoglobals // immutable target list
var allArchTargets = []archTarget{
	{GOOS: goosLinux, GOARCH: goarchAmd64},
	{GOOS: goosLinux, GOARCH: "arm64"},
	{GOOS: goosDarwin, GOARCH: goarchAmd64},
	{GOOS: goosDarwin, GOARCH: "arm64"},
	{GOOS: goosWindows, GOARCH: goarchAmd64},
}

const (
	// downloadTimeout caps total time for a single release binary download.
	downloadTimeout = 10 * time.Minute
	// maxDownloadBytes limits the response body to avoid excessive memory usage (500 MB).
	maxDownloadBytes = 500 << 20

	goosWindows = "windows"
	goosDarwin  = "darwin"
	goosLinux   = "linux"
	goarchAmd64 = "amd64"
)

// writeTempBinaryCloseFunc closes temp binaries (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var writeTempBinaryCloseFunc = func(f *os.File) error { return f.Close() }

// fetchURLFunc downloads release archives (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var fetchURLFunc = fetchURL

// extractFromZipReaderFunc opens zip archives (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var extractFromZipReaderFunc = zip.NewReader

// extractFromZipEntryOpenFunc opens zip entries (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var extractFromZipEntryOpenFunc = func(f *zip.File) (io.ReadCloser, error) { return f.Open() }

// httpDownloadClient is the HTTP client used for downloading release binaries.
//
//nolint:gochecknoglobals // overridable in tests via HTTPDownloadClient
var httpDownloadClient = &http.Client{
	Timeout:   downloadTimeout,
	Transport: nethosts.Own{},
} //nolint:exhaustruct // only Timeout matters

const prePackageLong = `Bundle a .kdeps package with the entire kdeps runtime into a single executable per architecture.

The produced binaries are fully self-contained - no separate kdeps installation is required.
When executed they automatically detect the embedded .kdeps package and run it.

The binary is for the kind of computer that runs the command. --arch names
another one (linux-amd64, linux-arm64, darwin-amd64, darwin-arm64 or
windows-amd64), or all for a binary of each: kdeps downloads its release for
those.

Examples:
  # For this kind of computer
  kdeps build --to binary myagent-1.0.0.kdeps

  # For another one
  kdeps build --to binary myagent-1.0.0.kdeps --arch windows-amd64

  # For each one
  kdeps build --to binary myagent-1.0.0.kdeps --arch all

  # Write to a custom output directory
  kdeps build --to binary myagent-1.0.0.kdeps --output dist/

  # Use a specific kdeps runtime version as the base
  kdeps build --to binary myagent-1.0.0.kdeps --kdeps-version 2.0.1

  # Pre-bake the chat models (llamafile or GGUF) for fully offline execution
  # (adds ~1-4 GB per model; the binary needs no network on first run)
  kdeps build --to binary myagent-1.0.0.kdeps --include-models

  # Agencies work the same way
  kdeps build --to binary my-agency-1.0.0.kagency --include-models`

// newPrePackageCmd constructs the cobra.Command for "kdeps build --to binary".
func newPrePackageCmd() *cobra.Command {
	kdeps_debug.Log("enter: newPrePackageCmd")
	flags := &PrePackageFlags{}

	cmd := &cobra.Command{
		Use:   "prepackage [.kdeps-file]",
		Short: "Bundle a .kdeps package into standalone executables",
		Long:  prePackageLong,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cobraCmd *cobra.Command, args []string) error {
			args, err := orCurrentPackage(args)
			if err != nil {
				return err
			}
			return PrePackageWithFlags(cobraCmd.Context(), args, flags)
		},
	}

	cmd.Flags().
		StringVarP(&flags.Output, "output", "o", ".", "Output directory for produced binaries")
	cmd.Flags().StringVar(
		&flags.Arch,
		"arch",
		"",
		"Target architecture (e.g. linux-amd64). Default: all architectures.",
	)
	cmd.Flags().StringVar(
		&flags.KdepsVersion,
		"kdeps-version",
		"",
		"The kdeps version to embed (default: version of the running binary)",
	)
	cmd.Flags().BoolVar(
		&flags.IncludeModels,
		"include-models",
		false,
		"Pre-bake chat models (llamafile or GGUF) into the executable (offline-ready, large output)",
	)

	return cmd
}

// validateKdepsInput ensures the prepackage input is an accessible
// .kdeps or .kagency package.
func validateKdepsInput(kdepsFile string) error {
	if !strings.HasSuffix(kdepsFile, ".kdeps") && !strings.HasSuffix(kdepsFile, kagencyExtension) {
		return fmt.Errorf("input must be a .kdeps or .kagency file: %s", kdepsFile)
	}
	if _, err := os.Stat(kdepsFile); err != nil {
		return fmt.Errorf("cannot access package file: %w", err)
	}
	return nil
}

// resolvePrepackageVersion returns the normalised kdeps runtime version for prepackaging.
func resolvePrepackageVersion(versionFlag string) string {
	ver := versionFlag
	if ver == "" {
		ver = version.Version
	}
	return strings.TrimPrefix(ver, "v")
}

// resolvePrepackageName determines the output package name from workflow metadata.
func resolvePrepackageName(kdepsFile string) string {
	pkgName, err := getPackageName(kdepsFile)
	if err == nil {
		return pkgName
	}
	base := filepath.Base(kdepsFile)
	pkgName = strings.TrimSuffix(base, ".kdeps")
	fmt.Fprintf(os.Stderr,
		"Warning: could not parse workflow metadata (%v); using filename %q as package name\n",
		err, pkgName)
	return pkgName
}

// buildPrepackageTarget produces a single prepackaged binary for one arch target.
