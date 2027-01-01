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

package cmd

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// githubArchive matches a GitHub release archive URL: owner/repo and the tag.
var githubArchive = regexp.MustCompile(
	`^https://(?:github\.com/([^/]+/[^/]+)/archive/refs/tags/|codeload\.github\.com/([^/]+/[^/]+)/tar\.gz/refs/tags/)` +
		`([^/]+?)(?:\.tar\.gz)?$`)

// githubTag matches the other ways to name a release: owner/repo@tag, and
// the page of a tag or a release.
var githubTag = regexp.MustCompile(
	`^(?:github:)?([\w.-]+/[\w.-]+)@([^@\s]+)$|^https://github\.com/([^/]+/[^/]+)/(?:releases/tag|tree)/([^?#]+?)/?$`)

// releaseArchiveURL is the archive URL of the release ref names. Any other
// ref is returned as it is.
func releaseArchiveURL(ref string) string {
	m := githubTag.FindStringSubmatch(ref)
	if m == nil {
		return ref
	}
	return "https://github.com/" + m[1] + m[3] + "/archive/refs/tags/" + m[2] + m[4] + ".tar.gz"
}

// newRegistryCreateCmd is kdeps publish: write a formula for a package archive.
func newRegistryCreateCmd() *cobra.Command {
	kdeps_debug.Log("enter: newRegistryCreateCmd")
	var noFetch bool
	c := &cobra.Command{
		Use:   "create OWNER/REPO@TAG | URL",
		Short: "Write a formula for a package release",
		Long: `Write a formula for a release on GitHub, or for the package archive at URL,
and print it.

kdeps downloads the archive, computes its sha256, and reads the name, version
and description under metadata: in the project file (workflow.yaml,
agency.yaml or component.yaml). A kdeps.pkg.yaml beside it is optional: it
adds license: and tags:. --no-fetch skips the download: the name and version
come from the release, and sha256 and type stay empty for you to fill in.

Add the formula as formulas/<name>.yaml to a registry: open a pull request
to kdeps/registry, or commit it to a registry of your own.

Examples:
  kdeps publish acme/invoice-bot@v1.2.0
  kdeps publish https://github.com/acme/invoice-bot/archive/refs/tags/v1.2.0.tar.gz
  kdeps publish --no-fetch https://github.com/acme/invoice-bot/archive/refs/tags/v1.2.0.tar.gz`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCreate(cmd, args[0], noFetch)
		},
	}
	c.Flags().BoolVar(&noFetch, "no-fetch", false, "do not download the archive; leave sha256 and type empty")
	return c
}

// runCreate prints the formula of the release or the archive that ref names.
func runCreate(cmd *cobra.Command, ref string, noFetch bool) error {
	f, err := createFormula(releaseArchiveURL(ref), noFetch)
	if err != nil {
		return err
	}
	w := cmd.ErrOrStderr()
	if !noFetch {
		warnFormula(w, f)
	}
	text, err := printFormulaYAML(cmd.OutOrStdout(), f)
	if err != nil {
		return err
	}
	if noFetch {
		fmt.Fprintln(w, notices.Text("publish.next_no_fetch", "name", f.Name))
		return nil
	}
	fmt.Fprintln(w)
	printPublishNext(processParent(cmd.Context()), w, f, text)
	return nil
}

// createFormula builds the formula for the archive at rawURL.
func createFormula(rawURL string, noFetch bool) (formulas.Formula, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return formulas.Formula{}, fmt.Errorf(
			"%q is not an http(s) archive URL, and not OWNER/REPO@TAG", rawURL)
	}
	f := formulas.Formula{Tarball: rawURL}
	if m := githubArchive.FindStringSubmatch(rawURL); m != nil {
		f.GitHub = m[1] + m[2]
		f.Name = f.GitHub[strings.Index(f.GitHub, "/")+1:]
		f.Version = strings.TrimPrefix(m[3], "v")
	}
	if noFetch {
		if f.Name == "" {
			return f, errors.New(
				"--no-fetch needs a GitHub release URL (.../archive/refs/tags/<tag>.tar.gz) to name the package",
			)
		}
		return f, nil
	}
	return fetchFormula(f)
}

