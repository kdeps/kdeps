// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A step from kdeps add http_request stops the run on an answer such as
// 404, kdeps validate finds a read of a field that the result does not have
// and of a step that is gone, and a step with no failOnError that got a 404
// says so below the failed case.
func TestBrokenSteps_FoundBeforeAndAtTheRun(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("NO_PROXY", "127.0.0.1")
	t.Setenv("no_proxy", "127.0.0.1")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<!DOCTYPE html>\n<html><head><title>No such page</title></head>" +
			"<body>many lines</body></html>"))
	}))
	defer server.Close()

	require.NoError(t, runRoot(t, "new", "my-agent"))
	t.Chdir("my-agent")
	require.NoError(t, runRoot(t, "add", "http_request", "fetch", "--with", "url="+server.URL+"/prices.json"))
	fetchFile := filepath.Join("resources", "fetch.yaml")
	responseFile := filepath.Join("resources", "response.yaml")
	edit := func(file, old, with string) {
		t.Helper()
		text, err := os.ReadFile(file)
		require.NoError(t, err)
		require.Contains(t, string(text), old)
		require.NoError(t, os.WriteFile(file, []byte(strings.Replace(string(text), old, with, 1)), 0o600))
	}
	step, err := os.ReadFile(fetchFile)
	require.NoError(t, err)
	assert.Contains(t, string(step), "\n    failOnError: true  # ")

	// A field that the result of http_request does not have is an error.
	edit(responseFile, "get('llm').model", "get('fetch').boddy")
	err = runRoot(t, "validate")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "get('fetch').boddy: the output of the step fetch (http_request) "+
		"has no field boddy; did you mean get('fetch').body?")

	// A read of a step that the project does not have is a warning.
	edit(responseFile, "get('fetch').boddy", "get('prices').data.tea")
	out := stdoutOf(t, func() { err = runRoot(t, "validate") })
	require.NoError(t, err)
	assert.Contains(t, out, "get('prices'): the project has no step prices (steps: fetch, llm, response)")

	// The new step stops the run at the 404, with the title of the page.
	edit(responseFile, "get('prices').data.tea", "get('fetch').data.tea")
	out = stdoutOf(t, func() { err = runRoot(t, "test") })
	require.Error(t, err)
	assert.Contains(t, out, "step fetch failed: ")
	assert.Contains(t, out, "HTTP 404 Not Found from GET "+server.URL+"/prices.json: "+
		`an HTML page with the title "No such page"`)
	assert.NotContains(t, out, "many lines")

	// A step with no failOnError goes on, and the failed case says why.
	edit(fetchFile, "    failOnError: true", "    # failOnError: true")
	out = stdoutOf(t, func() { err = runRoot(t, "test") })
	require.Error(t, err)
	assert.Contains(t, out, "note: the step fetch got HTTP 404 and the run went on. "+
		"failOnError: true stops the run at this step")

	// failOnError: false says that the status is expected: no note.
	edit(fetchFile, "    # failOnError: true", "    failOnError: false")
	out = stdoutOf(t, func() { err = runRoot(t, "test") })
	require.Error(t, err)
	assert.NotContains(t, out, "the run went on")
}

// A field read on a step whose result is text, and a wrong field on the
// result of a write tool, are errors of kdeps validate at the line of the
// read. kdeps rename changes a value of the response with no {{ }}.
func TestBrokenSteps_TextResultAndWriteToolFields(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")

	require.NoError(t, runRoot(t, "new", "my-agent"))
	t.Chdir("my-agent")
	require.NoError(t, runRoot(t, "add", "read_file", "page", "--with", "file_path=README.md"))
	require.NoError(t, runRoot(t, "add", "sheet_write", "rows", "--with", "file_path=out.xlsx"))
	responseFile := filepath.Join("resources", "response.yaml")
	text, err := os.ReadFile(responseFile)
	require.NoError(t, err)
	lines := strings.Count(string(text), "\n")
	more := "    page: get('page')\n    saved: get('rows').file_path\n    first: page.lines\n"
	require.NoError(t, os.WriteFile(responseFile, []byte(string(text)+more), 0o600))
	require.NoError(t, runRoot(t, "validate"))

	more += "    title: get('page').content\n    sheet: \"{{ get('rows').path }}\"\n"
	require.NoError(t, os.WriteFile(responseFile, []byte(string(text)+more), 0o600))
	err = runRoot(t, "validate")
	require.Error(t, err)
	assert.Contains(t, err.Error(), fmt.Sprintf("response.yaml:%d:12: get('page').content: "+
		"the output of the step page (read_file) is text, which has no field content. Read get('page'), or fromJSON(get('page')) for a field of a text with JSON", lines+4))
	assert.Contains(t, err.Error(), fmt.Sprintf("response.yaml:%d:", lines+5)+
		"16: get('rows').path: the output of the step rows (sheet_write) has no field path. "+
		"Its fields: file_path, sheet, added, changed, note")

	out := stdoutOf(t, func() { err = runRoot(t, "rename", "page", "readme") })
	require.NoError(t, err)
	assert.NotContains(t, out, "Not changed")
	text, err = os.ReadFile(responseFile)
	require.NoError(t, err)
	assert.Contains(t, string(text), "    first: readme.lines\n    title: get('readme').content\n")
}
