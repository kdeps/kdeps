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
	"io"
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/editorschema"
	"github.com/kdeps/kdeps/v3/pkg/textshape"
)

const (
	// explainWidth is the longest line that kdeps explain prints.
	explainWidth = 100
	// explainMaxValues is how many known values kdeps explain prints for a key.
	explainMaxValues = 12
	// explainMinText is the least room for a description beside a key.
	explainMinText = 30
	// explainMaxType is the widest column of types in a list of keys.
	explainMaxType = 22
	explainStep    = "  "
	// explainHalf: a first sentence that fills half of the room is enough.
	explainHalf = 2
)

// explainFileLabel says in which file a key is.
func explainFileLabel(file string) string {
	if name, ok := strings.CutPrefix(file, editorschema.CallFile("")); ok {
		return "the component " + name + ": a step calls it with component:"
	}
	switch file {
	case domain.FileResource:
		return "a step: resources/NAME.yaml, or an entry of resources: in workflow.yaml"
	case domain.FileWorkflow:
		return "workflow.yaml"
	case domain.FileComponent:
		return "component.yaml, the file of a component of your own"
	case domain.FileAgency:
		return "agency.yaml"
	}
	return file
}

// explainTitle is explainFileLabel at the start of a line.
func explainTitle(file string) string {
	if file == domain.FileResource {
		return "A step (resources/NAME.yaml, or an entry of resources: in workflow.yaml)"
	}
	label, _, _ := strings.Cut(explainFileLabel(file), ",")
	return label
}

// explainRef is what a person types after kdeps explain to see a key: its
// path, with the name of its file in front when another file has the path too.
func explainRef(index *explainIndex, key editorschema.Key) string {
	path := explainTyped(key.Path)
	if component, ok := strings.CutPrefix(key.File, editorschema.CallFile("")); ok {
		return domain.ExplainName(component) + strings.TrimPrefix(path, component)
	}
	if found := index.find(key.Path); len(found) > 0 && found[0].File == key.File {
		return path
	}
	return key.File + "." + path
}

// explainTyped is a path without the marks of a list and of a name of your
// own, which a shell would read as a pattern: kdeps explain finds it as well.
func explainTyped(path string) string {
	return strings.NewReplacer("[]", "", ".*", "").Replace(path)
}

// printExplainKey prints everything about one key and the keys below it.
func printExplainKey(out io.Writer, index *explainIndex, key editorschema.Key, others []editorschema.Key) {
	fmt.Fprintf(out, "%s\n  In %s\n", key.Path, explainFileLabel(key.File))
	if key.Description != "" {
		text := textshape.Wrap(key.Description, explainWidth-len(explainStep))
		fmt.Fprintf(out, "\n%s\n", textshape.Indent(text, explainStep))
	}
	fmt.Fprintf(out, "\n  Holds:     %s\n", key.Type)
	if len(key.Values) > 0 {
		fmt.Fprintf(out, "  Values:    %s\n", explainValues(key.Values))
	}
	if key.Default != nil {
		fmt.Fprintf(out, "  Default:   %v\n", key.Default)
	}
	if key.Required {
		fmt.Fprintln(out, "  Required:  yes")
	}
	fmt.Fprintf(out, "\n  Where it goes:\n%s", explainPlace(key))
	printExplainResult(out, index.resultOf(key))
	if strings.Contains(key.Type, "step") {
		fmt.Fprintln(out, "\n  An entry is an expression, such as set('name', value), or a step with its own keys:")
		fmt.Fprintln(out, "  kdeps explain lists the keys of a step.")
	}
	below := index.below(key)
	if len(below) > 0 {
		printExplainBelow(out, index, key, below)
		fmt.Fprintf(out, "\nShow one:  kdeps explain %s", explainRef(index, below[0]))
	}
	fmt.Fprintln(out)
	for _, other := range others {
		fmt.Fprintf(out, "Also in %s:  kdeps explain %s.%s\n",
			explainTitle(other.File), other.File, explainTyped(other.Path))
	}
	if name, ok := strings.CutPrefix(key.File, editorschema.CallFile("")); ok {
		fmt.Fprintf(out, "Add it to a project:  kdeps add %s\n", name)
		return
	}
	if call := index.findCall(explainPath(key.Path)); call != nil {
		fmt.Fprintf(out, "Also a component:  kdeps explain component.%s\n", call[0].Path)
	}
	fmt.Fprintf(out, "Docs:  %s\n", explainDocs)
}

