// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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

package compare

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/datatext"
)

// Data compares two lists or records, field by field. Two lists of records
// that have the field of opts.Key are compared row by row, whatever the order
// of the rows. Other lists are compared item by item, in order.
func Data(before, after any, opts *Options) (*Result, error) {
	if opts == nil {
		opts = &Options{}
	}
	walk := &dataWalk{opts: opts, out: &Result{Kind: kindData}}
	if err := walk.value("", datatext.Plain(before), datatext.Plain(after), nil); err != nil {
		return nil, err
	}
	walk.out.cut(opts.Limit)
	return walk.out, nil
}

// Lines prints the changes of data, one on a line: "~ path: was old, now new" for a
// change, "+ path: value" for a new field or item and "- path: value" for one
// that is gone.
func (r *Result) Lines() string {
	lines := make([]string, 0, len(r.Changes))
	for _, change := range r.Changes {
		switch change.Kind {
		case Added:
			lines = append(lines, fmt.Sprintf("+ %s: %s", change.Path, compact(change.New)))
		case Removed:
			lines = append(lines, fmt.Sprintf("- %s: %s", change.Path, compact(change.Old)))
		default:
			lines = append(
				lines,
				fmt.Sprintf("~ %s: was %s, now %s", change.Path, compact(change.Old), compact(change.New)),
			)
		}
	}
	return strings.Join(lines, "\n")
}

func compact(value any) string {
	var out strings.Builder
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return fmt.Sprint(value)
	}
	return strings.TrimSuffix(out.String(), "\n")
}

// row is the row of a list with a key that a change is in.
type row struct {
	key  any
	path string
}

type dataWalk struct {
	opts *Options
	out  *Result
}

func (w *dataWalk) add(kind, path string, before, after any, in *row) {
	change := Change{Kind: kind, Path: path, Old: before, New: after}
	if path == "" {
		change.Path = "."
	}
	if in != nil {
		change.Key = in.key
		change.Field = strings.TrimPrefix(strings.TrimPrefix(path, in.path), ".")
	}
	switch kind {
	case Added:
		w.out.Added++
	case Removed:
		w.out.Removed++
	default:
		w.out.Changed++
	}
	w.out.Changes = append(w.out.Changes, change)
}

func (w *dataWalk) value(path string, before, after any, in *row) error {
	oldFields, oldIsRecord := before.(map[string]any)
	newFields, newIsRecord := after.(map[string]any)
	if oldIsRecord && newIsRecord {
		return w.fields(path, oldFields, newFields, in)
	}
	oldList, oldIsList := before.([]any)
	newList, newIsList := after.([]any)
	if oldIsList && newIsList {
		return w.list(path, oldList, newList, in)
	}
	if w.form(before) != w.form(after) {
		w.add(Changed, path, before, after, in)
	}
	return nil
}

