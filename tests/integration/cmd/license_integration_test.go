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

package cmd_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/license"
)

func runLicenseRoot(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	root := cmd.NewRootCmd()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(""))
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// TestLoginLicenseLogout saves a key with kdeps login, lists what it covers
// with kdeps license, and removes it with kdeps logout, against a
// marketplace that knows one key.
func TestLoginLicenseLogout(t *testing.T) {
	const key = "kdeps_integration"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key || r.URL.Path != "/api/v1/license" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"email":"j***@example.com","entitlements":[` +
			`{"listing":"invoice-agency","group":"","kind":"one-time","status":"active","period_end":0,"usable":true}]}`))
	}))
	defer srv.Close()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(license.KeyEnv, "")
	t.Setenv(license.URLEnv, srv.URL)
	t.Chdir(t.TempDir())

	_, err := runLicenseRoot(t, "license")
	require.ErrorContains(t, err, "kdeps has no license key")

	_, err = runLicenseRoot(t, "login", "--key", "kdeps_wrong")
	require.ErrorContains(t, err, "does not know this license key")

	out, err := runLicenseRoot(t, "login", "--key", key)
	require.NoError(t, err)
	assert.Contains(t, out, "It covers 1 item.")
	data, err := os.ReadFile(filepath.Join(home, ".kdeps", "license.key"))
	require.NoError(t, err)
	assert.Equal(t, key+"\n", string(data))

	out, err = runLicenseRoot(t, "license")
	require.NoError(t, err)
	assert.Contains(t, out, "invoice-agency")
	assert.Contains(t, out, "one-time")

	out, err = runLicenseRoot(t, "logout")
	require.NoError(t, err)
	assert.Contains(t, out, "Removed the license key")
	_, err = os.Stat(filepath.Join(home, ".kdeps", "license.key"))
	assert.True(t, os.IsNotExist(err))
}

// TestInstallAssetPackGroup installs one group of a paid asset pack with
// kdeps install --group: the formula comes from the local registry copy, the
// marketplace gets the license key and the name of the group, and the item
// goes into the asset store with the pack as its source.
func TestInstallAssetPackGroup(t *testing.T) {
	const key = "kdeps_integration"
	item := "version: 1.0.0\nbody: ledger\n"
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "harness/ledger.yaml", Mode: 0o600, Size: int64(len(item))}))
	_, err := tw.Write([]byte(item))
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	var groups []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"listing":"finance-pack","price":"$15 a month"}`))
			return
		}
		groups = append(groups, r.URL.Query().Get("group"))
		_, _ = w.Write(archive.Bytes())
	}))
	defer srv.Close()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(home, "config.yaml"))
	t.Setenv("KDEPS_ASSETS_DIR", filepath.Join(home, "assets"))
	t.Setenv(license.KeyEnv, "")
	t.Setenv(license.URLEnv, srv.URL)
	t.Chdir(t.TempDir())
	reg := filepath.Join(home, ".kdeps", "registries", "kdeps", "registry")
	require.NoError(t, os.MkdirAll(filepath.Join(reg, "formulas"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(reg, ".fetched"), []byte("now\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(reg, "formulas", "finance-pack.yaml"), []byte(
		"name: finance-pack\nversion: 1.0.0\ntype: asset-group\nseller: acme\ndescription: Finance tools\n"+
			"tarball: "+srv.URL+"/api/v1/download/finance-pack/1.0.0\n"+
			"pricing:\n  monthly: 15\n  currency: USD\n"+
			"groups:\n  - name: ledger\n    items: [harness/ledger]\n    monthly: 5\n"), 0o600))

	out, err := runLicenseRoot(t, "info", "finance-pack")
	require.NoError(t, err)
	assert.Contains(t, out, "$15 a month")
	assert.Contains(t, out, "ledger, $5 a month (harness/ledger)")

	_, err = runLicenseRoot(t, "install", "finance-pack", "--group", "ledger")
	require.ErrorContains(t, err, "finance-pack costs $15 a month")

	t.Setenv(license.KeyEnv, key)
	_, err = runLicenseRoot(t, "install", "finance-pack", "--group", "nope")
	require.ErrorContains(t, err, "finance-pack has no group nope")

	out, err = runLicenseRoot(t, "install", "finance-pack", "--group", "ledger")
	require.NoError(t, err)
	assert.Contains(t, out, "Installed finance-pack (ledger) 1.0.0: 1 asset")
	assert.Equal(t, []string{"ledger"}, groups)
	lock, err := assets.ReadLock(filepath.Join(home, "assets"))
	require.NoError(t, err)
	assert.Equal(t, "finance-pack", lock.Items["harness/ledger"].Source)
}
