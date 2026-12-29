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

// Package datatext reads and writes the text of data files: XML, YAML, TOML
// and JSON lines. Every reader gives the plain values of a workflow: an
// object, a list, a text, a number, true or false, or nothing.
package datatext

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	toml "github.com/pelletier/go-toml/v2"
	"gopkg.in/yaml.v3"
)

// maxExact is the largest whole number up to which a float holds each one.
const maxExact = 1 << 53

// byteOrderMark starts the files of some Windows programs.
const byteOrderMark = "\ufeff"

// FromJSON reads one JSON value. A number is a float, as in every expression,
// or a whole number where the float would be another number.
func FromJSON(text string) (any, error) {
	values, err := jsonValues(text, 1)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, errors.New("the text is empty")
	}
	return values[0], nil
}

// FromJSONL reads JSON lines (.jsonl, .ndjson): a JSON value on each line.
// Empty lines are left out, and a value may cover more than one line.
func FromJSONL(text string) ([]any, error) {
	return jsonValues(text, -1)
}

// jsonValues reads the JSON values of text one after the other, at most limit
// of them when limit is positive: text after them is an error then.
func jsonValues(text string, limit int) ([]any, error) {
	text = strings.TrimPrefix(text, byteOrderMark)
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	out := []any{}
	for {
		start := int(dec.InputOffset())
		var value any
		err := dec.Decode(&value)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("line %d is not JSON: %w", lineAt(text, start), err)
		}
		if limit > 0 && len(out) == limit {
			return nil, fmt.Errorf("line %d: there is text after the JSON value", lineAt(text, start))
		}
		out = append(out, Plain(value))
	}
}

// lineAt returns the line of the first character of the value that starts at
// or after start.
func lineAt(text string, start int) int {
	at := min(start, len(text))
	for at < len(text) && strings.ContainsRune(" \t\r\n", rune(text[at])) {
		at++
	}
	return 1 + strings.Count(text[:at], "\n")
}

// ToJSONL writes each row as JSON on a line of its own.
func ToJSONL(rows []any) (string, error) {
	var b strings.Builder
	for _, row := range rows {
		line, err := marshalJSON(row)
		if err != nil {
			return "", err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// marshalJSON is json.Marshal that keeps <, > and & as they are.
func marshalJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// FromYAML reads YAML. A file with more than one document, with --- between
// them, gives a list of them.
func FromYAML(text string) (any, error) {
	dec := yaml.NewDecoder(strings.NewReader(strings.TrimPrefix(text, byteOrderMark)))
	var docs []any
	for {
		var doc any
		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errors.New(strings.TrimPrefix(err.Error(), "yaml: "))
		}
		docs = append(docs, Plain(doc))
	}
	// An empty file has no value, and that is not an error.
	var value any
	switch len(docs) {
	case 0:
	case 1:
		value = docs[0]
	default:
		value = docs
	}
	return value, nil
}

// ToYAML writes v as YAML with two spaces for each level.
func ToYAML(v any) (string, error) {
	var b strings.Builder
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(yamlIndent)
	if err := enc.Encode(whole(Plain(v), false)); err != nil {
		return "", err
	}
	return b.String(), enc.Close()
}

const yamlIndent = 2

// FromTOML reads TOML. A date or a time is a text, as it is written.
func FromTOML(text string) (any, error) {
	var out map[string]any
	if err := toml.Unmarshal([]byte(strings.TrimPrefix(text, byteOrderMark)), &out); err != nil {
		var decodeErr *toml.DecodeError
		if errors.As(err, &decodeErr) {
			line, _ := decodeErr.Position()
			return nil, fmt.Errorf("line %d: %s", line, strings.TrimPrefix(decodeErr.Error(), "toml: "))
		}
		return nil, errors.New(strings.TrimPrefix(err.Error(), "toml: "))
	}
	if out == nil {
		out = map[string]any{}
	}
	return Plain(out), nil
}

// ToTOML writes an object as TOML. TOML has no value for nothing, so a field
// without a value is left out.
func ToTOML(v any) (string, error) {
	table, isTable := whole(Plain(v), true).(map[string]any)
	if !isTable {
		return "", errors.New("TOML needs an object with names at the top, such as {server: {port: 8080}}")
	}
	out, err := toml.Marshal(table)
	if err != nil {
		return "", errors.New(strings.TrimPrefix(err.Error(), "toml: "))
	}
	return string(out), nil
}

// Plain returns v with only the values of a workflow in it: map[string]any,
// []any, string, float64 (int64 beyond what a float holds), bool and nil.
func Plain(v any) any {
	switch value := v.(type) {
	case nil, string, bool, float64:
		return value
	case json.Number:
		if n, err := strconv.ParseInt(value.String(), 10, 64); err == nil && (n > maxExact || n < -maxExact) {
			return n
		}
		f, err := value.Float64()
		if err != nil {
			return value.String()
		}
		return f
	case map[string]any:
		out := make(map[string]any, len(value))
		for key, item := range value {
			out[key] = Plain(item)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(value))
		for key, item := range value {
			out[fmt.Sprint(key)] = Plain(item)
		}
		return out
	case []any:
		out := make([]any, len(value))
		for i, item := range value {
			out[i] = Plain(item)
		}
		return out
	case []map[string]any:
		out := make([]any, len(value))
		for i, item := range value {
			out[i] = Plain(item)
		}
		return out
	case time.Time:
		return timeText(value)
	case fmt.Stringer:
		return value.String()
	default:
		return plainNumber(value)
	}
}

// timeText writes a day without a time as YAML and TOML write it.
func timeText(t time.Time) string {
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 && t.Nanosecond() == 0 && t.Location() == time.UTC {
		return t.Format(time.DateOnly)
	}
	return t.Format(time.RFC3339Nano)
}

func plainNumber(v any) any {
	switch n := v.(type) {
	case int:
		return wholeNumber(int64(n))
	case int64:
		return wholeNumber(n)
	case int32:
		return float64(n)
	case uint64:
		if n > maxExact {
			return strconv.FormatUint(n, 10)
		}
		return float64(n)
	case float32:
		return float64(n)
	default:
		data, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		out, err := FromJSON(string(data))
		if err != nil {
			return fmt.Sprint(v)
		}
		return out
	}
}

func wholeNumber(n int64) any {
	if n > maxExact || n < -maxExact {
		return n
	}
	return float64(n)
}

// whole returns a plain value with each float that is a whole number as an
// int64, so that a writer gives 8080 and not 8080.0. With dropNil, a field of
// an object that has no value is left out.
func whole(v any, dropNil bool) any {
	switch value := v.(type) {
	case float64:
		if value == math.Trunc(value) && math.Abs(value) <= maxExact {
			return int64(value)
		}
		return value
	case map[string]any:
		out := make(map[string]any, len(value))
		for key, item := range value {
			if item == nil && dropNil {
				continue
			}
			out[key] = whole(item, dropNil)
		}
		return out
	case []any:
		out := make([]any, 0, len(value))
		for _, item := range value {
			if item == nil && dropNil {
				continue
			}
			out = append(out, whole(item, dropNil))
		}
		return out
	default:
		return v
	}
}
