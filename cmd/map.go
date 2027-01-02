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
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/flowmap"
	"github.com/kdeps/kdeps/v3/pkg/input/listen"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// The forms of kdeps map next to text and json.
const (
	formatMermaid = "mermaid"
	formatSVG     = "svg"
)

// The lines around the diagram that kdeps map --output writes in a Markdown
// file. What is between them belongs to kdeps.
const (
	mapStart = "<!-- kdeps map: start. kdeps map --output writes the lines up to the end again. -->"
	mapEnd   = "<!-- kdeps map: end -->"
)

// mapOptions are the flags of kdeps map.
type mapOptions struct {
	format string
	output string
	check  bool
}

func newMapCmd() *cobra.Command {
	opts := &mapOptions{}
	c := &cobra.Command{
		Use:   "map [PROJECT]",
		Short: "Show how the steps of a project fit together, as a list or a diagram",
		Long: `Show how the steps of a project fit together: what starts a run, and for each
step what it does, where it is, which steps it reads, which steps read it, and
when it runs. An agency has one list for each of its agents.

PROJECT is a folder (default: the current one), a workflow.yaml, an
agency.yaml, a package, or an installed agent by its name. Nothing runs, and
no key or model is necessary.

--output writes a file. Its ending says which form it gets:

  README.md   a diagram that GitHub and GitLab draw. kdeps keeps the rest of
              the file, and writes the diagram again in the same place
  steps.svg   a picture, for a browser, a document or a presentation
  steps.mmd   the diagram as Mermaid text
  steps.json  everything, for a program

With --check, kdeps map writes nothing and fails when the file does not show
the steps as they are now: use it in the check of a pull request.

Examples:
  # The steps of the project in this folder
  kdeps map

  # Put the diagram in the README, and check later that it is not old
  kdeps map --output README.md
  kdeps map --output README.md --check

  # A picture of an agency
  kdeps map examples/codeguard-agency --output steps.svg`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMap(cmd.OutOrStdout(), orCurrentDir(args)[0], opts)
		},
	}
	c.Flags().
		StringVar(&opts.format, "format", "", "Output format: text, mermaid, svg, json (default: text, or from the name of --output)")
	addJSONFlag(c, &opts.format)
	c.Flags().StringVarP(&opts.output, "output", "o", "", "Write this file: .md, .svg, .mmd or .json")
	c.Flags().
		BoolVar(&opts.check, "check", false, "With --output: write nothing, and fail when the file is not as it would be written now")
	return c
}

func runMap(out io.Writer, path string, opts *mapOptions) error {
	format, err := opts.formatOf()
	if err != nil {
		return err
	}
	file, cleanup, err := mapProject(path)
	if err != nil {
		return err
	}
	defer cleanup()
	m, err := readMap(out, file, format == formatText && opts.output == "")
	if err != nil {
		return err
	}
	text, err := drawMap(m, format)
	if err != nil {
		return err
	}
	if opts.output == "" {
		_, err = io.WriteString(out, text)
		return err
	}
	return writeMap(out, opts, text)
}

// formatOf is the form that the flags ask for.
func (o *mapOptions) formatOf() (string, error) {
	if o.check && o.output == "" {
		return "", errors.New("--check needs --output: the file to check, such as --output README.md")
	}
	known := []string{formatText, formatMermaid, formatSVG, formatJSON}
	if o.format != "" && !slices.Contains(known, o.format) {
		return "", fmt.Errorf("--format %s: want %s", o.format, strings.Join(known, ", "))
	}
	if o.output == "" {
		return cmp.Or(o.format, formatText), nil
	}
	ofName := map[string]string{
		".md": formatMermaid, ".markdown": formatMermaid, ".mmd": formatMermaid, ".mermaid": formatMermaid,
		".svg": formatSVG, ".json": formatJSON, ".txt": formatText,
	}[strings.ToLower(filepath.Ext(o.output))]
	switch {
	case ofName == "" && o.format == "":
		return "", fmt.Errorf(
			"--output %s: name a file that ends in .md, .svg, .mmd or .json, or set --format",
			o.output,
		)
	case isMarkdown(o.output) && o.format != "" && o.format != formatMermaid:
		return "", fmt.Errorf("--output %s gets a Mermaid diagram: leave out --format %s", o.output, o.format)
	}
	return cmp.Or(o.format, ofName), nil
}

func isMarkdown(file string) bool {
	ext := strings.ToLower(filepath.Ext(file))
	return ext == ".md" || ext == ".markdown"
}

