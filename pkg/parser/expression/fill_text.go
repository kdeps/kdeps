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
	"reflect"

	"github.com/kdeps/kdeps/v3/pkg/office"
)

// addFillHelpers registers fill, for letters and emails from a template.
func addFillHelpers(evalEnv map[string]interface{}) {
	evalEnv["fill"] = fill
}

// fill is fill(text, values): the text with the values of a record in its
// {{name}} places, as word_write does it in a Word file. A place without a
// value is an error, so no letter goes out with an empty name.
func fill(args ...any) (string, error) {
	const count = 2
	if len(args) != count {
		return "", errors.New("invalid arguments for fill: write fill('Dear {{Name}}', person)")
	}
	text, isText := args[0].(string)
	if !isText {
		return "", fmt.Errorf("fill: the first value is the text with the places, not %s; "+
			"read it from a file with file('templates/letter.md')", typeName(args[0]))
	}
	values, isRecord := placeValues(args[1]).(map[string]any)
	if !isRecord {
		return "", fmt.Errorf("fill: the second value is a record such as {Name: 'Ann'}, not %s", typeName(args[1]))
	}
	out, err := office.FillText(text, values)
	if err != nil {
		return "", fmt.Errorf("fill: %w", err)
	}
	return out, nil
}

// placeValues gives value with each list as []any and each record as
// map[string]any, at every depth: a step can make lists of another type.
func placeValues(value any) any {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return nil
	}
	if kind := v.Kind(); kind == reflect.Slice || kind == reflect.Array {
		list, _ := listOf(value)
		out := make([]any, len(list))
		for i, item := range list {
			out[i] = placeValues(item)
		}
		return out
	}
	if v.Kind() == reflect.Map {
		out := make(map[string]any, v.Len())
		for _, key := range v.MapKeys() {
			out[fmt.Sprint(key.Interface())] = placeValues(v.MapIndex(key).Interface())
		}
		return out
	}
	return value
}

// IsWhole reports whether text is one expression from start to end. A text
// with an expression in {{ }} is not.
func IsWhole(text string) bool {
	_, err := parse(text)
	return err == nil
}
