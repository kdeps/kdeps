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
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// uvOnPath reports whether this computer has uv (overridable in tests).
//
//nolint:gochecknoglobals // test-replaceable hook
var uvOnPath = func() bool {
	_, err := exec.LookPath("uv")
	return err == nil
}

// uvInstall is the command that installs uv on goos.
func uvInstall(goos string) string {
	if goos == "windows" {
		return notices.Text("python.uv_install_windows")
	}
	return notices.Text("python.uv_install")
}

// toolNeedsUV reports whether the kdeps tool id runs in a Python environment
// that uv builds: python itself, and each tool with Python packages.
func toolNeedsUV(id string) bool {
	if id == "python" {
		return true
	}
	script := agent.DeclaredTool(id).Python
	return script != nil && len(script.Packages) > 0
}

// componentNeedsUV reports whether a call of comp needs uv.
func componentNeedsUV(comp *domain.Component) bool {
	if comp == nil {
		return false
	}
	if comp.Setup != nil && len(comp.Setup.PythonPackages) > 0 {
		return true
	}
	return slices.ContainsFunc(comp.Resources, func(res *domain.Resource) bool {
		if res == nil || res.HTTPClient == nil {
			return false
		}
		tool, ok := api.ToolFromCallURL(res.HTTPClient.URL)
		return ok && toolNeedsUV(tool)
	})
}

// uvUsers names what needs uv in the workflows: the components and tools that
// they call, and the Python packages of deploy.runtime.
func uvUsers(workflows []*domain.Workflow) []string {
	var out []string
	for _, wf := range workflows {
		if wf == nil {
			continue
		}
		refs := collectRuntimeRefs(wf)
		for name := range refs.used {
			if componentNeedsUV(wf.Components[name]) {
				out = append(out, name)
			}
		}
		for _, tool := range refs.tools {
			if toolNeedsUV(tool) {
				out = append(out, tool)
			}
		}
		if s := wf.Settings.AgentSettings; len(s.PythonPackages) > 0 || s.RequirementsFile != "" {
			out = append(out, "deploy.runtime")
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// uvUser names comp when a call of it needs uv.
func uvUser(comp *domain.Component) []string {
	if !componentNeedsUV(comp) {
		return nil
	}
	return []string{comp.Metadata.Name}
}

// uvMissing says that this computer has no uv and that users need it. It is
// empty when uv is there, or when nothing needs it.
func uvMissing(users []string) string {
	if len(users) == 0 || uvOnPath() {
		return ""
	}
	return notices.Text("python.uv_missing", "users", strings.Join(users, ", "), "command", uvInstall(runtime.GOOS))
}

// uvCheck is the line of kdeps doctor about uv. ok is false when nothing in
// the workflows needs it.
func uvCheck(workflows []*domain.Workflow) (config.HealthCheck, bool) {
	users := uvUsers(workflows)
	c := config.HealthCheck{Name: "uv", Status: config.HealthPass}
	switch {
	case len(users) == 0:
		return c, false
	case uvOnPath():
		c.Message = notices.Text("python.uv_found", "users", strings.Join(users, ", "))
	default:
		c.Status = config.HealthFail
		c.Message = notices.Text("python.uv_not_found", "users", strings.Join(users, ", "))
		c.Fix = uvInstall(runtime.GOOS)
	}
	return c, true
}

// projectsNeedUV reports whether a project at path, or below it, needs uv. A
// project that kdeps cannot read counts as one that does not: kdeps validate
// names its mistake.
func projectsNeedUV(path string) bool {
	projects, _ := projectsOf([]string{path})
	return slices.ContainsFunc(projects, func(dir string) bool {
		files := []string{FindWorkflowFile(dir)}
		if agency := FindAgencyFile(dir); agency != "" {
			_, agents, parser, err := ParseAgencyFileWithParser(agency)
			if err != nil {
				return false
			}
			defer parser.Cleanup()
			files = agents
		}
		return slices.ContainsFunc(files, func(file string) bool {
			if file == "" {
				return false
			}
			wf, err := ParseWorkflowFile(filepath.Clean(file))
			return err == nil && len(uvUsers([]*domain.Workflow{wf})) > 0
		})
	})
}
