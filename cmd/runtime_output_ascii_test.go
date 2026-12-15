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

package cmd_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// runtimeOutputSources are the files whose string literals reach the
// terminal during `kdeps new` and `kdeps run`. Glyphs such as a rocket or a
// check mark print as boxes or mojibake on Windows consoles and in CI logs,
// so the text there stays ASCII.
func runtimeOutputSources() []string {
	return []string{
		"new*.go",
		"run*.go",
		"package*.go",
		"build*.go",
		"bundle*.go",
		"prepackage*.go",
		"export*.go",
		"../pkg/config/bootstrap.go",
		"../pkg/config/credential_prompt.go",
		"../pkg/config/connection_prompt.go",
	}
}

// printedOutputPackages are packages that mix printed text with model
// prompts. Only literals passed straight to a print call are checked there.
func printedOutputPackages() []string {
	return []string{
		"../pkg/agent",
		"../pkg/input/llm",
	}
}

func TestRuntimeOutputIsASCII(t *testing.T) {
	var bad []string
	for _, pattern := range runtimeOutputSources() {
		files, err := filepath.Glob(pattern)
		if err != nil || len(files) == 0 {
			t.Fatalf("no files match %s (err=%v)", pattern, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			bad = append(bad, nonASCIILiterals(t, file, false)...)
		}
	}
	for _, dir := range printedOutputPackages() {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files in %s (err=%v)", dir, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			bad = append(bad, nonASCIILiterals(t, file, true)...)
		}
	}
	for _, b := range bad {
		t.Errorf("non-ASCII text in runtime output: %s", b)
	}
}

// nonASCIILiterals returns the position and text of each string literal in
// file that holds a non-ASCII rune. With printOnly, only literals that are
// direct arguments of an fmt print call (Print*, Fprint*) count.
func nonASCIILiterals(t *testing.T, file string, printOnly bool) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	var out []string
	for _, lit := range checkedLiterals(f, printOnly) {
		if hasNonASCII(lit) {
			out = append(out, fset.Position(lit.Pos()).String()+" "+lit.Value)
		}
	}
	return out
}

// checkedLiterals lists the string literals of f to check.
func checkedLiterals(f *ast.File, printOnly bool) []*ast.BasicLit {
	var lits []*ast.BasicLit
	ast.Inspect(f, func(n ast.Node) bool {
		if !printOnly {
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				lits = append(lits, lit)
			}
			return true
		}
		if call, ok := n.(*ast.CallExpr); ok && isPrintCall(call) {
			for _, arg := range call.Args {
				if lit, isLit := arg.(*ast.BasicLit); isLit && lit.Kind == token.STRING {
					lits = append(lits, lit)
				}
			}
		}
		return true
	})
	return lits
}

func hasNonASCII(lit *ast.BasicLit) bool {
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		s = lit.Value
	}
	for _, r := range s {
		if r > unicode.MaxASCII {
			return true
		}
	}
	return false
}

func isPrintCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	name := sel.Sel.Name
	return strings.HasPrefix(name, "Print") || strings.HasPrefix(name, "Fprint")
}
