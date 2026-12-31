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
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	kdepsmanifest "github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// installWorkflowOrAgency installs the unpacked package as
// ~/.kdeps/agents/<name>/.
func installWorkflowOrAgency(cmd *cobra.Command, manifest *domain.KdepsPkg, srcDir, version string) error {
	kdeps_debug.Log("enter: installWorkflowOrAgency")
	agentsDir, err := kdepsAgentsDir()
	if err != nil {
		return err
	}

	destDir := cmp.Or(manifest.Replaces, filepath.Join(agentsDir, manifest.Name))
	if _, statErr := os.Stat(destDir); statErr == nil && manifest.Replaces == "" {
		return errors.New(notices.Text("install.installed", "name", manifest.Name,
			"version", readReceipt(destDir).Version, "dir", destDir))
	}
	result, err := placePackage(manifest, srcDir, destDir, version)
	if err != nil {
		return fmt.Errorf("install into %s: %w", destDir, err)
	}
	if manifest.Replaces != "" {
		printUpgraded(cmd.OutOrStdout(), manifest, version, result)
		printBoughtNotice(cmd.OutOrStdout(), manifest, destDir)
		return nil
	}

	w := cmd.OutOrStdout()
	fmt.Fprintln(w)
	fmt.Fprintf(w, "✓ Installed %s (%s) @%s\n", manifest.Name, manifest.Type, version)
	if manifest.Description != "" {
		fmt.Fprintf(w, "  %s\n", manifest.Description)
	}
	printPackageTokens(w, destDir)
	printBoughtNotice(w, manifest, destDir)
	printAgentNextSteps(w, manifest.Name, destDir)
	return nil
}

// printUpgraded says which version replaced which, and what happened to the
// files of the user.
func printUpgraded(w io.Writer, pkg *domain.KdepsPkg, version string, result placeResult) {
	name := pkg.Name
	if result.previous == version && result.same {
		fmt.Fprintln(w, notices.Text("upgrade.unchanged",
			"name", name, "version", version, "source", strings.TrimPrefix(pkg.Source, githubSourcePrefix)))
		return
	}
	if result.previous == version {
		fmt.Fprintf(w, "✓ Installed %s %s again\n", name, version)
	} else {
		fmt.Fprintf(w, "✓ Upgraded %s %s -> %s\n", name, cmp.Or(result.previous, "(no version)"), version)
	}
	result.print(w)
}

// kdepsAgentsDir returns the directory where agents are installed.
// Override with $KDEPS_AGENTS_DIR; default is ~/.kdeps/agents/.
func kdepsAgentsDir() (string, error) {
	kdeps_debug.Log("enter: kdepsAgentsDir")
	if d := os.Getenv("KDEPS_AGENTS_DIR"); d != "" {
		return d, nil
	}
	home, err := userHomeDirFunc()
	if err != nil {
		return "", fmt.Errorf("could not determine home directory: %w", err)
	}
	return filepath.Join(home, ".kdeps", "agents"), nil
}

