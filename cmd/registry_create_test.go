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
	"archive/tar"
	"bytes"
	"compress/gzip"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// releaseArchive is a GitHub-style archive: one top folder with kdeps.pkg.yaml.
func releaseArchive(t *testing.T, manifestYAML string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{
		"invoice-bot-1.2.0/kdeps.pkg.yaml": manifestYAML,
		"invoice-bot-1.2.0/workflow.yaml":  "apiVersion: kdeps.io/v1\nkind: Workflow\n",
	} {
		require.NoError(
			t,
			tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}),
		)
		_, err := tw.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	return buf.Bytes()
}

func TestCreateFormula_FetchesAndReadsManifest(t *testing.T) {
	body := releaseArchive(
		t,
		"name: invoice-bot\nversion: 1.2.0\ntype: workflow\ndescription: Reads invoices\nlicense: MIT\n",
	)
	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	f, err := createFormula(srv.URL+"/invoice-bot-1.2.0.tar.gz", false)
	require.NoError(t, err)
	assert.Equal(t, "invoice-bot", f.Name)
	assert.Equal(t, "1.2.0", f.Version)
	assert.Equal(t, "workflow", f.Type)
	assert.Equal(t, "MIT", f.License)
	assert.Len(t, f.SHA256, 64)

	var out bytes.Buffer
	require.NoError(t, printFormulaYAML(&out, f))
	assert.Contains(t, out.String(), "# Save as formulas/invoice-bot.yaml")
	assert.Contains(t, out.String(), "https://github.com/kdeps/registry/new/main/formulas?filename=invoice-bot.yaml")
	assert.Contains(t, out.String(), "sha256: "+f.SHA256)
}

func TestCreateFormula_IgnoresAppleDouble(t *testing.T) {
	manifestYAML := "name: invoice-bot\nversion: 1.2.0\ntype: workflow\ndescription: Reads invoices\n"
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{
		"._invoice-bot-1.2.0":                "junk",
		"invoice-bot-1.2.0/kdeps.pkg.yaml":   manifestYAML,
		"invoice-bot-1.2.0/._kdeps.pkg.yaml": "junk",
	} {
		require.NoError(t, tw.WriteHeader(&tar.Header{
			Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg,
		}))
		_, err := tw.Write([]byte(body))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	f, err := createFormula(srv.URL+"/invoice-bot-1.2.0.tar.gz", false)
	require.NoError(t, err)
	assert.Equal(t, "invoice-bot", f.Name)
	assert.Equal(t, "1.2.0", f.Version)
}

func TestCreateFormula_NoFetchGitHubRelease(t *testing.T) {
	f, err := createFormula("https://github.com/acme/invoice-bot/archive/refs/tags/v1.2.0.tar.gz", true)
	require.NoError(t, err)
	assert.Equal(t, "acme/invoice-bot", f.GitHub)
	assert.Equal(t, "invoice-bot", f.Name)
	assert.Equal(t, "1.2.0", f.Version)
	assert.Empty(t, f.SHA256)

	f, err = createFormula("https://codeload.github.com/acme/tool/tar.gz/refs/tags/2.0.0", true)
	require.NoError(t, err)
	assert.Equal(t, "acme/tool", f.GitHub)
	assert.Equal(t, "2.0.0", f.Version)
}

func TestCreateFormula_FromTheProjectFile(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range [][2]string{
		{"bot-1/agency.yaml", "kind: Agency\nmetadata: {name: bot, version: 1.2.0, description: Two agents}\n"},
		{"bot-1/agents/a/workflow.yaml", "kind: Workflow\nmetadata: {name: a, version: 9.0.0}\n"},
	} {
		require.NoError(t, tw.WriteHeader(&tar.Header{
			Name: f[0], Mode: 0o644, Size: int64(len(f[1])), Typeflag: tar.TypeReg,
		}))
		_, err := tw.Write([]byte(f[1]))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	f, err := createFormula(srv.URL+"/bot.tar.gz", false)
	require.NoError(t, err)
	assert.Equal(t, "bot", f.Name)
	assert.Equal(t, "1.2.0", f.Version)
	assert.Equal(t, "agency", f.Type)
	assert.Equal(t, "Two agents", f.Description)

	var out bytes.Buffer
	f.Tarball = "https://github.com/acme/bot/archive/refs/tags/v1.3.0.tar.gz"
	f.Description = ""
	warnFormula(&out, f)
	assert.Contains(t, out.String(), "the tag is v1.3.0, but the version of the package is 1.2.0")
	assert.Contains(t, out.String(), "no description")
}

func TestReleaseArchiveURL(t *testing.T) {
	const want = "https://github.com/acme/invoice-bot/archive/refs/tags/v1.2.0.tar.gz"
	for _, ref := range []string{
		"acme/invoice-bot@v1.2.0", "github:acme/invoice-bot@v1.2.0", want,
		"https://github.com/acme/invoice-bot/releases/tag/v1.2.0", "https://github.com/acme/invoice-bot/tree/v1.2.0/",
	} {
		assert.Equal(t, want, releaseArchiveURL(ref), ref)
	}
	assert.Equal(t, "acme/invoice-bot", releaseArchiveURL("acme/invoice-bot"))
}

func TestCreateFormula_Errors(t *testing.T) {
	_, err := createFormula("ftp://x/y.tar.gz", false)
	require.ErrorContains(t, err, "not an http(s) archive URL")
	_, err = createFormula("https://example.com/pkg.tar.gz", true)
	require.ErrorContains(t, err, "--no-fetch needs a GitHub release URL")

	srv := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.WriteHeader(stdhttp.StatusNotFound)
	}))
	defer srv.Close()
	_, err = createFormula(srv.URL+"/missing.tar.gz", false)
	require.ErrorContains(t, err, "download")

	body := releaseArchive(t, "name: invoice-bot\n")
	bad := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		_, _ = w.Write(body)
	}))
	defer bad.Close()
	_, err = createFormula(bad.URL+"/a.tar.gz", false)
	require.Error(t, err)
}

