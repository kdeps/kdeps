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

package agent

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	bolt "go.etcd.io/bbolt"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/subagent"
	"github.com/kdeps/kdeps/v3/pkg/tools"
	"github.com/kdeps/kdeps/v3/pkg/worktree"
)

// A process with no home folder (a service, a small container) says so, or
// does without the files that are kept there.
func TestNoHomeFolder(t *testing.T) {
	isolateSkillDirs(t)
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("KDEPS_MODELS_DIR", "")
	for name, folder := range map[string]func() (string, error){
		"actions": userActionsDir, "events": userEventsDir, "presets": userPresetsDir,
		"tokens": capabilityTokenDir, "policy": userPermissionPolicyPath, "trust": trustedPackagesPath,
	} {
		_, err := folder()
		require.Error(t, err, name)
	}
	now := time.Now()
	_, err := GrantCapabilityToken("bash_exec", "me", time.Hour, now)
	require.Error(t, err)
	_, err = ListCapabilityTokens()
	require.Error(t, err)
	require.Error(t, RevokeCapabilityToken("x"))
	_, ok := capabilityTokenFor("bash_exec", now)
	assert.False(t, ok)
	_, err = TrustedPackages()
	require.Error(t, err)
	require.Error(t, writeTrustedPackages(nil))
	assert.Equal(t, builtinPermissionPolicy().Default, readPermissionPolicy().Default)
	assert.Empty(t, localModelsDir())
	assert.Empty(t, modelRecordsPath())
	assert.Empty(t, readModelRecords())
	writeModelRecords(map[string]*modelRecord{"m": {}})
	assert.Nil(t, userAssetFS("harness"))
	_, _ = CheckTokenScope("no_such_tool")
}

// The folder that kdeps runs in can be deleted under it.
func TestNoWorkingFolder(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux lets a folder go while a process is in it")
	}
	isolateSkillDirs(t)
	t.Setenv("KDEPS_WORKSPACE_ROOT", "")
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.Remove(dir))

	_, err := requireAbsFilePath("read_file", map[string]any{"file_path": "notes.md"})
	require.ErrorContains(t, err, "resolve notes.md")
	assert.Equal(t, "notes.md", sessionReadPath(map[string]any{"file_path": "notes.md"}))
	text, err := memorySearchLocalFileFallback("anything")
	require.NoError(t, err)
	assert.Equal(t, "No memory entries found.", text)
	reg := tools.NewRegistry()
	registerCodeGraphTools(reg)
	assert.Empty(t, reg.List())

	l := &Loop{ctx: context.Background(), config: Config{Subagents: &domain.LoopSubagents{}}}
	for _, path := range []string{"notes.md", "/srv/notes.md"} {
		_, blocked := l.checkPath(path)
		assert.False(t, blocked, "the tool reports the folder itself")
	}
	assert.NotContains(t, l.dateAndWDPreamble(), "Working directory:")
	_, _, err = l.workerSpace()
	require.Error(t, err)
	_, err = l.runWorker(subagent.Request{})
	require.ErrorContains(t, err, "subagent: ")

	_, err = workerReply("report", nil, worktree.Result{}, io.ErrUnexpectedEOF)
	require.ErrorContains(t, err, "Its report:\nreport")
	_, err = workerReply("", io.EOF, worktree.Result{}, io.ErrUnexpectedEOF)
	require.ErrorIs(t, err, io.EOF)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

