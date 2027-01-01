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

package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/expr-lang/expr"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	kdepstools "github.com/kdeps/kdeps/v3/pkg/tools"
)

// defaultRelQueryMaxRows applies when the memory-query-rows-max event is off.
const defaultRelQueryMaxRows = 500

// defaultRelQueryLimit is the limit of memory_query.yaml, for a computer
// that does not have the file yet.
const defaultRelQueryLimit = 50

// The call route lives in pkg/api. This package owns the memory, so the handlers
// reach it through the setters.
//
//nolint:gochecknoinits // wires the memory tools before any call
func init() {
	api.SetMemoryBackend(projectMemory)
	api.SetMemoryQueryBackend(runMemoryQuery)
}

// registerMemoryQueryTool registers the memory_query builtin tool: a
// relational query layer (select/project/join/union) over agent state --
// persistent memory, tool-call history, and the active goal's task list.
func registerMemoryQueryTool(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "memory_query", api.MemoryQuery)
}

func runMemoryQuery(_ context.Context, args map[string]any) (string, error) {
	// A call from outside a loop reads the memory of the project. The tool
	// calls of a loop belong to its own request, so only that loop reads them.
	return queryState(GetOrCreateMemoryStore(), nil, args)
}

// registerOwnMemoryQuery points the memory_query of l at l: its memory and its
// own tool calls. Requests run at the same time, so the last loop that started
// is not always the one that asks.
func (l *Loop) registerOwnMemoryQuery() {
	if l.registry == nil {
		return
	}
	if t := l.registry.Get("memory_query"); t != nil {
		t.Execute = func(args map[string]any) (string, error) {
			return queryState(l.MemoryStore(), l.ToolCallLog(), args)
		}
	}
}

func queryState(ms *MemoryStore, calls []ToolCallRecord, args map[string]any) (string, error) {
	query, _ := args[toolParamQuery].(string)
	if strings.TrimSpace(query) == "" {
		return "", errors.New("memory_query: query is required")
	}
	env := buildQueryEnv(ms, calls)
	program, err := expr.Compile(expression.Source(query), expr.Env(env))
	if err != nil {
		hint := infixOperatorHint(query)
		if hint == "" {
			hint = backslashEscapeHint(query, err)
		}
		if hint != "" {
			return "", fmt.Errorf("memory_query: compile: %w; hint: %s", err, hint)
		}
		return "", fmt.Errorf("memory_query: compile: %w", err)
	}
	result, err := expr.Run(program, env)
	if err != nil {
		return "", fmt.Errorf("memory_query: run: %w", err)
	}
	return marshalQueryResult(result, resolveQueryLimit(args["limit"]))
}

// infixOperatorHint explains expr-lang's parse failure for the function-call
// form of an infix operator. The parser reports
// `unexpected token Operator("contains")`, which does not tell the model that
// the operator exists in infix form, so a model that writes
// contains(lower(.value), "x") burns rounds rediscovering the syntax.
func infixOperatorHint(query string) string {
	for _, op := range []string{"contains", "startsWith", "endsWith", "matches"} {
		if strings.Contains(query, op+"(") {
			return fmt.Sprintf(
				"%s is an infix operator, not a function: write `.field %s \"text\"` instead of `%s(...)`",
				op, op, op,
			)
		}
	}
	return ""
}

// backslashEscapeHint explains expr-lang's `unrecognized character: U+005C`
// parse failure. It happens when the model double-escapes the quotes while
// building the JSON tool call, so the parsed query literally contains \"
// instead of a quote; expr reads the backslash as a stray character and
// stops at the first one.
func backslashEscapeHint(query string, compileErr error) string {
	if !strings.Contains(compileErr.Error(), "U+005C") {
		return ""
	}
	if !strings.Contains(query, `\"`) {
		return ""
	}
	return `remove the backslashes around quotes: the query is already a JSON ` +
		`string, so write .name == "bash_exec", not .name == \"bash_exec\"`
}

// resolveQueryLimit reads the limit argument (an LLM tool call may send it
// as a JSON number, i.e. float64) and clamps it to the memory-query-rows-max
// event. A zero or invalid limit gets memory_query.yaml's limit default, the
// same value the tool runtime fills in when the model leaves limit out.
func resolveQueryLimit(raw any) int {
	limit := 0
	switch v := raw.(type) {
	case float64:
		limit = int(v)
	case int:
		limit = v
	}
	if limit <= 0 {
		limit = cmp.Or(api.ParamDefaultInt("memory_query", "limit"), defaultRelQueryLimit)
	}
	return min(limit, itemsOr(eventMemoryQueryRowsMax, defaultRelQueryMaxRows))
}

// marshalQueryResult renders an expr-lang query result as JSON. When the
// result is a relation ([]relRow), it is truncated to limit rows -- capping
// the row list, not the marshaled byte string, so the returned JSON is
// always valid (unlike a byte-cap that could cut mid-object). Any other
// result type (a bare map/scalar from a non-relation-returning expression)
// is marshaled as-is.
func marshalQueryResult(result any, limit int) (string, error) {
	rows, ok := asRelation(result)
	if !ok {
		out, err := json.Marshal(result)
		if err != nil {
			return "", fmt.Errorf("memory_query: marshal result: %w", err)
		}
		return string(out), nil
	}

	total := len(rows)
	truncated := false
	if total > limit {
		rows = rows[:limit]
		truncated = true
	}
	out, err := json.Marshal(map[string]any{
		"rows":      rows,
		"count":     total,
		"truncated": truncated,
	})
	if err != nil {
		return "", fmt.Errorf("memory_query: marshal result: %w", err)
	}
	return string(out), nil
}

// asRelation recognizes a query result as a relation. join()/union() and a
// bare relation reference (e.g. query: "memory") return []relRow directly,
// but expr-lang's own filter()/map() builtins return []interface{} (each
// element a map[string]interface{} when the input was a relation) --
// reflection-free type assertions alone would miss that shape, so both are
// handled here.
func asRelation(result any) ([]relRow, bool) {
	switch v := result.(type) {
	case []relRow:
		return v, true
	case []interface{}:
		rows := make([]relRow, 0, len(v))
		for _, elem := range v {
			row, ok := elem.(relRow)
			if !ok {
				return nil, false
			}
			rows = append(rows, row)
		}
		return rows, true
	default:
		return nil, false
	}
}
