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

package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/afero"

	"github.com/kdeps/kdeps/v3/pkg/api"
	_ "github.com/kdeps/kdeps/v3/pkg/executor/http" // wires http_request; that package imports pkg/api
	kdepstools "github.com/kdeps/kdeps/v3/pkg/tools"
)

// registerResourceTools registers all resource-based tools (HTTP, SearchLocal, etc.)
// that an LLM agent can use without needing a workflow YAML file.
func registerResourceTools(ctx context.Context, reg *kdepstools.Registry) {
	registerMemoryTools(ctx, reg) // memory works in both agent and workflow modes
	registerHTTPTool(ctx, reg)
	registerSearchLocalTool(ctx, reg)
	registerLoaderTool(ctx, reg)
	registerCalendarTools(ctx, reg)
	registerFileServerTools(ctx, reg)
	registerSiteTools(ctx, reg)
	registerLaterTools(ctx, reg)
	registerEmbeddingTools(ctx, reg)
}

// registerHTTPTool registers an HTTP request tool (http_request).
// The handler is the kdeps API.
func registerHTTPTool(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "http_request", api.HTTPRequest)
}

// registerSearchLocalTool registers a local file search tool (search_local).
// A folder's inverted index is built on its first search.
func registerSearchLocalTool(ctx context.Context, reg *kdepstools.Registry) {
	tool := defined(&kdepstools.Tool{Name: toolNameSearchLocal})
	if tool == nil {
		return
	}
	tool.Execute = func(args map[string]any) (string, error) {
		query, _ := args[toolParamQuery].(string)
		return trackToolCall(
			toolCallCtx(ctx, args),
			toolNameSearchLocal,
			searchLocalKey(query, args),
			func() (string, error) {
				callCtx := api.WithSearch(toolCallCtx(ctx, args), api.SearchOpts{
					Index: func(root string, paths []string) {
						indexInBackground(func() { api.IndexSearchFiles(root, paths) })
					},
				})
				out, err := api.CallTool(callCtx, toolNameSearchLocal, jsonArgs(args))
				if err != nil {
					return "", err
				}
				return finishSearchLocal(out, query)
			},
		)
	}
	api.RegisterTool(api.ToolSpec{
		Name:        tool.Name,
		Description: tool.Description,
		Parameters:  tool.Parameters,
		Call:        api.SearchLocal,
	})
	reg.Register(tool)
}

// registerLoaderTool registers the tools for documents (load_document, sheet_read,
// sheet_write, word_write, pdf_write, the ones for PDF forms, for archives, for
// data files, for pictures, for web pages, for charts and for
// questions over tables, and for Google Sheets).
// The handler is the kdeps API.
func registerLoaderTool(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "load_document", api.LoadDocument)
	registerAPITool(ctx, reg, "sheet_read", api.SheetRead)
	registerAPITool(ctx, reg, "sheet_write", api.SheetWrite)
	registerAPITool(ctx, reg, "word_write", api.WordWrite)
	registerAPITool(ctx, reg, "office_texts", api.OfficeTexts)
	registerAPITool(ctx, reg, "pdf_write", api.PDFWrite)
	registerAPITool(ctx, reg, "pdf_form_read", api.PDFFormRead)
	registerAPITool(ctx, reg, "pdf_form_fill", api.PDFFormFill)
	registerAPITool(ctx, reg, "pdf_pages", api.PDFPages)
	registerAPITool(ctx, reg, "archive_read", api.ArchiveRead)
	registerAPITool(ctx, reg, "archive_write", api.ArchiveWrite)
	registerAPITool(ctx, reg, "data_read", api.DataRead)
	registerAPITool(ctx, reg, "data_write", api.DataWrite)
	registerAPITool(ctx, reg, "image_read", api.ImageRead)
	registerAPITool(ctx, reg, "image_write", api.ImageWrite)
	registerAPITool(ctx, reg, "html_write", api.HTMLWrite)
	registerAPITool(ctx, reg, "chart_write", api.ChartWrite)
	registerAPITool(ctx, reg, "qr_write", api.QRWrite)
	registerAPITool(ctx, reg, "qr_read", api.QRRead)
	registerAPITool(ctx, reg, "compare_files", api.CompareFiles)
	registerAPITool(ctx, reg, "table_query", api.TableQuery)
	registerAPITool(ctx, reg, "google_sheet_read", api.GoogleSheetRead)
	registerAPITool(ctx, reg, "google_sheet_write", api.GoogleSheetWrite)
	registerAPITool(ctx, reg, "github_read", api.GitHubRead)
	registerAPITool(ctx, reg, "github_answer", api.GitHubAnswer)
}

