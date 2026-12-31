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
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/datatext"
)

// addDataTextHelpers registers the functions that read and write the text of a
// data file: XML, YAML, TOML and JSON lines.
func addDataTextHelpers(evalEnv map[string]interface{}) {
	evalEnv["json"] = toJSONText
	evalEnv["toJSON"] = toJSONText
	evalEnv["safe"] = safeAt
	evalEnv["fromXML"] = fromXML
	evalEnv["toXML"] = toXML
	evalEnv["fromYAML"] = func(value any) (any, error) { return readData("fromYAML", value, datatext.FromYAML) }
	evalEnv["toYAML"] = func(value any) (string, error) { return writeData("toYAML", value, datatext.ToYAML) }
	evalEnv["fromTOML"] = func(value any) (any, error) { return readData("fromTOML", value, datatext.FromTOML) }
	evalEnv["toTOML"] = func(value any) (string, error) { return writeData("toTOML", value, datatext.ToTOML) }
	evalEnv["fromJSONL"] = func(value any) (any, error) {
		return readData("fromJSONL", value, func(text string) (any, error) { return datatext.FromJSONL(text) })
	}
	evalEnv["toJSONL"] = func(rows any) (string, error) {
		list, isList := stripFuncs(rows).([]any)
		if !isList {
			return "", fmt.Errorf("invalid argument for toJSONL: it needs a list, not %s", typeName(rows))
		}
		return writeData("toJSONL", list, func(any) (string, error) { return datatext.ToJSONL(list) })
	}
}

// maxJSONIndent is the most spaces that json(value, indent) writes for a level.
const maxJSONIndent = 16

// toJSONText is json(value) and json(value, 2): the value as JSON text, on one
// line or with indent spaces for each level.
func toJSONText(data any, indent ...any) (string, error) {
	cleaned := stripFuncs(data)
	if len(indent) == 0 {
		if out, err := withTextKeys(cleaned, json.Marshal); err == nil {
			return string(out), nil
		}
		// As before: a value that JSON cannot hold is written as text.
		return fmt.Sprintf("%v", data), nil
	}
	spaces, isNumber := wholeNumberOf(indent[0])
	if len(indent) > 1 || !isNumber || spaces < 0 || spaces > maxJSONIndent {
		return "", errors.New("invalid argument for json: write json(value) or json(value, 2)")
	}
	out, err := withTextKeys(cleaned, func(v any) ([]byte, error) {
		return json.MarshalIndent(v, "", strings.Repeat(" ", spaces))
	})
	if err != nil {
		return "", fmt.Errorf("json: %w", err)
	}
	return string(out), nil
}

// withTextKeys writes data with marshal. An object with other keys than texts,
// such as groupBy(orders, 'year'), gets them as texts: JSON has no others.
func withTextKeys(data any, marshal func(any) ([]byte, error)) ([]byte, error) {
	out, err := marshal(data)
	if err != nil {
		return marshal(placeValues(data))
	}
	return out, nil
}

func wholeNumberOf(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), n == float64(int(n))
	default:
		return 0, false
	}
}

// safeAt is safe(value, 'orders[0].customer.name'): the value at a path, or
// nothing when a part of the path is not there.
func safeAt(obj any, path string) any {
	if obj == nil || path == "" {
		return nil
	}
	value, _ := datatext.At(obj, path)
	return value
}

// readData runs a reader on a text. An object or a list is already read and
// stays as it is, as with fromJSON.
func readData(name string, value any, read func(string) (any, error)) (any, error) {
	switch v := value.(type) {
	case map[string]any, []any:
		return v, nil
	case string:
		out, err := read(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("invalid argument for %s: it needs a text, not %s", name, typeName(value))
	}
}

func writeData(name string, value any, write func(any) (string, error)) (string, error) {
	out, err := write(stripFuncs(value))
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return out, nil
}

// fromXML is fromXML(text, {lists: ['InvoiceLine'], attributes: false}): see
// datatext.FromXML.
func fromXML(value any, options ...map[string]any) (any, error) {
	const usage = "invalid argument for fromXML: write fromXML(text, {lists: ['Line', 'Item'], attributes: false})"
	var lists []string
	attributes := true
	for _, option := range options {
		for key, v := range option {
			names, isList := textList(v)
			choice, isBool := v.(bool)
			switch {
			case key == "lists" && isList:
				lists = names
			case key == "attributes" && isBool:
				attributes = choice
			default:
				return nil, errors.New(usage)
			}
		}
	}
	return readData("fromXML", value, func(text string) (any, error) {
		return datatext.FromXML(text, lists, attributes)
	})
}

// toXML is toXML(value, {root: 'Invoice', indent: 2, declaration: true,
// order: ['ID', 'IssueDate']}): see datatext.ToXML.
func toXML(value any, options ...map[string]any) (string, error) {
	const usage = "invalid argument for toXML: write toXML(value, " +
		"{root: 'Invoice', indent: 2, declaration: true, order: ['ID', 'IssueDate']})"
	opts := datatext.XMLOptions{Indent: defaultXMLIndent}
	for _, option := range options {
		for key, v := range option {
			text, isText := v.(string)
			choice, isBool := v.(bool)
			number, isNumber := wholeNumberOf(v)
			names, isList := textList(v)
			switch {
			case key == "root" && isText:
				opts.Root = text
			case key == "indent" && isNumber && number >= 0 && number <= maxJSONIndent:
				opts.Indent = number
			case key == "declaration" && isBool:
				opts.Declaration = choice
			case key == "order" && isList:
				opts.Order = names
			default:
				return "", errors.New(usage)
			}
		}
	}
	return writeData("toXML", value, func(v any) (string, error) { return datatext.ToXML(v, opts) })
}

const defaultXMLIndent = 2

// textList returns a list of texts, or a text alone as a list of one.
func textList(v any) ([]string, bool) {
	switch value := v.(type) {
	case string:
		return []string{value}, true
	case []string:
		return value, true
	case []any:
		out := make([]string, 0, len(value))
		for _, item := range value {
			text, isText := item.(string)
			if !isText {
				return nil, false
			}
			out = append(out, text)
		}
		return out, true
	default:
		return nil, false
	}
}
