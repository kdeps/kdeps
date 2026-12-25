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

package loader

import (
	"encoding/csv"
	"slices"
	"strconv"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/valuetext"
)

// csvDocuments makes one document of each row of a CSV text: a line for each
// column, "name: value". columns, when there are any, chooses the columns.
func csvDocuments(text string, columns []string) ([]Document, error) {
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma, reader.FieldsPerRecord, reader.LazyQuotes = valuetext.CSVDelimiter(text), -1, true
	records, err := reader.ReadAll()
	if err != nil || len(records) == 0 {
		return nil, err
	}
	names := records[0]
	docs := make([]Document, 0, len(records)-1)
	for i, record := range records[1:] {
		var lines []string
		for column, value := range record {
			name := "column" + strconv.Itoa(column+1)
			if column < len(names) && strings.TrimSpace(names[column]) != "" {
				name = names[column]
			}
			if len(columns) == 0 || slices.Contains(columns, name) {
				lines = append(lines, name+": "+value)
			}
		}
		docs = append(docs, Document{
			Content: strings.Join(lines, "\n"), Metadata: map[string]interface{}{"row": i + 1},
		})
	}
	return docs, nil
}
