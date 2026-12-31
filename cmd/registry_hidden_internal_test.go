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
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/license"
	"github.com/kdeps/kdeps/v3/pkg/registry/mirror"
)

// hiddenMarket is a kdeps.io that answers the list of hidden packages with
// body and status; it counts the questions.
func hiddenMarket(t *testing.T, status int, body string) *int {
	t.Helper()
	asked := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/market/hidden", r.URL.Path)
		asked++
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(license.URLEnv, srv.URL)
	return &asked
}

func freePackage() *packageInfo {
	return &packageInfo{
		Name: "bad-bot", Registry: formulas.DefaultRegistry,
		TarballURL: "https://github.com/someone/bad-bot/archive/v1.0.0.tar.gz",
	}
}

func TestCheckNotHidden(t *testing.T) {
	t.Setenv(mirror.Env, "")
	asked := hiddenMarket(t, http.StatusOK, `{"hidden":["other","bad-bot"]}`)
	err := checkNotHidden(&cobra.Command{}, freePackage())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Kdeps hid bad-bot on kdeps.io")
	assert.Contains(t, err.Error(), "kdeps did not install it")
	assert.Contains(t, err.Error(), os.Getenv(license.URLEnv)+"/packages/bad-bot")
	assert.Equal(t, 1, *asked)

	// A package that is not on the list installs.
	hiddenMarket(t, http.StatusOK, `{"hidden":["other"]}`)
	require.NoError(t, checkNotHidden(&cobra.Command{}, freePackage()))
}

func TestCheckNotHidden_NoAnswer(t *testing.T) {
	t.Setenv(mirror.Env, "")
	// An error of kdeps.io, or no kdeps.io: the install goes on.
	asked := hiddenMarket(t, http.StatusInternalServerError, "")
	require.NoError(t, checkNotHidden(&cobra.Command{}, freePackage()))
	assert.Equal(t, 1, *asked)

	t.Setenv(license.URLEnv, "http://127.0.0.1:1")
	require.NoError(t, checkNotHidden(&cobra.Command{}, freePackage()))
}

func TestCheckNotHidden_DoesNotAsk(t *testing.T) {
	asked := hiddenMarket(t, http.StatusOK, `{"hidden":["bad-bot"]}`)

	// Another registry can have its own package with that name.
	t.Setenv(mirror.Env, "")
	other := &packageInfo{Name: "bad-bot", Registry: "acme/tools", TarballURL: "https://example.com/a.tar.gz"}
	require.NoError(t, checkNotHidden(&cobra.Command{}, other))

	// The download of a paid package says that it is off the shop.
	paid := freePackage()
	paid.TarballURL = os.Getenv(license.URLEnv) + "/api/v1/download/bad-bot/1.0.0"
	require.NoError(t, checkNotHidden(&cobra.Command{}, paid))

	// An install from a mirror needs no network.
	t.Setenv(mirror.Env, t.TempDir())
	require.NoError(t, checkNotHidden(&cobra.Command{}, freePackage()))

	assert.Zero(t, *asked)
}
