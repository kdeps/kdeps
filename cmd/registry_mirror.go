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
	"github.com/kdeps/kdeps/v3/pkg/formulas"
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
		Use:   "mirror DIR",
		Short: "Copy the registries, their packages and the kdeps assets into a folder for offline installs",
		Long: `Copy everything kdeps installs into DIR: the index of every registry
(kdeps/registry and the registries: list in ~/.kdeps/config.yaml), every
package archive the formulas name, and every version of every kdeps asset.

Run it again to bring the mirror up to date: files already there with the
right checksum are not downloaded again.

On a machine without the internet, point kdeps at the copy, as a folder or
served by any web server:

  export KDEPS_REGISTRY_MIRROR=/mnt/kdeps-mirror      # or https://mirror.internal/kdeps
  kdeps update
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
	if err := downloadArchiveFunc(f.Tarball, part); err != nil {
		return err
	}
	if err := verifySHA256(part, f.SHA256); err != nil {
		return err
	}
	return os.Rename(part, dst)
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
	ids := make([]string, 0, len(idx.Items))
	for id := range idx.Items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	type job struct {
		id  string
		v   assets.IndexVersion
		dst string
	}
	var jobs []job
	for _, id := range ids {
		for _, v := range idx.Items[id].Versions {
			dst := filepath.Join(root, filepath.FromSlash(assets.PublishedPath(id, v.Version)))
			if data, readErr := os.ReadFile(dst); readErr == nil && assets.Sum(data) == v.SHA256 {
				st.kept++
				continue
			}
			jobs = append(jobs, job{id, v, dst})
		}
	}
	if len(jobs) > 0 {
		fmt.Fprintf(out, "Copying %d asset files...\n", len(jobs))
	}
	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		errs []error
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
