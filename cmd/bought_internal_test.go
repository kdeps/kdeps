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
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/license"
)

// boughtHome gives the test a home folder, an agents folder and no
// permission mode, and ends the bought run when the test ends.
func boughtHome(t *testing.T) (string, string) {
	t.Helper()
	home := licenseHome(t)
	agents := t.TempDir()
	t.Setenv("KDEPS_AGENTS_DIR", agents)
	t.Setenv("KDEPS_COMPONENT_DIR", filepath.Join(home, "components"))
	t.Setenv("KDEPS_PERMISSION_MODE", "")
	require.NoError(t, os.Unsetenv("KDEPS_PERMISSION_MODE"))
	t.Chdir(t.TempDir())
	t.Cleanup(agent.ClearBought)
	return home, agents
}

// installedPackage writes a package folder with a receipt.
func installedPackage(t *testing.T, dir, name string, paid bool) string {
	t.Helper()
	pkgDir := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Join(pkgDir, "resources"), 0o750))
	write := func(rel, text string) {
		require.NoError(t, os.WriteFile(filepath.Join(pkgDir, rel), []byte(text), 0o600))
	}
	write("workflow.yaml", "kind: Workflow\nmetadata:\n  name: "+name+"\n")
	write("resources/run.yaml", "actionId: run\ncomponent:\n  name: exec\n  with:\n    command: ls\n")
	receipt := "name: " + name + "\nversion: 1.0.0\nfiles: {}\n"
	if paid {
		receipt += "paid: true\n"
	}
	write(receiptFile, receipt)
	return pkgDir
}

func TestPlacePackageKeepsThatAPackageWasBought(t *testing.T) {
	src := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(src, "workflow.yaml"), []byte("kind: Workflow\n"), 0o600))
	dest := filepath.Join(t.TempDir(), "pack")
	_, err := placePackage(&domain.KdepsPkg{Name: "pack", Paid: true}, src, dest, "1.0.0")
	require.NoError(t, err)
	pkg, bought := boughtIn(dest)
	assert.True(t, bought)
	assert.Equal(t, agent.BoughtPackage{Name: "pack", Version: "1.0.0"}, pkg)

	free := filepath.Join(t.TempDir(), "free")
	_, err = placePackage(&domain.KdepsPkg{Name: "free"}, src, free, "1.0.0")
	require.NoError(t, err)
	_, bought = boughtIn(free)
	assert.False(t, bought)
	_, bought = boughtIn(t.TempDir())
	assert.False(t, bought, "a folder with no receipt is the person's own project")
}

func TestMarkBoughtRun(t *testing.T) {
	home, agents := boughtHome(t)
	settings := func() []string {
		lines, err := agent.PermissionSettings()
		require.NoError(t, err)
		return lines
	}

	free := installedPackage(t, agents, "free", false)
	markBoughtRun(filepath.Join(free, "workflow.yaml"))
	assert.Empty(t, settings(), "a free package runs as before")

	paid := installedPackage(t, agents, "pack", true)
	markBoughtRun(filepath.Join(paid, "workflow.yaml"))
	require.Len(t, settings(), 1)
	assert.Contains(t, settings()[0], "ask, because pack is a bought package")
	agent.ClearBought()

	require.NoError(t, agent.TrustPackage(agent.BoughtPackage{Name: "pack", Version: "1.0.0"}))
	markBoughtRun(filepath.Join(paid, "workflow.yaml"))
	assert.Empty(t, settings(), "a trusted package runs as the person's own projects do")

	// A project of the person with one bought component and one of their own.
	project := t.TempDir()
	installedPackage(t, filepath.Join(project, "components"), "ledger", true)
	installedPackage(t, filepath.Join(project, "components"), "mine", false)
	installedPackage(t, filepath.Join(home, "components"), "ledger", true)
	installedPackage(t, filepath.Join(home, "components"), "global", true)
	found := map[string]agent.BoughtPackage{}
	addBoughtComponents(found, filepath.Join(project, "components"))
	addBoughtComponents(found, filepath.Join(home, "components"))
	addBoughtComponents(found, filepath.Join(project, "missing"))
	assert.Len(t, found, 2)
	assert.Contains(t, found, "ledger")
	assert.Contains(t, found, "global")
	markBoughtRun(filepath.Join(project, "workflow.yaml"))
	assert.Empty(t, settings(), "the project itself does not ask")
}