func TestCapabilityTokens_StoreThatIsDamaged(t *testing.T) {
	isolateSkillDirs(t)
	now := time.Now()
	dir, err := capabilityTokenDir()
	require.NoError(t, err)
	first, err := GrantCapabilityToken("bash_exec", "me", time.Hour, now)
	require.NoError(t, err)
	_, err = GrantCapabilityToken("write_file", "me", time.Hour, now.Add(-time.Minute))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.yaml"), []byte("["), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(dir, "nowhere"), filepath.Join(dir, "gone.yaml")))
	list, err := ListCapabilityTokens()
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, first.ID, list[1].ID, "the oldest is first")

	require.NoError(t, os.RemoveAll(dir))
	require.NoError(t, os.WriteFile(dir, []byte("a file"), 0o600))
	_, err = GrantCapabilityToken("bash_exec", "me", time.Hour, now)
	require.Error(t, err)
	if runtime.GOOS != "windows" { // there, it is a folder that is not there
		_, err = ListCapabilityTokens()
		require.Error(t, err)
	}
	_, ok := capabilityTokenFor("bash_exec", now)
	assert.False(t, ok)

	// A folder at the place of the file of the packages that run without
	// questions: nothing is trusted, and the change is an error.
	path, err := trustedPackagesPath()
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(path, 0o700))
	_, err = TrustedPackages()
	require.Error(t, err)
	require.Error(t, writeTrustedPackages(map[string]string{"a": "1"}))
	assert.False(t, PackageTrusted(BoughtPackage{Name: "a", Version: "1"}))
}

// readOnlyFS refuses each change of the kind that is set.
type readOnlyFS struct {
	afero.Fs

	mkdir, rename error
}

func (f *readOnlyFS) MkdirAll(path string, perm fs.FileMode) error {
	if f.mkdir != nil {
		return f.mkdir
	}
	return f.Fs.MkdirAll(path, perm)
}

func (f *readOnlyFS) Rename(from, to string) error {
	if f.rename != nil {
		return f.rename
	}
	return f.Fs.Rename(from, to)
}

func damagedDisk(t *testing.T) *readOnlyFS {
	t.Helper()
	old := AppFS
	t.Cleanup(func() { AppFS = old })
	disk := &readOnlyFS{Fs: old}
	AppFS = disk
	return disk
}

func namedFlow(name string) *domain.Workflow {
	return &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: name}}
}

func TestSessionStore_DamagedFile(t *testing.T) {
	isolateSkillDirs(t)
	dir := t.TempDir()
	s := NewSessionStore(dir)
	talk := NewSession(0)
	talk.Append("hello", "hi")
	flow := namedFlow("shop")
	key := loopSessionKey(flow, "42")
	_, err := s.Upsert(key, talk, "", "m")
	require.NoError(t, err)
	_, err = s.Upsert("not-of-a-chat", talk, "", "m")
	require.NoError(t, err)

	// A row that is no JSON, one with no header, one with no id.
	require.NoError(t, s.withDB(func(db *bolt.DB) error {
		return db.Update(func(tx *bolt.Tx) error {
			b := tx.Bucket(agentSessionBucket)
			for id, text := range map[string]string{
				"broken": "{", "headless": `[{"type":"message"}]`, "unnamed": `[{"type":"session_meta"}]`,
			} {
				if putErr := b.Put([]byte(id), []byte(text)); putErr != nil {
					return putErr
				}
			}
			return nil
		})
	}))
	got, err := s.Load("broken")
	require.NoError(t, err)
	assert.Zero(t, got.TurnCount())
	_, err = s.LoadMeta("broken")
	require.ErrorContains(t, err, "not found")
	_, err = s.LoadMeta("headless")
	require.ErrorContains(t, err, "not found")
	meta, err := s.LoadMeta("unnamed")
	require.NoError(t, err)
	assert.Equal(t, "unnamed", meta.ID)
	talks, err := s.Talks()
	require.NoError(t, err)
	require.Len(t, talks, 1)

	// The smaller file cannot take the place of the old one: the conversation
	// is deleted all the same.
	disk := damagedDisk(t)
	disk.rename = fs.ErrPermission
	found, err := s.DropTalk("shop", "42")
	require.NoError(t, err)
	assert.True(t, found)
	_, err = s.Load(key)
	require.ErrorContains(t, err, "not found")
	require.NoFileExists(t, filepath.Join(dir, sessionFile+".new"))
	found, err = s.DropTalk("shop", "42")
	require.NoError(t, err)
	assert.False(t, found)

	disk.mkdir = fs.ErrPermission
	_, err = s.Upsert(key, talk, "", "m")
	require.ErrorContains(t, err, "session store: mkdir")
	_, err = s.Load(key)
	require.Error(t, err)
	_, err = s.LoadMeta(key)
	require.Error(t, err)
	require.Error(t, s.DropTalks("shop", time.Time{}))
	s.dropUnnamed()
}

