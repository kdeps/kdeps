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

package agent

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func toolHistory(t *testing.T, msgs []map[string]any) string {
	t.Helper()
	b, err := json.Marshal(msgs)
	if err != nil {
		t.Fatalf("marshal history: %v", err)
	}
	return string(b)
}

func TestGatheredToolDigest_InlinesResultsSkipsBlocks(t *testing.T) {
	history := toolHistory(t, []map[string]any{
		{"role": RoleUser, toolParamContent: "world news"},
		{"role": "tool", "name": "web_scraper", toolParamContent: "BBC: ceasefire signed in region X"},
		{"role": "tool", "name": "web_search", toolParamContent: "convergence (5 calls): ALL web/search calls blocked"},
		{"role": "tool", "name": "web_scraper", toolParamContent: "Reuters: markets rose 2%"},
	})
	digest := gatheredToolDigest(history, effectiveBytes(eventForceAnswerDigest, 12*1024))

	if !strings.Contains(digest, "ceasefire signed") || !strings.Contains(digest, "markets rose 2%") {
		t.Fatalf("digest missing gathered research:\n%s", digest)
	}
	if strings.Contains(digest, "convergence (") {
		t.Fatalf("digest must skip convergence-block notices:\n%s", digest)
	}
	if !strings.Contains(digest, "[web_scraper]") {
		t.Fatalf("digest should label results by tool name:\n%s", digest)
	}
}

// The force-answer inlining is tool-type agnostic: every category's limiter
// emits the same "convergence (N calls): ..." error, so bash/file/code blocks
// are skipped while their gathered results are inlined, exactly like web.
func TestGatheredToolDigest_AllToolTypes(t *testing.T) {
	history := toolHistory(t, []map[string]any{
		{"role": "tool", "name": "bash_exec", toolParamContent: "go version go1.26"},
		{
			"role":           "tool",
			"name":           "bash_exec",
			toolParamContent: "convergence (25 calls): ALL shell commands blocked — consolidate your approach and continue without bash_exec",
		},
		{"role": "tool", "name": "read_file", toolParamContent: "package main func main"},
		{
			"role":           "tool",
			"name":           "read_file",
			toolParamContent: "convergence (40 calls): ALL file reads blocked — work with what you have already read",
		},
		{"role": "tool", "name": "search_local", toolParamContent: "loop.go:914 appendToolRoundTrip"},
		{
			"role":           "tool",
			"name":           "search_local",
			toolParamContent: "convergence (15 calls): ALL code searches blocked — narrow your approach and work with existing results",
		},
	})
	digest := gatheredToolDigest(history, effectiveBytes(eventForceAnswerDigest, 12*1024))

	for _, want := range []string{"go version go1.26", "package main func main", "loop.go:914 appendToolRoundTrip"} {
		if !strings.Contains(digest, want) {
			t.Fatalf("digest missing gathered %q:\n%s", want, digest)
		}
	}
	if strings.Contains(digest, "convergence (") {
		t.Fatalf("digest must skip every tool type's convergence-block notice:\n%s", digest)
	}
}

func TestGatheredToolDigest_Truncates(t *testing.T) {
	const limit = 64
	big := strings.Repeat("x", limit*2)
	history := toolHistory(t, []map[string]any{
		{"role": "tool", "name": "web_scraper", toolParamContent: big},
	})
	digest := gatheredToolDigest(history, limit)
	if len(digest) > limit+len("\n...[truncated]") {
		t.Fatalf("digest not truncated: %d bytes", len(digest))
	}
	if !strings.HasSuffix(digest, "[truncated]") {
		t.Fatal("expected truncation marker")
	}
}

// Over budget, the newest results win: a late page scrape carries more of the
// answer than the first search snippets.
func TestGatheredToolDigest_KeepsMostRecent(t *testing.T) {
	filler := strings.Repeat("o", 400)
	history := toolHistory(t, []map[string]any{
		{"role": "tool", "name": "web_search", toolParamContent: "OLDEST " + filler},
		{"role": "tool", "name": "web_search", toolParamContent: "MIDDLE " + filler},
		{"role": "tool", "name": "web_scraper", toolParamContent: "NEWEST " + filler},
	})
	digest := gatheredToolDigest(history, 600) // fits roughly one result

	if !strings.Contains(digest, "NEWEST") {
		t.Fatalf("most recent result must be kept:\n%s", digest)
	}
	if strings.Contains(digest, "OLDEST") {
		t.Fatalf("oldest result should be dropped when over budget:\n%s", digest)
	}
}

// The last result is kept even when it alone blows the budget (then truncated).
func TestGatheredToolDigest_KeepsLastEvenIfOversized(t *testing.T) {
	history := toolHistory(t, []map[string]any{
		{"role": "tool", "name": "web_scraper", toolParamContent: strings.Repeat("z", 5000)},
	})
	if d := gatheredToolDigest(history, 100); d == "" {
		t.Fatal("an oversized sole result must still be inlined (truncated), not dropped")
	}
}

// Truncation must not split a UTF-8 rune — scraped CJK/accented text would
// otherwise become invalid UTF-8 in the prompt.
func TestGatheredToolDigest_TruncatesOnRuneBoundary(t *testing.T) {
	history := toolHistory(t, []map[string]any{
		{"role": "tool", "name": "web_scraper", toolParamContent: strings.Repeat("世界", 2000)},
	})
	digest := gatheredToolDigest(history, 501) // odd budget: lands mid-rune
	if !utf8.ValidString(digest) {
		t.Fatalf("digest must remain valid UTF-8 after truncation")
	}
}

