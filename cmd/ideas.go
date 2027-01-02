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

package cmd

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/formulas"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// ideaRows is how many agents, and how many steps, an error for a wrong name
// shows. kdeps search shows the others.
const ideaRows = 4

// ideas are the agents and the steps that fit what a person typed: what the
// registries have for the words, and the steps for an everyday word such as
// weather, which no component has in its name.
type ideas struct {
	agents, steps, published, packs []formulas.Formula
	// parts is how many parts of kdeps itself have the words.
	parts int
	// found are all of them, with the parts of kdeps.
	found []formulas.Formula
	// word is what kdeps looked for when the query found nothing and looks
	// like a typing error of it, else "".
	word string
	// task is the everyday task that the query names, or an empty one.
	task suggest.Task
}

// findIdeas looks query up. A query that finds nothing is looked up again as
// the word that it is a typing error of.
func findIdeas(ctx context.Context, src formulaFinder, query string) (ideas, error) {
	found, err := src.Search(ctx, query)
	if err != nil {
		return ideas{}, err
	}
	if query == "" { // no word: the packages that people published
		found = slices.DeleteFunc(found, func(f formulas.Formula) bool { return !isPublishedPackage(f) })
	}
	if query == "" || strings.HasPrefix(query, "/") {
		return groupIdeas(found, query, nil), nil
	}
	all, err := src.Search(ctx, "")
	if err != nil {
		return ideas{}, err
	}
	typo := ""
	if len(found) == 0 {
		if typo = typoIn(query, all); typo != "" {
			if found, err = src.Search(ctx, typo); err != nil {
				return ideas{}, err
			}
		}
	}
	task, _, _ := suggest.Everyday(cmp.Or(typo, query))
	for _, also := range task.Also {
		more, searchErr := src.Search(ctx, also)
		if searchErr != nil {
			return ideas{}, searchErr
		}
		found = withFormulas(found, slices.DeleteFunc(more, func(f formulas.Formula) bool {
			return !isPublishedPackage(f) // only the agents: the task names the steps
		}))
	}
	steps := make([]string, 0, len(task.Steps))
	for _, name := range task.Steps {
		steps = append(steps, stepFormulaName(name))
	}
	found = withFormulas(found, formulasNamed(all, steps))
	out := groupIdeas(found, cmp.Or(typo, query), steps)
	out.word, out.task = typo, task
	return out, nil
}

// typoIn is the word that query, which finds nothing, is a typing error of, or
// "" when it is an everyday word or near none. A part of the name of an agent,
// such as chatgpt, comes before an everyday word.
func typoIn(query string, all []formulas.Formula) string {
	_, word, known := suggest.Everyday(query)
	if known && strings.Contains(strings.ToLower(query), word) {
		return ""
	}
	return cmp.Or(suggest.Closest(query, ideaWords(all)), word)
}

// chatStepFormula is the formula of the chat: step.
const chatStepFormula = assets.ResourcePackageType + "/" + chatKind

// stepFormulaName is the name in the registry (searchResultName) of a step
// that kdeps add makes.
func stepFormulaName(step string) string {
	if step == chatKind {
		return chatStepFormula
	}
	return componentSet + step
}

// formulasNamed are the formulas of all with these names, in their order.
func formulasNamed(all []formulas.Formula, names []string) []formulas.Formula {
	var out []formulas.Formula
	for _, name := range names {
		i := slices.IndexFunc(all, func(f formulas.Formula) bool { return searchResultName(f) == name })
		if i >= 0 {
			out = append(out, all[i])
		}
	}
	return out
}

// withFormulas is list and the formulas of more that it does not have.
func withFormulas(list, more []formulas.Formula) []formulas.Formula {
	for _, f := range more {
		if !slices.ContainsFunc(list, func(have formulas.Formula) bool {
			return have.Registry == f.Registry && have.Name == f.Name
		}) {
			list = append(list, f)
		}
	}
	return list
}

// ideaWords are the names of the agents and the steps, and the words in them:
// what a person can have meant with a typing error.
func ideaWords(all []formulas.Formula) []string {
	var out []string
	for _, f := range all {
		name := searchResultName(f)
		step, isStep := strings.CutPrefix(name, componentSet)
		if !isStep && !isPublishedPackage(f) {
			continue
		}
		out = append(out, step)
		for _, word := range strings.FieldsFunc(step, func(r rune) bool { return r == '-' || r == '_' }) {
			if len(word) > ideaRows {
				out = append(out, word)
			}
		}
	}
	return out
}

// groupIdeas sorts found into the groups that a person can use. The steps of
// first come first, then the formulas with a word of query in their name.
func groupIdeas(found []formulas.Formula, query string, first []string) ideas {
	out := ideas{found: found}
	for _, f := range found {
		name := searchResultName(f)
		switch {
		case isPublishedPackage(f) && f.Type == pkgTypeComponent:
			out.published = append(out.published, f)
		case isPublishedPackage(f) && isAssetPack(f.Type):
			out.packs = append(out.packs, f)
		case isPublishedPackage(f):
			out.agents = append(out.agents, f)
		case strings.HasPrefix(name, componentSet), slices.Contains(first, name):
			out.steps = append(out.steps, f)
		default:
			out.parts++
		}
	}
	for _, group := range [][]formulas.Formula{out.agents, out.steps, out.published, out.packs} {
		// A name with the word in it comes before a description that has it.
		slices.SortStableFunc(group, func(a, b formulas.Formula) int {
			return cmp.Or(cmp.Compare(placeIn(first, a), placeIn(first, b)),
				cmp.Compare(nameRank(a, query), nameRank(b, query)))
		})
	}
	return out
}

