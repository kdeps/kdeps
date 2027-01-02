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
	"context"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	kupgrade "github.com/kdeps/kdeps/v3/pkg/upgrade"
)

// runNames runs kdeps with args and returns what it prints on both streams of
// the command, and what it writes to stdout past them.
func runNames(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	// The setup of a command keeps the installer of assets for the whole process.
	t.Cleanup(func() {
		assets.SetOnDemand(nil)
		assets.SetPublished(nil)
	})
	root := createRootCommand()
	var out strings.Builder
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	var err error
	stdout := captureStdout(t, func() { err = root.Execute() })
	return out.String(), stdout, err
}

// shipProject is a project in a folder of its own, with the assets of this
// checkout and an empty home.
func shipProject(t *testing.T) string {
	t.Helper()
	src, err := filepath.Abs(filepath.Join("..", "assets"))
	require.NoError(t, err)
	t.Setenv("KDEPS_ASSETS_SRC", src)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Chdir(t.TempDir())
	_, _, err = runNames(t, "new", "shop")
	require.NoError(t, err)
	t.Chdir("shop")
	return home
}

// kdeps has no old name: each one only fails with its new name, which is a
// command that the help shows.
func TestRenamedCommands_OnlyTheNewExist(t *testing.T) {
	root := createRootCommand()
	for old, name := range renamedCommands() {
		was, _, err := root.Find(strings.Fields(old))
		require.NoError(t, err, old)
		assert.True(t, was.Hidden, "%s is in the help", old)
		assert.True(t, was.DisableFlagParsing, "%s is still a command that works", old)
		assert.Empty(t, was.Commands(), old)
		is, rest, err := root.Find(strings.Fields(name))
		require.NoError(t, err, name)
		assert.False(t, is.Hidden, "%s is an old name", name)
		if len(rest) > 0 {
			require.True(t, strings.HasPrefix(rest[0], "--"), "kdeps %s is no command", name)
			assert.NotNil(t, is.Flag(strings.TrimPrefix(rest[0], "--")), "kdeps %s", name)
		}
	}
	for _, group := range oldGroups() {
		was, _, err := root.Find([]string{group})
		require.NoError(t, err, group)
		assert.True(t, was.Hidden && was.DisableFlagParsing, group)
	}
}

func TestOldName_FailsWithTheNewName(t *testing.T) {
	shipProject(t)
	for old, want := range map[string]string{
		"exec shop --dev":       "kdeps exec is now kdeps run",
		"update":                "kdeps update is now kdeps upgrade --check",
		"login --key k":         "kdeps login is now kdeps store activate",
		"seller payouts":        "kdeps seller payouts is now kdeps store seller payouts",
		"llm list":              "kdeps llm list is now kdeps model-server engines",
		"llm models":            "kdeps llm models is now kdeps model --list",
		"llm show vllm":         "kdeps llm show is now kdeps model-server show",
		"llm":                   "kdeps llm is now kdeps model-server",
		"llamafile list":        "kdeps llamafile list is now kdeps model --list",
		"export k8s -o a.yaml":  "kdeps export k8s is now kdeps build --to k8s",
		"bundle package . -o d": "kdeps bundle package is now kdeps build --to package",
		"bundle export iso":     "kdeps bundle export iso is now kdeps build --to iso",
	} {
		_, _, err := runNames(t, strings.Fields(old)...)
		require.EqualError(t, err, want, old)
	}
	for _, group := range []string{"bundle", "bundle --help", "llamafile nosuch"} {
		_, _, err := runNames(t, strings.Fields(group)...)
		require.ErrorContains(t, err, "is a group of an older kdeps. Its commands now:\n", group)
	}
	_, _, err := runNames(t, "bundle")
	require.ErrorContains(t, err, "\n  kdeps bundle package         kdeps build --to package")
	assert.Empty(t, renamedNote(nil))
	assert.Empty(t, renamedNote([]string{"run", "update"}), "an agent with the name of an old command")

	for _, name := range []string{"model-server engines", "model --list", "model-server show vllm", "build --to k8s"} {
		notes, _, runErr := runNames(t, strings.Fields(name)...)
		require.NoError(t, runErr, name)
		assert.NotContains(t, notes, "is now kdeps")
	}
}