// mapProject finds the workflow.yaml or agency.yaml of path. The function
// removes what a package was unpacked to.
func mapProject(path string) (string, func(), error) {
	nothing := func() {}
	args := installedAgentArg([]string{path})
	if err := checkRunName(args); err != nil {
		return "", nothing, err
	}
	path = args[0]
	if strings.HasSuffix(path, ".kdeps") || isKagencyFile(path) {
		defer reserveStdout()() // opening a package prints progress
		file, cleanup, err := resolveWorkflowPath(path)
		if cleanup == nil {
			cleanup = nothing
		}
		return file, cleanup, err
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nothing, missingPathError(path)
	}
	if err != nil {
		return "", nothing, err
	}
	if !info.IsDir() {
		if project := projectOf(path); project != "" { // a file of resources/ or evals/
			path = project
		}
	} else {
		file, _ := manifest.ResolveDirectory(path)
		file = cmp.Or(file, manifest.Component(path))
		if file == "" {
			return "", nothing, fmt.Errorf("no workflow.yaml or agency.yaml found in %s%s", path, noProjectNote(path))
		}
		path = file
	}
	if manifest.IsComponentFile(filepath.Base(path)) {
		return "", nothing, fmt.Errorf("%s is a component, and kdeps map shows an agent or an agency. "+
			"Its inputs: kdeps explain %s", path, filepath.Base(filepath.Dir(path)))
	}
	return path, nothing, nil
}

// readMap reads the project of file. For a project with a mistake, it prints
// the steps that it can read above the error when list is true.
func readMap(out io.Writer, file string, list bool) (*flowmap.Map, error) {
	if isAgencyFile(file) {
		return readAgencyMap(file)
	}
	workflow, err := ParseWorkflowFile(file)
	if err == nil {
		var agent flowmap.Agent
		if agent, err = mapAgent(filepath.Dir(file), file, workflow); err == nil {
			meta := workflow.Metadata
			return &flowmap.Map{
				Name: meta.Name, Version: meta.Version, Description: strings.TrimSpace(meta.Description),
				Agents: []flowmap.Agent{agent},
			}, nil
		}
	}
	if list {
		planBrokenSteps(out, workflow, filepath.Dir(file))
	}
	return nil, err
}

// readAgencyMap reads each agent of an agency. The one that takes the
// requests is the first.
func readAgencyMap(file string) (*flowmap.Map, error) {
	agency, run, err := readAgency(file)
	if err != nil {
		return nil, err
	}
	defer run.parser.Cleanup()
	if err = run.index(agency.Metadata.TargetAgentID); err != nil {
		return nil, err
	}
	meta := agency.Metadata
	m := &flowmap.Map{Name: meta.Name, Version: meta.Version, Description: strings.TrimSpace(meta.Description)}
	for _, member := range run.agents {
		agent, agentErr := mapAgent(filepath.Dir(file), member.path, member.workflow)
		if agentErr != nil {
			return nil, fmt.Errorf("agent %s: %w", member.workflow.Metadata.Name, agentErr)
		}
		if member.path == run.entry {
			m.Agents = slices.Insert(m.Agents, 0, agent)
		} else {
			agent.Starts = nil
			m.Agents = append(m.Agents, agent)
		}
	}
	for i := range m.Agents {
		for _, caller := range m.Agents {
			for _, step := range caller.Steps {
				if slices.Contains(step.Calls, m.Agents[i].Name) {
					m.Agents[i].CalledBy = append(m.Agents[i].CalledBy, caller.Name+"/"+step.ID)
				}
			}
		}
	}
	return m, nil
}

// mapAgent is the map of one workflow. dir is the folder that the places of
// the steps are written from.
func mapAgent(dir, file string, workflow *domain.Workflow) (flowmap.Agent, error) {
	a := flowmap.Agent{Name: workflow.Metadata.Name, File: relPath(dir, file), Starts: mapStarts(workflow)}
	order, links, err := mapOrder(workflow)
	if err != nil {
		return a, err
	}
	places := actionPlaces(file)
	readBy, toolOf := map[string][]string{}, map[string][]string{}
	for _, r := range order {
		for _, id := range links[r.ActionID].Reads {
			readBy[id] = append(readBy[id], r.ActionID)
		}
		for _, id := range links[r.ActionID].Tools {
			toolOf[id] = append(toolOf[id], r.ActionID)
		}
	}
	used := stepsInUse(workflow.Metadata.TargetActionID, order, links)
	for _, r := range order {
		id, link := r.ActionID, links[r.ActionID]
		step := flowmap.Step{
			ID: id, Kind: mapKind(r), Does: stepDoes(r), Description: oneLine(r.Description), After: r.Requires,
			Reads: link.Reads, ReadBy: readBy[id], Tools: link.Tools, ToolOf: toolOf[id], Calls: link.Agents,
			Also: stepAlso(r), When: stepWhen(r), Answers: id == workflow.Metadata.TargetActionID, NotUsed: !used[id],
		}
		if at, ok := places[id]; ok {
			step.File, step.Line = relPath(dir, at.file), at.line
		} else {
			step.File = relPath(dir, file)
		}
		a.Steps = append(a.Steps, step)
	}
	return a, nil
}

