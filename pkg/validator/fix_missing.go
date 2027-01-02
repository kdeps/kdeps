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
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// missingLine is a line that a step needs and does not have: a step in
// flow.requires, or an input in the with: of a component call.
type missingLine struct {
	requires  string // the step to require
	component string // the component of the call, when requires is ""
	input     domain.ComponentInput
}

// addition returns the text that adds the missing line of issue to file, with
// its place. It is nil when the place is not certain: a file that a template
// changes, an alias, a value of another kind than kdeps reads.
func (l *Locator) addition(file string, issue AnalysisIssue) *Fix {
	if issue.missing == nil || file == "" {
		return nil
	}
	doc := l.load(file)
	if doc == nil || l.templates[file] {
		return nil
	}
	step := stepNode(doc, issue.ActionID)
	if step == nil || !isOwn(step) {
		return nil
	}
	rows := yamlRows(l.texts[file])
	m := issue.missing
	if m.requires != "" {
		return titled(rows.addRequires(step, m.requires), "Add "+m.requires+" to flow.requires")
	}
	line := m.input.NewLineYAML()
	return titled(rows.addInput(componentCall(step, m.component, m.input.Name), line), "Add "+line+" to with")
}

func titled(fix *Fix, title string) *Fix {
	if fix != nil {
		fix.Title = title
	}
	return fix
}

// componentCall returns the component: of the step that calls name with no
// input of this name, in the order of Resource.ComponentCalls.
func componentCall(step *yaml.Node, name, input string) *yaml.Node {
	var calls []*yaml.Node
	actions := func(key string) {
		if _, list := entry(step, key); list != nil {
			for _, item := range list.Content {
				_, call := entry(item, "component")
				calls = append(calls, call)
			}
		}
	}
	actions("before")
	_, own := entry(step, "component")
	calls = append(calls, own)
	actions("after")
	for _, call := range calls {
		if call == nil || scalarAt(call, "name") != name {
			continue
		}
		if _, with := entry(call, "with"); with == nil {
			return call
		} else if key, _ := entry(with, input); key == nil {
			return call
		}
	}
	return nil
}

// entry returns the key and the value of a mapping, or nil for both.
func entry(n *yaml.Node, key string) (*yaml.Node, *yaml.Node) {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i], n.Content[i+1]
		}
	}
	return nil, nil
}

// yamlRows is the text of a YAML file, by line.
type yamlRows []string

// addRequires adds id to flow.requires of a step, in the style of the list
// that is there. With no list, it writes one as kdeps add does.
func (r yamlRows) addRequires(step *yaml.Node, id string) *Fix {
	flowKey, flow := entry(step, "flow")
	if flowKey == nil {
		// Below the actionId, or the name after it.
		var above *Fix
		line := 0
		for _, key := range []string{"actionId", "name"} {
			if k, v := entry(step, key); k != nil && k.Line > line && !isFlow(step) {
				if fix := r.below(v, k.Column-1, "flow:", "  requires:", "    - "+id); fix != nil {
					above, line = fix, k.Line
				}
			}
		}
		return above
	}
	if !isNull(flow) && !isOwn(flow) {
		return nil
	}
	key, list := entry(flow, "requires")
	if key == nil {
		return r.addEntry(flowKey, flow, "requires: ["+id+"]", "requires:", "  - "+id)
	}
	switch {
	case isNull(list):
		return r.belowKey(key, key.Column+1, "- "+id)
	case list.Kind != yaml.SequenceNode || list.Anchor != "":
		return nil
	case len(list.Content) == 0:
		return r.afterBracket(list, id)
	}
	last := list.Content[len(list.Content)-1]
	if isFlow(list) {
		return r.after(last, ", "+id)
	}
	row := r.row(last.Line)
	indent := len(row) - len(strings.TrimLeft(row, " "))
	if !strings.HasPrefix(row[indent:], "- ") {
		return nil
	}
	return r.below(last, indent, "- "+id)
}

// addInput adds line to the with: of a component call.
func (r yamlRows) addInput(call *yaml.Node, line string) *Fix {
	if call == nil || !isOwn(call) {
		return nil
	}
	if key, with := entry(call, "with"); key != nil {
		return r.addEntry(key, with, line, line)
	}
	key, name := entry(call, "name")
	if isFlow(call) {
		return r.after(name, ", with: {"+line+"}")
	}
	return r.below(name, key.Column-1, "with:", "  "+line)
}

