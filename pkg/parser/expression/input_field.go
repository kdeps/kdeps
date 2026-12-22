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

package expression

import (
	"strings"

	"github.com/expr-lang/expr/ast"
)

// inputVar is the name of input('field'), and of input.field.
const inputVar = "input"

// inputField makes input.field the call input('field'), so that both forms
// read the same places. It is used only where input is the function.
type inputField struct{}

func (inputField) Visit(node *ast.Node) {
	n, ok := (*node).(*ast.MemberNode)
	if !ok {
		return
	}
	id, isName := n.Node.(*ast.IdentifierNode)
	field, isField := n.Property.(*ast.StringNode)
	if !isName || !isField || id.Value != inputVar {
		return
	}
	ast.Patch(node, &ast.CallNode{Callee: n.Node, Arguments: []ast.Node{field}})
}

// inputPath resolves "input.field" and "input.field.sub". It returns false for
// another expression, and when input is not the function. A field the input does
// not have is nil, and a missing part of a longer path is empty text.
func (e *Evaluator) inputPath(path string) (any, bool) {
	rest, ok := strings.CutPrefix(path, inputVar+".")
	if !ok || e.api == nil || e.api.Input == nil {
		return nil, false
	}
	field, sub, nested := strings.Cut(rest, ".")
	val, err := e.api.Input(field)
	if err != nil {
		val = nil
	}
	if !nested {
		return val, true
	}
	m, _ := val.(map[string]any)
	if found := e.lookupSimpleValue(sub, m); found != nil {
		return found, true
	}
	return "", true
}