// mapOrder is every step of the workflow: those of a run in their order, then
// the tools of the models, then the others.
func mapOrder(workflow *domain.Workflow) ([]*domain.Resource, map[string]validator.StepLinks, error) {
	graph, links := executor.NewGraph(), map[string]validator.StepLinks{}
	steps := ownSteps(workflow)
	for _, r := range steps {
		if err := graph.AddResource(r); err != nil {
			return nil, nil, err
		}
		links[r.ActionID] = validator.LinksOf(workflow, r)
	}
	var order []*domain.Resource
	listed := map[string]bool{}
	add := func(target string) error {
		run, err := graph.GetExecutionOrder(target)
		for _, r := range run {
			if !listed[r.ActionID] {
				listed[r.ActionID] = true
				order = append(order, r)
			}
		}
		return err
	}
	if err := add(workflow.Metadata.TargetActionID); err != nil {
		return nil, nil, err
	}
	for i := range order { // a tool can have tools of its own
		for _, tool := range links[order[i].ActionID].Tools {
			if err := add(tool); err != nil {
				return nil, nil, err
			}
		}
	}
	for _, r := range steps {
		if err := add(r.ActionID); err != nil {
			return nil, nil, err
		}
	}
	return order, links, nil
}

// ownSteps are the steps that the project itself has. The steps of its
// components are in workflow.Resources too, and run when a step calls the
// component.
func ownSteps(workflow *domain.Workflow) []*domain.Resource {
	inside := map[string]bool{}
	for _, c := range workflow.Components {
		if c == nil {
			continue
		}
		for _, r := range c.Resources {
			if r != nil {
				inside[r.ActionID] = true
			}
		}
	}
	var steps []*domain.Resource
	for _, r := range workflow.Resources {
		if r != nil && !r.Installed && !inside[r.ActionID] {
			steps = append(steps, r)
		}
	}
	return steps
}

// stepsInUse are the steps that a run can do: the target, and what a step in
// use requires or gives to its model.
func stepsInUse(target string, steps []*domain.Resource, links map[string]validator.StepLinks) map[string]bool {
	requires := map[string][]string{}
	for _, r := range steps {
		requires[r.ActionID] = r.Requires
	}
	used := map[string]bool{}
	next := []string{target}
	for len(next) > 0 {
		id := next[0]
		next = next[1:]
		if !used[id] {
			used[id] = true
			next = slices.Concat(next, requires[id], links[id].Tools)
		}
	}
	return used
}

// mapStarts says what starts a run of the workflow.
func mapStarts(workflow *domain.Workflow) []string {
	var starts []string
	s := &workflow.Settings
	if s.APIServer != nil {
		for _, route := range s.APIServer.Routes {
			starts = append(starts, strings.TrimSpace(strings.Join(route.Methods, "|")+" "+route.Path))
		}
	}
	if s.WebServer != nil {
		for _, route := range s.WebServer.Routes {
			starts = append(starts, "the web page "+route.Path)
		}
	}
	for _, l := range listen.Describe(listenSpecs(workflow)) {
		starts = append(starts, strings.TrimSpace(l.Kind+" "+l.ID))
	}
	if s.Input != nil && s.Input.HasFileSource() {
		starts = append(starts, "a file")
	}
	if wantsStdinREPL(workflow) {
		starts = append(starts, "a line that you type")
	}
	if len(starts) == 0 {
		starts = []string{"kdeps run"}
	}
	return starts
}

func mapKind(r *domain.Resource) flowmap.Kind {
	key, _ := stepKind(r)
	switch {
	case r.Approval != nil:
		return flowmap.KindPerson
	case key == "chat":
		return flowmap.KindModel
	case key == "agent":
		return flowmap.KindAgent
	case key == "apiResponse":
		return flowmap.KindAnswer
	}
	return flowmap.KindWork
}

// stepAlso is the work of a step next to its own: what before: and after: do,
// without their expressions.
func stepAlso(r *domain.Resource) []string {
	var also []string
	list := func(when string, actions []domain.ActionConfig) {
		for _, a := range actions {
			does := stepDoes(&domain.Resource{
				Tool: a.Tool, Chat: a.Chat, HTTPClient: a.HTTPClient, Python: a.Python, Exec: a.Exec, Agent: a.Agent,
				Component: a.Component, Embedding: a.Embedding, SearchLocal: a.SearchLocal, Loader: a.Loader,
				VectorStore: a.VectorStore, APIResponse: a.APIResponse,
			})
			if a.Expr == "" {
				also = append(also, when+" "+does)
			}
		}
	}
	list("before that, it", r.Before)
	list("after that, it", r.After)
	return also
}