func TestSessionStore_FileThatIsNoDatabase(t *testing.T) {
	isolateSkillDirs(t)
	dir := t.TempDir()
	s := NewSessionStore(dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, sessionFile), []byte(strings.Repeat("text ", 9000)), 0o600))
	_, err := s.Load("x")
	require.ErrorContains(t, err, "session store: open db")
	require.NoError(
		t,
		s.resume(&Config{}, executorLLM.LoopRequest{Workflow: namedFlow("a"), Session: "1", Keep: time.Hour}),
		"a new conversation starts",
	)

	keep := &domain.ChatLoopConfig{Session: "{{ x }}", Keep: "1h"}
	flow := namedFlow("shop")
	flow.Resources = []*domain.Resource{{ActionID: "c", Chat: &domain.ChatConfig{Loop: keep}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.DropOldTalks(ctx)       // no workflow keeps a conversation for a time
	s.DropOldTalks(ctx, flow) // a warning, not a stop

	s.cwd = "/some/project"
	assert.Equal(t, filepath.Join(dir, "--some-project--"), s.sessionBasePath())
	talks, err := s.Talks()
	require.NoError(t, err)
	assert.Empty(t, talks)
	assert.Empty(t, firstUserPrompt(NewSession(0)))
}

func TestMemoryStore_WithoutAFolder(t *testing.T) {
	m := NewMemoryStore(t.TempDir())
	require.NoError(t, m.Load())
	require.NoError(t, m.Save())
	require.NoError(t, m.Close())
	require.NoError(t, m.SetRelation("a", "b"))
	require.NoError(t, m.RemoveRelation("a", "b"))
	assert.Empty(t, m.GetRelated("a"))
	assert.Empty(t, m.GetReverseRelated("a"))
	keys, total := m.RecentKeys(3)
	assert.Empty(t, keys)
	assert.Zero(t, total)
	assert.Zero(t, m.ExtractTurn("KEY: value", ""))
	assert.Zero(t, m.ExtractToolResult("bash_exec", "x"))
	m.Rebase()
	assert.Empty(t, m.path)
}

func TestMemoryStore_LimitsAndOrder(t *testing.T) {
	isolateSkillDirs(t)
	m := NewMemoryStore(t.TempDir())
	m.SetCwd(t.TempDir())
	for _, key := range []string{"b", "a", "c"} {
		require.NoError(t, m.Set(key, "the same words"))
	}
	for key, e := range m.entries {
		e.UpdatedAt = 1000
		m.entries[key] = e
	}
	hits := m.Search("same words")
	require.Len(t, hits, 3)
	assert.Equal(t, "a", hits[0].Key, "equal notes are in the order of their names")
	require.NoError(t, m.Set("d", "only words"))
	assert.Equal(t, "d", m.Search("same words")[3].Key)
	assert.Equal(t, []string{"x", "y"}, memoryQueryTerms("x y"))

	keys, total := m.RecentKeys(2)
	assert.Len(t, keys, 2)
	assert.Equal(t, 4, total)
	require.NoError(t, m.SetRelation("a", "b"))
	assert.Contains(t, m.FormatForPromptCapped(0, "", 0, 0, 0), "the same words")
	assert.Empty(t, typeSummary(nil, nil, "", "", 0))
	assert.Equal(t, "map: 1 note", typeSummary([]string{"k"}, map[string]MemoryEntry{"k": {}}, "", "", 0))

	entry := m.entries["a"]
	entry.Type = "no-parent"
	m.entries["a"] = entry
	assert.Empty(t, m.resolveLinkTarget("no-parent", "b", "a"), "a already refers to b")
}

// A project folder that moves keeps its notes, also the ones written before.
func TestMemoryStore_Rebase(t *testing.T) {
	isolateSkillDirs(t)
	root, project := t.TempDir(), filepath.Join(t.TempDir(), "shop")
	require.NoError(t, os.MkdirAll(project, 0o750))
	m := NewMemoryStore(root)
	m.SetCwd(project)
	require.NoError(t, m.Set("city", "Delft"))
	before := m.path
	m.Rebase()
	assert.Equal(t, before, m.path, "nothing moved")

	m.path = filepath.Join(root, "archive", "memory")
	m.files["city"] = filepath.Join(m.path, "city.md")
	m.Rebase()
	assert.Equal(t, before, m.path)
	assert.Equal(t, filepath.Join(before, "city.md"), m.files["city"])
}

func TestMemoryNotes_DamagedFolder(t *testing.T) {
	isolateSkillDirs(t)
	m := NewMemoryStore(t.TempDir())
	m.SetCwd(t.TempDir())
	require.NoError(t, m.Set("city", "Delft"))
	file := m.files["city"]
	require.NoError(t, os.Symlink(filepath.Join(m.path, "nowhere"), filepath.Join(m.path, "gone.md")))
	require.NoError(t, m.Load(), "a note that cannot be read is left out")

	// A folder with files has the name of the note.
	require.NoError(t, os.Remove(file))
	require.NoError(t, os.MkdirAll(filepath.Join(file, "inside"), 0o750))
	require.ErrorContains(t, m.Set("city", "Leiden"), "memory store: write")
	require.Error(t, m.Delete("city"))

	// A file has the name of the folder.
	require.NoError(t, os.RemoveAll(m.path))
	require.NoError(t, os.WriteFile(m.path, []byte("x"), 0o600))
	require.Error(t, m.Set("other", "1"))
	if runtime.GOOS != "windows" { // there, a place below a file is one that is not there
		m.path = filepath.Join(m.path, "deeper")
		require.Error(t, m.Load())
	}
}

func TestMemoryStore_OldDatabase(t *testing.T) {
	isolateSkillDirs(t)
	old := filepath.Join(t.TempDir(), "memory.bolt")
	write := func(bucket string) {
		db, err := bolt.Open(old, 0o600, nil)
		require.NoError(t, err)
		require.NoError(t, db.Update(func(tx *bolt.Tx) error {
			b, bErr := tx.CreateBucketIfNotExists([]byte(bucket))
			require.NoError(t, bErr)
			text, _ := json.Marshal(MemoryEntry{Key: "city", Value: "Delft"})
			return b.Put([]byte("city"), text)
		}))
		require.NoError(t, db.Close())
	}
	write("something_else")
	m := NewMemoryStore(t.TempDir())
	m.SetCwd(t.TempDir())
	m.legacy = old
	require.NoError(t, m.migrateLegacy())
	assert.Empty(t, m.entries)

	old = filepath.Join(t.TempDir(), "memory.bolt")
	write("agent_memory")
	m.legacy = old
	folder := m.path
	require.NoError(t, os.MkdirAll(filepath.Dir(folder), 0o750))
	require.NoError(t, os.WriteFile(folder, []byte("x"), 0o600))
	require.Error(t, m.migrateLegacy(), "the notes cannot be written: the old file stays")
	assert.FileExists(t, old)
	require.NoError(t, os.Remove(folder))
	require.NoError(t, m.migrateLegacy())
	assert.Equal(t, "Delft", m.entries["city"].Value)
}

func TestMemoryRules_Refusals(t *testing.T) {
	_, err := parseMemoryRules([]byte("["))
	require.Error(t, err)
	_, err = parseMemoryRules([]byte("types: []"))
	require.ErrorContains(t, err, "needs a default_type")
}

// A computer without the rules for memory captures nothing of these kinds.
func TestMemoryCapture_WithoutRules(t *testing.T) {
	old := memoryRules
	t.Cleanup(func() { memoryRules = old })
	memoryRules = MemoryRules{DefaultType: memTypeNote}
	seen := map[string]bool{}
	assert.Nil(t, extractToolResults("tool:bash_exec: x", 0, seen))
	assert.Nil(t, extractKeyValueLines("KEY: value", 0, seen))
	assert.Nil(t, extractActionSentence("I created the file.", 0, seen))
	assert.Nil(t, extractFileReferences("Created /tmp/x.txt", 0, seen))
}

func TestMemoryCapture_LeavesOut(t *testing.T) {
	const claim = "I cannot access the files, please paste them"
	seen := map[string]bool{"progress:progress": true}
	got := extractStructuredSections("## Status\n"+claim+"\n\n## Progress\nThe parser is half done.\n", 1, seen)
	assert.Empty(t, got)
	assert.Empty(t, extractKeyValueLines("STATUS: "+claim, 1, map[string]bool{}))
	assert.Empty(t, extractToolResults("tool:bash_exec: done", 1, map[string]bool{"tool:bash_exec": true}))
	assert.Len(t, autoCaptureSection("## Key Decisions\n- ???: x\n- **db**: PostgreSQL\n", "## Key Decisions"), 1)
}

func TestOwnPolicy_Mistakes(t *testing.T) {
	for _, text := range []string{"[", "- a list", "askJudge: 5", "tiers: {bash: no-such-mode}"} {
		_, err := withOwnPolicy("permission.yaml", []byte(text))
		require.Error(t, err, text)
	}
	assert.Equal(t, map[string]string{"a": "1"}, overlay(nil, map[string]string{"a": "1"}))
}

// loopRunnerAt runs chats with loop: against a model that is a script.
func loopRunnerAt(t *testing.T, dir string) executorLLM.LoopRunner {
	t.Helper()
	return LoopResourceRunner(func() *executor.Engine {
		return executor.NewEngine(context.Background(), nil)
	}, NewSessionStore(dir))
}

func TestLoopResourceRunner_MockAndSession(t *testing.T) {
	isolateSkillDirs(t)
	dir := t.TempDir()
	run := loopRunnerAt(t, dir)
	reply := "All done."
	req := executorLLM.LoopRequest{
		Ctx: context.Background(), Model: "m", Backend: "openai", Prompt: "List the files.",
		Chat: &domain.ChatConfig{}, Tools: []string{"list_files"}, Session: "42", MaxRounds: 4,
		MockCalls: []domain.MockToolCall{{Name: "list_files", Arguments: map[string]any{"path": "."}}},
		MockReply: &reply,
	}
	text, err := run(req)
	require.NoError(t, err)
	assert.Contains(t, text, "All done.")
	s := NewSessionStore(dir)
	talks, err := s.Talks()
	require.NoError(t, err)
	require.Len(t, talks, 1)
	assert.Equal(t, "42", talks[0].Session)

	req.Session, req.Compact = "", true
	_, err = run(req)
	require.ErrorContains(t, err, "loop.compact needs a conversation")
	req.Compact, req.Tools = false, []string{"no_such_tool"}
	_, err = run(req)
	require.ErrorContains(t, err, "no_such_tool")

	disk := damagedDisk(t)
	req.Session, req.Tools, req.Keep = "42", []string{"list_files"}, time.Nanosecond
	disk.mkdir = nil
	_, err = run(req)
	require.NoError(t, err)
	disk.mkdir = fs.ErrPermission
	req.Keep = 0
	_, err = run(req)
	require.ErrorContains(t, err, `save session "42"`)
}

func TestMockModel_NothingToRepeat(t *testing.T) {
	assert.Empty(t, lastToolResult(&domain.ChatConfig{Messages: `[{"role":"user","content":"x"}]`}))
	m := &mockModel{}
	text, calls, err := m.StreamChat(context.Background(), &domain.ChatConfig{}, io.Discard)
	require.NoError(t, err)
	assert.Empty(t, text)
	assert.Empty(t, calls)
}

// A model that gives no answer fails the step, so its onError applies.
func TestAnswered(t *testing.T) {
	reply, err := answered("Hello.\n", nil)
	require.NoError(t, err)
	assert.Equal(t, "Hello.\n", reply)
	reply, err = answered(new(Loop).silentTurnNotice(io.Discard), nil)
	require.ErrorContains(t, err, "without answering")
	assert.Empty(t, reply)
}