// registerFileServerTools registers the tools for files on another computer.
// The handler is the kdeps API.
func registerFileServerTools(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "file_server_list", api.FileServerList)
	registerAPITool(ctx, reg, "file_server_get", api.FileServerGet)
	registerAPITool(ctx, reg, "file_server_put", api.FileServerPut)
	registerAPITool(ctx, reg, "file_server_move", api.FileServerMove)
	registerAPITool(ctx, reg, "file_server_delete", api.FileServerDelete)
}

// registerLaterTools registers the tools for reminders, for a workflow with a
// listener that runs them.
func registerLaterTools(ctx context.Context, reg *kdepstools.Registry) {
	if api.HasLater(ctx) {
		addLaterTools(ctx, reg)
	}
}

func addLaterTools(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "later_add", api.LaterAdd)
	registerAPITool(ctx, reg, "later_list", api.LaterList)
	registerAPITool(ctx, reg, "later_cancel", api.LaterCancel)
}

// registerSiteTools registers the tools for whole websites. The handler is the
// kdeps API.
func registerSiteTools(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "site_read", api.SiteRead)
	registerAPITool(ctx, reg, "site_pages", api.SitePages)
	registerAPITool(ctx, reg, "site_check", api.SiteCheck)
}

// registerCalendarTools registers the tools for calendars. The handler is the
// kdeps API.
func registerCalendarTools(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "calendar_read", api.CalendarRead)
	registerAPITool(ctx, reg, "calendar_free", api.CalendarFree)
	registerAPITool(ctx, reg, "calendar_write", api.CalendarWrite)
}

// registerEmbeddingTools registers embedding tools (embedding_vectorize, embedding_search).
// The handler is the kdeps API.
func registerEmbeddingTools(ctx context.Context, reg *kdepstools.Registry) {
	registerAPITool(ctx, reg, "embedding_search", api.EmbeddingSearch)
	registerAPITool(ctx, reg, "embedding_vectorize", api.EmbeddingVectorize)
}

// finishSearchLocal adds match_id fields and, for a single folder, memory hits.
// A multi-folder result carries "folders" and skips memory.
func finishSearchLocal(out, query string) (string, error) {
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		return "", err
	}
	annotateSearchMatches(searchRows(doc), query)
	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", err
	}
	if _, multi := doc["folders"]; multi {
		return string(encoded), nil
	}
	return appendSearchMemory(string(encoded), query), nil
}

func searchRows(doc map[string]any) []map[string]any {
	raw, ok := doc["results"].([]any)
	if !ok {
		return nil
	}
	rows := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		row, rowOK := item.(map[string]any)
		if rowOK {
			rows = append(rows, row)
		}
	}
	return rows
}

func appendSearchMemory(out, query string) string {
	ms := GetOrCreateMemoryStore()
	if ms == nil {
		return out
	}
	memResults := ms.Search(query)
	if len(memResults) == 0 {
		return out
	}
	var sb strings.Builder
	sb.WriteString(out)
	sb.WriteString("\n\n--- memory ---\n")
	for _, entry := range memResults {
		fmt.Fprintf(&sb, "%s: %s\n", entry.Key, entry.Value)
	}
	return sb.String()
}

// annotateSearchMatches adds match_id/line/revision to each result so
// read_file can reference a hit directly (path + line) instead of the
// model retyping a path and guessing a line range from a truncated
// snippet. Best-effort: a result whose file can't be bound-read, or that
// has no findable query line, is left without these fields rather than
// failing the whole search.
func annotateSearchMatches(results []map[string]interface{}, query string) {
	if query == "" {
		return
	}
	for _, r := range results {
		path, _ := r["path"].(string)
		if path == "" {
			continue
		}
		info, statErr := AppFS.Stat(path)
		if statErr != nil || info.IsDir() || info.Size() > int64(maxFileReadBytes()) {
			continue
		}
		data, readErr := afero.ReadFile(AppFS, path)
		if readErr != nil {
			continue
		}
		line := firstMatchLine(string(data), query)
		if line == 0 {
			continue
		}
		revision := api.FileRevision(data)
		id := mintMatchID(path, line, revision)
		rememberMatch(id, matchRef{path: path, line: line, revision: revision})
		r["match_id"] = id
		r["line"] = line
		r["revision"] = revision
	}
}

// firstMatchLine returns the 1-based line query first (case-insensitively)
// occurs on in content, or 0 if it doesn't appear.
func firstMatchLine(content, query string) int {
	// A place in the small letters is not one in content: İ gets longer.
	before, _, found := strings.Cut(strings.ToLower(content), strings.ToLower(query))
	if !found {
		return 0
	}
	return 1 + strings.Count(before, "\n")
}

// searchLocalKey identifies a search by everything it asks for: the same words
// in another folder are another search.
func searchLocalKey(query string, args map[string]any) string {
	key, err := json.Marshal(jsonArgs(args))
	if err != nil {
		return query
	}
	return string(key)
}