// stepWhen is when a step runs, and how often.
func stepWhen(r *domain.Resource) []string {
	var when []string
	if r.Approval != nil {
		text := "waits for the yes of a person"
		if r.Approval.When != "" {
			text += " when " + oneLine(r.Approval.When)
		}
		when = append(when, text)
	}
	if v := r.Validations; v != nil {
		if only := strings.TrimSpace(strings.Join(v.Methods, "|") + " " + strings.Join(v.Routes, ", ")); only != "" {
			when = append(when, "only for "+only)
		}
		for _, skip := range v.Skip {
			when = append(when, "not when "+oneLine(skip.Raw))
		}
	}
	if len(r.Items) > 0 {
		when = append(when, "one time for each of "+oneLine(strings.Join(r.Items, ", ")))
	}
	if r.Loop != nil {
		when = append(when, "again and again while "+oneLine(cmp.Or(r.Loop.While, "true")))
	}
	return when
}

// maxMapText is how much of an expression or a description one line shows.
const maxMapText = 90

// oneLine is text in one line that is not too long.
func oneLine(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > maxMapText {
		return string(r[:maxMapText-1]) + "…"
	}
	return text
}

// actionPlace is where the actionId of a step is written.
type actionPlace struct {
	file string
	line int
}

var reActionID = regexp.MustCompile(`^\s*(?:- )?actionId:\s*["']?([A-Za-z0-9_.-]+)`)

// actionPlaces finds the actionId of each step in the project of a workflow.yaml.
func actionPlaces(workflowFile string) map[string]actionPlace {
	places := map[string]actionPlace{}
	p := &stepProject{dir: filepath.Dir(workflowFile), wfPath: workflowFile}
	files, err := p.files()
	if err != nil {
		return places // the map then has no line numbers
	}
	for _, file := range files {
		data, readErr := os.ReadFile(file)
		if readErr != nil {
			continue
		}
		for i, line := range strings.Split(string(data), "\n") {
			if m := reActionID.FindStringSubmatch(line); m != nil && places[m[1]].file == "" {
				places[m[1]] = actionPlace{file: file, line: i + 1}
			}
		}
	}
	return places
}

func drawMap(m *flowmap.Map, format string) (string, error) {
	switch format {
	case formatMermaid:
		return m.Mermaid(), nil
	case formatSVG:
		return m.SVG(), nil
	case formatJSON:
		data, err := json.MarshalIndent(m, "", "  ")
		return string(data) + "\n", err
	}
	var b strings.Builder
	m.Text(&b)
	return b.String(), nil
}

// writeMap writes text to the file of --output, or compares them for --check.
func writeMap(out io.Writer, opts *mapOptions, text string) error {
	old, err := os.ReadFile(opts.output)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// git can give a checkout on Windows other ends of the lines.
	eol := "\n"
	if bytes.Contains(old, []byte("\r\n")) {
		eol = "\r\n"
	}
	before := strings.ReplaceAll(string(old), "\r\n", "\n")
	after := text
	if isMarkdown(opts.output) {
		if after, err = withDiagram(before, text); err != nil {
			return fmt.Errorf("%s: %w", opts.output, err)
		}
	}
	if opts.check {
		if before == after && err == nil {
			fmt.Fprintf(out, "%s shows the steps as they are now\n", opts.output)
			return nil
		}
		return fmt.Errorf("%s does not show the steps as they are now. Write it again: kdeps map --output %s",
			opts.output, opts.output)
	}
	if err = os.WriteFile(opts.output, []byte(strings.ReplaceAll(after, "\n", eol)), savedFilePerm); err != nil {
		return err
	}
	fmt.Fprintf(out, "Wrote the steps to %s\n", opts.output)
	return nil
}

// withDiagram puts a diagram in the text of a Markdown file: in the place of
// the one before, or at the end below a title.
func withDiagram(text, diagram string) (string, error) {
	block := mapStart + "\n\n```mermaid\n" + diagram + "```\n\n" + mapEnd
	// The words after "start" can change: an older file keeps its place.
	head, _, _ := strings.Cut(mapStart, ".")
	from, to := strings.Index(text, head), strings.Index(text, mapEnd)
	switch {
	case from >= 0 && to > from:
		return text[:from] + block + text[to+len(mapEnd):], nil
	case from >= 0 || to >= 0:
		return "", fmt.Errorf("one of the two lines around the diagram is gone (%s and %s): "+
			"remove the other one too, and run the command again", mapStart, mapEnd)
	}
	if text = strings.TrimRight(text, "\n"); text != "" {
		text += "\n\n"
	}
	return text + "## The steps\n\n" + block + "\n", nil
}