func TestCommandsAndShortHelp(t *testing.T) {
	root := createRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"commands"})
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), "Publish a package:\n  verify, publish, edit\n")
	assert.Contains(t, out.String(), "Each with its summary: kdeps commands --verbose\n")
	assert.NotContains(t, out.String(), "completion")
	assert.Less(t, bytes.Count(out.Bytes(), []byte("\n")), 25, "the list of the commands fits a screen")

	out.Reset()
	root.SetArgs([]string{"commands", "--verbose"})
	require.NoError(t, root.Execute())
	assert.Regexp(t, `(?m)^publish +Share a package`, out.String())
	assert.Regexp(t, `(?m)^upgrade +Upgrade`, out.String())
	assert.NotContains(t, out.String(), "completion")

	// A word finds the commands with it in their name or summary, and all
	// commands of a task with it in its title.
	out.Reset()
	root.SetArgs([]string{"commands", "Backup"})
	require.NoError(t, root.Execute())
	assert.Regexp(t,
		`^Look after this computer:\nbackup +Write .*\nrestore +Put back what kdeps backup wrote\n$`, out.String())
	out.Reset()
	root.SetArgs([]string{"commands", "package"})
	require.NoError(t, root.Execute())
	assert.Regexp(t, `(?m)^verify +Check a project`, out.String(), "every command of a task with the word in its title")
	assert.Contains(t, out.String(), "\n\nPublish a package:\n")
	root.SetArgs([]string{"commands", "zzz"})
	require.ErrorContains(t, root.Execute(), `no kdeps command has "zzz" in its name or summary`)

	out.Reset()
	root.SetArgs([]string{"--help"})
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), "kdeps commands", "the short help says where the other commands are")

	out.Reset()
	root.SetArgs([]string{"search", "--help"})
	require.NoError(t, root.Execute())
	assert.Contains(t, out.String(), "Usage:")
}
