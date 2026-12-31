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
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"html"
	"io"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/expr-lang/expr"

	"github.com/kdeps/kdeps/v3/pkg/valuetext"
)

// byteOrderMark at the start of a file tells Excel that the text is UTF-8.
const byteOrderMark = "\ufeff"

// fromCSV is fromCSV(text, {delimiter: ';', numbers: false}): a list with an
// object for each row, whose keys are the names in the first row. A column
// becomes numbers when all of its cells are plain numbers.
func fromCSV(value any, options ...map[string]any) ([]any, error) {
	text, isText := value.(string)
	if !isText {
		return nil, fmt.Errorf("invalid argument for fromCSV: it needs a text, not %s", typeName(value))
	}
	text = strings.TrimPrefix(text, byteOrderMark)
	delimiter, numbers := valuetext.CSVDelimiter(text), true
	for _, option := range options {
		for key, v := range option {
			choice, isBool := v.(bool)
			char, isChar := v.(string)
			switch {
			case key == "numbers" && isBool:
				numbers = choice
			case key == "delimiter" && isChar && len([]rune(char)) == 1:
				delimiter = []rune(char)[0]
			default:
				return nil, errors.New(
					"invalid argument for fromCSV: write fromCSV(text, {delimiter: ';', numbers: false})")
			}
		}
	}
	_, rows, err := csvTable(text, delimiter, numbers)
	if err != nil {
		return nil, fmt.Errorf("fromCSV: %w", err)
	}
	return rows, nil
}

// CSVTable reads a CSV text as fromCSV does: the names of the columns, and an
// object for each row.
func CSVTable(text string) ([]string, []any, error) {
	text = strings.TrimPrefix(text, byteOrderMark)
	return csvTable(text, valuetext.CSVDelimiter(text), true)
}

func csvTable(text string, delimiter rune, numbers bool) ([]string, []any, error) {
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma, reader.FieldsPerRecord, reader.LazyQuotes = delimiter, -1, true
	names, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return []string{}, []any{}, nil
	}
	if err != nil {
		return nil, nil, err
	}
	for i, name := range names {
		if names[i] = strings.TrimSpace(name); names[i] == "" {
			names[i] = "column" + strconv.Itoa(i+1)
		}
	}
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	rows := make([]any, len(records))
	for i := range records {
		rows[i] = make(map[string]any, len(names))
	}
	for column, name := range names {
		asNumbers := numbers && numberColumn(records, column)
		for i, record := range records {
			row, _ := rows[i].(map[string]any)
			row[name] = csvCell(record, column, asNumbers)
		}
	}
	return names, rows, nil
}

// numberColumn reports whether each cell of a column that is not empty is a
// number, and one that text would not lose: 007 and +31 are not numbers here.
func numberColumn(records [][]string, column int) bool {
	found := false
	for _, record := range records {
		if column >= len(record) || strings.TrimSpace(record[column]) == "" {
			continue
		}
		if !plainNumber(strings.TrimSpace(record[column])) {
			return false
		}
		found = true
	}
	return found
}

func plainNumber(cell string) bool {
	digits := strings.TrimPrefix(cell, "-")
	whole, _, _ := strings.Cut(digits, ".")
	if whole == "" || len(digits) > maxDigits || (len(whole) > 1 && whole[0] == '0') ||
		strings.Trim(digits, ".0123456789") != "" {
		return false
	}
	_, err := strconv.ParseFloat(cell, 64)
	return err == nil
}

// csvCell is one cell. An empty cell of a column with numbers has no value.
func csvCell(record []string, column int, number bool) any {
	cell := ""
	if column < len(record) {
		cell = record[column]
	}
	if !number {
		return cell
	}
	if cell = strings.TrimSpace(cell); cell == "" {
		return nil
	}
	return numberOfText(cell)
}

// toCSV is toCSV(rows, columns, {bom: true, delimiter: ';'}): a text with the
// names of the columns first. Excel needs the byte order mark (bom) to read é.
func toCSV(rows any, options ...any) (string, error) {
	var choices map[string]any
	if len(options) > 0 {
		if last, isObject := options[len(options)-1].(map[string]any); isObject {
			choices, options = last, options[:len(options)-1]
		}
	}
	bom, delimiter, err := csvChoices(choices)
	if err != nil {
		return "", err
	}
	names, cells, err := tableCells("toCSV", rows, options)
	if err != nil {
		return "", err
	}
	if len(names) > 0 {
		cells = append([][]string{names}, cells...)
	}
	var b strings.Builder
	if bom {
		b.WriteString(byteOrderMark)
	}
	w := csv.NewWriter(&b)
	w.Comma = delimiter
	if err = w.WriteAll(cells); err != nil {
		return "", err
	}
	return b.String(), nil
}

func csvChoices(choices map[string]any) (bool, rune, error) {
	bom, delimiter := false, ','
	for key, value := range choices {
		on, isBool := value.(bool)
		char, isText := value.(string)
		switch {
		case key == "bom" && isBool:
			bom = on
		case key == "delimiter" && isText && len([]rune(char)) == 1:
			delimiter = []rune(char)[0]
		default:
			return false, 0, errors.New(
				"invalid argument for toCSV: write toCSV(rows, ['name', 'total'], {bom: true, delimiter: ';'})")
		}
	}
	return bom, delimiter, nil
}

