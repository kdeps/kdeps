package toolguard

import (
	"testing"
)

func TestLooksLikeConfabulation(t *testing.T) {
	if !LooksLikeConfabulation("I cannot access the files, please paste them") {
		t.Error("should detect confabulation")
	}
	if LooksLikeConfabulation("Here is the answer to your question.") {
		t.Error("false positive")
	}
	if LooksLikeConfabulation("short") {
		t.Error("too short should be false")
	}
}

// Phrasings where the model blames the environment for empty tool results
// instead of retrying with a real fenced tool call. Each must be caught so
// the confab-retry loop forces another turn.
func TestLooksLikeConfabulation_EnvironmentBlame(t *testing.T) {
	cases := []string{
		`All bash_exec calls are returning "NO CONTENT AVAILABLE" regardless of command.`,
		"This appears to be an infrastructure problem preventing me from accessing the filesystem.",
		"The issue requires resolution at the system level before I can proceed.",
		"There is a critical system failure: all bash_exec calls return nothing.",
		"The execution environment is not functioning properly.",
		"I cannot complete the task without working tool access.",
	}
	for _, c := range cases {
		if !LooksLikeConfabulation(c) {
			t.Errorf("should detect environment-blame confabulation: %q", c)
		}
	}
	// A genuine final answer that merely mentions the word "system" must not trip.
	if LooksLikeConfabulation("The system prompt controls the assistant's behavior on every turn.") {
		t.Error("false positive on a normal sentence mentioning 'system'")
	}
}

func TestLooksLikeHallucinatedCompletion(t *testing.T) {
	if !LooksLikeHallucinatedCompletion("I've created the file and updated the README") {
		t.Error("should detect hallucination")
	}
	if LooksLikeHallucinatedCompletion("What would you like to do?") {
		t.Error("false positive")
	}
	if LooksLikeHallucinatedCompletion("short") {
		t.Error("too short should be false")
	}
}

// /mnt/data is the mount of a provider's own sandbox filesystem, not the
// caller's real disk. A reply that reports facts about it describes the
// wrong machine. A model explored an empty /mnt/data and reported "no
// project found" for a real, populated local repository.
func TestLooksLikeHallucinatedCompletion_ProviderSandboxPath(t *testing.T) {
	if !LooksLikeHallucinatedCompletion(
		"## Current project status\n\n- Project directory: `/mnt/data`\n- Files present: None",
	) {
		t.Error("should flag a reply reporting facts about /mnt/data as a hallucinated completion")
	}
}
