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
	"reflect"
	"slices"
	"strconv"

	"github.com/expr-lang/expr/ast"
)

// eitherValue lets ||, && and ! take any value, as Python, JavaScript and
// Jinja do: get('lang') || 'en' is the language, or 'en' when it is not there.
// expr-lang takes only true and false, so each expression that this changes
// was an error before.
type eitherValue struct {
	names int
}

func (v *eitherValue) Visit(node *ast.Node) {
	switch n := (*node).(type) {
	case *ast.UnaryNode:
		if (n.Operator == "!" || n.Operator == "not") && !isTrueOrFalse(n.Node) {
			truthOf(&n.Node)
		}
	case *ast.BinaryNode:
		isOr := n.Operator == "||" || n.Operator == "or"
		if !isOr && n.Operator != "&&" && n.Operator != "and" {
			return
		}
		left, right := isTrueOrFalse(n.Left), isTrueOrFalse(n.Right)
		switch {
		case left && right:
		case left || right:
			// amount > 1000 || get('isNew') asks a question: true or false.
			truthOf(&n.Left)
			truthOf(&n.Right)
		default:
			v.pick(node, n, isOr)
		}
	}
}

// pick makes n the value of one of its sides. The left side runs one time, and
// the right side only when it is the result.
func (v *eitherValue) pick(node *ast.Node, n *ast.BinaryNode, isOr bool) {
	v.names++
	name := "__side" + strconv.Itoa(v.names)
	side := func() ast.Node { return &ast.IdentifierNode{Value: name} }
	choice := &ast.ConditionalNode{Cond: side(), Exp1: side(), Exp2: n.Right}
	if !isOr {
		choice.Exp1, choice.Exp2 = n.Right, side()
	}
	truthOf(&choice.Cond)
	let := &ast.VariableDeclaratorNode{Name: name, Value: n.Left, Expr: choice}
	let.SetLocation(n.Location())
	*node = let
}

// isTrueOrFalse reports whether node can only be true or false.
func isTrueOrFalse(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.BoolNode:
		return true
	case *ast.UnaryNode:
		return n.Operator == "!" || n.Operator == "not"
	case *ast.BinaryNode:
		return slices.Contains([]string{
			"==", "!=", "<", "<=", ">", ">=", "in", "contains", "startsWith", "endsWith", "matches",
			// Visited before: what is left of these has true or false on both sides.
			"||", "&&", "or", "and",
		}, n.Operator)
	case *ast.CallNode:
		if id, ok := n.Callee.(*ast.IdentifierNode); ok && id.Value == truthFunc {
			return true
		}
	}
	t := node.Type()
	return t != nil && t.Kind() == reflect.Bool
}
