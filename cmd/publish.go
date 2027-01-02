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
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/license"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

const (
	// minPrice is the lowest price of a paid package, in US dollars.
	minPrice = 5
	// maxPublishBytes is the largest archive that kdeps.io takes.
	maxPublishBytes = 50 << 20
	// groupIndent is the indent of the YAML that kdeps publish --group prints.
	groupIndent = 2
)

type publishOptions struct {
	monthly, oneTime          float64
	name, version, typ, group string
	noFetch, check            bool
}

// publishLong is the help of kdeps publish.
const publishLong = `Share a package with other people, free or with a price.
--check only looks if a project is safe to publish, and publishes nothing.

Free: run kdeps publish in the project folder. kdeps checks the project
(see below), and finds its GitHub repository and the tag of its version.
When a step is missing, such as the tag, kdeps prints the commands for it. You
can also name the release on GitHub, or the address of the archive.

kdeps downloads the release, computes its checksum, reads the name, version and
description in the project file, and prints the formula that puts it in the
registry, with a link to send it. You need no upload to kdeps.io and no sign-in
there. --no-fetch skips the download: the checksum and the type stay empty for
you to fill in.

With a price: kdeps uploads FILE to kdeps.io, which puts it on sale. Sign in
one time: kdeps store seller login.

FILE is an archive from kdeps build --to package (.kdeps, .kagency, .komponent),
or the .tar.gz of an asset pack. Give one price: --monthly for a
subscription, or --one-time. kdeps.io checks the archive (it must hold no
.env file and no private key), stores it, and gives it only to a buyer.

The page of the package on kdeps.io shows the README.md of the archive, with
the pictures and videos that the README names with a relative path, such as
![A demo](screenshots/demo.mp4). Those files are public. Every other file of
the archive is only for buyers.

The package is for sale when the command ends: you open no pull request.
kdeps.io writes the formula and gives the registry its copy some minutes
later. From then, kdeps store buy and kdeps install find the package. To
change the price, run the command again with the new price. A new version is
a new archive: publish it the same way.

An asset pack has no project file: give --name, --version and --type. To
sell a part of a pack on its own, publish the pack first, then upload the
archive of that part with --group.

A version does not change after you publish it: a new archive needs a new
version.

The check stops with an error when:
  - a file holds a key, or a credential field does not use env()
  - git would publish a .env file
  - the project file has no name or no version, or kdeps.pkg.yaml has others

It warns when the package has no description or needs a certain model, or when
git would publish a SQLite database.

Then it looks for the mistakes that kdeps validate finds, and stops with the
first ones. A key that is not set on your computer is no mistake.`

func newPublishCmd() *cobra.Command {
	kdeps_debug.Log("enter: newPublishCmd")
	var o publishOptions
	c := &cobra.Command{
		Use:   "publish [FOLDER | OWNER/REPO@TAG | URL | FILE]",
		Short: "Share a package: free from a GitHub release, or paid with a price",
		Long:  publishLong,
		Example: `  kdeps publish --check                     # is this project safe to publish?
  kdeps publish
  kdeps publish acme/invoice-bot@v1.2.0
  kdeps publish invoice-agency-1.2.0.kagency --monthly 15
  kdeps publish research-kit-2.0.0.kdeps --one-time 49
  kdeps publish finance-pack.tar.gz --name finance-pack --version 1.0.0 --type asset-group --monthly 15
  kdeps publish ledger.tar.gz --name finance-pack --version 1.0.0 --group ledger --monthly 5`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kdeps_debug.Log("enter: publishCmd.RunE")
			if o.check {
				return doRegistryVerify(cmd, pathArg(args)[0])
			}
			return publishRef(cmd, pathArg(args)[0], o)
		},
	}
	c.Flags().Float64Var(&o.monthly, "monthly", 0, "The price for each month, in US dollars (`PRICE`)")
	c.Flags().Float64Var(&o.oneTime, "one-time", 0, "The price to pay one time, in US dollars (`PRICE`)")
	c.Flags().StringVar(&o.name, "name", "", "The `NAME` of the package, in place of the name in the archive")
	c.Flags().StringVar(&o.version, "version", "", "The `VERSION`, in place of the version in the archive")
	c.Flags().StringVar(&o.typ, "type", "", "The `TYPE` of an archive with no project file: asset-group or profile")
	c.Flags().StringVar(&o.group, "group", "", "Upload FILE as the group `GROUP` of an asset pack")
	c.Flags().BoolVar(&o.noFetch, "no-fetch", false,
		"For a free package: do not download the archive; leave sha256 and type empty")
	c.Flags().BoolVar(&o.check, "check", false,
		"Only check that the project can be published: no mistakes, no keys in its files, a name, a version")
	for _, name := range []string{"monthly", "one-time", "name", "version", "type", "group", "no-fetch"} {
		c.MarkFlagsMutuallyExclusive("check", name)
	}
	groupFlags(c, "Asset pack", "group", "type")
	groupFlags(c, "In place of what the archive says", "name", "version")
	return c
}

