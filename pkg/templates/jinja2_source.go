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

package templates

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/nikolalohinski/gonja/v2"
)

const (
	rawOpen  = "{% raw %}"
	rawClose = "{% endraw %}"

	exprOpen  = "{{"
	exprClose = "}}"
)

var (
	// tagRe is a control tag, such as {% if env.X %} or {%- endif -%}.
	tagRe = regexp.MustCompile(`^\{%[-+]?\s*([A-Za-z_]\w*)[^\n]*?%\}`)
	// openTagRe is the start of a known tag, closed on a later line or never.
	openTagRe = regexp.MustCompile(
		`^\{%[-+]?\s*(?:if|elif|else|endif|for|endfor|set|endset|macro|endmacro|include|import|from|raw|endraw|` +
			`with|endwith|filter|endfilter|block|endblock|extends|call|endcall)\b`)
	rawTagRe    = regexp.MustCompile(`^\{%[-+]?\s*raw\s*[-+]?%\}`)
	endrawTagRe = regexp.MustCompile(`\{%[-+]?\s*endraw\s*[-+]?%\}`)

	// The tags that give names to a template.
	setNamesRe    = regexp.MustCompile(`\{%[-+]?\s*set\s+([A-Za-z_][\w\s,]*)`)
	forNamesRe    = regexp.MustCompile(`\{%[-+]?\s*for\s+([A-Za-z_][\w\s,]*?)\s+in\b`)
	macroNamesRe  = regexp.MustCompile(`\{%[-+]?\s*macro\s+([A-Za-z_]\w*)\s*\(([^)]*)\)`)
	withNamesRe   = regexp.MustCompile(`\{%[-+]?\s*with\s+([^%]*)%\}`)
	importNamesRe = regexp.MustCompile(`\{%[-+]?\s*import\s.*?\bas\s+([A-Za-z_]\w*)`)
	fromNamesRe   = regexp.MustCompile(`\{%[-+]?\s*from\s.*?\bimport\s+([^%]*)%\}`)
	assignRe      = regexp.MustCompile(`([A-Za-z_]\w*)\s*=[^=]`)
	loopCallRe    = regexp.MustCompile(`^\.(?:index|count|results)\s*\(`)
	nameRe        = regexp.MustCompile(`[A-Za-z_]\w*`)
)

// templateSource is the text of one template and what is known about it.
type templateSource struct {
	text string
	// yaml is true for a YAML file: a {{ }} that is not about the names of
	// the template is a kdeps expression, and a value inside quotes is escaped.
	yaml bool
	// vars are the names in the context (env); names adds those the template
	// itself makes with {% set %}, {% for %}, {% macro %} and {% import %}.
	vars  map[string]bool
	names map[string]bool
	// callable are the names that a template can call: macros and imports.
	callable map[string]bool
	// reads collects the environment variables that the templates read. It
	// is nil when nobody asks.
	reads *envReads
	// file is the included file, or "" for the file itself.
	file string
	// mark adds a marker with the line number to the end of each line.
	mark bool
}

func newTemplateSource(text string, yaml bool, vars map[string]any) *templateSource {
	s := &templateSource{
		text: text, yaml: yaml,
		vars: map[string]bool{}, names: map[string]bool{}, callable: map[string]bool{},
	}
	for name := range vars {
		s.vars[name] = true
	}
	s.addNames(text)
	return s
}

// child is the source of a file that s includes. It knows the names of s.
func (s *templateSource) child(file, text string) *templateSource {
	c := &templateSource{
		text: text, yaml: s.yaml, vars: s.vars, reads: s.reads, file: file,
		names: maps.Clone(s.names), callable: maps.Clone(s.callable),
	}
	c.addNames(text)
	return c
}

