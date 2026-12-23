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
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// AgencyAgent is one agent of an agency: the workflow, and its file relative
// to the agency folder (agents/writer/workflow.yaml).
type AgencyAgent struct {
	File     string
	Workflow *domain.Workflow
}

// AgencyErrors returns what stops an agency from working: two agents with one
// name, a targetAgentId that names no agent, and an agent: step that calls an
// agent the agency does not have. unlisted maps the name of each agent under
// agents/ that agency.yaml does not list to its folder.
func AgencyErrors(agency *domain.Agency, agents []AgencyAgent, unlisted map[string]string) []error {
	var errs []error
	files := make(map[string]string, len(agents))
	for _, a := range agents {
		name := a.Workflow.Metadata.Name
		if other, dup := files[name]; dup {
			errs = append(errs, fmt.Errorf(
				"two agents have the metadata.name %q: %s and %s. Rename one", name, other, a.File))
			continue
		}
		files[name] = a.File
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)

	if target := agency.Metadata.TargetAgentID; target != "" && files[target] == "" {
		errs = append(errs, fmt.Errorf("agency.yaml: targetAgentId %q %s",
			target, unknownAgent(target, names, unlisted)))
	}
	for _, a := range agents {
		for _, call := range agentCalls(a.Workflow) {
			if !call.chosenAtRun() && files[call.name] == "" {
				errs = append(errs, fmt.Errorf("%s: %s calls the agent %q, which %s",
					a.File, call.resource.Label(), call.name, unknownAgent(call.name, names, unlisted)))
			}
		}
	}
	return errs
}

// unknownAgent says why name is no agent of the agency, with the fix.
func unknownAgent(name string, names []string, unlisted map[string]string) string {
	if dir := unlisted[name]; dir != "" {
		return fmt.Sprintf("is not in the agents: list of agency.yaml: add %s to it", dir)
	}
	return fmt.Sprintf("is not the metadata.name of an agent here%s (agents: %s)",
		suggest.Hint(name, names), strings.Join(names, ", "))
}

// AgencyWarnings returns what probably is a mistake in an agency that can
// run: ignored keys, a start agent that nobody chose, agents that call each
// other in a circle, and agent folders that agency.yaml does not list.
func AgencyWarnings(agency *domain.Agency, agents []AgencyAgent, unlisted map[string]string) []string {
	warnings := slices.Clone(agency.KeyWarnings)
	if agency.Metadata.TargetAgentID == "" && len(agents) > 1 {
		warnings = append(warnings, fmt.Sprintf(
			"metadata.targetAgentId is not set, so kdeps run starts the first agent, %q. Set it to the agent to start",
			agents[0].Workflow.Metadata.Name))
	}
	if circle := agentCircle(agents); circle != "" {
		warnings = append(warnings, fmt.Sprintf(
			"these agents call each other with no end: %s. Give one agent: step a validations.skip condition", circle))
	}
	dirs := make([]string, 0, len(unlisted))
	for _, dir := range unlisted {
		dirs = append(dirs, dir)
	}
	slices.Sort(dirs)
	for _, dir := range dirs {
		warnings = append(warnings, dir+" is not in the agents: list of agency.yaml, so kdeps does not load it")
	}
	return warnings
}

// detectAgentCalls warns about an agent: step in a workflow that is in no
// agency: there is no other agent to call.
func detectAgentCalls(workflow *domain.Workflow) []AnalysisIssue {
	if workflow.InAgency {
		return nil
	}
	var issues []AnalysisIssue
	for _, call := range agentCalls(workflow) {
		issues = append(issues, AnalysisIssue{
			ActionID: call.resource.ActionID,
			Severity: severityWarning,
			Message: fmt.Sprintf("agent: calls %q, but this workflow is not an agent of an agency, so the step fails. "+
				"Make an agency (kdeps new NAME --template agency), or call a component", call.name),
		})
	}
	return issues
}

// agentCall is one agent: step, or an agent: entry in its before: or after:.
type agentCall struct {
	name     string
	resource *domain.Resource
}

// CallsAgents reports whether the workflow has an agent: step.
func CallsAgents(workflow *domain.Workflow) bool {
	return len(agentCalls(workflow)) > 0
}

// chosenAtRun reports whether the name is an expression: which agent it calls
// is known only at run time.
func (c agentCall) chosenAtRun() bool { return strings.Contains(c.name, "{{") }

func agentCalls(workflow *domain.Workflow) []agentCall {
	var calls []agentCall
	for _, r := range workflow.Resources {
		if r == nil {
			continue
		}
		configs := []*domain.AgentCallConfig{r.Agent}
		for _, entry := range slices.Concat(r.Before, r.After) {
			configs = append(configs, entry.Agent)
		}
		for _, c := range configs {
			if c != nil {
				calls = append(calls, agentCall{name: c.Name, resource: r})
			}
		}
	}
	return calls
}

// certainCalls names the agents that a run of the workflow always calls: a
// condition can end a circle, and so can a name chosen at run time.
func certainCalls(workflow *domain.Workflow) []string {
	var names []string
	for _, call := range agentCalls(workflow) {
		v := call.resource.Validations
		conditional := v != nil && (len(v.Skip) > 0 || len(v.Check) > 0 || len(v.Routes) > 0)
		if !conditional && !call.chosenAtRun() {
			names = append(names, call.name)
		}
	}
	return names
}

// agentCircle is the first circle of agent: steps that always run, as
// "front -> writer -> front", or "".
func agentCircle(agents []AgencyAgent) string {
	next := make(map[string][]string, len(agents))
	for _, a := range agents {
		next[a.Workflow.Metadata.Name] = certainCalls(a.Workflow)
	}
	done := map[string]bool{}
	var path []string
	var visit func(name string) string
	visit = func(name string) string {
		if at := slices.Index(path, name); at >= 0 {
			return strings.Join(append(slices.Clone(path[at:]), name), " -> ")
		}
		if done[name] {
			return ""
		}
		path = append(path, name)
		for _, to := range next[name] {
			if circle := visit(to); circle != "" {
				return circle
			}
		}
		path = path[:len(path)-1]
		done[name] = true
		return ""
	}
	for _, a := range agents {
		if circle := visit(a.Workflow.Metadata.Name); circle != "" {
			return circle
		}
	}
	return ""
}