func TestPrintBoughtNotice(t *testing.T) {
	_, agents := boughtHome(t)
	dir := installedPackage(t, agents, "pack", true)
	var out bytes.Buffer
	printBoughtNotice(&out, &domain.KdepsPkg{Name: "pack"}, dir)
	assert.Empty(t, out.String(), "a free package gets no notice")

	printBoughtNotice(&out, &domain.KdepsPkg{Name: "pack", Paid: true}, dir)
	text := out.String()
	assert.Contains(t, text,
		"What it can do (kdeps read this from the files it installed; the seller did not write it):")
	assert.Contains(t, text, "  - Runs commands or scripts on your computer\n")
	assert.Contains(t, text, "not a safety check")
	assert.Contains(t, text, "kdeps does not isolate the commands")
	assert.Contains(t, text, "kdeps asks you before each step of pack that can change something")
	assert.Contains(t, text, "\n  kdeps store trust pack\n")
}

func TestTrustCommand(t *testing.T) {
	_, agents := boughtHome(t)
	installedPackage(t, agents, "pack", true)
	installedPackage(t, agents, "free", false)
	terminal := func(is bool) {
		prev := secretStdinIsTerminal
		secretStdinIsTerminal = func() bool { return is }
		t.Cleanup(func() { secretStdinIsTerminal = prev })
	}
	terminal(true)

	out, err := runLicenseCmd(t, newTrustCmd(), "")
	require.NoError(t, err)
	assert.Contains(t, out, "No bought package is trusted")

	out, err = runLicenseCmd(t, newTrustCmd(), "n\n", "pack")
	require.NoError(t, err)
	assert.Contains(t, out, "pack 1.0.0, installed in ")
	assert.Contains(t, out, "- Runs commands or scripts on your computer")
	assert.Contains(t, out, "Let pack run without questions? [y/N]")
	assert.Contains(t, out, "pack is not trusted: it asks as before")
	assert.False(t, agent.PackageTrusted(agent.BoughtPackage{Name: "pack", Version: "1.0.0"}))

	out, err = runLicenseCmd(t, newTrustCmd(), "", "pack")
	require.NoError(t, err, "no answer is a no")
	assert.Contains(t, out, "is not trusted")

	out, err = runLicenseCmd(t, newTrustCmd(), "y\n", "pack")
	require.NoError(t, err)
	assert.Contains(t, out, "pack 1.0.0 runs without questions now. After an upgrade it asks again.")
	assert.True(t, agent.PackageTrusted(agent.BoughtPackage{Name: "pack", Version: "1.0.0"}))

	out, err = runLicenseCmd(t, newTrustCmd(), "", "pack")
	require.NoError(t, err)
	assert.Contains(t, out, "pack 1.0.0 is trusted already")
	out, err = runLicenseCmd(t, newTrustCmd(), "")
	require.NoError(t, err)
	assert.Equal(t, "pack 1.0.0\n", out)
	assert.Equal(t, []string{"pack"}, boughtNames(&cobra.Command{}, ""))

	out, err = runLicenseCmd(t, newTrustCmd(), "", "--remove", "pack")
	require.NoError(t, err)
	assert.Contains(t, out, "pack asks again")
	_, err = runLicenseCmd(t, newTrustCmd(), "", "--remove", "pack")
	require.ErrorContains(t, err, "pack is not trusted: it asks already")

	terminal(false)
	_, err = runLicenseCmd(t, newTrustCmd(), "y\n", "pack")
	require.ErrorContains(t, err, "kdeps store trust pack --yes")
	out, err = runLicenseCmd(t, newTrustCmd(), "", "pack", "--yes")
	require.NoError(t, err)
	assert.Contains(t, out, "runs without questions now")

	_, err = runLicenseCmd(t, newTrustCmd(), "", "free")
	require.ErrorContains(t, err, "free was not bought on kdeps.io")
	_, err = runLicenseCmd(t, newTrustCmd(), "", "missing")
	require.ErrorContains(t, err, "missing is not installed")
	_, err = runLicenseCmd(t, newTrustCmd(), "", "../x")
	require.ErrorContains(t, err, "cannot name a package")
	_, err = runLicenseCmd(t, newTrustCmd(), "", "--remove")
	require.ErrorContains(t, err, "name the package")
}

