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

package validator

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
)

// project writes files in a new folder.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}
	return dir
}

// Each message of an issue leads to the line that it is about.
func TestLocator_PlacesOfIssues(t *testing.T) {
	dir := project(t, map[string]string{
		"workflow.yaml": `apiVersion: kdeps.io/v1
settings:
  mode: odd
resources:
  - actionId: ask
    chat:
      model:
        timeout: soon
      prompt: get('q') and "said"
  - actionId: call
    component:
      name: mail
      with:
        - other: 1
          to: ""
`,
		"evals/a.yaml":  "name: a\n---\n",
		"evals/b.yml":   "- name: the long case\n  request: {}\n",
		"evals/c.yaml":  "{{ nothing",
		"other.yaml":    "actionId: x\nexec:\n  command: ls\n",
		"resources/bad": "a: [",
	})
	for _, tc := range []struct {
		issue AnalysisIssue
		want  string
	}{
		{AnalysisIssue{ActionID: "ask", Message: "chat.model.timeout: is no time"}, "workflow.yaml:8:9: chat.model.timeout: is no time"},
		{AnalysisIssue{ActionID: "ask", Message: "it is wrong"}, "workflow.yaml:5:5: it is wrong"},
		{AnalysisIssue{ActionID: "ask", Message: "chat.none.here: x"}, "workflow.yaml:6:5: chat.none.here: x"},
		{AnalysisIssue{ActionID: "call", Message: `requires input "to" but it is empty`}, `workflow.yaml:15:11: requires input "to" but it is empty`},
		{AnalysisIssue{ActionID: "lost", Message: "no step"}, "no step"},
		{AnalysisIssue{Message: "line 3: x"}, "workflow.yaml:3: x"},
		{AnalysisIssue{Message: "yaml: line 3, column 2: x"}, "workflow.yaml:3:2: x"},
		{AnalysisIssue{Message: `eval "the long case": no`}, `evals/b.yml:1:9: eval "the long case": no`},
		{AnalysisIssue{Message: "nobody knows"}, "workflow.yaml: nobody knows"},
		{AnalysisIssue{File: "other.yaml", Message: `"ls" is odd (other.yaml)`}, `other.yaml:3:12: "ls" is odd`},
		{AnalysisIssue{File: "gone.yaml", Message: "x"}, "gone.yaml: x"},
		{AnalysisIssue{File: "resources/bad", Message: "x"}, "resources/bad: x"},
	} {
		problems := NewLocator(dir).FromIssues([]AnalysisIssue{tc.issue})
		require.Len(t, problems, 1)
		got := filepath.ToSlash(strings.Replace(problems[0].String(), dir+string(filepath.Separator), "", 1))
		assert.Equal(t, tc.want, got)
	}
	empty := NewLocator(t.TempDir()).FromIssues([]AnalysisIssue{{Message: "x"}})
	assert.Equal(t, "x", empty[0].String(), "no workflow file, so no place")
}

// The text of an error of a file names one line or more.
func TestLocator_PlacesOfErrors(t *testing.T) {
	dir := project(t, map[string]string{"a.yaml": "actionId: x\npython:\n  script: 1\n"})
	file := filepath.Join(dir, "a.yaml")
	places := func(text string) []string {
		var out []string
		for _, p := range NewLocator(dir).FromError(&domain.FileError{File: file, Err: errors.New(text)}) {
			out = append(out, strings.TrimPrefix(p.String(), file))
		}
		return out
	}
	assert.Equal(t, []string{":2: cannot read: a", ":3: cannot read: b"},
		places("cannot read: yaml: unmarshal errors:\n  line 2: a\n  line 3: b"))
	assert.Equal(t, []string{":2:1: resource 'x' uses python directly"}, places("resource 'x' uses python directly"))

	manifest := filepath.Join(dir, "workflow.yaml")
	plain := errors.New("no file")
	assert.Equal(t, plain, Located(plain, manifest))
	gone := &domain.FileError{File: filepath.Join(dir, "gone.yaml"), Err: errors.New("x")}
	assert.Equal(t, error(gone), Located(gone, manifest))
	assert.Empty(t, ShownPath(""))
	old := &ProblemsError{Problems: []Problem{{Message: "x", OldFormat: true}}}
	assert.Contains(t, old.Error(), "--fix")
	assert.Nil(t, keyNamed(&yaml.Node{Kind: yaml.MappingNode}, "a"))
}

