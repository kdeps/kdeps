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
	"fmt"
	"reflect"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/vm/runtime"
)

// containsFunc is the function that a contains b becomes. Users don't call it.
const containsFunc = "__contains"

// listContains lets contains look for an item in a list, as it looks for text
// in a text: get('tags') contains 'news'.
type listContains struct{}

func (listContains) Visit(node *ast.Node) {
	b, ok := (*node).(*ast.BinaryNode)
	if !ok || b.Operator != "contains" {
		return
	}
	call := &ast.CallNode{
		Callee:    &ast.IdentifierNode{Value: containsFunc},
		Arguments: []ast.Node{b.Left, b.Right},
	}
	call.SetLocation(b.Location())
	*node = call
}

func contains(args ...any) (any, error) {
	if text, isText := args[0].(string); isText {
		if part, partIsText := args[1].(string); partIsText {
			return strings.Contains(text, part), nil
		}
	}
	list := reflect.ValueOf(args[0])
	if list.IsValid() && (list.Kind() == reflect.Slice || list.Kind() == reflect.Array) {
		for i := range list.Len() {
			if runtime.Equal(list.Index(i).Interface(), args[1]) {
				return true, nil
			}
		}
		return false, nil
	}
	return nil, fmt.Errorf(
		"invalid operation: %T contains %T: the left side must be a text or a list", args[0], args[1])
}

// nullName makes null another name for nil, as in YAML and JSON.
type nullName struct{}

func (nullName) Visit(node *ast.Node) {
	if id, ok := (*node).(*ast.IdentifierNode); ok && id.Value == "null" {
		ast.Patch(node, &ast.NilNode{})
	}
}

// nameOptions registers null and the contains of lists.
func nameOptions() []expr.Option {
	return []expr.Option{
		expr.Patch(nullName{}),
		expr.Patch(listContains{}),
		expr.Function(containsFunc, contains),
	}
}