// textFiles are the pages of the docs and the sources with the texts of kdeps.
// The generated files, and the pages that list the old names for a person who
// upgrades, are not in it.
func textFiles(t *testing.T) []string {
	t.Helper()
	skip := []string{"stability.md", "upgrade-notes.md", "node_modules", ".vitepress", "setflow_gen.go", "key-list.md"}
	var out []string
	for _, dir := range []string{"docs/v2", "cmd", "pkg/notices"} {
		require.NoError(
			t,
			filepath.WalkDir(filepath.Join(repoRoot(t), dir), func(path string, d os.DirEntry, err error) error {
				switch {
				case err != nil:
					return err
				case slices.Contains(skip, d.Name()) && d.IsDir():
					return filepath.SkipDir
				case d.IsDir(), slices.Contains(skip, d.Name()), strings.HasSuffix(path, "_test.go"):
					return nil
				case slices.Contains([]string{".md", ".go", ".yaml"}, filepath.Ext(path)):
					out = append(out, path)
				}
				return nil
			}),
		)
	}
	return out
}

// No page of the docs and no text of kdeps teaches an old name.
func TestDocsAndTexts_UseTheNewNames(t *testing.T) {
	old := regexp.MustCompile(
		`kdeps (bundle|export (iso|k8s)|exec|update|--upgrade|create|llamafile|llm|login|logout|license|buy|seller)\b`,
	)
	allowed := regexp.MustCompile(
		"kdeps update kdeps|^// commands of kdeps llm|is kdeps update:|is kdeps create:|" +
			"kdeps llm run and the others|On kdeps 3.46.0 or older")
	for _, path := range textFiles(t) {
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		for i, line := range strings.Split(string(data), "\n") {
			if m := old.FindString(line); m != "" && !allowed.MatchString(line) {
				t.Errorf("%s:%d uses the old name %q", path, i+1, m)
			}
		}
	}
}

func TestBuild_ChecksTheTargetAndItsFlags(t *testing.T) {
	shipProject(t)
	_, _, err := runNames(t, "build", "--to", "dockre")
	require.EqualError(t, err, `--to takes docker, package, binary, iso, k8s, not "dockre"; did you mean "docker"?`)
	_, _, err = runNames(t, "build", "--to", "package", "--gpu", "cuda")
	require.EqualError(t, err, "--gpu does nothing with --to package: see kdeps build --help")
	_, _, err = runNames(t, "build", "--to", "binary", "nosuch")
	require.ErrorContains(t, err, "nosuch does not exist")
}

func TestBuild_Package(t *testing.T) {
	shipProject(t)
	_, stdout, err := runNames(t, "build", "--to", "package", "--output", "dist", "--debug")
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join("dist", "shop-1.0.0.kdeps"))
	assert.Contains(t, stdout, "kdeps build ")
}

func TestBuild_K8sWritesTheFile(t *testing.T) {
	shipProject(t)
	_, _, err := runNames(t, "build", "--to", "k8s", "-o", "k8s.yaml", "-i", "reg/shop:9")
	require.NoError(t, err)
	data, err := os.ReadFile("k8s.yaml")
	require.NoError(t, err)
	assert.Contains(t, string(data), "reg/shop:9")
}

// A binary comes from the project itself: no package to make first, and none
// left behind.
func TestBuild_BinaryOfAProject(t *testing.T) {
	shipProject(t)
	host := runtime.GOOS + "-" + runtime.GOARCH
	for _, path := range [][]string{nil, {"."}, {"workflow.yaml"}} {
		out := t.TempDir()
		args := append([]string{"build", "--to", "binary", "--output", out}, path...)
		_, stdout, err := runNames(t, args...)
		require.NoError(t, err, stdout)
		made, err := os.ReadDir(out)
		require.NoError(t, err)
		require.Len(t, made, 1)
		assert.Contains(t, made[0].Name(), "shop-1.0.0-"+host)
		assert.NotContains(t, stdout, "kdeps build "+out, "the steps of the package, which is not what was asked for")
		assert.Contains(t, stdout, made[0].Name()+" --dev")
	}
	left, err := filepath.Glob("*.kdeps")
	require.NoError(t, err)
	assert.Empty(t, left)
}

