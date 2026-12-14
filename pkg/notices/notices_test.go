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

package notices_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/notices"
)

func TestText_ReplacesNames(t *testing.T) {
	assert.Equal(t, "Next: kdeps run --plan-free without --plan starts it",
		notices.Text("run.plan_next", "path", "--plan-free"))
	assert.Equal(t, "cd my-agent\nkdeps run --dev", notices.Text("new.next.workflow", "dir", "my-agent"))
	assert.Equal(t, "Next: kdeps validate, then kdeps run --dev", notices.Text("model.next", "arg", ""))
}

func TestText_PanicsOnUnknownKeyOrOddPairs(t *testing.T) {
	assert.Panics(t, func() { notices.Text("no.such.key") })
	assert.Panics(t, func() { notices.Text("run.plan_next", "path") })
}

func TestPrefix(t *testing.T) {
	assert.Equal(t, "The model repeated the same ", notices.Prefix("agent.stuck_loop"))
	assert.Equal(t, notices.Text("agent.silent_turn"), notices.Prefix("agent.silent_turn"))
}

func TestAll_TextsAreASCIIAndNotEmpty(t *testing.T) {
	keys, texts := notices.All()
	require.NotEmpty(t, keys)
	for _, k := range keys {
		assert.NotEmpty(t, strings.TrimSpace(texts[k]), k)
		for _, r := range texts[k] {
			if r > unicode.MaxASCII {
				t.Errorf("%s: non-ASCII rune %q", k, r)
				break
			}
		}
	}
}

// placeholder is a {name} in a notice text.
var placeholder = regexp.MustCompile(`\{[a-z_]+\}`)

// noticeFragments are the fixed parts of every notice: each line, cut at its
// {name} placeholders, that is long enough to be a copy and not a chance
// match. A bare command such as "kdeps run agency.yaml" is shorter: docs
// text may name it.
func noticeFragments() []string {
	const minLen = 25
	keys, texts := notices.All()
	var out []string
	for _, k := range keys {
		for _, line := range strings.Split(texts[k], "\n") {
			for _, part := range placeholder.Split(line, -1) {
				if part = strings.TrimSpace(part); len(part) >= minLen {
					out = append(out, part)
				}
			}
		}
	}
	return out
}

// TestGuard_NoCopyOfANoticeInGo fails when a Go file in cmd/ or pkg/agent
// has a copy of a notice text. A copy drifts: the user then sees two forms
// of one next step. Read the text with notices.Text instead.
func TestGuard_NoCopyOfANoticeInGo(t *testing.T) {
	fragments := noticeFragments()
	require.NotEmpty(t, fragments)
	for _, dir := range []string{"../../cmd", "../agent"} {
		for _, lit := range stringLiterals(t, dir) {
			for _, frag := range fragments {
				if strings.Contains(lit.text, frag) {
					t.Errorf("%s has a copy of a notice (%q); use notices.Text", lit.pos, frag)
				}
			}
		}
	}
}

// TestGuard_NextStepsComeFromNotices fails when the commands that print a
// next step (kdeps new, model, validate, run) build a "Next" line in Go.
func TestGuard_NextStepsComeFromNotices(t *testing.T) {
	files := []string{"new_guide.go", "model.go", "validate.go", "run.go"}
	for _, lit := range stringLiterals(t, "../../cmd") {
		base := filepath.Base(strings.SplitN(lit.pos, ":", 2)[0])
		if !contains(files, base) {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(lit.text), "Next:") {
			t.Errorf("%s builds a next step in Go (%q); add it to notices.yaml", lit.pos, lit.text)
		}
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

type literal struct {
	pos  string
	text string
}

// stringLiterals returns the string literals of the non-test Go files in dir.
func stringLiterals(t *testing.T, dir string) []literal {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	require.NoError(t, err)
	require.NotEmpty(t, files, dir)
	var out []literal
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		f, parseErr := parser.ParseFile(fset, file, nil, 0)
		require.NoError(t, parseErr, file)
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, unquoteErr := strconv.Unquote(lit.Value)
			if unquoteErr != nil {
				s = lit.Value
			}
			out = append(out, literal{pos: fset.Position(lit.Pos()).String(), text: s})
			return true
		})
	}
	return out
}