func (s *templateSource) addNames(text string) {
	add := func(list string, to ...map[string]bool) {
		for _, name := range nameRe.FindAllString(list, -1) {
			for _, m := range to {
				m[name] = true
			}
		}
	}
	for _, m := range setNamesRe.FindAllStringSubmatch(text, -1) {
		add(m[1], s.names)
	}
	for _, m := range forNamesRe.FindAllStringSubmatch(text, -1) {
		add(m[1]+" loop", s.names)
	}
	for _, m := range macroNamesRe.FindAllStringSubmatch(text, -1) {
		add(m[1]+" caller", s.names, s.callable)
		for param := range strings.SplitSeq(m[2], ",") {
			name, _, _ := strings.Cut(param, "=")
			add(name, s.names)
		}
	}
	for _, m := range withNamesRe.FindAllStringSubmatch(text, -1) {
		for _, a := range assignRe.FindAllStringSubmatch(m[1], -1) {
			add(a[1], s.names)
		}
	}
	for _, m := range importNamesRe.FindAllStringSubmatch(text, -1) {
		add(m[1], s.names, s.callable)
	}
	for _, m := range fromNamesRe.FindAllStringSubmatch(text, -1) {
		add(m[1], s.names, s.callable)
	}
}

// pieceKind says what a piece of a template is.
type pieceKind int

const (
	pieceText    pieceKind = iota
	pieceTag               // {% if %}, a {# comment #} or a {% raw %} block: the engine gets it as it is
	pieceExpr              // {{ }}
	pieceLiteral           // {# or {% that opens nothing, as in ${#list[@]}
)

type piece struct {
	kind pieceKind
	text string
}

// inner is the expression of a {{ }}.
func (p piece) inner() string {
	return strings.TrimSuffix(strings.TrimPrefix(p.text, exprOpen), exprClose)
}

// split cuts the text into pieces.
func (s *templateSource) split() []piece {
	var out []piece
	start, i := 0, 0
	flush := func(end int) {
		if end > start {
			out = append(out, piece{pieceText, s.text[start:end]})
		}
	}
	for i < len(s.text) {
		if s.text[i] != '{' || i+1 == len(s.text) {
			i++
			continue
		}
		kind, size := s.construct(i)
		if size == 0 {
			i++
			continue
		}
		flush(i)
		out = append(out, piece{kind, s.text[i : i+size]})
		i += size
		start = i
	}
	flush(len(s.text))
	return out
}

// construct is the kind and the size of what starts at i, or a size of 0.
func (s *templateSource) construct(i int) (pieceKind, int) {
	rest := s.text[i:]
	switch rest[1] {
	case '#':
		// ${#name} is the length of a variable in a shell.
		if end := strings.Index(rest, "#}"); end > 0 && (i == 0 || s.text[i-1] != '$') {
			return pieceTag, end + len("#}")
		}
		return pieceLiteral, len("{#")
	case '%':
		if tag := rawTagRe.FindString(rest); tag != "" {
			if end := endrawTagRe.FindStringIndex(rest); end != nil {
				return pieceTag, end[1]
			}
		}
		if tag := tagRe.FindString(rest); tag != "" {
			return pieceTag, len(tag)
		}
		if tag := openTagRe.FindString(rest); tag != "" {
			if end := strings.Index(rest, "%}"); end > 0 {
				return pieceTag, end + len("%}")
			}
			return pieceTag, len(rest)
		}
		return pieceLiteral, len("{%")
	case '{':
		return pieceExpr, exprSize(rest)
	}
	return pieceText, 0
}