// publishRef publishes a release or an address for free, and a file with a
// price.
func publishRef(cmd *cobra.Command, ref string, o publishOptions) error {
	priced := o.monthly != 0 || o.oneTime != 0
	switch remote := isPublishRef(ref); {
	case remote && priced:
		return errors.New(notices.Text("publish.paid_file"))
	case remote:
		return runCreate(cmd, ref, o.noFetch)
	case !priced && o.group == "" && o.typ == "" && isFolder(ref):
		return publishProject(cmd, ref, o.noFetch)
	case o.noFetch:
		return errors.New(notices.Text("publish.fetch_file"))
	case !priced:
		return errors.New(notices.Text("publish.free_ref", "ref", ref))
	}
	return runPublish(cmd, ref, o)
}

// isPublishRef reports whether ref names a release or an address, not a file.
func isPublishRef(ref string) bool {
	if _, err := os.Stat(ref); err == nil {
		return false
	}
	return isURL(ref) || githubTag.MatchString(ref)
}

func runPublish(cmd *cobra.Command, file string, o publishOptions) error {
	if (o.monthly > 0) == (o.oneTime > 0) || o.monthly < 0 || o.oneTime < 0 {
		return errors.New(notices.Text("publish.one_price"))
	}
	if o.monthly+o.oneTime < minPrice {
		return errors.New(notices.Text("publish.min_price", "min", strconv.Itoa(minPrice)))
	}
	token := license.SellerToken()
	if token == "" {
		return errors.New(notices.Text("seller.sign_in"))
	}
	data, err := readPublishArchive(file)
	if err != nil {
		return err
	}
	f, err := publishFormula(file, o)
	if err != nil {
		return err
	}
	w := cmd.OutOrStdout()
	fmt.Fprintf(cmd.ErrOrStderr(), "Uploading %s %s to %s...\n", f.Name, f.Version, license.BaseURL())
	up, err := license.Upload(processParent(cmd.Context()), token, f.Name, f.Version, o.group, data)
	if err != nil {
		return sellerError(err)
	}
	if o.group != "" {
		return listGroup(cmd, token, f, formulas.Group{
			Name: o.group, Items: up.Items, Monthly: o.monthly, OneTime: o.oneTime, SHA256: up.SHA256,
		})
	}
	f.Tarball, f.SHA256, f.Seller = up.Tarball, up.SHA256, up.Seller
	f.Pricing = &formulas.Pricing{Monthly: o.monthly, OneTime: o.oneTime, Currency: "USD"}
	listed, err := license.List(processParent(cmd.Context()), token, f.Name, license.Listing{
		Version: f.Version, Type: f.Type, Description: f.Description, Tags: f.Tags, License: f.License,
		Pricing: &license.ListingPrice{Monthly: o.monthly, OneTime: o.oneTime},
	})
	switch {
	case errors.Is(err, license.ErrNoListingRoute):
		// A marketplace that does not list by itself: the formula goes to
		// the registry by hand.
		if _, err = printFormulaYAML(w, f); err != nil {
			return err
		}
		fmt.Fprintln(cmd.ErrOrStderr(), notices.Text("publish.next", "name", f.Name))
		return nil
	case err != nil:
		return notListed(f.Name, f.Version, err)
	}
	fmt.Fprintln(w, notices.Text("publish.listed", "name", f.Name, "version", f.Version, "url", listed.URL))
	return nil
}

