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
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/license"
	"github.com/kdeps/kdeps/v3/pkg/registry/mirror"
)

// mirrorRegistries is the registries kdeps mirror copies (test-replaceable).
//
//nolint:gochecknoglobals // test hook
var mirrorRegistries = func() ([]string, error) {
	src, err := formulas.Configured()
	if err != nil {
		return nil, err
	}
	return src.Registries, nil
}

// mirrorAssetClient downloads the kdeps assets index and files
// (test-replaceable).
//
//nolint:gochecknoglobals // test hook
var mirrorAssetClient = assets.NewClient

// newRegistryMirrorCmd is kdeps mirror: copy everything kdeps installs into
// one folder, for machines without the internet.
func newRegistryMirrorCmd() *cobra.Command {
	kdeps_debug.Log("enter: newRegistryMirrorCmd")
	var skipAssets bool
	c := &cobra.Command{
		Use: "mirror DIR",
		Example: `  kdeps mirror ./kdeps-mirror
  kdeps mirror ./kdeps-mirror --skip-assets`,
		Short: "Copy the registries, their packages and the kdeps assets into a folder for offline installs",
		Long: `Copy everything kdeps installs into DIR: the index of every registry
(kdeps/registry and the registries: list in ~/.kdeps/config.yaml), every
package archive the formulas name, every version of every kdeps asset, and
PyBot, the model of a new project. Other local models are not in it: copy
their files from ~/.kdeps/models.

Run it again to bring the mirror up to date: files already there with the
right checksum are not downloaded again.

On a machine without the internet, point kdeps at the copy, as a folder or
served by any web server:

  export KDEPS_REGISTRY_MIRROR=/mnt/kdeps-mirror      # or https://mirror.internal/kdeps
  kdeps upgrade --check
  kdeps install invoice-extractor

Package archives are checked against the sha256 in their formula, from the
mirror as from the internet.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRegistryMirror(processParent(cmd.Context()), cmd.OutOrStdout(), args[0], !skipAssets)
		},
	}
	c.Flags().BoolVar(&skipAssets, "skip-assets", false, "copy the registries and packages only")
	return c
}

// mirrorWorkers is how many asset files kdeps mirror downloads at once.
const mirrorWorkers = 8

// mirrorProgressLines is about how many progress lines the asset copy prints.
const mirrorProgressLines = 10

// mirrorStats counts what one kdeps mirror run did.
type mirrorStats struct {
	downloaded, kept, skipped int
}

func (s mirrorStats) String() string {
	return fmt.Sprintf("%d downloaded, %d already there, %d skipped", s.downloaded, s.kept, s.skipped)
}

// runRegistryMirror writes the mirror into dir and reports each part.
func runRegistryMirror(ctx context.Context, out io.Writer, dir string, withAssets bool) error {
	kdeps_debug.Log("enter: runRegistryMirror")
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if mirror.BaseOf(abs) == mirror.Base() {
		return fmt.Errorf("%s is the mirror %s reads from; unset it to update this mirror", dir, mirror.Env)
	}
	regs, err := mirrorRegistries()
	if err != nil {
		return err
	}
	var errs []error
	var pkgs mirrorStats
	for _, reg := range regs {
		if regErr := mirrorRegistry(ctx, out, abs, reg, &pkgs); regErr != nil {
			errs = append(errs, regErr)
		}
	}
	fmt.Fprintf(out, "Packages: %s\n", pkgs)
	if withAssets {
		st, assetErr := mirrorAssets(ctx, out, abs)
		if assetErr != nil {
			errs = append(errs, assetErr)
		}
		fmt.Fprintf(out, "Assets: %s\n", st)
		models, pybotErr := mirrorPybot(out, abs)
		if pybotErr != nil {
			errs = append(errs, fmt.Errorf("PyBot: %w", pybotErr))
		}
		fmt.Fprintf(out, "PyBot: %s\n", models)
	}
	if err = errors.Join(errs...); err != nil {
		return fmt.Errorf("mirror %s is incomplete: %w", dir, err)
	}
	fmt.Fprintf(out, "Mirror ready. On the offline machine: export %s=%s\n", mirror.Env, abs)
	return nil
}

// mirrorRegistry copies registry's index archive and the package archive of
// each of its formulas.
func mirrorRegistry(ctx context.Context, out io.Writer, dir, reg string, st *mirrorStats) error {
	archive := filepath.Join(dir, filepath.FromSlash(mirror.ArchivePath(reg)))
	if err := mirrorDownload(ctx, formulas.ArchiveURL(reg), archive); err != nil {
		return fmt.Errorf("registry %s: %w", reg, err)
	}
	fs, err := mirrorFormulas(reg, archive)
	if err != nil {
		return fmt.Errorf("registry %s: %w", reg, err)
	}
	fmt.Fprintf(out, "%s: %d formulas\n", reg, len(fs))
	var errs []error
	for _, f := range fs {
		// Resources are built in; asset formulas come with the assets.
		if f.Tarball == "" || f.Type == assets.ResourcePackageType || formulaAssetID(f) != "" {
			continue
		}
		if f.SHA256 == "" {
			fmt.Fprintf(out, "  skipped %s: its formula has no sha256 to check it by\n", f.Name)
			st.skipped++
			continue
		}
		dst := filepath.Join(dir, filepath.FromSlash(mirror.PackagePath(f.SHA256)))
		if verifySHA256(dst, f.SHA256) == nil {
			st.kept++
			continue
		}
		if pkgErr := mirrorPackage(f, dst); pkgErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f.Name, pkgErr))
			continue
		}
		st.downloaded++
	}
	return errors.Join(errs...)
}

// mirrorFormulas reads the formulas of a registry archive on disk.
func mirrorFormulas(reg, archive string) ([]formulas.Formula, error) {
	f, err := os.Open(archive)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	root, err := os.MkdirTemp("", "kdeps-mirror-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(root)
	if err = formulas.FromArchive(root, reg, f); err != nil {
		return nil, err
	}
	return formulas.Load(root, reg)
}

// mirrorPackage downloads f's archive to dst, checked against its sha256.
func mirrorPackage(f formulas.Formula, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	part := dst + ".part"
	defer os.Remove(part)
	// A mirror holds the archive the seller uploaded, with no buyer's mark.
	defer os.Remove(license.MarkPath(part))
	if err := downloadArchiveFunc(f.Tarball, part); err != nil {
		return err
	}
	if err := verifySHA256(part, f.SHA256); err != nil {
		return err
	}
	return os.Rename(part, dst)
}

// mirrorPybot copies PyBot, the model of a chat that names none, for each
// version of its asset in the mirror. It goes where package archives go, by
// its checksum.
func mirrorPybot(out io.Writer, dir string) (mirrorStats, error) {
	var st mirrorStats
	files, err := filepath.Glob(filepath.Join(dir, mirror.AssetsDir, "models", "pybot", "*.yaml"))
	if err != nil {
		return st, err
	}
	var errs []error
	seen := map[string]bool{}
	for _, file := range files {
		data, readErr := os.ReadFile(file)
		if readErr != nil {
			errs = append(errs, readErr)
			continue
		}
		url, sum, specErr := llm.PybotDownload(data)
		if specErr != nil || seen[sum] {
			continue // An old version of the asset with another layout, or the same PyBot.
		}
		seen[sum] = true
		dst := filepath.Join(dir, filepath.FromSlash(mirror.PackagePath(sum)))
		if verifySHA256(dst, sum) == nil {
			st.kept++
			continue
		}
		fmt.Fprintln(out, "Copying PyBot, the model of a new project (14 MB)...")
		if dlErr := mirrorPackage(formulas.Formula{Name: "pybot", Tarball: url, SHA256: sum}, dst); dlErr != nil {
			errs = append(errs, dlErr)
			continue
		}
		st.downloaded++
	}
	return st, errors.Join(errs...)
}

// mirrorDownload writes the body of url to dst, replacing it whole.
func mirrorDownload(ctx context.Context, url, dst string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := formulas.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned %s", url, resp.Status)
	}
	if err = os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	part := dst + ".part"
	defer os.Remove(part)
	w, err := os.Create(part)
	if err != nil {
		return err
	}
	if _, err = io.Copy(w, resp.Body); err != nil {
		_ = w.Close()
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	return os.Rename(part, dst)
}

// mirrorAssetJob is one asset file that the mirror does not have yet.
type mirrorAssetJob struct {
	id  string
	v   assets.IndexVersion
	dst string
}

// missingAssets lists the asset files of idx that root does not hold, and
// counts the ones that it does.
func missingAssets(idx assets.Index, root string) ([]mirrorAssetJob, int) {
	ids := make([]string, 0, len(idx.Items))
	for id := range idx.Items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var jobs []mirrorAssetJob
	kept := 0
	for _, id := range ids {
		for _, v := range idx.Items[id].Versions {
			dst := filepath.Join(root, filepath.FromSlash(assets.PublishedPath(id, v.Version)))
			if data, err := os.ReadFile(dst); err == nil && assets.Sum(data) == v.SHA256 {
				kept++
				continue
			}
			jobs = append(jobs, mirrorAssetJob{id, v, dst})
		}
	}
	return jobs, kept
}

// mirrorAssets copies the assets index and every published version of every
// asset into dir/assets, laid out as KDEPS_ASSETS_URL expects.
func mirrorAssets(ctx context.Context, out io.Writer, dir string) (mirrorStats, error) {
	var st mirrorStats
	c := mirrorAssetClient()
	idx, err := c.Index(ctx)
	if err != nil {
		return st, err
	}
	root := filepath.Join(dir, mirror.AssetsDir)
	jobs, kept := missingAssets(idx, root)
	st.kept = kept
	if len(jobs) > 0 {
		fmt.Fprintf(out, "Copying %d asset files...\n", len(jobs))
	}
	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		errs []error
		done int
		sem  = make(chan struct{}, mirrorWorkers)
	)
	for _, j := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			data, fileErr := c.File(ctx, j.id, j.v)
			if fileErr == nil {
				fileErr = writeMirrorFile(j.dst, data)
			}
			mu.Lock()
			defer mu.Unlock()
			// About ten lines in all: a first copy takes minutes.
			if done++; done%max(len(jobs)/mirrorProgressLines, 1) == 0 && len(jobs) > mirrorProgressLines {
				fmt.Fprintf(out, "  %d of %d\n", done, len(jobs))
			}
			if fileErr != nil {
				errs = append(errs, fileErr)
				return
			}
			st.downloaded++
		}()
	}
	wg.Wait()
	// The index goes last: an interrupted run leaves the previous index.
	if err = os.MkdirAll(root, 0o750); err == nil {
		err = assets.WriteIndex(root, idx)
	}
	return st, errors.Join(append(errs, err)...)
}

func writeMirrorFile(dst string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644) //nolint:gosec // a mirror is meant to be served
}