// exprSize is the size of the {{ }} that text starts with: up to the }} that
// is outside of quotes and braces, or else the first one. 0: it has no end.
func exprSize(text string) int {
	depth, quote := 0, byte(0)
	for i := len(exprOpen); i < len(text); i++ {
		c := text[i]
		switch {
		case quote != 0:
			switch c {
			case '\\':
				i++
			case quote:
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '{':
			depth++
		case c == '}' && depth > 0:
			depth--
		case strings.HasPrefix(text[i:], exprClose):
			return i + len(exprClose)
		}
	}
	if end := strings.Index(text, exprClose); end > 0 {
		return end + len(exprClose)
	}
	return 0
}

// hasTemplate reports whether the text has a tag, a comment, or a {{ }} that
// reads a name of the template, such as env.PORT.
func (s *templateSource) hasTemplate() bool {
	return slices.ContainsFunc(s.split(), func(p piece) bool {
		return p.kind == pieceTag || p.kind == pieceExpr &&
			slices.ContainsFunc(expressionNames(p.inner()), func(n exprName) bool { return !n.call && s.vars[n.name] })
	})
}

// protected is the text for the template engine. What the engine must not
// touch is in {% raw %} blocks.
func (s *templateSource) protected() string {
	var b strings.Builder
	var at yamlPosition
	line := 1
	for _, p := range s.split() {
		switch p.kind {
		case pieceText:
			at.feed(p.text)
			line = s.writeText(&b, p.text, line)
			continue
		case pieceTag:
			s.reads.tag(p.text)
			b.WriteString(p.text)
		case pieceLiteral:
			at.feed(p.text)
			b.WriteString(rawOpen + p.text + rawClose)
		case pieceExpr:
			b.WriteString(s.expression(p, at.quote, line))
			at.value()
		}
		line += strings.Count(p.text, "\n")
	}
	return b.String()
}

// writeText writes plain text, and the line markers when s.mark is set.
func (s *templateSource) writeText(b *strings.Builder, text string, line int) int {
	for {
		row, rest, more := strings.Cut(text, "\n")
		if s.mark && more {
			trimmed := strings.TrimRight(row, " \t\r")
			if trimmed != "" {
				b.WriteString(trimmed + lineMarker(line) + row[len(trimmed):])
			} else {
				b.WriteString(row)
			}
		} else {
			b.WriteString(row)
		}
		if !more {
			return line
		}
		b.WriteByte('\n')
		line++
		text = rest
	}
}

// expression is what the engine gets for one {{ }}. quote is the YAML quote
// around it, or 0.
func (s *templateSource) expression(p piece, quote byte, line int) string {
	if !s.yaml {
		if kdepsAPIRe.MatchString(p.text) {
			return rawOpen + p.text + rawClose
		}
		return p.text
	}
	names := expressionNames(p.inner())
	if s.isStatic(p.inner(), names) {
		s.reads.expression(p.inner(), names, s.file, line)
		return escapeFor(quote, p.text)
	}
	return s.runtimeExpression(p.text, names, quote)
}

// isStatic reports whether the template engine evaluates the expression: it
// reads only names of the template, and it is Jinja2.
func (s *templateSource) isStatic(inner string, names []exprName) bool {
	for _, n := range names {
		if n.call && !s.callable[n.name] && !jinjaFunction(n.name) {
			return false
		}
		if !n.call && !s.names[n.name] && !s.vars[n.name] {
			return false
		}
	}
	_, err := gonja.FromString(exprOpen + inner + exprClose)
	return err == nil
}

// runtimeExpression keeps a kdeps expression for the time of the request.
// The names that the template makes, such as the x of {% for x in ... %},
// are gone by then, so their values take their place now. env.NAME becomes
// env('NAME'), which reads the variable at the request.
func (s *templateSource) runtimeExpression(text string, names []exprName, quote byte) string {
	var b strings.Builder
	b.WriteString(rawOpen)
	pos := 0
	for _, n := range names {
		start, end := len(exprOpen)+n.start, len(exprOpen)+n.end
		if n.call || !s.names[n.name] {
			if name, ok := strings.CutPrefix(text[start:end], "env."); ok && !n.call && !strings.Contains(name, ".") {
				b.WriteString(text[pos:start] + envCall(name, quote))
				pos = end
			}
			continue
		}
		b.WriteString(text[pos:start])
		b.WriteString(rawClose)
		b.WriteString(escapeFor(quote, exprOpen+" "+text[start:end]+" | "+filterLiteral+" "+exprClose))
		b.WriteString(rawOpen)
		pos = end
	}
	b.WriteString(text[pos:])
	b.WriteString(rawClose)
	return b.String()
}

// envCall is env('NAME') inside the YAML quote.
func envCall(name string, quote byte) string {
	if quote == '\'' {
		return "env(''" + name + "'')"
	}
	return "env('" + name + "')"
}

// escapeFor escapes the value of a {{ }} for the YAML quotes around it.
func escapeFor(quote byte, expr string) string {
	switch quote {
	case '"':
		return "{% filter " + filterDoubleQuoted + " %}" + expr + "{% endfilter %}"
	case '\'':
		return "{% filter " + filterSingleQuoted + " %}" + expr + "{% endfilter %}"
	}
	return expr
}

// jinjaFunction reports whether name is a function of Jinja2 itself.
func jinjaFunction(name string) bool {
	return slices.Contains([]string{"range", "dict", "namespace", "cycler", "joiner", "lipsum"}, name)
}

// exprName is a name that an expression reads: x in x.y | upper.
type exprName struct {
	name       string
	call       bool // name(...)
	start, end int  // of the name with its .attributes
}

// expressionNames lists the names an expression reads. Attributes, filters,
// keyword arguments, keys and words such as "and" are not names.
func expressionNames(expr string) []exprName {
	var out []exprName
	for i := 0; i < len(expr); {
		c := expr[i]
		if c == '\'' || c == '"' || c == '`' {
			i = skipString(expr, i)
			continue
		}
		if !isNameByte(c) {
			i++
			continue
		}
		end := i
		for end < len(expr) && isNameByte(expr[end]) {
			end++
		}
		name, before, after := expr[i:end], strings.TrimRight(expr[:i], " \t\n"), strings.TrimLeft(expr[end:], " \t\n")
		if readsName(name, before, after) {
			n := exprName{name: name, call: strings.HasPrefix(after, "("), start: i, end: end}
			if !n.call {
				n.end = attributesEnd(expr, end)
				// loop.index is of the {% for %}, loop.index() of the loop: of a step.
				n.call = name == "loop" && loopCallRe.MatchString(expr[end:])
			}
			out = append(out, n)
		}
		i = end
	}
	return out
}

func readsName(name, before, after string) bool {
	switch {
	case name[0] >= '0' && name[0] <= '9':
		return false
	case strings.HasSuffix(before, ".") && !strings.HasSuffix(before, ".."):
		return false // an attribute
	case strings.HasSuffix(before, "|") && !strings.HasSuffix(before, "||"):
		return false // a filter
	case strings.HasSuffix(before, " is") || strings.HasSuffix(before, " is not"):
		return false // a test
	case strings.HasPrefix(after, "=") && !strings.HasPrefix(after, "=="):
		return false // a keyword argument
	case strings.HasPrefix(after, ":") && (strings.HasSuffix(before, "{") || strings.HasSuffix(before, ",")):
		return false // the key of a map
	}
	return !slices.Contains([]string{
		"and", "or", "not", "in", "is", "if", "else",
		"true", "false", "none", "True", "False", "None", "nil", "null",
	}, name)
}

// attributesEnd is the end of the .attributes that follow a name. A method
// call is not part of it.
func attributesEnd(expr string, end int) int {
	for end+1 < len(expr) && expr[end] == '.' && isNameByte(expr[end+1]) {
		next := end + 1
		for next < len(expr) && isNameByte(expr[next]) {
			next++
		}
		if next < len(expr) && expr[next] == '(' {
			break
		}
		end = next
	}
	return end
}

func skipString(text string, i int) int {
	quote := text[i]
	for i++; i < len(text); i++ {
		switch text[i] {
		case '\\':
			i++
		case quote:
			return i + 1
		}
	}
	return len(text)
}

func isNameByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}
