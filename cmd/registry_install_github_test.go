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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
)

func TestGitHubInstallRef(t *testing.T) {
	bot := domain.GitHubRef{Owner: "acme", Repo: "bot"}
	tagged := domain.GitHubRef{Owner: "acme", Repo: "bot", Ref: "v1.2.0"}
	sub := domain.GitHubRef{Owner: "acme", Repo: "bot", Subpath: "agents/a"}
	for ref, want := range map[string]domain.GitHubRef{
		"acme/bot":                                        bot,
		"github:tools/bot":                                {Owner: "tools", Repo: "bot"},
		"acme/bot@v1.2.0":                                 tagged,
		"acme/bot:agents/a":                               sub,
		"acme/bot:a":                                      {Owner: "acme", Repo: "bot", Subpath: "a"},
		"https://github.com/acme/bot":                     bot,
		"https://github.com/acme/bot/":                    bot,
		"https://github.com/acme/bot.git":                 bot,
		"git@github.com:acme/bot.git":                     bot,
		"https://github.com/acme/bot/releases/tag/v1.2.0": tagged,
		"https://github.com/acme/bot/tree/v1.2.0":         tagged,
		"https://github.com/acme/bot/archive/refs/tags/v1.2.0.tar.gz": tagged,
		"https://github.com/acme/bot/tree/main/agents/a": {
			Owner: "acme", Repo: "bot", Ref: "main", Subpath: "agents/a",
		},
	} {
		got, ok := githubInstallRef(ref)
		assert.True(t, ok, ref)
		assert.Equal(t, want, got, ref)
	}
	for _, ref := range []string{
		"bot", "bot@1.0.0", "acme/tools/bot", "./acme/bot", "/tmp/a/b.kdeps", "acme/bot.kdeps",
		"https://example.com/bot.kdeps",
		"https://github.com/acme/bot/releases/download/v1.2.0/bot-1.2.0.kdeps",
	} {
		_, ok := githubInstallRef(ref)
		assert.False(t, ok, ref)
	}
}

const testBotYAML = `apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: bot
  version: 1.0.0
`

// serveGitHub serves archives by path (acme/bot/tar.gz/HEAD) in place of
// GitHub, and gives the install folders of the test.
func serveGitHub(t *testing.T, archives map[string]map[string]string) (string, string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		files, ok := archives[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(testCreateTarGz(t, files))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(formulas.ArchiveBaseEnv, srv.URL)
	agents := t.TempDir()
	t.Setenv("KDEPS_AGENTS_DIR", agents)
	t.Setenv("KDEPS_COMPONENT_DIR", t.TempDir())
	t.Chdir(t.TempDir())
	return srv.URL, agents
}

func runInstall(t *testing.T, upgrade bool, ref string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	c := &cobra.Command{}
	c.SetOut(&out)
	if upgrade {
		err := doRegistryUpdate(c, ref)
		return out.String(), err
	}
	err := doRegistryInstall(c, ref)
	return out.String(), err
}

func TestInstallGitHub(t *testing.T) {
	archives := map[string]map[string]string{
		"/acme/bot/tar.gz/HEAD":   {"bot-HEAD/workflow.yaml": testBotYAML},
		"/acme/bot/tar.gz/v1.0.0": {"bot-1.0.0/workflow.yaml": testBotYAML},
	}
	_, agents := serveGitHub(t, archives)

	_, err := runInstall(t, false, "https://github.com/acme/bot")
	require.NoError(t, err)
	assert.Equal(t, "github:acme/bot", readReceipt(filepath.Join(agents, "bot")).Source)

	_, err = runInstall(t, false, "acme/bot")
	require.ErrorContains(t, err, "already installed")
	out, err := runInstall(t, true, "bot")
	require.NoError(t, err)
	assert.Contains(t, out, "nothing new in acme/bot")

	archives["/acme/bot/tar.gz/HEAD"]["bot-HEAD/workflow.yaml"] = testBotYAML + "  description: new\n"
	require.NoError(t, os.WriteFile(filepath.Join(agents, "bot", ".env"), []byte("A=1"), 0o600))
	out, err = runInstall(t, true, "bot")
	require.NoError(t, err)
	assert.Contains(t, out, "Kept your .env")

	_, err = runInstall(t, true, "acme/bot@v1.0.0")
	require.NoError(t, err)
	_, err = runInstall(t, true, "bot")
	require.ErrorContains(t, err, "kdeps upgrade acme/bot@TAG")
}

func TestInstallGitHub_Errors(t *testing.T) {
	serveGitHub(t, map[string]map[string]string{
		"/acme/mono/tar.gz/HEAD": {
			"m/a/workflow.yaml": testBotYAML, "m/b/component.yaml": "kind: Component\n",
		},
		"/acme/docs/tar.gz/HEAD": {"d/README.md": "# Docs\n"},
	})
	for ref, want := range map[string]string{
		"acme/mono":     "several packages: a, b. Name one: kdeps install acme/mono:a",
		"acme/docs":     "acme/docs is not a kdeps package",
		"acme/none":     "no public repository acme/none",
		"acme/docs@v2":  "with a branch, tag or commit v2",
		"acme/mono:zzz": "the repository has no zzz",
		"acme/bad ref":  "is not a package name, owner/repo",
	} {
		_, err := runInstall(t, false, ref)
		require.ErrorContains(t, err, want, ref)
	}
	_, err := runInstall(t, false, "acme/mono:a")
	require.NoError(t, err)
}

func TestInstallGitHub_PackageFile(t *testing.T) {
	inner := testCreateTarGz(t, map[string]string{"workflow.yaml": testBotYAML})
	_, agents := serveGitHub(t, map[string]map[string]string{
		"/acme/built/tar.gz/HEAD": {"b/bot-1.0.0.kdeps": string(inner), "b/README.md": "x"},
	})
	_, err := runInstall(t, false, "acme/built")
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(agents, "bot", "workflow.yaml"))
}

func TestInstallURL(t *testing.T) {
	base, agents := serveGitHub(t, map[string]map[string]string{
		"/files/bot-1.0.0.kdeps": {"workflow.yaml": testBotYAML},
	})
	_, err := runInstall(t, false, base+"/files/bot-1.0.0.kdeps")
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(agents, "bot", "workflow.yaml"))
	_, err = runInstall(t, true, "bot")
	require.ErrorContains(t, err, "was installed from "+base)
	_, err = runInstall(t, false, base+"/files/none.kdeps")
	require.ErrorContains(t, err, "not found")
}