// printExplainBelow prints the keys below a key. Of a component with many
// inputs it prints the main ones, and only the names of the others: --verbose
// has a line for each.
func printExplainBelow(out io.Writer, index *explainIndex, key editorschema.Key, below []editorschema.Key) {
	more := index.moreInputs[key.Path]
	if index.every || len(more) == 0 || key.File != editorschema.CallFile(key.Path) {
		fmt.Fprintf(out, "\nKeys below it (%d):\n", len(below))
		printExplainRows(out, below, explainName)
		return
	}
	first := slices.DeleteFunc(slices.Clone(below), func(k editorschema.Key) bool {
		return slices.Contains(more, explainName(k.Path))
	})
	fmt.Fprintf(out, "\nThe inputs that most steps use (%d of %d):\n", len(first), len(below))
	printExplainRows(out, first, explainName)
	fmt.Fprintln(out, "More inputs:")
	printExplainNameLines(out, more)
	fmt.Fprintf(out, "\nAll with what they do:  kdeps explain %s --verbose", explainRef(index, key))
}

// printExplainResult prints what a component gives to the step that calls it.
func printExplainResult(out io.Writer, result componentResult) {
	if !result.known() {
		return
	}
	pad := explainStep + explainStep
	block := func(text string) string {
		return textshape.Indent(textshape.Wrap(text, explainWidth-len(pad)), pad)
	}
	fmt.Fprintln(out, "\n  What it gives:")
	if result.Gives != "" {
		fmt.Fprintf(out, "%s\n\n", block(result.Gives))
	}
	if fields := result.fieldList(); fields != "" {
		fmt.Fprintf(out, "%s\n", block(fields))
	}
	fmt.Fprintf(out, "%s\n", block(result.read()))
	if result.Notes != "" {
		fmt.Fprintf(out, "\n  Notes:\n%s\n", block(result.Notes))
	}
	if result.SeeAlso != "" {
		fmt.Fprintf(out, "\n  See also:  %s\n", result.SeeAlso)
	}
}

