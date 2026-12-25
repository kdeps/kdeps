// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/templates"
)

// Every help screen is plain ASCII text: no NUL byte in the --instrument
// default, and no bullet characters.
func TestHelp_PlainText(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"run", "--help"}, {"new", "--help"}, {"validate", "--help"}} {
		root := NewRootCmd()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(args)
		require.NoError(t, root.Execute(), args)
		text := out.String()
		for _, r := range text {
			assert.True(t, r == '\n' || r == '\t' || (r >= ' ' && r <= '~'), "%v: non-ASCII %q", args, r)
		}
		if args[0] == "run" {
			assert.Contains(t, text, `--instrument string[="auto"]`)
			assert.NotContains(t, text, "Instant startup")
		}
		if args[0] == "new" {
			assert.Contains(t, text, "Project template: "+newTemplateNames)
		}
	}
}

// The --template help names each template kdeps new accepts.
func TestNewTemplateNames_MatchTheAssets(t *testing.T) {
	src, err := filepath.Abs(filepath.Join("..", "assets"))
	require.NoError(t, err)
	t.Setenv("KDEPS_ASSETS_SRC", src)
	want := append(templates.ProjectScaffolds(), componentTemplate)
	slices.Sort(want)
	var got []string
	for _, n := range strings.Split(newTemplateNames, ", ") {
		got = append(got, strings.TrimSuffix(n, " (default)"))
	}
	slices.Sort(got)
	assert.Equal(t, want, got)
}

// After validate, the next step runs what was validated: no path for the
// workflow of the current folder.
func TestPrintValidateNext(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	printNext := func(path, flags string) { (&validation{out: os.Stdout}).printNext(path, flags) }
	out := captureStdout(t, func() { printNext(filepath.Join(dir, "workflow.yaml"), " --dev") })
	assert.Equal(t, "Next: kdeps run --dev\n", out)
	out = captureStdout(t, func() { printNext(filepath.Join(dir, "p", "workflow.yaml"), " --dev") })
	assert.Equal(t, "Next: kdeps run "+filepath.Join("p", "workflow.yaml")+" --dev\n", out)
	out = captureStdout(t, func() { printNext("workflow.yaml", " --dev") })
	assert.Equal(t, "Next: kdeps run --dev\n", out, "a relative path")
	out = captureStdout(t, func() { printNext(filepath.Join(dir, "agency.yaml"), "") })
	assert.Equal(t, "Next: kdeps run agency.yaml\n", out)
	_ = os.Remove(dir)
}