func TestValidate_MistakesOfSettings(t *testing.T) {
	judges := &domain.ChatConfig{Prompt: "x", JudgePreset: "strict", Judges: []domain.Judge{{}}}
	v := NewWorkflowValidator(nil)
	require.ErrorContains(t, v.validateResourceExecutionTypes(
		&domain.Resource{Before: []domain.ActionConfig{{Chat: judges}}}, &domain.Workflow{},
	), "not both")
	require.ErrorContains(t, v.ValidateChatConfig(&domain.ChatConfig{
		Prompt: "x", Loop: &domain.ChatLoopConfig{Keep: "soon"},
	}), "keep")
	require.Error(t, validateRunBounds(&domain.WorkflowSettings{Session: &domain.SessionConfig{TTL: "soon"}}))
	require.ErrorContains(t, validateRoutePath(1, "/a/:b/:b"), "route 1: ")
	require.Error(t, ValidateComponentEvals(&domain.Component{
		Resources: []*domain.Resource{{ActionID: "ask", Chat: &domain.ChatConfig{}}},
		Tests: []domain.TestCase{{
			Name: "a", Input: &map[string]any{}, Mock: map[string]any{"ask": map[string]any{"toolCalls": 1}},
			Assert: domain.TestAssert{Steps: map[string]domain.TestStepAssert{"ask": {}}},
		}},
	}))
	assert.Equal(t, "duplicate actionID: b is in 1.yaml and in 2.yaml; rename one", duplicateActionError{
		&domain.Resource{SourceFile: "1.yaml"}, &domain.Resource{ActionID: "b", SourceFile: "2.yaml"},
	}.Error())

	err := v.Validate(&domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "a", Version: "1.0.0", TargetActionID: "a"},
		Resources: []*domain.Resource{
			{ActionID: "a", Requires: []string{"b"}}, {ActionID: "b", Requires: []string{"a"}},
		},
	})
	require.ErrorContains(t, err, "a")
}

func TestAnalysis_SmallCases(t *testing.T) {
	for parser, want := range map[string]string{
		"regex:(": "missing closing", "regex": `regex:(?P<year>\d{4})`, "combining": "combining:boolean,simple",
		"enum": "enum:red,blue", "combining:boolean,regex_dict:x": "regex_dict needs",
	} {
		require.ErrorContains(t, checkOutputParser(parser), want, parser)
	}
	workflow := &domain.Workflow{KeyWarnings: []string{"old key"}, Dir: t.TempDir()}
	assert.Equal(t, []AnalysisIssue{{Severity: severityWarning, Message: "old key"}}, detectDeprecations(workflow))
	assert.Empty(t, componentFolderProblem(workflow, "none"))
	assert.Empty(t, chatBotListener(&domain.InputConfig{Listen: []domain.ListenSpec{{}}}))

	workflow.Resources = []*domain.Resource{{ActionID: "r", APIResponse: &domain.APIResponseConfig{
		Success: "maybe", Response: "nofunc(1) + 2",
	}}}
	issues := detectResponseMistakes(workflow)
	require.Len(t, issues, 2)
	assert.Contains(t, issues[0].Message, "nofunc")
	assert.Contains(t, issues[1].Message, "counts as false")
	for text, want := range map[string]bool{"yes": false, " ": false, "{{ x }}": false, "1": false, "done": true} {
		assert.Equal(t, want, neverTrue(expression.NewParser(), text), text)
	}
}