func (w *dataWalk) fields(path string, before, after map[string]any, in *row) error {
	all := make([]string, 0, len(before)+len(after))
	for name := range before {
		all = append(all, name)
	}
	for name := range after {
		if _, both := before[name]; !both {
			all = append(all, name)
		}
	}
	slices.Sort(all)
	for _, name := range all {
		at := fieldPath(path, name)
		if w.ignored(name, at) {
			continue
		}
		oldValue, wasThere := before[name]
		newValue, isThere := after[name]
		switch {
		case !wasThere:
			w.add(Added, at, nil, newValue, in)
		case !isThere:
			w.add(Removed, at, oldValue, nil, in)
		default:
			if err := w.value(at, oldValue, newValue, in); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *dataWalk) ignored(name, path string) bool {
	return slices.Contains(w.opts.Ignore, name) || slices.Contains(w.opts.Ignore, path)
}

// fieldPath adds a name to a path in the form that safe() and data_read take.
func fieldPath(path, name string) string {
	if name == "" || strings.ContainsAny(name, ".[] \"'") {
		return path + "[" + strconv.Quote(name) + "]"
	}
	if path == "" {
		return name
	}
	return path + "." + name
}

func (w *dataWalk) list(path string, before, after []any, in *row) error {
	if w.opts.Key != "" && w.hasKey(before, after) {
		return w.rows(path, before, after)
	}
	a, b := version{same: w.forms(before)}, version{same: w.forms(after)}
	atOld, atNew := 0, 0
	for _, run := range runs(steps(a, b)) {
		// The first removed items and the first added items of a run are the
		// same items with a change inside, when they are alike.
		both := 0
		for both < min(run.removed, run.added) && w.alike(before[atOld+both], after[atNew+both]) {
			if err := w.value(itemPath(path, atNew+both), before[atOld+both], after[atNew+both], in); err != nil {
				return err
			}
			both++
		}
		for i := both; i < run.removed; i++ {
			w.add(Removed, itemPath(path, atOld+i), before[atOld+i], nil, in)
		}
		for i := both; i < run.added; i++ {
			w.add(Added, itemPath(path, atNew+i), nil, after[atNew+i], in)
		}
		atOld, atNew = atOld+run.same+run.removed, atNew+run.same+run.added
	}
	return nil
}

// run counts the steps of a part of a script: only kept items, or only
// removed and added ones.
type run struct {
	same, removed, added int
}

// runs cuts a script where kept items and changed items meet.
func runs(script []byte) []run {
	var out []run
	for start := 0; start < len(script); {
		var next run
		end := start
		for ; end < len(script) && (script[end] == stepSame) == (script[start] == stepSame); end++ {
			switch script[end] {
			case stepRemove:
				next.removed++
			case stepAdd:
				next.added++
			default:
				next.same++
			}
		}
		out = append(out, next)
		start = end
	}
	return out
}

// alike reports whether an item before and an item after at the same place
// are one item that changed: two records are when half of their fields or
// more are equal, and a record is never a changed text or number.
func (w *dataWalk) alike(before, after any) bool {
	oldFields, oldIsRecord := before.(map[string]any)
	newFields, newIsRecord := after.(map[string]any)
	if !oldIsRecord || !newIsRecord {
		return oldIsRecord == newIsRecord
	}
	equal := 0
	for name, value := range oldFields {
		if other, both := newFields[name]; both && w.form(value) == w.form(other) {
			equal++
		}
	}
	return equal+equal >= max(len(oldFields), len(newFields))
}

func itemPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}

// hasKey reports whether the items of both lists are records and one of them
// has the key field.
func (w *dataWalk) hasKey(lists ...[]any) bool {
	found := false
	for _, list := range lists {
		for _, item := range list {
			fields, isRecord := item.(map[string]any)
			if !isRecord {
				return false
			}
			if _, has := fields[w.opts.Key]; has {
				found = true
			}
		}
	}
	return found
}

// rows compares two lists of records by the key field of each record.
func (w *dataWalk) rows(path string, before, after []any) error {
	oldRows, _, err := w.byKey(before, "first")
	if err != nil {
		return err
	}
	_, newKeys, err := w.byKey(after, "second")
	if err != nil {
		return err
	}
	count := &RowCount{}
	for i, item := range after {
		fields, _ := item.(map[string]any)
		in := &row{key: fields[w.opts.Key], path: fmt.Sprintf("%s[%s=%s]", path, w.opts.Key, newKeys[i])}
		was, known := oldRows[newKeys[i]]
		if !known {
			w.add(Added, in.path, nil, item, &row{key: in.key, path: in.path})
			count.Added++
			continue
		}
		delete(oldRows, newKeys[i])
		changes := len(w.out.Changes)
		if err = w.fields(in.path, was, fields, in); err != nil {
			return err
		}
		if len(w.out.Changes) > changes {
			count.Changed++
		} else {
			count.Same++
		}
	}
	for _, item := range before {
		fields, _ := item.(map[string]any)
		key := keyText(fields[w.opts.Key])
		if _, gone := oldRows[key]; gone {
			at := fmt.Sprintf("%s[%s=%s]", path, w.opts.Key, key)
			w.add(Removed, at, item, nil, &row{key: fields[w.opts.Key], path: at})
			count.Removed++
		}
	}
	if path == "" {
		w.out.Rows = count
	}
	return nil
}

// byKey returns the rows of a list by the text of their key, and the key
// texts in the order of the list.
func (w *dataWalk) byKey(list []any, which string) (map[string]map[string]any, []string, error) {
	rows := make(map[string]map[string]any, len(list))
	keys := make([]string, len(list))
	for i, item := range list {
		fields, _ := item.(map[string]any)
		value, has := fields[w.opts.Key]
		if !has || value == nil || value == "" {
			return nil, nil, fmt.Errorf("row %d of the %s list has no %q, so the rows cannot be compared by it. "+
				"The fields of that row are: %s", i+1, which, w.opts.Key, strings.Join(fieldNames(fields), ", "))
		}
		keys[i] = keyText(value)
		if _, twice := rows[keys[i]]; twice {
			return nil, nil, fmt.Errorf(
				"two rows of the %s list have the %s %s, so the rows cannot be compared by it. "+
					"Name a field that is different in every row",
				which,
				w.opts.Key,
				keys[i],
			)
		}
		rows[keys[i]] = fields
	}
	return rows, keys, nil
}

func fieldNames(fields map[string]any) []string {
	out := make([]string, 0, len(fields))
	for name := range fields {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// keyText writes the key of a row: 17 for the number 17.0 and the text "17".
func keyText(value any) string {
	if text, isText := value.(string); isText {
		return strings.TrimSpace(text)
	}
	return compact(value)
}

// forms returns the form of each item of a list that is equal for equal items.
func (w *dataWalk) forms(list []any) []string {
	out := make([]string, len(list))
	for i, item := range list {
		out[i] = w.form(item)
	}
	return out
}

// form writes a value so that two values that count as equal give the same text.
func (w *dataWalk) form(value any) string {
	return compact(w.bare(value))
}

// bare returns a value without the ignored fields, and with its texts in the
// form that IgnoreCase and IgnoreSpace compare.
func (w *dataWalk) bare(value any) any {
	switch typed := value.(type) {
	case string:
		if w.opts.IgnoreSpace {
			typed = strings.Join(strings.Fields(typed), " ")
		}
		if w.opts.IgnoreCase {
			typed = strings.ToLower(typed)
		}
		return typed
	case map[string]any:
		out := make(map[string]any, len(typed))
		for name, item := range typed {
			if !slices.Contains(w.opts.Ignore, name) {
				out[name] = w.bare(item)
			}
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = w.bare(item)
		}
		return out
	default:
		return value
	}
}