// fetchFormula downloads f.Tarball, hashes it, and reads its manifest.
func fetchFormula(f formulas.Formula) (formulas.Formula, error) {
	dir, err := os.MkdirTemp("", "kdeps-create-*")
	if err != nil {
		return f, err
	}
	defer os.RemoveAll(dir)
	archive := filepath.Join(dir, "package.tar.gz")
	if err = releaseDownloadError(downloadArchive(f.Tarball, archive), f.Tarball); err != nil {
		return f, fmt.Errorf("download %s: %w", f.Tarball, err)
	}
	if f.SHA256, err = fileSHA256(archive); err != nil {
		return f, err
	}
	out := filepath.Join(dir, "x")
	if err = extractArchive(archive, out); err != nil {
		return f, err
	}
	m, err := loadArchiveManifest(out)
	if err != nil {
		return f, err
	}
	if m.Version == "" {
		m.Version = f.Version // the release tag
	}
	if err = manifest.Validate(m); err != nil {
		return f, err
	}
	if !manifest.ValidName(m.Name) {
		return f, fmt.Errorf("%q cannot name a package: use letters, digits, '.', '_' and '-'", m.Name)
	}
	f.Name, f.Version, f.Type = m.Name, m.Version, m.Type
	f.Description, f.Tags, f.License = m.Description, m.Tags, m.License
	return f, nil
}

// warnFormula says what a reviewer of the formula would ask for.
func warnFormula(w io.Writer, f formulas.Formula) {
	if m := githubArchive.FindStringSubmatch(f.Tarball); m != nil && strings.TrimPrefix(m[3], "v") != f.Version {
		fmt.Fprintf(w, "warning: the tag is %s, but the version of the package is %s. "+
			"Change the version in the project file and tag again.\n", m[3], f.Version)
	}
	if f.Description == "" {
		fmt.Fprintln(w, "warning: the package has no description: kdeps search shows an empty line. "+
			"Set metadata.description in the project file.")
	}
}

// loadArchiveManifest describes the package at the archive root, or in its
// single top folder (a GitHub archive has one). macOS tar also writes
// AppleDouble files (._name); those are not part of the package.
func loadArchiveManifest(root string) (*manifest.Manifest, error) {
	m, err := manifest.Package(root)
	if !errors.Is(err, manifest.ErrNoProject) {
		return m, err
	}
	entries, _ := os.ReadDir(root)
	var dirs []os.DirEntry
	for _, e := range entries {
		if !archiveMeta(e.Name()) {
			dirs = append(dirs, e)
		}
	}
	if len(dirs) == 1 && dirs[0].IsDir() {
		m, err = manifest.Package(filepath.Join(root, dirs[0].Name()))
	}
	if errors.Is(err, manifest.ErrNoProject) {
		return nil, fmt.Errorf("the archive is not a kdeps package: its top folder has %w", err)
	}
	return m, err
}

// archiveMeta is a macOS tar extra, not a package file.
func archiveMeta(name string) bool {
	base := filepath.Base(name)
	return base == "__MACOSX" || base == ".DS_Store" || strings.HasPrefix(base, "._")
}

func fileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	h := sha256.New()
	if _, err = io.Copy(h, file); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// printFormulaYAML prints f with a comment that says where it goes, and
// returns its YAML.
func printFormulaYAML(w io.Writer, f formulas.Formula) (string, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2) //nolint:mnd // YAML indent
	if err := enc.Encode(f); err != nil {
		return "", fmt.Errorf("encode formula: %w", err)
	}
	fmt.Fprintf(w, "# Save as formulas/%s.yaml in a registry\n\n", f.Name)
	_, err := w.Write(buf.Bytes())
	return buf.String(), err
}
