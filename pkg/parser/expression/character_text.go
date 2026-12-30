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
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/vm/runtime"
)

// sliceFunc is the function that text[from:to] becomes. Users don't call it.
const sliceFunc = "__slice"

// characterSlice makes text[0:10] count characters, as len() does. expr-lang
// counts bytes, and cuts é or 東 in the middle. A list stays as it was.
type characterSlice struct{}

func (characterSlice) Visit(node *ast.Node) {
	s, ok := (*node).(*ast.SliceNode)
	if !ok {
		return
	}
	bounds := []ast.Node{s.Node, &ast.NilNode{}, &ast.NilNode{}}
	if s.From != nil {
		bounds[1] = s.From
	}
	if s.To != nil {
		bounds[2] = s.To
	}
	call := &ast.CallNode{Callee: &ast.IdentifierNode{Value: sliceFunc}, Arguments: bounds}
	call.SetLocation(s.Location())
	*node = call
}

func slice(args ...any) (any, error) {
	value, from, to := args[0], args[1], args[2]
	if value == nil {
		return nil, errors.New("cannot slice <nil>")
	}
	text, isText := value.(string)
	if isText {
		value = []rune(text)
	}
	if from == nil {
		from = 0
	}
	if to == nil {
		to = runtime.Len(value)
	}
	part := runtime.Slice(value, from, to)
	if characters, ok := part.([]rune); ok && isText {
		return string(characters), nil
	}
	return part, nil
}

// characterOptions registers the text functions that count characters.
func characterOptions() []expr.Option {
	position := func(name string, last bool, find func(string, string) int) func(...any) (any, error) {
		return func(args ...any) (any, error) {
			if items, isList := listItems(args[0]); isList {
				return listPosition(items, args[1], last), nil
			}
			text, isText := args[0].(string)
			part, isPart := args[1].(string)
			if !isText || !isPart {
				return nil, fmt.Errorf(
					"invalid argument for %s: write %s(text, 'part') or %s(list, value), not %s(%s, %s)",
					name, name, name, name, typeName(args[0]), typeName(args[1]))
			}
			at := find(text, part)
			if at < 0 {
				return at, nil
			}
			return utf8.RuneCountInString(text[:at]), nil
		}
	}
	return []expr.Option{
		expr.Patch(characterSlice{}),
		expr.Function(sliceFunc, slice, new(func(any, any, any) any)),
		expr.Function("indexOf", position("indexOf", false, strings.Index), new(func(any, any) int)),
		expr.Function("lastIndexOf", position("lastIndexOf", true, strings.LastIndex), new(func(any, any) int)),
	}
}