// addEntry adds an entry as the first one of the mapping that is the value of
// key: inFlow in a mapping with { }, else the lines.
func (r yamlRows) addEntry(key, mapping *yaml.Node, inFlow string, lines ...string) *Fix {
	switch {
	case isNull(mapping):
		return r.belowKey(key, key.Column+1, lines...)
	case mapping.Kind != yaml.MappingNode || mapping.Anchor != "":
		return nil
	case isFlow(mapping) && len(mapping.Content) > 0:
		return r.afterBracket(mapping, inFlow+", ")
	case isFlow(mapping):
		return r.afterBracket(mapping, inFlow)
	}
	return r.belowKey(key, mapping.Content[0].Column-1, lines...)
}

// belowKey adds lines under the line of a key that has no value on it.
func (r yamlRows) belowKey(key *yaml.Node, indent int, lines ...string) *Fix {
	rest, ok := r.rest(key)
	value, colon := strings.CutPrefix(strings.TrimLeft(rest, " "), ":")
	if !ok || !colon || !isBlank(value) {
		return nil
	}
	return r.newLines(key.Line, indent, lines)
}

// below adds lines under the line of a scalar, when nothing else is on it.
func (r yamlRows) below(scalar *yaml.Node, indent int, lines ...string) *Fix {
	if rest, ok := r.rest(scalar); !ok || !isBlank(rest) {
		return nil
	}
	return r.newLines(scalar.Line, indent, lines)
}

// newLines adds lines after the line with this number, each with the indent.
func (r yamlRows) newLines(number, indent int, lines []string) *Fix {
	end := "\n"
	if strings.HasSuffix(r[number-1], "\r") {
		end = "\r\n"
	}
	start := end + strings.Repeat(" ", indent)
	return &Fix{Add: start + strings.Join(lines, start), Line: number, Column: len([]rune(r.row(number))) + 1}
}

// after adds text on the line of a scalar, behind it.
func (r yamlRows) after(scalar *yaml.Node, text string) *Fix {
	rest, ok := r.rest(scalar)
	if !ok {
		return nil
	}
	return &Fix{Add: text, Line: scalar.Line, Column: len([]rune(strings.TrimSuffix(r.row(scalar.Line), rest))) + 1}
}

// afterBracket adds text behind the [ or { that starts n.
func (r yamlRows) afterBracket(n *yaml.Node, text string) *Fix {
	row := []rune(r.row(n.Line))
	if n.Column < 1 || n.Column > len(row) || !strings.ContainsRune("[{", row[n.Column-1]) {
		return nil
	}
	return &Fix{Add: text, Line: n.Line, Column: n.Column + 1}
}

// row is the line with this number, from 1, without its end.
func (r yamlRows) row(number int) string {
	if number < 1 || number > len(r) {
		return ""
	}
	return strings.TrimSuffix(r[number-1], "\r")
}

// rest returns what follows a scalar on its line. It is false when the line
// does not have the whole scalar, as with a block text.
func (r yamlRows) rest(scalar *yaml.Node) (string, bool) {
	row := []rune(r.row(scalar.Line))
	if scalar.Kind != yaml.ScalarNode || scalar.Column < 1 || scalar.Column > len(row) {
		return "", false
	}
	text := scalar.Value
	switch {
	case scalar.Style&yaml.DoubleQuotedStyle != 0:
		text = `"` + text + `"`
	case scalar.Style&yaml.SingleQuotedStyle != 0:
		text = "'" + text + "'"
	case scalar.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0:
		return "", false
	}
	return strings.CutPrefix(string(row[scalar.Column-1:]), text)
}

// isBlank is true for the end of a line that has no value: nothing, or a
// comment.
func isBlank(rest string) bool {
	text := strings.TrimLeft(rest, " \t")
	return text == "" || (text[0] == '#' && text != rest)
}

// isOwn is true for a mapping with all its keys in its own place: no anchor
// that another place uses, and no << that takes keys from there.
func isOwn(n *yaml.Node) bool {
	merged, _ := entry(n, "<<")
	return n.Kind == yaml.MappingNode && n.Anchor == "" && merged == nil
}

func isFlow(n *yaml.Node) bool { return n.Style&yaml.FlowStyle != 0 }

func isNull(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.Tag == "!!null" }