// listGroup puts one group of a pack on sale. A marketplace that does not
// list by itself gets the lines for the formula printed.
func listGroup(cmd *cobra.Command, token string, f formulas.Formula, g formulas.Group) error {
	listed, err := license.List(processParent(cmd.Context()), token, f.Name, license.Listing{
		Version: f.Version,
		Group: &license.ListingGroup{
			Name: g.Name, Items: g.Items, ListingPrice: license.ListingPrice{Monthly: g.Monthly, OneTime: g.OneTime},
		},
	})
	switch {
	case errors.Is(err, license.ErrNoListingRoute):
		return printGroupYAML(cmd.OutOrStdout(), f.Name, g)
	case err != nil:
		return notListed(f.Name, f.Version, err)
	}
	fmt.Fprintln(cmd.OutOrStdout(),
		notices.Text("publish.group_listed", "group", g.Name, "name", f.Name, "url", listed.URL))
	return nil
}

// notListed is the error of an upload that the marketplace stored and did
// not put on sale.
func notListed(name, version string, err error) error {
	if errors.Is(err, license.ErrNotSeller) {
		return sellerError(err)
	}
	return errors.New(notices.Text("publish.not_listed", "name", name, "version", version, "why", err.Error()))
}

func readPublishArchive(file string) ([]byte, error) {
	info, err := os.Stat(file)
	if err != nil {
		return nil, fmt.Errorf("read the archive: %w", err)
	}
	if info.IsDir() {
		return nil, errors.New(notices.Text("publish.folder", "path", file))
	}
	if info.Size() > maxPublishBytes {
		return nil, errors.New(notices.Text("publish.too_large"))
	}
	return os.ReadFile(file)
}

// publishFormula describes the package in file: from its project file, or
// from the flags for an asset pack, which has none.
func publishFormula(file string, o publishOptions) (formulas.Formula, error) {
	var f formulas.Formula
	var err error
	switch {
	case o.group != "" || isAssetPack(o.typ):
		f, err = packFormula(o)
	case o.typ != "":
		err = errors.New(notices.Text("publish.type", "type", o.typ))
	default:
		f, err = packageFormulaOf(file, o)
	}
	if err != nil {
		return f, err
	}
	if !manifest.ValidName(f.Name) || f.Name != strings.ToLower(f.Name) {
		return f, fmt.Errorf("%q cannot name a paid package: use small letters, digits, '.', '_' and '-'", f.Name)
	}
	return f, nil
}

// packFormula is the formula of an asset pack: the flags name it.
func packFormula(o publishOptions) (formulas.Formula, error) {
	f := formulas.Formula{Name: o.name, Version: o.version, Type: cmp.Or(o.typ, formulas.TypeAssetGroup)}
	if f.Name == "" || f.Version == "" {
		return f, errors.New(notices.Text("publish.pack_flags"))
	}
	return f, nil
}

// packageFormulaOf is the formula of an agent or a component: its project
// file names it, and --name and --version take the place of what it says.
func packageFormulaOf(file string, o publishOptions) (formulas.Formula, error) {
	m, err := archiveManifest(file)
	if err != nil {
		return formulas.Formula{}, err
	}
	return formulas.Formula{
		Name: cmp.Or(o.name, m.Name), Version: cmp.Or(o.version, m.Version), Type: m.Type,
		Description: m.Description, Tags: m.Tags, License: m.License,
	}, nil
}

// archiveManifest reads the project file of a package archive.
func archiveManifest(file string) (*manifest.Manifest, error) {
	dir, err := os.MkdirTemp("", "kdeps-publish-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err = extractArchive(file, filepath.Join(dir, "x")); err != nil {
		return nil, err
	}
	m, err := loadArchiveManifest(filepath.Join(dir, "x"))
	if err != nil {
		return nil, err
	}
	if err = manifest.Validate(m); err != nil {
		return nil, err
	}
	return m, nil
}

// printGroupYAML prints the entry of one group, to add to the formula of
// its pack.
func printGroupYAML(w io.Writer, pack string, g formulas.Group) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(groupIndent)
	if err := enc.Encode(map[string][]formulas.Group{"groups": {g}}); err != nil {
		return fmt.Errorf("encode group: %w", err)
	}
	fmt.Fprintf(w, "# Add this group under groups: in formulas/%s.yaml\n\n", pack)
	_, err := w.Write(buf.Bytes())
	return err
}
