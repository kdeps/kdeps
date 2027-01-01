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

package validator_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// The step of a component of the project has its place in component.yaml.
func TestLocator_StepOfAComponent(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	write("workflow.yaml", "kind: Workflow\nresources:\n  - actionId: own\n    name: get('nowhere')\n")
	write("components/greeter/component.yaml",
		"kind: Component\nresources:\n  - actionId: sayHello\n    after:\n      - \"set('x', get('nowhere'))\"\n")
	write("components/twin-a/component.yaml", "kind: Component\nresources:\n  - actionId: twin\n")
	write("components/twin-b/component.yaml", "kind: Component\nresources:\n  - actionId: twin\n")
	write("components/broken/component.yaml", "kind: [")
	write("components/notes.txt", "no folder")

	issue := func(step string) validator.Problem {
		found := validator.NewLocator(dir).FromIssues([]validator.AnalysisIssue{
			{ActionID: step, Severity: "warning", Message: "get('nowhere'): the project has no step nowhere"},
		})
		require.Len(t, found, 1)
		return found[0]
	}
	p := issue("sayHello")
	assert.Equal(t, filepath.Join(dir, "components", "greeter", "component.yaml"), p.File)
	assert.Equal(t, 5, p.Line)
	assert.Equal(t, 19, p.Column)

	p = issue("own")
	assert.Equal(t, filepath.Join(dir, "workflow.yaml"), p.File, "a step of the workflow stays there")
	assert.Equal(t, 4, p.Line)

	assert.Empty(t, issue("twin").File, "two components have the step: the file is not known")
	assert.Empty(t, issue("installed").File, "a component that is not in the project")

	// A component on its own: the step is in its component.yaml.
	p = validator.NewLocator(filepath.Join(dir, "components", "greeter")).FromIssues([]validator.AnalysisIssue{
		{ActionID: "sayHello", Severity: "warning", Message: "get('nowhere'): the project has no step nowhere"},
	})[0]
	assert.Equal(t, filepath.Join(dir, "components", "greeter", "component.yaml"), p.File)
	assert.Equal(t, 5, p.Line)
}