// placeIn is the place of f in names, or the length of names.
func placeIn(names []string, f formulas.Formula) int {
	if i := slices.Index(names, searchResultName(f)); i >= 0 {
		return i
	}
	return len(names)
}

// printTaskHints prints why the steps of a task fit, and the key that does it
// with no component.
func printTaskHints(w io.Writer, task suggest.Task) {
	if task.Note != "" {
		fmt.Fprintln(w, task.Note)
	}
	if task.Explain != "" {
		fmt.Fprintln(w, notices.Text("search.explain", "key", task.Explain))
	}
}

// ideaKind is what the command of a wrong name can use.
type ideaKind int

const (
	ideaAll       ideaKind = iota // agents and steps
	ideaAgents                    // agents
	ideaTemplates                 // agents that kdeps new --template takes: the free ones
	ideaSteps                     // steps
)

// nameIdeas is what an error for the wrong name adds: the agents and the steps
// that fit it, and the command that shows more. It is "" when nothing fits or
// the registries cannot be read.
func nameIdeas(ctx context.Context, name string, kind ideaKind) string {
	src, err := formulaSource()
	if err != nil {
		return ""
	}
	query := strings.Join(strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '_' || r == ' ' }), " ")
	fit, err := findIdeas(ctx, src, query)
	if err != nil {
		return ""
	}
	agents, title := fit.agents, "search.agents"
	if kind == ideaTemplates {
		agents, title = slices.DeleteFunc(agents, formulas.Formula.Paid), "search.templates"
	}
	var out strings.Builder
	if kind != ideaSteps && len(agents) > 0 {
		fmt.Fprintln(&out, notices.Text(title))
		printSearchRows(&out, firstOf(agents, ideaRows))
	}
	steps := kind == ideaAll || kind == ideaSteps
	if steps && len(fit.steps) > 0 {
		fmt.Fprintln(&out, notices.Text("search.steps"))
		printSearchRows(&out, firstOf(bestSteps(fit, cmp.Or(fit.word, query)), ideaRows))
	}
	if steps {
		printTaskHints(&out, fit.task)
	}
	if out.Len() == 0 {
		return ""
	}
	return out.String() + notices.Text("search.all", "query", cmp.Or(fit.word, query))
}

// bestSteps are the steps of the everyday task and those with a word of query
// in their name. With none of them, all steps of fit: their description has it.
func bestSteps(fit ideas, query string) []formulas.Formula {
	var best []formulas.Formula
	for _, f := range fit.steps {
		inTask := slices.ContainsFunc(fit.task.Steps, func(step string) bool {
			return stepFormulaName(step) == searchResultName(f)
		})
		if inTask || nameRank(f, query) == 0 {
			best = append(best, f)
		}
	}
	if len(best) == 0 {
		return fit.steps
	}
	return best
}

// withIdeas adds to err, for a name that kdeps does not know, what fits the
// name, or else the search command. Another error, such as no network, only
// gets the command.
func withIdeas(ctx context.Context, err error, name string, kind ideaKind) error {
	name = name[strings.LastIndex(name, "/")+1:]
	more := ""
	// "did you mean" is the better answer: one name, and it is the nearest.
	if errors.Is(err, formulas.ErrNotFound) && !strings.Contains(err.Error(), "did you mean") {
		more = nameIdeas(ctx, name, kind)
	}
	return fmt.Errorf("%w\n%s", err, cmp.Or(more, notices.Text("info.find", "name", name)))
}

// everydayHint points from a word that is no command or key, such as weather,
// to the steps for it. It reads no registry, and is "" for another word.
func everydayHint(word string) string {
	task, known, ok := suggest.Everyday(word)
	switch {
	case !ok:
		return ""
	case len(task.Steps) == 0:
		return notices.Text("search.explain", "key", task.Explain)
	}
	return notices.Text("guess.everyday", "word", known, "steps",
		strings.Join(task.Steps[:min(len(task.Steps), ideaRows)], ", "))
}

// agentHint says how to get the agent name for kdeps run. It does not
// download a registry: with no copy on this computer, kdeps cannot know that
// the name is wrong.
func agentHint(name string) string {
	install := notices.Text("run.install_first", "name", name)
	src, err := formulas.Configured()
	if err != nil || slices.ContainsFunc(src.Registries, func(registry string) bool {
		return !formulas.Fetched(src.Root, registry)
	}) {
		return install
	}
	for _, registry := range src.Registries {
		have, loadErr := formulas.Load(src.Root, registry)
		if loadErr != nil || slices.ContainsFunc(have, func(f formulas.Formula) bool { return f.Name == name }) {
			return install
		}
	}
	return notices.Text("run.no_agent", "name", name)
}