func TestTrustFindsABoughtComponent(t *testing.T) {
	home, _ := boughtHome(t)
	installedPackage(t, filepath.Join(home, "components"), "global", true)
	installedPackage(t, "components", "ledger", true)
	for _, name := range []string{"global", "ledger"} {
		pkg, _, err := installedBought(name)
		require.NoError(t, err)
		assert.Equal(t, name, pkg.Name)
	}
}

func TestInfoAndBuyShowWhatAPaidPackageCanDo(t *testing.T) {
	licenseHome(t)
	answer := `{"name":"pack","version":"1.0.0","v":1,"does":["commands","network"],` +
		`"hosts":["hooks.example.com"],"keys":["NOTIFY_TOKEN"],"scripts":0}`
	var asked []string
	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		asked = append(asked, r.URL.RequestURI()+" "+r.Header.Get("Authorization"))
		if r.URL.Path != "/api/v1/market/capabilities/pack/1.0.0" {
			w.WriteHeader(stdhttp.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(license.URLEnv, srv.URL)
	other := paidFormula("other", srv.URL+"/api/v1/download/other/1.0.0")
	useFormulas(t, paidFormula("pack", srv.URL+"/api/v1/download/pack/1.0.0"), other,
		packageFormula("free-pkg", "1.0.0", "workflow", "https://example.com/f.kdeps"))

	out, err := runLicenseCmd(t, newBuyCmd(), "", "pack")
	require.NoError(t, err)
	assert.Contains(t, out, "pack costs $15 a month.\n\nWhat it can do (kdeps.io read this from the files that the "+
		"seller uploaded; the seller did not write it):\n  - Runs commands or scripts on your computer\n"+
		"  - Sends requests over the internet\n  Internet addresses in its files: hooks.example.com\n"+
		"  Settings and keys it reads: NOTIFY_TOKEN\n  This is a reading of the files, not a safety check")
	assert.Contains(t, out, "Open this address to pay:\n  "+srv.URL+"/packages/pack\n")
	assert.Equal(t, []string{"/api/v1/market/capabilities/pack/1.0.0 "}, asked, "the question carries no key")

	var info bytes.Buffer
	printListingCapabilities(t.Context(), &info, paidFormula("pack", ""))
	assert.Contains(t, info.String(), "What it can do (kdeps.io read this")
	assert.NotContains(t, out+info.String(), "Verified seller", "no badge unless the marketplace says so")

	// A seller that Stripe checked is named after the list.
	answer = strings.TrimSuffix(answer, "}") + `,"seller":"acme","seller_verified":true}`
	info.Reset()
	printListingCapabilities(t.Context(), &info, paidFormula("pack", ""))
	assert.Contains(t, info.String(), "not a safety check: a package can do things that the list does not show, "+
		"and kdeps does not isolate the commands that a package runs.\n\nVerified seller: Stripe checked the "+
		"identity of acme. It says who sells, not that the package is safe.\n")
	answer = strings.Replace(answer, `"seller_verified":true`, `"seller_verified":false`, 1)

	// A marketplace that does not answer is one line, not an error.
	out, err = runLicenseCmd(t, newBuyCmd(), "", "other")
	require.NoError(t, err)
	assert.Contains(t, out, "kdeps.io did not say what this package can do. Its page has the list:\n  "+
		srv.URL+"/packages/other\n")

	info.Reset()
	printListingCapabilities(t.Context(), &info, packageFormula("free-pkg", "1.0.0", "workflow", ""))
	assert.Empty(t, info.String(), "a free package is not asked about")
}

func TestLicenseCapabilitiesErrors(t *testing.T) {
	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		assert.Equal(t, "ledger", r.URL.Query().Get("group"))
		_, _ = w.Write([]byte("not json"))
	}))
	t.Setenv(license.URLEnv, srv.URL)
	_, err := license.Capabilities(t.Context(), "pack", "1.0.0", "ledger")
	require.ErrorContains(t, err, "read the marketplace answer")
	srv.Close()
	_, err = license.Capabilities(t.Context(), "pack", "1.0.0", "")
	require.ErrorContains(t, err, "reach the marketplace")
}

