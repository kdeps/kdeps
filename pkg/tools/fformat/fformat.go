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

// Package fformat provides built-in format validation, formatting, and conversion tools.
// Supported formats: json, yaml, csv, xml, toml, markdown, sql, html.
package fformat

import (
	"fmt"

	"github.com/kdeps/kdeps/v3/pkg/datatext"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// Format represents a supported data format.
type Format string

const (
	minCSVRows        = 2
	JSON       Format = "json"
	YAML       Format = "yaml"
	CSV        Format = "csv"
	XML        Format = "xml"
	TOML       Format = "toml"
	Markdown   Format = "markdown"
	SQL        Format = "sql"
	HTML       Format = "html"
)

// Result holds the output of a format operation.
type Result struct {
	Valid  bool   `json:"valid"`
	Output string `json:"output,omitempty"`
	Error  string `json:"error,omitempty"`
}

// ValidateString checks whether the input is valid for the given format.
func ValidateString(input string, format Format) Result {
	kdeps_debug.Log("enter: Validate")
	switch format {
	case JSON:
		return check(datatext.FromJSON(input))
	case YAML:
		return check(datatext.FromYAML(input))
	case CSV:
		return check(readCSV(input))
	case XML:
		return validateXML(input)
	case TOML:
		return validateTOML(input)
	case Markdown:
		return validateMarkdown(input)
	case SQL:
		return validateSQL(input)
	case HTML:
		return validateHTML(input)
	default:
		return Result{Valid: true}
	}
}

// FormatString pretty-prints the input in the given format.
func FormatString(input string, format Format) Result {
	kdeps_debug.Log("enter: Format")
	switch format {
	case JSON:
		return formatJSON(input)
	case YAML:
		return formatYAML(input)
	case XML:
		return formatXML(input)
	case CSV:
		return Result{Valid: true, Output: input}
	case TOML:
		return formatTOML(input)
	case Markdown:
		return Result{Valid: true, Output: input}
	case SQL:
		return formatSQL(input)
	case HTML:
		return formatHTML(input)
	default:
		return Result{Valid: true, Output: input}
	}
}

// ConvertToJSON converts input from the given format to JSON.
func ConvertToJSON(from Format, input string) Result {
	kdeps_debug.Log("enter: ConvertToJSON")
	switch from {
	case JSON:
		return Result{Valid: true, Output: input}
	case YAML:
		return toJSON(datatext.FromYAML(input))
	case CSV:
		return csvToJSON(input)
	case XML:
		return toJSON(datatext.FromXML(input, nil, true))
	case TOML:
		return toJSON(datatext.FromTOML(input))
	case Markdown, SQL, HTML:
		return Result{Error: fmt.Sprintf("conversion from %s to JSON not supported", from)}
	default:
		return Result{Error: fmt.Sprintf("unknown format: %s", from)}
	}
}

// ConvertFromJSON converts JSON input to the given format.
func ConvertFromJSON(to Format, input string) Result {
	kdeps_debug.Log("enter: ConvertFromJSON")
	switch to {
	case JSON:
		return Result{Valid: true, Output: input}
	case YAML:
		return jsonToYAML(input)
	case CSV:
		return jsonToCSV(input)
	case XML, TOML, Markdown, SQL, HTML:
		return Result{Error: fmt.Sprintf("conversion from JSON to %s not supported", to)}
	default:
		return Result{Error: fmt.Sprintf("unknown format: %s", to)}
	}
}