// installRegistryComponent installs the unpacked package into the components
// directory, in place of the one there.
func installRegistryComponent(cmd *cobra.Command, manifest *domain.KdepsPkg, srcDir, version string) error {
	kdeps_debug.Log("enter: installRegistryComponent")
	compDir, err := componentInstallDir()
	if err != nil {
		return err
	}
	// Prefer ./components/ if inside a kdeps project.
	if kdepsmanifest.IsProjectDir(".") {
		compDir = filepath.Join(".", "components")
	}

	destDir := cmp.Or(manifest.Replaces, filepath.Join(compDir, manifest.Name))
	_, statErr := os.Stat(destDir)
	result, err := placePackage(manifest, srcDir, destDir, version)
	if err != nil {
		return fmt.Errorf("install into %s: %w", destDir, err)
	}
	if statErr == nil {
		printUpgraded(cmd.OutOrStdout(), manifest, version, result)
		printBoughtNotice(cmd.OutOrStdout(), manifest, destDir)
		return nil
	}

	w := cmd.OutOrStdout()
	fmt.Fprintln(w)
	fmt.Fprintf(w, "✓ Component %s @%s installed to %s\n", manifest.Name, version, destDir)
	if manifest.Description != "" {
		fmt.Fprintf(w, "  %s\n", manifest.Description)
	}
	printPackageTokens(w, destDir)
	printBoughtNotice(w, manifest, destDir)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage in your workflow:")
	inputs, _ := componentInputs(destDir)
	for line := range strings.Lines(componentUsage(manifest.Name, inputs)) {
		fmt.Fprint(w, "  "+line)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Documentation: kdeps info %s\n", manifest.Name)
	return nil
}

// extractToTempDir extracts the whole archive into a fresh temp directory and
// returns it with a cleanup func.
func extractToTempDir(archivePath string) (string, func(), error) {
	kdeps_debug.Log("enter: extractToTempDir")
	tmp, err := osMkdirTempInstallFunc("", "kdeps-install-*")
	if err != nil {
		return "", nil, fmt.Errorf("create temp dir: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(tmp) }
	if extractErr := extractArchive(archivePath, tmp); extractErr != nil {
		cleanup()
		return "", nil, extractErr
	}
	return tmp, cleanup, nil
}

// findPackageDir locates, within root, the directory of the package whose
// manifest name matches wantName. When wantName is empty it returns the sole
// package. Handles monorepo archives (e.g. a whole-repo GitHub tarball) that
// contain many kdeps.pkg.yaml manifests.
func findPackageDir(root, wantName string) (string, *domain.KdepsPkg, error) {
	kdeps_debug.Log("enter: findPackageDir")
	all, walkErr := pkgManifests(root)
	if walkErr != nil {
		return "", nil, fmt.Errorf("scan archive: %w", walkErr)
	}
	if f := pickPackage(all, wantName); f != nil {
		return f.dir, f.pkg, nil
	}
	// A package needs no kdeps.pkg.yaml: its project file names it.
	if f := pickPackage(projectPackages(root), wantName); f != nil {
		return f.dir, f.pkg, nil
	}
	switch {
	case wantName != "":
		return "", nil, fmt.Errorf("package %q not found in archive", wantName)
	case len(all) == 0:
		return "", nil, fmt.Errorf("the archive is not a kdeps package: %w", kdepsmanifest.ErrNoProject)
	default:
		return "", nil, errors.New("archive contains multiple packages; install a specific one")
	}
}

// fillFromProject adds to m what its kdeps.pkg.yaml leaves out and the
// project file of dir has.
func fillFromProject(m *domain.KdepsPkg, dir string) {
	p, err := kdepsmanifest.Project(dir)
	if err != nil {
		return
	}
	for _, f := range []struct {
		to   *string
		from string
	}{{&m.Name, p.Name}, {&m.Version, p.Version}, {&m.Type, p.Type}, {&m.Description, p.Description}} {
		if *f.to == "" {
			*f.to = f.from
		}
	}
}

// foundPackage is a package and its folder in an unpacked archive.
type foundPackage struct {
	dir string
	pkg *domain.KdepsPkg
}

// pickPackage is the package named wantName, else the only one, else nil.
func pickPackage(all []foundPackage, wantName string) *foundPackage {
	for i := range all {
		if wantName != "" && all[i].pkg.Name == wantName {
			return &all[i]
		}
	}
	if len(all) == 1 {
		return &all[0]
	}
	return nil
}

// pkgManifests finds the packages of an archive that have a kdeps.pkg.yaml.
// It skips a manifest that it cannot read.
func pkgManifests(root string) ([]foundPackage, error) {
	var all []foundPackage
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (d.Name() != manifestFileName && d.Name() != "kdeps.pkg.yml") {
			return nil
		}
		data, readErr := os.ReadFile(p) //nolint:gosec // p is under the extracted temp root
		if readErr != nil {
			return nil //nolint:nilerr // skip an unreadable manifest, keep scanning
		}
		m, parseErr := domain.ParseKdepsPkgFromBytes(data)
		if parseErr != nil || m == nil {
			return nil //nolint:nilerr // skip an invalid manifest, keep scanning
		}
		fillFromProject(m, filepath.Dir(p))
		all = append(all, foundPackage{filepath.Dir(p), m})
		return nil
	})
	return all, err
}

// projectPackages finds the packages of an archive by their project files.
// It does not look inside a project, whose agents and components are parts
// of it.
func projectPackages(root string) []foundPackage {
	kdeps_debug.Log("enter: projectPackages")
	var all []foundPackage
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if d == nil || !d.IsDir() {
			return err
		}
		m := &domain.KdepsPkg{}
		if fillFromProject(m, p); m.Type == "" {
			return nil
		}
		all = append(all, foundPackage{p, m})
		return fs.SkipDir
	})
	return all
}
