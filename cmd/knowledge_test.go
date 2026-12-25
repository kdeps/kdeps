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
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/knowledge"
)

func runKnowledge(t *testing.T, args ...string) (string, error) {
	t.Helper()
	c := newKnowledgeCmd()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	err := c.Execute()
	return out.String(), err
}

func TestKnowledgeCmd(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("KDEPS_CONFIG_PATH", cfgPath)
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	vault := filepath.Join(t.TempDir(), "notes")

	_, err := runKnowledge(t, "build", "--vault", vault)
	require.ErrorContains(t, err, "yet: kdeps knowledge init")

	out, err := runKnowledge(t, "init")
	require.NoError(t, err)
	assert.Contains(t, out, knowledge.DefaultVault(), "no folder: the default vault")
	assert.NotContains(t, out, "Set knowledge.vault", "the default needs no setting")
	t.Cleanup(func() { _ = os.RemoveAll(knowledge.DefaultVault()) })

	out, err = runKnowledge(t, "init", vault)
	require.NoError(t, err)
	assert.Contains(t, out, "created "+filepath.Join(vault, "KDEPS.md"))
	assert.Contains(t, out, "Set knowledge.vault")
	cfg, err := config.LoadStruct()
	require.NoError(t, err)
	require.NotNil(t, cfg.Knowledge)
	assert.Equal(t, vault, cfg.Knowledge.Vault)

	out, err = runKnowledge(t, "init", vault)
	require.NoError(t, err)
	assert.Contains(t, out, "already has everything")
	assert.NotContains(t, out, "Set knowledge.vault", "an existing vault setting is kept")

	require.NoError(t, os.WriteFile(filepath.Join(vault, "shared", "Graph recall.md"),
		[]byte("---\nsummary: Walk the link graph.\n---\n[[One home]] [[Gone]]\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(vault, "shared", "One home.md"),
		[]byte("---\nsummary: One home per fact.\n---\n"), 0o600))

	out, err = runKnowledge(t, "recall", "graph")
	require.NoError(t, err)
	assert.Contains(t, out, "shared/Graph recall.md")

	out, err = runKnowledge(t, "build")
	require.NoError(t, err)
	assert.Regexp(t, `\d+ notes \(0 changed\)`, out, "a current graph re-reads nothing")

	require.NoError(t, os.WriteFile(filepath.Join(vault, "shared", "One home.md"),
		[]byte("---\nsummary: One canonical home per fact.\n---\n"), 0o600))
	out, err = runKnowledge(t, "build")
	require.NoError(t, err)
	assert.Regexp(t, `\d+ notes \(1 changed\)`, out)

	out, err = runKnowledge(t, "build")
	require.NoError(t, err)
	assert.Regexp(t, `\d+ notes \(\d+ changed\)`, out)
	assert.Contains(t, out, "Links to notes that do not exist: 1")

	out, err = runKnowledge(t, "recall", "link", "graph")
	require.NoError(t, err)
	assert.Contains(t, out, "shared/Graph recall.md")

	out, err = runKnowledge(t, "explain", "One home")
	require.NoError(t, err)
	assert.Contains(t, out, "shared/Graph recall.md:L")
	assert.Contains(t, out, "One home.md")
	out, err = runKnowledge(t, "recall", "zzz")
	require.NoError(t, err)
	assert.Contains(t, out, "No notes relate")

	out, err = runKnowledge(t, "check")
	require.ErrorContains(t, err, "1 finding")
	assert.Contains(t, out, "shared/Graph recall.md: links to [[Gone]]")
	require.NoError(
		t,
		os.WriteFile(filepath.Join(vault, "shared", "Gone.md"), []byte("---\nsummary: Back.\n---\n"), 0o600),
	)
	out, err = runKnowledge(t, "check")
	require.NoError(t, err)
	assert.Contains(t, out, "every fact has one home")

	_, err = runKnowledge(t, "build", "--vault", filepath.Join(vault, "missing"))
	require.ErrorContains(t, err, "there is no vault in")
}

func TestPrintFindings_OutsideVault(t *testing.T) {
	var out bytes.Buffer
	printFindings(&out, "/vault", nil)
	assert.Contains(t, out.String(), "No findings")
	out.Reset()
	printFindings(&out, "/vault", []knowledge.Finding{{File: "/elsewhere/x.md", Problem: "p"}})
	assert.Contains(t, out.String(), "/elsewhere/x.md: p")
}

func TestKnowledgeBuild_Extract(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(t.TempDir(), "config.yaml"))
	t.Setenv("KDEPS_DEFAULT_BACKEND", "")
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	t.Setenv("OLLAMA_HOST", "http://127.0.0.1:1")
	vault := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(vault, "Note.md"), []byte("---\nsummary: s\n---\nbody\n"), 0o600))
	out, err := runKnowledge(t, "build", "--vault", vault, "--extract", "--model", "nope-model", "--limit", "5")
	require.NoError(t, err, out)
	assert.Contains(t, out, "Reading changed notes with nope-model")
	assert.Contains(t, out, "1 note read (1 failed)", "an unreachable model fails the note, not the build")
	assert.Contains(t, out, "1 note (1 changed)")
	assert.Contains(t, out, "\n  Note.md: ", "the note that failed, with the reason")
	_, err = runKnowledge(t, "build", "--vault", vault, "--extract", "--model", "pybot")
	require.ErrorContains(t, err, "PyBot has no language model")
}

func TestResolveExtractModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("llm:\n  subagent: current\n"), 0o600))
	t.Setenv("KDEPS_CONFIG_PATH", path)
	kc := &config.KnowledgeConfig{Extract: config.KnowledgeExtractConfig{Model: "qwen", Backend: "ollama"}}

	m, b, u := resolveExtractModel(t.Context(), "pinned", kc)
	assert.Equal(t, []string{"pinned", "", ""}, []string{m, b, u})

	m, b, u = resolveExtractModel(t.Context(), "", kc)
	assert.Equal(t, []string{"qwen", "ollama", ""}, []string{m, b, u})

	require.NoError(t, os.WriteFile(path, []byte(
		"llm:\n  backend: ollama\n  base_url: http://127.0.0.1:11434\n  subagent: not-a-free-model\n"), 0o600))
	m, b, u = resolveExtractModel(t.Context(), "", kc)
	assert.Equal(t, []string{"not-a-free-model", "ollama", "http://127.0.0.1:11434"}, []string{m, b, u})

	require.NoError(t, os.WriteFile(path, []byte("llm:\n  subagent: acme/paid-model\n"), 0o600))
	m, b, u = resolveExtractModel(t.Context(), "", kc)
	assert.Equal(t, []string{"acme/paid-model", "openrouter", ""}, []string{m, b, u})

	require.NoError(t, os.WriteFile(path, []byte("llm:\n  subagent: free\n"), 0o600))
	m, b, u = resolveExtractModel(t.Context(), "", kc)
	if m == "" || m == "qwen" {
		t.Fatalf("free subagent = %q %q, want an OpenRouter free id", m, b)
	}
	assert.Equal(t, "openrouter", b)
	assert.Empty(t, u)
}

func TestKnowledgeBuild_ExtractOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("knowledge:\n  build: off\n"), 0o600))
	t.Setenv("KDEPS_CONFIG_PATH", path)
	t.Setenv("KDEPS_DATA_DIR", t.TempDir())
	vault := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(vault, "Note.md"), []byte("body\n"), 0o600))
	_, err := runKnowledge(t, "build", "--vault", vault, "--extract")
	require.ErrorContains(t, err, "knowledge build is off")
}

func TestKnowledgeAdd(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(dir, "config.yaml"))
	out, err := runKnowledge(t, "add", "Refunds: how/when", "The refund window: 45 days.\n\nMore.",
		"--tag", "#billing", "--tag", "money", "--vault", "kb")
	require.NoError(t, err, out)
	assert.Contains(t, out, "Made the vault ")
	file := filepath.Join("kb", "shared", "Refunds- how-when.md")
	assert.Contains(t, out, file, "a relative --vault is below the current folder")
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Regexp(t, `^---\nsummary: "The refund window: 45 days\."\ntags: \[billing, money\]\n`+
		`created: \d{4}-\d\d-\d\d\n---\nThe refund window: 45 days\.\n\nMore\.\n$`, string(data))

	out, err = runKnowledge(t, "recall", "refund window", "--vault", "kb")
	require.NoError(t, err)
	assert.Contains(t, out, "1 note, ~")
	out, err = runKnowledge(t, "check", "--vault", "kb")
	require.NoError(t, err, out)

	_, err = runKnowledge(t, "add", "Refunds: how/when", "x", "--vault", "kb")
	require.ErrorContains(t, err, "exists: edit it")
	_, err = runKnowledge(t, "add", "???", "x", "--vault", "kb")
	require.ErrorContains(t, err, "needs a title")
	_, err = runKnowledge(t, "add", "Empty", " ", "--vault", "kb")
	require.ErrorContains(t, err, "has no text")
	_, err = runKnowledge(t, "add", "X", "x", "--project", "shop", "--vault", "kb")
	require.ErrorContains(t, err, "it has no projects yet")

	card := filepath.Join("kb", "projects", "shop", "shop.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(card), 0o755))
	writeCard := func(status string) {
		require.NoError(t, os.WriteFile(card,
			[]byte("---\ntype: project\nstatus: "+status+"\nnext: x\nupdated: 2026-12-24\n---\n"), 0o600))
	}
	writeCard("active")
	_, err = runKnowledge(t, "add", "X", "x", "--project", "shpo", "--vault", "kb")
	require.ErrorContains(t, err, "its projects are shop")

	c := newKnowledgeCmd()
	var buf bytes.Buffer
	c.SetOut(&buf)
	c.SetIn(bytes.NewBufferString("From stdin\n"))
	c.SetArgs([]string{"add", "Piped", "--project", "Shop", "--summary", "short", "--vault", "kb"})
	require.NoError(t, c.Execute())
	data, err = os.ReadFile(filepath.Join("kb", "projects", "shop", "notes", "Piped.md"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "summary: short\n")

	writeCard("archived")
	out, err = runKnowledge(t, "build", "--vault", "kb")
	require.NoError(t, err)
	assert.Contains(t, out, "Moved project shop to the archive")
	assert.FileExists(t, filepath.Join("kb", "archive", "shop", "notes", "Piped.md"))
	require.NoError(t, os.MkdirAll(filepath.Dir(card), 0o755))
	writeCard("archived")
	out, err = runKnowledge(t, "build", "--vault", "kb")
	require.NoError(t, err)
	assert.Contains(t, out, "Not archived: ")
	assert.FileExists(t, card, "a project is never moved over another one")
}

func TestKnowledgeInit_SaysWhichVaultChatsUse(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(dir, "config.yaml"))
	one, two := filepath.Join(dir, "one"), filepath.Join(dir, "two")
	out, err := runKnowledge(t, "init", one)
	require.NoError(t, err)
	assert.NotContains(t, out, "Chats still use")
	out, err = runKnowledge(t, "init", two)
	require.NoError(t, err)
	assert.Contains(t, out, "Chats still use "+one)

	t.Setenv(knowledge.EnvVault, two)
	got, kc := knowledge.Configured()
	assert.Equal(t, two, got, "the environment wins")
	assert.Equal(t, two, kc.Vault)
}

