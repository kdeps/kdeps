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
	"fmt"
	"regexp"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// CodeInput is the input of a component that runs as code: python's
// script, the command of exec and bash_exec.
type CodeInput struct {
	Input string // the with: key that holds the code
	Read  string // how the code reads an env: value named Q
}

// codeInputs are the components whose input runs as code.
//
//nolint:gochecknoglobals // read-only table
var codeInputs = map[string]CodeInput{
	"python":    {Input: "script", Read: "os.environ['Q']"},
	"exec":      {Input: "command", Read: `"$Q"`},
	"bash_exec": {Input: "command", Read: `"$Q"`},
}

// CodeInputOf returns the code input of component name, if it runs code.
func CodeInputOf(name string) (CodeInput, bool) {
	c, ok := codeInputs[name]
	return c, ok
}

// reTemplate matches a {{ }} block; reDataCall a call in it that reads
// request data or another step's output: get(...), input(...), output(...)
// or request.
var (
	reTemplate = regexp.MustCompile(`\{\{([^}]*)\}\}`)
	reDataCall = regexp.MustCompile(`\b(get|input|output)\s*\(\s*(['"]([^'"]*)['"])?|\brequest\.`)
)

// hasDataInTemplate reports whether code has a {{ }} block that reads data a
// caller sends. get('config.NAME') reads kdeps configuration: not data.
func hasDataInTemplate(code string) bool {
	for _, block := range reTemplate.FindAllStringSubmatch(code, -1) {
		for _, call := range reDataCall.FindAllStringSubmatch(block[1], -1) {
			if call[1] == "get" && strings.HasPrefix(call[3], "config.") {
				continue
			}
			return true
		}
	}
	return false
}

// detectDataInCode warns when request data is pasted into code with {{ }}:
// a quote in the data breaks the script, and a caller can send code that
// runs. env: passes the value as data.
func detectDataInCode(workflow *domain.Workflow) []AnalysisIssue {
	var issues []AnalysisIssue
	for _, r := range workflow.Resources {
		if r == nil || r.Installed {
			continue
		}
		for _, cc := range r.ComponentCalls() {
			ci, ok := codeInputs[cc.Name]
			if !ok {
				continue
			}
			code, _ := cc.With[ci.Input].(string)
			if !hasDataInTemplate(code) {
				continue
			}
			issues = append(issues, AnalysisIssue{
				ActionID: r.ActionID,
				Severity: severityWarning,
				Message:  DataInCodeMessage(cc.Name, ci),
			})
		}
	}
	return issues
}

// DataInCodeMessage says how to pass request data to the code of component.
func DataInCodeMessage(component string, ci CodeInput) string {
	return fmt.Sprintf(
		"%s (%s component) puts request data into the code with {{ }}: a quote in it breaks the code, "+
			"and a caller can send code that runs. Pass it in env: instead "+
			"(env: {Q: \"{{ get('q') }}\"}) and read %s",
		ci.Input+":", component, ci.Read)
}

// DataInCodeWarnings is the warning for each step that puts request data
// into code with {{ }}, with its file. kdeps run prints them at start.
func DataInCodeWarnings(workflow *domain.Workflow) []AnalysisIssue {
	return withFiles(workflow, detectDataInCode(workflow))
}