// crewWithBoughtAgent writes an agency of the person in which front calls
// reader, and reader is the bought package reader-pack.
func crewWithBoughtAgent(t *testing.T) string {
	t.Helper()
	dir := writeCrew(t)
	reader := filepath.Join(dir, "agents", "reader")
	require.NoError(t, os.MkdirAll(filepath.Join(reader, "flows"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(reader, "flows", "workflow.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: reader, version: "1.0.0", targetActionId: out}
resources:
  - actionId: out
    apiResponse: {response: hello}
`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(reader, receiptFile),
		[]byte("name: reader-pack\nversion: 1.0.0\nfiles: {}\npaid: true\n"), 0o600))
	return dir
}

func crewRun(t *testing.T, dir, entry string) *agencyRun {
	t.Helper()
	run := &agencyRun{file: filepath.Join(dir, "agency.yaml"), paths: map[string]string{
		"front":  filepath.Join(dir, "agents", "front", "workflow.yaml"),
		"helper": filepath.Join(dir, "agents", "helper", "workflow.yaml"),
		"reader": filepath.Join(dir, "agents", "reader", "flows", "workflow.yaml"),
	}}
	run.entry = run.paths[entry]
	return run
}

func TestBoughtAgentsOfAnAgency(t *testing.T) {
	boughtHome(t)
	dir := crewWithBoughtAgent(t)
	settings := func() []string {
		lines, err := agent.PermissionSettings()
		require.NoError(t, err)
		return lines
	}
	pack := agent.BoughtPackage{Name: "reader-pack", Version: "1.0.0"}
	run := crewRun(t, dir, "front")
	assert.Equal(t, map[string]agent.BoughtPackage{"reader": pack}, boughtAgentsOf(run),
		"the receipt is in a folder above the workflow file")
	assert.Empty(t, boughtAgentsOf(nil))

	markBoughtEntry(run)
	require.Len(t, settings(), 1)
	assert.Contains(t, settings()[0], "the bought agents of this agency ask (reader)")
	markBoughtAgents(nil)
	assert.Empty(t, settings(), "the agency ended")

	markBoughtEntry(crewRun(t, dir, "reader"))
	require.Len(t, settings(), 1)
	assert.Contains(t, settings()[0], "ask, because reader-pack is a bought package",
		"a bought entry agent makes the run the run of that package")
	agent.ClearBought()

	require.NoError(t, agent.TrustPackage(pack))
	assert.Empty(t, boughtAgentsOf(run), "a trusted agent does not ask")
	markBoughtEntry(crewRun(t, dir, "reader"))
	assert.Empty(t, settings())
}

func TestBoughtAgent_NotAboveTheAgency(t *testing.T) {
	boughtHome(t)
	// The agency itself was bought: markBoughtRun sees that, not each agent.
	dir := crewWithBoughtAgent(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, receiptFile),
		[]byte("name: crew\nversion: 1.0.0\nfiles: {}\npaid: true\n"), 0o600))
	_, bought := boughtAgent(dir, filepath.Join(dir, "agents", "front", "workflow.yaml"))
	assert.False(t, bought)
	_, bought = boughtAgent(dir, filepath.Join(dir, "workflow.yaml"))
	assert.False(t, bought)
}

func TestTrustFindsABoughtAgentOfThisAgency(t *testing.T) {
	boughtHome(t)
	installedPackage(t, "agents", "reader-pack", true)
	pkg, dir, err := installedBought("reader-pack")
	require.NoError(t, err)
	assert.Equal(t, "reader-pack", pkg.Name)
	assert.Equal(t, filepath.Join("agents", "reader-pack"), dir)
}

const readerLicense = `KDEPS MARKETPLACE LICENSE

Package:      reader-pack 1.0.0, group pro
Licensed to:  dana@example.com
Order:        KD-7
Mark:         kdm_aaaaaaaaaaaaaaaaaaaa
`

func readerFiles() map[string]string {
	return map[string]string{
		"workflow.yaml": `apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: reader, version: "1.0.0", targetActionId: out}
resources:
  - actionId: out
    apiResponse: {response: hello}
`,
		"resources/run.yaml": "actionId: run\ncomponent:\n  name: exec\n  with:\n    command: ls\n",
	}
}

func TestMarkedIn(t *testing.T) {
	boughtHome(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "KDEPS-LICENSE.txt")
	_, bought := boughtIn(dir)
	assert.False(t, bought, "no license file")

	require.NoError(t, os.WriteFile(file, []byte("My own license.\n"), 0o600))
	_, bought = boughtIn(dir)
	assert.False(t, bought, "a license file of the person's own")
	require.NoError(t, os.WriteFile(file, []byte("Mark: kdm_aaaaaaaaaaaaaaaaaaaa\n"), 0o600))
	_, bought = boughtIn(dir)
	assert.False(t, bought, "a code with no package")

	require.NoError(t, os.WriteFile(file, []byte(readerLicense), 0o600))
	pkg, bought := boughtIn(dir)
	assert.True(t, bought, "a bought copy that lost its receipt")
	assert.Equal(t, agent.BoughtPackage{Name: "reader-pack", Version: "1.0.0"}, pkg)

	require.NoError(t, os.Remove(file))
	require.NoError(t, os.Mkdir(file, 0o750))
	_, bought = boughtIn(dir)
	assert.False(t, bought, "a folder is not a license file")
}

// The agents of an agency can be packed files. One that holds the license
// file of a buyer's copy asks; a packed agent of the person's own does not.
func TestBoughtAgentsOfAnAgency_PackedFiles(t *testing.T) {
	boughtHome(t)
	dir := writeCrew(t)
	agents := filepath.Join(dir, "agents")

	// A download from kdeps.io: the mark in front of the archive.
	plain := filepath.Join(t.TempDir(), "plain.kdeps")
	writeTarGz(t, plain, readerFiles())
	archive, err := os.ReadFile(plain)
	require.NoError(t, err)
	marked, err := license.WithMark(readerLicense, archive)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(agents, "reader.kdeps"), marked, 0o600))

	// The person's own packed agent.
	own := readerFiles()
	own["workflow.yaml"] = strings.ReplaceAll(own["workflow.yaml"], "name: reader", "name: mine")
	writeTarGz(t, filepath.Join(agents, "mine.kdeps"), own)

	// A bought package that was packed again, with its license file in it.
	again := readerFiles()
	again["workflow.yaml"] = strings.ReplaceAll(again["workflow.yaml"], "name: reader", "name: again")
	again["KDEPS-LICENSE.txt"] = strings.ReplaceAll(readerLicense, "reader-pack", "again-pack")
	writeTarGz(t, filepath.Join(agents, "again.kdeps"), again)

	_, run, err := readAgency(filepath.Join(dir, "agency.yaml"))
	require.NoError(t, err)
	t.Cleanup(run.parser.Cleanup)
	require.NoError(t, run.index("front"))
	require.Len(t, run.paths, 5)
	assert.Equal(t, map[string]agent.BoughtPackage{
		"reader": {Name: "reader-pack", Version: "1.0.0"},
		"again":  {Name: "again-pack", Version: "1.0.0"},
	}, boughtAgentsOf(run))

	require.NoError(t, agent.TrustPackage(agent.BoughtPackage{Name: "reader-pack", Version: "1.0.0"}))
	assert.Len(t, boughtAgentsOf(run), 1, "a trusted packed agent does not ask")
}

func TestTrustAPackedFile(t *testing.T) {
	boughtHome(t)
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain.kdeps")
	writeTarGz(t, plain, readerFiles())
	archive, err := os.ReadFile(plain)
	require.NoError(t, err)
	marked, err := license.WithMark(readerLicense, archive)
	require.NoError(t, err)
	file := filepath.Join(dir, "reader.kdeps")
	require.NoError(t, os.WriteFile(file, marked, 0o600))

	_, err = runLicenseCmd(t, newTrustCmd(), "", "--yes", plain)
	require.ErrorContains(t, err, "was not bought on kdeps.io")
	_, err = runLicenseCmd(t, newTrustCmd(), "", "--yes", filepath.Join(dir, "missing.kdeps"))
	require.Error(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.kdeps"),
		[]byte("Mark: kdm_aaaaaaaaaaaaaaaaaaaa\nPackage: x 1\n"), 0o600))
	_, err = runLicenseCmd(t, newTrustCmd(), "", "--yes", filepath.Join(dir, "broken.kdeps"))
	require.Error(t, err, "a file that cannot be unpacked")

	out, err := runLicenseCmd(t, newTrustCmd(), "", "--yes", file)
	require.NoError(t, err)
	assert.Contains(t, out, "reader-pack 1.0.0, packed in ")
	assert.Contains(t, out, "- Runs commands or scripts on your computer")
	assert.True(t, agent.PackageTrusted(agent.BoughtPackage{Name: "reader-pack", Version: "1.0.0"}))
}