func TestTruncateAtRune(t *testing.T) {
	if got := truncateAtRune("hello", 100); got != "hello" {
		t.Fatalf("under budget should pass through, got %q", got)
	}
	got := truncateAtRune(strings.Repeat("世", 10), 7) // 世 = 3 bytes; 7 lands mid-rune
	if !utf8.ValidString(got) {
		t.Fatalf("truncation split a rune: %q", got)
	}
	if !strings.HasSuffix(got, "[truncated]") {
		t.Fatalf("expected truncation marker, got %q", got)
	}
}

func TestGatheredToolDigest_EmptyWhenNoToolResults(t *testing.T) {
	history := toolHistory(t, []map[string]any{
		{"role": RoleUser, toolParamContent: "hi"},
		{"role": RoleAssistant, toolParamContent: "hello"},
	})
	if d := gatheredToolDigest(history, effectiveBytes(eventForceAnswerDigest, 12*1024)); d != "" {
		t.Fatalf("expected empty digest, got %q", d)
	}
}

func TestForceAnswerConfig_InlinesGatheredResults(t *testing.T) {
	history := toolHistory(t, []map[string]any{
		{"role": RoleUser, toolParamContent: "world news"},
		{"role": "tool", "name": "web_scraper", toolParamContent: "BBC: ceasefire signed in region X"},
	})
	cfg := &domain.ChatConfig{
		Tools:    []domain.Tool{{Name: "web_search"}},
		Messages: history,
	}
	got := forceAnswerConfig(t.Context(), cfg)

	if len(got.Tools) != 0 {
		t.Fatal("forceAnswerConfig must strip tools")
	}
	if !strings.Contains(got.Prompt, "ceasefire signed") {
		t.Fatalf("forced prompt must inline gathered research so the model sees it:\n%s", got.Prompt)
	}
	if !strings.Contains(got.Prompt, "Tool budget exhausted") {
		t.Fatalf("forced prompt missing the answer directive:\n%s", got.Prompt)
	}
}

func TestForceAnswerConfig_NoToolsNoOp(t *testing.T) {
	cfg := &domain.ChatConfig{Prompt: "keep"}
	if got := forceAnswerConfig(t.Context(), cfg); got != cfg {
		t.Fatal("forceAnswerConfig should be a no-op when there are no tools")
	}
}

func TestRunStreaming_IdenticalToolCallsAskForAnAnswer(t *testing.T) {
	isolateEventsAndPresetsHome(t)
	calls := []domain.StreamedToolCall{
		{ID: "c1", Name: "noop", Arguments: `{}`},
		{ID: "c2", Name: "noop", Arguments: `{}`},
		{ID: "c3", Name: "noop", Arguments: `{}`},
	}
	ms := &cfgRecordingStreamer{inner: mockStreamer{responses: []mockStreamResponse{
		{toolCalls: []domain.StreamedToolCall{calls[0]}},
		{toolCalls: []domain.StreamedToolCall{calls[1]}},
		{toolCalls: []domain.StreamedToolCall{calls[2]}},
		{content: "the file is unchanged"},
	}}}
	loop := newStreamingLoop(ms, 8)
	var buf bytes.Buffer
	got, err := loop.RunStreaming(t.Context(), "check the file", &buf)
	require.NoError(t, err)
	assert.Contains(t, got, "the file is unchanged")
	assert.NotContains(t, buf.String(), "ending the turn")
	require.GreaterOrEqual(t, len(ms.cfgs), 4)
	last := ms.cfgs[3]
	assert.Empty(t, last.Tools)
	assert.Contains(t, last.Prompt, "Do not call it again")
	assert.Contains(t, last.Prompt, "noop ok")
}

// On the first round the user's question still rides in Prompt. Forcing an
// answer there (maxRounds: 1) must keep it, or the model only sees the
// "Tool budget exhausted" directive and answers nothing.
func TestForceAnswerConfig_KeepsPendingUserPrompt(t *testing.T) {
	cfg := &domain.ChatConfig{
		Tools:  []domain.Tool{{Name: "web_search"}},
		Prompt: "what is the capital of France?",
	}
	got := forceAnswerConfig(t.Context(), cfg)

	assert.Empty(t, got.Tools)
	require.True(t, strings.HasPrefix(got.Prompt, "what is the capital of France?"),
		"forced prompt must lead with the user's question:\n%s", got.Prompt)
	assert.Contains(t, got.Prompt, "Tool budget exhausted")
	assert.Equal(t, "what is the capital of France?", cfg.Prompt, "input config must not change")
}

func TestRunStreaming_MaxRoundsOneSendsUserPrompt(t *testing.T) {
	isolateEventsAndPresetsHome(t)
	ms := &cfgRecordingStreamer{inner: mockStreamer{responses: []mockStreamResponse{
		{content: "Paris"},
	}}}
	loop := newStreamingLoop(ms, 1)
	var buf bytes.Buffer
	got, err := loop.RunStreaming(t.Context(), "what is the capital of France?", &buf)
	require.NoError(t, err)
	assert.Contains(t, got, "Paris")
	require.Len(t, ms.cfgs, 1)
	first := ms.cfgs[0]
	assert.Empty(t, first.Tools, "the only round is the forced final round")
	assert.Contains(t, first.Prompt, "what is the capital of France?")
	assert.Contains(t, first.Prompt, "Tool budget exhausted")
}