// toTable is toTable(rows, columns, 'html'): a table in Markdown, or in HTML
// for an email or a web page.
func toTable(rows any, options ...any) (string, error) {
	var columns []any
	asHTML := false
	for i, option := range options {
		switch {
		case i == 0 && option != "html":
			columns = []any{option}
		case i <= 1 && option == "html":
			asHTML = true
		default:
			return "", errors.New("invalid argument for toTable: write toTable(rows, ['name', 'total'], 'html')")
		}
	}
	names, cells, err := tableCells("toTable", rows, columns)
	if err != nil {
		return "", err
	}
	if len(names) == 0 && len(cells) > 0 { // rows that are lists: the first has the names
		names, cells = cells[0], cells[1:]
	}
	if len(names) == 0 {
		return "", nil
	}
	if asHTML {
		return htmlTable(names, cells), nil
	}
	return markdownTable(names, cells), nil
}

func markdownTable(names []string, cells [][]string) string {
	escape := strings.NewReplacer("|", `\|`, "\r\n", "<br>", "\n", "<br>")
	var b strings.Builder
	line := func(row []string) {
		for _, cell := range row {
			b.WriteString("| " + escape.Replace(cell) + " ")
		}
		b.WriteString("|\n")
	}
	line(names)
	b.WriteString(strings.Repeat("|---", len(names)) + "|\n")
	for _, row := range cells {
		line(row)
	}
	return b.String()
}

func htmlTable(names []string, cells [][]string) string {
	var b strings.Builder
	line := func(tag string, row []string) {
		b.WriteString("<tr>")
		for _, cell := range row {
			text := strings.ReplaceAll(html.EscapeString(cell), "\n", "<br>")
			b.WriteString("<" + tag + ">" + text + "</" + tag + ">")
		}
		b.WriteString("</tr>\n")
	}
	b.WriteString("<table>\n")
	line("th", names)
	for _, row := range cells {
		line("td", row)
	}
	b.WriteString("</table>\n")
	return b.String()
}

// tableCells returns the names of the columns and the cells of rows as text.
// The rows are objects, or lists (without names then).
func tableCells(function string, rows any, columns []any) ([]string, [][]string, error) {
	list, ok := listItems(rows)
	if !ok {
		return nil, nil, fmt.Errorf(
			"invalid argument for %s: it needs a list of rows, not %s", function, typeName(rows))
	}
	var names []string
	if len(columns) > 0 {
		wanted, isList := listItems(columns[0])
		if !isList || len(columns) > 1 {
			return nil, nil, fmt.Errorf(
				"invalid argument for %s: write %s(rows, ['name', 'total'])", function, function)
		}
		for _, name := range wanted {
			names = append(names, valuetext.Of(name))
		}
	} else {
		names = columnNames(list)
	}
	cells := make([][]string, len(list))
	for i, row := range list {
		fields, isObject := row.(map[string]any)
		values, isList := listItems(row)
		switch {
		case isObject:
			for _, name := range names {
				cells[i] = append(cells[i], cellText(fields[name]))
			}
		case isList:
			for _, value := range values {
				cells[i] = append(cells[i], cellText(value))
			}
		default:
			return nil, nil, fmt.Errorf(
				"invalid argument for %s: a row is an object or a list, not %s", function, typeName(row))
		}
	}
	return names, cells, nil
}

// columnNames returns each key of the rows, in alphabetical order: an object
// does not keep the order in which it was written.
func columnNames(rows []any) []string {
	names := map[string]bool{}
	for _, row := range rows {
		if fields, ok := row.(map[string]any); ok {
			for name := range fields {
				names[name] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(names))
}

func cellText(value any) string {
	if value == nil {
		return ""
	}
	return textOf(value)
}

// listItems returns the items of any kind of list.
func listItems(value any) ([]any, bool) {
	if items, ok := value.([]any); ok {
		return items, true
	}
	list := reflect.ValueOf(value)
	if !list.IsValid() || (list.Kind() != reflect.Slice && list.Kind() != reflect.Array) {
		return nil, false
	}
	items := make([]any, list.Len())
	for i := range items {
		items[i] = list.Index(i).Interface()
	}
	return items, true
}

// sortedMapOptions makes keys, values and toPairs go through an object in the
// order of its keys. expr-lang gives another order on each run.
func sortedMapOptions() []expr.Option {
	option := func(name string, pick func(key, value reflect.Value) any) expr.Option {
		return expr.Function(name, func(args ...any) (any, error) {
			object := reflect.ValueOf(args[0])
			if object.Kind() != reflect.Map {
				return nil, fmt.Errorf("invalid argument for %s: it needs an object, not %s", name, typeName(args[0]))
			}
			keys := object.MapKeys()
			slices.SortFunc(keys, compareKeys)
			out := make([]any, len(keys))
			for i, key := range keys {
				out[i] = pick(key, object.MapIndex(key))
			}
			return out, nil
		}, new(func(any) []any))
	}
	return []expr.Option{
		option("keys", func(key, _ reflect.Value) any { return key.Interface() }),
		option("values", func(_, value reflect.Value) any { return value.Interface() }),
		option("toPairs", func(key, value reflect.Value) any { return []any{key.Interface(), value.Interface()} }),
	}
}

// compareKeys puts numbers first, in the order of their size, and then the
// other keys in alphabetical order.
func compareKeys(a, b reflect.Value) int {
	x, xIsNumber := keyNumber(a)
	y, yIsNumber := keyNumber(b)
	switch {
	case xIsNumber && yIsNumber && x != y:
		return cmp.Compare(x, y)
	case xIsNumber != yIsNumber && xIsNumber:
		return -1
	case xIsNumber != yIsNumber:
		return 1
	}
	return strings.Compare(valuetext.Of(a.Interface()), valuetext.Of(b.Interface()))
}

func keyNumber(key reflect.Value) (float64, bool) {
	number := numberOfText(key.Interface())
	if _, isText := number.(string); isText {
		return 0, false
	}
	return asFloat64(number)
}
