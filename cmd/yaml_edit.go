// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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
	"os"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// yamlEditor adds lines to a YAML file of a person. It changes no other line,
// so the comments and the style of the file stay. An edit that it cannot make
// in such a way reports false, and the file is as it was.
type yamlEditor struct {
	file  string
	lines []string
	eol   string
	root  *yaml.Node
}

func openYAML(file string) (*yamlEditor, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	e := &yamlEditor{file: file}
	e.lines, e.eol = splitLines(raw)
	e.root = parseYAMLLines(e.lines)
	return e, nil
}

// parseYAMLLines is the mapping of the first document, or nil.
func parseYAMLLines(lines []string) *yaml.Node {
	var doc yaml.Node
	if yaml.Unmarshal([]byte(strings.Join(lines, "\n")), &doc) != nil || len(doc.Content) == 0 {
		return nil
	}
	return doc.Content[0]
}

// yamlEntry gives the key and the value of name in a mapping, or nil.
func yamlEntry(mapping *yaml.Node, name string) (*yaml.Node, *yaml.Node) {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == name {
			return mapping.Content[i], mapping.Content[i+1]
		}
	}
	return nil, nil
}

// yamlAt follows keys from mapping, and gives the last key and its value.
func yamlAt(mapping *yaml.Node, keys ...string) (*yaml.Node, *yaml.Node) {
	var key *yaml.Node
	for _, name := range keys {
		key, mapping = yamlEntry(mapping, name)
	}
	return key, mapping
}

// yamlItem is the mapping of the file, at any depth, in which name is value.
func yamlItem(node *yaml.Node, name, value string) *yaml.Node {
	if node == nil {
		return nil
	}
	if _, found := yamlEntry(node, name); found != nil && found.Value == value {
		return node
	}
	for _, child := range node.Content {
		if item := yamlItem(child, name, value); item != nil {
			return item
		}
	}
	return nil
}

// isBlockMap reports whether a mapping has a line for each key.
func isBlockMap(node *yaml.Node) bool {
	return node != nil && node.Kind == yaml.MappingNode && node.Style&yaml.FlowStyle == 0 && len(node.Content) > 0
}

// addBelow puts lines at the start of the block mapping value, which is below
// key, with the indent of its other keys.
func (e *yamlEditor) addBelow(key, value *yaml.Node, add ...string) bool {
	if key == nil || !isBlockMap(value) || value.Content[0].Line <= key.Line {
		return false
	}
	return e.insert(key.Line, strings.Repeat(" ", value.Content[0].Column-1), add)
}

// addAfter puts lines below the line of a key whose value is on that line.
func (e *yamlEditor) addAfter(key, value *yaml.Node, add ...string) bool {
	if key == nil || value == nil || value.Kind != yaml.ScalarNode || value.Line != key.Line ||
		value.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return false
	}
	return e.insert(key.Line, strings.Repeat(" ", key.Column-1), add)
}

var reListOnLine = regexp.MustCompile(`^([^\[#]*\[)([^\]]*)(\].*)$`)

// addItem puts a text at the end of the list of key.
func (e *yamlEditor) addItem(key, list *yaml.Node, text string) bool {
	if key == nil || list == nil || list.Kind != yaml.SequenceNode || len(list.Content) == 0 {
		return false
	}
	if list.Style&yaml.FlowStyle == 0 {
		last := list.Content[len(list.Content)-1]
		if last.Kind != yaml.ScalarNode {
			return false
		}
		return e.insert(last.Line, strings.Repeat(" ", list.Column-1), []string{"- " + text})
	}
	m := reListOnLine.FindStringSubmatch(e.lines[key.Line-1])
	if m == nil || list.Line != key.Line {
		return false
	}
	lines := slices.Clone(e.lines)
	lines[key.Line-1] = m[1] + strings.TrimRight(m[2], " ,") + ", " + text + m[3]
	return e.accept(lines)
}

// set writes value in place of the value of key, a plain word on its line.
func (e *yamlEditor) set(key, was *yaml.Node, value string) bool {
	if key == nil || was == nil || was.Kind != yaml.ScalarNode || was.Line != key.Line || was.Style != 0 {
		return false
	}
	line := []rune(e.lines[was.Line-1])
	from := was.Column - 1
	to := from + len([]rune(was.Value))
	if to > len(line) {
		return false
	}
	lines := slices.Clone(e.lines)
	lines[was.Line-1] = string(line[:from]) + value + string(line[to:])
	return e.accept(lines)
}

func (e *yamlEditor) insert(after int, indent string, add []string) bool {
	indented := make([]string, len(add))
	for i, line := range add {
		indented[i] = indent + line
	}
	return e.accept(insertAt(e.lines, after, indented...))
}

// accept takes the new lines when they are still YAML.
func (e *yamlEditor) accept(lines []string) bool {
	root := parseYAMLLines(lines)
	if root == nil {
		return false
	}
	e.lines, e.root = lines, root
	return true
}

func (e *yamlEditor) save() error {
	info, err := os.Stat(e.file)
	if err != nil {
		return err
	}
	return os.WriteFile(e.file, []byte(strings.Join(e.lines, e.eol)), info.Mode().Perm())
}
