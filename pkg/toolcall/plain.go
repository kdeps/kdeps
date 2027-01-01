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

package toolcall

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// A small model sometimes writes a tool call the way a program calls a
// function, and ends its reply there:
//
//	read_file(file_path="src/calc.py")
//
// No markup says that this is a call, so only the name can tell: it must be
// a tool of the turn, and the reply must be nothing but such calls, with at
// most one line of text before them.

// plainLeadMaxRunes is the longest line of text that may stand before the
// calls ("Reading calc.py to find the function.").
const plainLeadMaxRunes = 200

// SalvagePlain recovers tool calls written as name(key="value", ...) or
// name({"key": "value"}). names are the tools of the turn. It returns nil
// unless the whole reply is such calls: a call in the middle of an answer is
// an example or a report, and is never run.
func SalvagePlain(content string, names []string) []domain.StreamedToolCall {
	text, start := plainCallStart(content, names)
	if start < 0 {
		return nil
	}
	var calls []domain.StreamedToolCall
	p := &plainParser{s: text, i: start}
	for {
		p.skipFiller()
		if p.i >= len(p.s) {
			return calls
		}
		call, ok := p.call(names)
		if !ok {
			return nil
		}
		calls = append(calls, call)
	}
}

// LooksPlain reports whether a reply starts a line with a tool name and an
// open bracket, whether the call can be recovered or not.
func LooksPlain(content string, names []string) bool {
	_, start := plainCallStart(content, names)
	return start >= 0
}

// plainCallStart returns content without its fence lines, and where the first
// call starts in it: -1 when no line starts with a call, or when more than
// one line of text stands before it.
func plainCallStart(content string, names []string) (string, int) {
	var kept []string
	for _, ln := range strings.Split(strings.TrimSpace(content), "\n") {
		if t := strings.TrimSpace(ln); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			continue
		}
		kept = append(kept, ln)
	}
	text := strings.Join(kept, "\n")
	offset, lead := 0, 0
	for _, ln := range kept {
		t := strings.TrimLeft(ln, " \t`")
		if plainName(t, names) != "" {
			return text, offset + len(ln) - len(t)
		}
		if t != "" {
			lead++
			if lead > 1 || len([]rune(t)) > plainLeadMaxRunes {
				break
			}
		}
		offset += len(ln) + 1
	}
	return text, -1
}

// plainName returns the tool that s calls: s starts with its name and "(".
func plainName(s string, names []string) string {
	for _, n := range names {
		if n != "" && strings.HasPrefix(s, n) && strings.HasPrefix(strings.TrimLeft(s[len(n):], " "), "(") {
			return n
		}
	}
	return ""
}

type plainParser struct {
	s string
	i int
}

// skipFiller passes what may stand between two calls.
func (p *plainParser) skipFiller() {
	for p.i < len(p.s) && strings.ContainsRune(" \t\r\n`;", rune(p.s[p.i])) {
		p.i++
	}
}

func (p *plainParser) skipSpace() {
	for p.i < len(p.s) && unicode.IsSpace(rune(p.s[p.i])) {
		p.i++
	}
}

func (p *plainParser) take(c byte) bool {
	p.skipSpace()
	if p.i < len(p.s) && p.s[p.i] == c {
		p.i++
		return true
	}
	return false
}

// call reads name(args) at the position.
func (p *plainParser) call(names []string) (domain.StreamedToolCall, bool) {
	name := plainName(p.s[p.i:], names)
	if name == "" {
		return domain.StreamedToolCall{}, false
	}
	p.i += len(name)
	if !p.take('(') {
		return domain.StreamedToolCall{}, false
	}
	args, ok := p.args()
	if !ok {
		return domain.StreamedToolCall{}, false
	}
	return domain.StreamedToolCall{Name: name, Arguments: args}, true
}

// args reads up to and with the closing bracket: a JSON object, or
// key=value pairs.
func (p *plainParser) args() (string, bool) {
	p.skipSpace()
	if p.i < len(p.s) && p.s[p.i] == '{' {
		dec := json.NewDecoder(strings.NewReader(p.s[p.i:]))
		var obj map[string]json.RawMessage
		if dec.Decode(&obj) != nil {
			return "", false
		}
		p.i += int(dec.InputOffset())
		return marshalArgObject(obj), p.take(')')
	}
	obj := map[string]json.RawMessage{}
	for !p.take(')') {
		key := p.ident()
		if key == "" || !p.take('=') && !p.take(':') {
			return "", false
		}
		val, ok := p.value()
		if !ok {
			return "", false
		}
		obj[key] = val
		if !p.take(',') && (p.i >= len(p.s) || p.s[p.i] != ')') {
			return "", false
		}
	}
	return marshalArgObject(obj), true
}

func (p *plainParser) ident() string {
	p.skipSpace()
	quote := byte(0)
	if p.i < len(p.s) && (p.s[p.i] == '"' || p.s[p.i] == '\'') {
		quote = p.s[p.i]
		p.i++
	}
	start := p.i
	for p.i < len(p.s) && (p.s[p.i] == '_' || unicode.IsLetter(rune(p.s[p.i])) || unicode.IsDigit(rune(p.s[p.i]))) {
		p.i++
	}
	key := p.s[start:p.i]
	if quote != 0 && !p.take(quote) {
		return ""
	}
	return key
}

// value reads a quoted string, or a number, true, false or null as a program
// writes them.
func (p *plainParser) value() (json.RawMessage, bool) {
	p.skipSpace()
	if p.i >= len(p.s) {
		return nil, false
	}
	if q := p.s[p.i]; q == '"' || q == '\'' {
		return p.quoted(q)
	}
	start := p.i
	for p.i < len(p.s) && p.s[p.i] != ',' && p.s[p.i] != ')' && p.s[p.i] != '\n' {
		p.i++
	}
	word := strings.TrimSpace(p.s[start:p.i])
	switch word {
	case "True":
		word = "true"
	case "False":
		word = "false"
	case "None":
		word = "null"
	}
	if !isJSONScalar(word) {
		return nil, false
	}
	return json.RawMessage(word), true
}

// quoted reads a string in quotes q, with the escapes of a program.
func (p *plainParser) quoted(q byte) (json.RawMessage, bool) {
	var b strings.Builder
	for p.i++; p.i < len(p.s); p.i++ {
		c := p.s[p.i]
		switch {
		case c == q:
			p.i++
			return json.RawMessage(quoteJSON(b.String())), true
		case c == '\\' && p.i+1 < len(p.s):
			p.i++
			b.WriteString(plainEscape(p.s[p.i]))
		default:
			b.WriteByte(c)
		}
	}
	return nil, false
}

func plainEscape(c byte) string {
	switch c {
	case 'n':
		return "\n"
	case 't':
		return "\t"
	case 'r':
		return "\r"
	case '"', '\'', '\\', '/':
		return string(c)
	default:
		return `\` + string(c)
	}
}