// explainValues joins the known values of a key, the first ones when there
// are many.
func explainValues(values []string) string {
	if len(values) <= explainMaxValues {
		return strings.Join(values, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(values[:explainMaxValues], ", "), len(values)-explainMaxValues)
}

// explainPlace is the place of a key in its file, as YAML: each parent on a
// line of its own, and the key with a value of its type.
func explainPlace(key editorschema.Key) string {
	path := key.Path
	if name, ok := strings.CutPrefix(key.File, editorschema.CallFile("")); ok {
		input := strings.TrimPrefix(strings.TrimPrefix(path, name), ".")
		path = strings.TrimSuffix("component.name="+name+".with."+input, ".")
	}
	var b strings.Builder
	pad, dash := explainStep+explainStep, "" // below "Where it goes:"
	parts := strings.Split(path, ".")
	for i, part := range parts {
		name, list := strings.CutSuffix(part, "[]")
		if name == "*" {
			name = "NAME"
		}
		name, value, sibling := strings.Cut(name, "=")
		if sibling { // a key beside the next one, with its value
			fmt.Fprintf(&b, "%s%s: %s\n", pad, name, value)
			continue
		}
		fmt.Fprintf(&b, "%s%s%s:", pad, dash, name)
		if dash != "" {
			pad += explainStep
		}
		pad, dash = pad+explainStep, ""
		if list {
			dash = "- "
		}
		if i == len(parts)-1 {
			b.WriteString(explainSample(key, pad))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// explainSample is a value for a key in explainPlace: its default, its first
// known value, or a mark for its type.
func explainSample(key editorschema.Key, pad string) string {
	kind, _, _ := strings.Cut(strings.Replace(key.Type, "true or false", "bool", 1), " or ")
	switch {
	case key.Default != nil && fmt.Sprint(key.Default) != "":
		return fmt.Sprintf(" %v", key.Default)
	case len(key.Values) > 0 && !strings.HasPrefix(kind, "list"):
		return " " + key.Values[0]
	case len(key.Values) > 0:
		return " [" + key.Values[0] + "]"
	case kind == "text":
		return " ..."
	case kind == "number":
		return " 1"
	case kind == "bool":
		return " true"
	case kind == "list of text" || kind == "list":
		return "\n" + pad + "- ..."
	case kind == "names of your own" && len(key.Keys) == 0:
		return "\n" + pad + "NAME: ..."
	}
	return ""
}

// printExplainRows prints one line for each key: its name, what it holds and
// the start of its description.
func printExplainRows(out io.Writer, keys []editorschema.Key, name func(string) string) {
	nameWidth, typeWidth := 0, 0
	for _, key := range keys {
		nameWidth = max(nameWidth, len(name(key.Path)))
		typeWidth = min(max(typeWidth, len(key.Type)), explainMaxType)
	}
	room := max(explainWidth-len(explainStep)-nameWidth-typeWidth-2*len(explainStep), explainMinText)
	for _, key := range keys {
		text := key.Description
		if key.Required {
			text = "Required. " + text
		}
		line := fmt.Sprintf("%s%-*s%s%-*s%s%s", explainStep, nameWidth, name(key.Path), explainStep,
			typeWidth, key.Type, explainStep, explainShort(text, room))
		fmt.Fprintln(out, strings.TrimRight(line, " "))
	}
}

// explainShort is the start of a description that fits in room: its first
// sentences, or its first words with "...".
func explainShort(text string, room int) string {
	text = textshape.Squish(text)
	if len(text) <= room {
		return text
	}
	cut := text[:room]
	if i := strings.LastIndex(cut, ". "); i >= room/explainHalf {
		return cut[:i+1]
	}
	cut = cut[:max(room-len("..."), 0)]
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return cut + "..."
}

func samePath(path string) string { return path }

// stepWorkKeys are the keys that say what a step does, the ones that most
// projects use first.
func stepWorkKeys() []string {
	return []string{
		"chat", "httpClient", "exec", "python", "component", "tool", "agent", "loader",
		"searchLocal", "embedding", "vectorStore", "approval", "apiResponse",
	}
}

// explainTopNames are the names of the first keys of a file, in the order of
// the index, and the ones among them that a file must have.
func explainTopNames(index *explainIndex, file string) ([]string, []string) {
	var names, required []string
	for _, key := range index.keys {
		if key.File != file || strings.Contains(key.Path, ".") {
			continue
		}
		names = append(names, key.Path)
		if key.Required {
			required = append(required, key.Path)
		}
	}
	return names, required
}

// printExplainNames is kdeps explain with no word: the names of the first
// keys of a step and of workflow.yaml, and how to see what one does. The
// names fit a screen; --verbose has the line for each key.
func printExplainNames(out io.Writer, index *explainIndex) {
	names, _ := explainTopNames(index, domain.FileResource)
	var work, other []string
	for _, name := range stepWorkKeys() {
		if slices.Contains(names, name) {
			work = append(work, name)
		}
	}
	for _, name := range names {
		if name != "actionId" && !slices.Contains(work, name) {
			other = append(other, name)
		}
	}
	fmt.Fprintln(out, "A step is a file, resources/NAME.yaml. It has an actionId, and one key that says what it does:")
	printExplainNameLines(out, work)
	fmt.Fprintln(out, "Other keys of a step:")
	printExplainNameLines(out, other)
	names, required := explainTopNames(index, domain.FileWorkflow)
	title := "Keys of workflow.yaml"
	if len(required) > 0 {
		title += " (required: " + strings.Join(required, ", ") + ")"
	}
	fmt.Fprintln(out, title+":")
	printExplainNameLines(out, names)
	fmt.Fprintln(out)
	fmt.Fprintln(out, "What a key does and the keys below it:  kdeps explain chat")
	fmt.Fprintln(out, "Find a key by a word:                   kdeps explain timeout")
	if len(index.names) > 0 {
		fmt.Fprintln(out, "The inputs of a component:              kdeps explain http_request")
	}
	fmt.Fprintln(out, "A step of your project:                 kdeps explain STEP")
	fmt.Fprintln(out, "Each of these keys with what it does:   kdeps explain --verbose")
}

// printExplainNameLines prints names with commas between them, on lines that
// are not longer than explainWidth.
func printExplainNameLines(out io.Writer, names []string) {
	text := textshape.Wrap(strings.Join(names, ", "), explainWidth-len(explainStep))
	for _, line := range strings.Split(text, "\n") {
		fmt.Fprintln(out, explainStep+line)
	}
}

// printExplainOverview prints the first keys of a step and of workflow.yaml,
// each with what it does, and how to see the rest.
func printExplainOverview(out io.Writer, index *explainIndex) {
	for _, file := range []string{domain.FileResource, domain.FileWorkflow} {
		var top []editorschema.Key
		for _, key := range index.keys {
			if key.File == file && !strings.Contains(key.Path, ".") {
				top = append(top, key)
			}
		}
		fmt.Fprintf(out, "%s: %d keys\n", explainTitle(file), len(top))
		printExplainRows(out, top, samePath)
		fmt.Fprintln(out)
	}
	fmt.Fprintf(out, "%d keys in all.\n", len(index.keys))
	fmt.Fprintln(out, "Show a key and the keys below it:  kdeps explain chat.loop")
	fmt.Fprintln(out, "Find a key by a word:              kdeps explain timeout")
	fmt.Fprintln(out, "A key of another file:             kdeps explain component.interface")
	if len(index.names) > 0 {
		fmt.Fprintln(out, "The inputs of a component:         kdeps explain http_request")
		fmt.Fprintf(out, "The components (%d):              kdeps info components\n", len(index.names))
	}
	fmt.Fprintf(out, "Docs:                              %s\n", explainDocs)
}

// printExplainMatches prints the keys that a search found, file by file.
func printExplainMatches(out io.Writer, query string, found []editorschema.Key) {
	var components []editorschema.Key
	keys := 0
	for _, file := range explainFiles() {
		var inFile []editorschema.Key
		for _, key := range found {
			if key.File == file {
				inFile = append(inFile, key)
			}
		}
		if len(inFile) == 0 {
			continue
		}
		keys += len(inFile)
		fmt.Fprintln(out, explainTitle(file))
		printExplainRows(out, inFile, samePath)
		fmt.Fprintln(out)
	}
	for _, key := range found {
		if strings.HasPrefix(key.File, editorschema.CallFile("")) {
			components = append(components, key)
		}
	}
	if len(components) > 0 {
		fmt.Fprintln(out, "Components")
		for i := range components {
			components[i].Type = ""
		}
		printExplainRows(out, components, samePath)
		fmt.Fprintln(out)
	}
	fmt.Fprintf(out, "%d found for %q (keys: %d, components: %d). Show one:  kdeps explain %s\n",
		len(found), query, keys, len(components), explainTyped(found[0].Path))
}

// explainMarkdown is the key list page of the docs: every key of each file,
// with what it holds and what it does. A test keeps
// docs/v2/reference/key-list.md the same as this text.
func explainMarkdown(index *explainIndex) string {
	var page strings.Builder
	page.WriteString("# Key list\n\n")
	fmt.Fprintf(&page, "Every key that kdeps reads in the files of a project: %d keys, file by file. ", len(index.keys))
	page.WriteString("`[]` stands for the entries of a list and `*` for a name of your own. " +
		"A step in `before:`, `after:` or `resources:` has the keys of a step.\n\n")
	page.WriteString("In a terminal, [`kdeps explain`](/reference/cli-dev#kdeps-explain) prints the names " +
		"of the first keys, `kdeps explain chat.loop` shows a key with the keys below it, and `kdeps explain WORD` finds a key " +
		"by what it does. An editor shows the same descriptions: see [Editors](/reference/editors).\n\n")
	page.WriteString("<!-- This page is made by: kdeps explain --markdown. " +
		"Change pkg/editorschema/describe.yaml or assets/schemas, not this page. -->\n")
	titles := map[string]string{
		domain.FileResource:  "A step",
		domain.FileWorkflow:  "workflow.yaml",
		domain.FileComponent: "component.yaml",
		domain.FileAgency:    "agency.yaml",
	}
	const table = "| Key | Holds | What it does |\n| :--- | :--- | :--- |\n"
	for _, file := range explainFiles() {
		fmt.Fprintf(&page, "\n## %s\n\n%s.\n\n%s", titles[file], explainTitle(file), table)
		var groups []editorschema.Key
		for _, key := range index.keys {
			switch {
			case key.File != file:
			case strings.Contains(key.Path, ".") || len(key.Keys) > 0:
				groups = append(groups, key)
			default:
				explainMarkdownRow(&page, key)
			}
		}
		for _, key := range groups {
			if !strings.Contains(key.Path, ".") {
				fmt.Fprintf(&page, "\n### %s\n\n%s", explainHeading(file, key.Path), table)
			}
			explainMarkdownRow(&page, key)
		}
	}
	return page.String()
}

// explainHeading is the heading of a first key on the docs page. Two files can
// have the same key, and a page cannot have a heading two times.
func explainHeading(file, key string) string {
	if file == domain.FileResource {
		return key
	}
	return key + " (" + file + ")"
}

func explainMarkdownRow(page *strings.Builder, key editorschema.Key) {
	fmt.Fprintf(page, "| %s | %s | %s |\n", markdownCode(key.Path), key.Type, explainMarkdownText(key))
}

func explainMarkdownText(key editorschema.Key) string {
	text := markdownCell(key.Description)
	if strings.Contains(text, "{{") { // the docs site would read it as an expression of its own
		text = "<span v-pre>" + text + "</span>"
	}
	if key.Required {
		text = "Required. " + text
	}
	if len(key.Values) > 0 {
		values := make([]string, 0, len(key.Values))
		for _, value := range key.Values {
			values = append(values, markdownCode(value))
		}
		text += " Values: " + strings.Join(values, ", ") + "."
	}
	if key.Default != nil && fmt.Sprint(key.Default) != "" {
		text += " Default: " + markdownCode(fmt.Sprint(key.Default)) + "."
	}
	return strings.TrimSpace(text)
}
