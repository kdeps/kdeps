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
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/validator"
)

var (
	docsYAMLBlock = regexp.MustCompile("(?ms)^( *)```ya?ml[^\n]*\n(.*?)^ *```")
	docsActionID  = regexp.MustCompile(`(?m)^actionId: *"?([\w-]+)`)
	// A step that an example names and the page shows elsewhere, or not at all.
	docsOtherStep = regexp.MustCompile(`depends on unknown resource '([^']+)'|` +
		`(?:no resource has|references unknown) actionId "([^"]+)"`)
)

// docsExample is a YAML block of a docs page that holds whole resources or a
// whole workflow.
type docsExample struct {
	where    string
	text     string
	workflow bool
}

func docsExamples(t *testing.T) []docsExample {
	t.Helper()
	root := filepath.Join(repoRoot(t), "docs", "v2")
	var out []docsExample
	require.NoError(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "node_modules" {
			return filepath.SkipDir
		}
		if filepath.Ext(path) != ".md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		page := strings.ReplaceAll(string(data), "\r\n", "\n")
		rel, _ := filepath.Rel(root, path)
		for _, m := range docsYAMLBlock.FindAllStringSubmatchIndex(page, -1) {
			text := strings.ReplaceAll("\n"+page[m[4]:m[5]], "\n"+page[m[2]:m[3]], "\n")
			workflow := strings.Contains(text, "\nkind: Workflow") && strings.Contains(text, "\nresources:")
			// "chat: { ... }" shows a shape, not a value.
			if strings.Contains(text, "{ ... }") || !workflow && !docsActionID.MatchString(text) {
				continue
			}
			line := strings.Count(page[:m[0]], "\n") + 1
			out = append(out, docsExample{fmt.Sprintf("%s:%d", filepath.ToSlash(rel), line), text, workflow})
		}
		return nil
	}))
	return out
}

// check reads the example as a project and returns its warnings, or the error.
// A step it only names gets a stand-in.
func (e docsExample) check(t *testing.T) ([]validator.AnalysisIssue, error) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600))
	}
	if e.workflow {
		write("workflow.yaml", e.text)
	} else {
		text := "apiVersion: kdeps.io/v1\nkind: Workflow\n" +
			"metadata: {name: demo, version: 1.0.0, targetActionId: " + docsActionID.FindStringSubmatch(e.text)[1] + "}\n"
		if strings.Contains(e.text, "name: later_") { // its page shows the listener first
			text += "deploy: {input: {listen: [{id: reminders, later: {}}]}}\n"
		}
		write("workflow.yaml", text)
		for i, doc := range strings.Split(e.text, "\n---\n") {
			write(fmt.Sprintf("resources/%d.yaml", i), doc)
		}
	}
	for stubs := map[string]bool{}; ; {
		workflow, err := ParseWorkflowFile(filepath.Join(dir, "workflow.yaml"))
		if err != nil {
			return nil, err
		}
		workflow.InAgency = true // an example with an agent: step is an agent of an agency
		err = ValidateWorkflow(workflow)
		if err == nil {
			return append(validator.Deprecations(workflow), validator.AnalyzeWorkflow(workflow).Warnings()...), nil
		}
		m := docsOtherStep.FindStringSubmatch(err.Error())
		if m == nil || stubs[m[1]+m[2]] {
			return nil, err
		}
		stubs[m[1]+m[2]] = true
		write("resources/other-"+m[1]+m[2]+".yaml",
			"actionId: "+m[1]+m[2]+"\ncomponent: {name: python, with: {script: \"print(1)\"}}\n")
	}
}

// TestDocsExamplesValidate: a new user copies the YAML of the docs, so each
// whole resource and workflow in them must pass kdeps validate, with no warning.
func TestDocsExamplesValidate(t *testing.T) {
	t.Setenv("KDEPS_ASSETS_SRC", filepath.Join(repoRoot(t), "assets"))
	t.Setenv("KDEPS_API_AUTH_TOKEN", "t")
	examples := docsExamples(t)
	assert.Greater(t, len(examples), 200, "the collector found the examples")
	for _, e := range examples {
		warnings, err := e.check(t)
		if err != nil && !strings.Contains(err.Error(), "not found: it is not in components/") {
			t.Errorf("docs/v2/%s: %v", e.where, err)
		}
		for _, w := range warnings {
			// A block that shows several steps can leave out the last one.
			if strings.Contains(w.Message, "is unreachable from targetActionId") {
				continue
			}
			// A page shows the step, not the data file that the step reads.
			if strings.Contains(w.Message, "reads a file that is not in the project") {
				continue
			}
			t.Errorf("docs/v2/%s: warning: %s: %s", e.where, w.ActionID, w.Message)
		}
	}
}