func TestPackForBinary_OnlyAWorkflowOrAnAgency(t *testing.T) {
	_, _, err := packForBinary(newPrePackageCmd(), t.TempDir())
	require.Error(t, err)
	file := filepath.Join(t.TempDir(), "a.kdeps")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	got, cleanup, err := packForBinary(newPrePackageCmd(), file)
	require.NoError(t, err)
	cleanup()
	assert.Equal(t, file, got)
	assert.FileExists(t, file, "a package that was given stays")
}

func TestRun_InstalledAgentByName(t *testing.T) {
	home := shipProject(t)
	agents := filepath.Join(home, ".kdeps", "agents")
	require.NoError(t, os.MkdirAll(agents, 0o755))
	require.NoError(t, os.CopyFS(filepath.Join(agents, "shop"), os.DirFS(".")))
	t.Chdir(t.TempDir())

	assert.Equal(t, []string{filepath.Join(agents, "shop", "workflow.yaml")}, installedAgentArg([]string{"shop"}))
	plan, stdout, err := runNames(t, "run", "shop", "--plan")
	require.NoError(t, err)
	assert.Contains(t, plan+stdout, "16395")

	_, _, err = runNames(t, "run", "shpo")
	require.ErrorContains(t, err, `did you mean "shop"?`)

	require.NoError(t, os.Mkdir("shop", 0o755))
	assert.Equal(t, []string{"shop"}, installedAgentArg([]string{"shop"}), "a folder comes first")
}

func TestUpgrade_Self(t *testing.T) {
	was := upgradeFreshFunc
	t.Cleanup(func() { upgradeFreshFunc = was })
	upgradeFreshFunc = func(context.Context) (kupgrade.CheckResult, error) {
		return kupgrade.CheckResult{Available: true, Current: "1.0.0", Latest: "2.0.0"}, nil
	}
	out, _, err := runNames(t, "upgrade", "--self", "--check")
	require.NoError(t, err)
	assert.Contains(t, out, "v1.0.0 -> v2.0.0")
	assert.Contains(t, out, "To install it: kdeps upgrade --self")

	for args, want := range map[string]string{
		"--self shop":          "give no package names",
		"--check shop":         "give no names",
		"--nightly":            "kdeps upgrade --self --nightly",
		"--target-version 1.2": "kdeps upgrade --self --target-version",
	} {
		_, _, err = runNames(t, append([]string{"upgrade"}, strings.Fields(args)...)...)
		require.ErrorContains(t, err, want, args)
	}
}

func TestPublish_FreeOrPaid(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("a.kdeps", nil, 0o600))
	out, _, err := runNames(t, "publish", "--no-fetch", "acme/invoice-bot@v1.2.0")
	require.NoError(t, err)
	assert.Contains(t, out, "name: invoice-bot")
	for args, want := range map[string]string{
		"a.kdeps":                             "kdeps publish OWNER/REPO@TAG",
		"a.kdeps --no-fetch":                  "--no-fetch is for a free package",
		"acme/invoice-bot@v1.2.0 --monthly 9": "comes from a file",
	} {
		_, _, err = runNames(t, append([]string{"publish"}, strings.Fields(args)...)...)
		require.ErrorContains(t, err, want, args)
	}
}

func TestModel_ListNeedsNoProject(t *testing.T) {
	shipProject(t)
	t.Chdir(t.TempDir())
	_, stdout, err := runNames(t, "model", "--list", "qwen", "--type", "gguf")
	require.NoError(t, err)
	assert.Contains(t, stdout, "qwen")
	assert.NotContains(t, stdout, "LF ")
	_, _, err = runNames(t, "model", "--type", "gguf")
	require.ErrorContains(t, err, "kdeps model --list --type gguf")
}