func TestKnowledgeVaultCheck(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(dir, "config.yaml"))
	vault := filepath.Join(dir, "kb")
	t.Setenv(knowledge.EnvVault, vault)
	c := knowledgeVaultCheck()
	require.Len(t, c, 1)
	assert.Equal(t, config.HealthWarn, c[0].Status)
	assert.Contains(t, c[0].Fix, "kdeps knowledge init")

	require.NoError(t, os.MkdirAll(vault, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(vault, "a.md"), []byte("x"), 0o600))
	c = knowledgeVaultCheck()
	assert.Equal(t, config.HealthPass, c[0].Status)
	assert.Contains(t, c[0].Message, "1 note in ")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("knowledge:\n  enabled: false\n"), 0o600))
	assert.Empty(t, knowledgeVaultCheck(), "off")
}

func TestPrintExtractErrors(t *testing.T) {
	var out bytes.Buffer
	printExtractErrors(&out, map[string]string{"d": "x", "b": "two\nlines", "a": "x", "c": "x", "e": "x"})
	assert.Equal(t, "  a: x\n  b: two lines\n  c: x\n  ... and 2 more\n", out.String())
}

func TestKnowledgeMove(t *testing.T) {
	t.Setenv("KDEPS_CONFIG_PATH", filepath.Join(t.TempDir(), "config.yaml"))
	cleanHome(t)
	vault, base := t.TempDir(), t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", base) // the temporary folder can be in a repository
	old, now := filepath.Join(base, "a", "shop"), filepath.Join(base, "b", "shop")
	require.NoError(t, os.MkdirAll(now, 0o750))
	v := knowledge.Vault{Root: vault}

	out, err := runKnowledge(t, "move", "--vault", vault)
	require.NoError(t, err)
	assert.Contains(t, out, "Every project is still in its folder.")

	_, _, err = v.CreateProject("shop", knowledge.Layout().Sources.Folder, old, time.Now())
	require.NoError(t, err)
	out, err = runKnowledge(t, "move", "--vault", vault)
	require.NoError(t, err)
	assert.Contains(t, out, old)
	assert.Contains(t, out, "kdeps knowledge move PROJECT FOLDER")
	c := newKnowledgeMoveCmd()
	c.Flags().String("vault", vault, "")
	assert.Equal(t, []string{"shop\t" + old}, lostProjectNames(c, ""))

	fresh, err := v.EnsureProject(now, time.Now())
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(fresh.Dir(), "memory"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(fresh.Dir(), "memory", "x.md"), []byte("x"), 0o600))
	out, err = runKnowledge(t, "move", "shop", now, "--vault", vault)
	require.NoError(t, err)
	assert.Contains(t, out, "shop: "+old+" is now "+now)
	assert.Contains(t, out, "Added 1 note of the project b-shop")

	t.Chdir(base)
	_, err = runKnowledge(t, "move", "shop", "--vault", vault)
	require.ErrorContains(t, err, "is still there")
	_, err = runKnowledge(t, "move", "shop", "--vault", filepath.Join(vault, "missing"))
	require.ErrorContains(t, err, "there is no vault in")
}