// kdeps run has too many flags for one list: the few that each project needs
// come first, and each other flag is below a heading.
func TestRunHelp_GroupsItsFlags(t *testing.T) {
	out, stdout, err := runNames(t, "run", "--help")
	require.NoError(t, err)
	help := out + stdout
	_, flags, found := strings.Cut(help, "\nFlags:\n")
	require.True(t, found, help)
	first, _, _ := strings.Cut(flags, "\n\n")
	assert.LessOrEqual(t, strings.Count(first, "\n")+1, 5, first)
	for _, name := range []string{"--dev", "--plan", "--port"} {
		assert.Contains(t, first, name)
	}
	root := createRootCommand()
	run, _, err := root.Find([]string{"run"})
	require.NoError(t, err)
	run.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
		if !f.Hidden && f.Name != "help" {
			assert.Equal(
				t,
				1,
				len(regexp.MustCompile(`(?m)^ +(-\w, )?--`+f.Name+` `).FindAllString(flags, -1)),
				"--%s",
				f.Name,
			)
		}
	})
}

// A new project teaches the new names, though its template has the old ones.
func TestNew_ProjectHasTheNewNames(t *testing.T) {
	shipProject(t)
	readme, err := os.ReadFile("README.md")
	require.NoError(t, err)
	assert.Contains(t, string(readme), "kdeps build --to package .")
	assert.NotContains(t, string(readme), "kdeps bundle")

	assert.Equal(t, "kdeps build --to package .   # one\nkdeps build a.kdeps          # two",
		withNewNames("kdeps bundle package .       # one\nkdeps bundle build a.kdeps   # two"))
	assert.Equal(t, "kdeps store seller login, kdeps run x", withNewNames("kdeps seller login, kdeps exec x"))
	assert.Equal(t, "kdeps updates nothing", withNewNames("kdeps updates nothing"))
}

func TestOldName_HelpSaysTheNewName(t *testing.T) {
	for args, want := range map[string]string{
		"help seller":    "kdeps seller is now kdeps store seller\n",
		"help exec":      "kdeps exec is now kdeps run\n",
		"help llamafile": "  kdeps llamafile list         kdeps model --list\n",
	} {
		out, _, err := runNames(t, strings.Fields(args)...)
		require.NoError(t, err, args)
		assert.Contains(t, out, want)
	}
	out, _, err := runNames(t, "--help")
	require.NoError(t, err)
	out2, _, err := runNames(t, "commands")
	require.NoError(t, err)
	for _, old := range []string{"exec", "bundle", "llamafile", "seller"} {
		assert.NotRegexp(t, `(?m)^\s*(kdeps )?`+old+`\b`, out+out2)
	}
}

// The README of a new project gives the address of the example step on the
// kdeps add line. The line of the template is for a kdeps with no --with, and
// must still be there, or the new project keeps the old line without notice.
func TestWithInputFlag_ReadmeOfANewProject(t *testing.T) {
	template, err := os.ReadFile(filepath.Join("..", "assets", "templates", "api-service", "README.md.j2"))
	require.NoError(t, err)
	text := withInputFlag(string(template))
	assert.Contains(t, text,
		"kdeps add http_request fetch --with url=https://example.com   # writes resources/fetch.yaml\n")
	assert.NotContains(t, text, "set its url")
}

// A new project shows where the role of the agent goes, and its README says so.
func TestNewProject_HasTheRoleOfTheAgent(t *testing.T) {
	dir := filepath.Join("..", "assets", "templates", "api-service")
	llm, err := os.ReadFile(filepath.Join(dir, "resources", "llm.yaml.j2"))
	require.NoError(t, err)
	assert.Contains(t, string(llm), "    scenario:\n")
	assert.Contains(t, string(llm), "      - role: system\n        prompt: |\n")
	assert.NotContains(t, string(llm), "    role: user\n", "a line that looks like the place for the role")
	readme, err := os.ReadFile(filepath.Join(dir, "README.md.j2"))
	require.NoError(t, err)
	assert.Contains(t, string(readme), "## Make it yours")
}
