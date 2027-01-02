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

// Package googletest stands in for Google Sheets: the sign-in of a service
// account, the API that reads and changes a spreadsheet, and the download of a
// public one.
package googletest

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const (
	// ID is the ID of the spreadsheet.
	ID = "1TestTestTestTestTestTestTestTest"
	// URL is its address.
	URL = "https://docs.google.com/spreadsheets/d/" + ID + "/edit"
	// Email is the address of the service account.
	Email = "agent@my-project.iam.gserviceaccount.com"

	keyBits = 2048
)

// Cell is a cell: text, float64, bool or nil, and the kind of a date.
type Cell struct {
	Value   any
	Kind    string // the type of the number format
	Pattern string
	Formula string
	Bold    bool
}

// Tab is one sheet.
type Tab struct {
	ID      int
	Title   string
	Kind    string
	Hidden  bool
	Rows    [][]Cell
	Frozen  int
	MaxRows int
	MaxCols int
}

// Google is the server.
type Google struct {
	mu   sync.Mutex
	tabs []*Tab
	// answers are given in place of the next answers of the API.
	answers []Answer
	// files are the downloads, by their query.
	files map[string]File
	calls []string
}

// Answer is an answer of the API.
type Answer struct {
	Status int
	Body   string
}

// File is a download.
type File struct {
	Status int
	Type   string
	Name   string
	Body   []byte
}

// New makes a Google with these sheets.
func New(tabs ...*Tab) *Google {
	for _, t := range tabs {
		t.defaults()
	}
	return &Google{tabs: tabs, files: map[string]File{}}
}

func (t *Tab) defaults() {
	const rows, columns = 1000, 26
	if t.MaxRows == 0 {
		t.MaxRows = rows
	}
	if t.MaxCols == 0 {
		t.MaxCols = columns
	}
	if t.Kind == "" {
		t.Kind = "GRID"
	}
}

// Values makes rows of cells from plain values.
func Values(rows ...[]any) [][]Cell {
	out := make([][]Cell, len(rows))
	for i, r := range rows {
		for _, v := range r {
			c, isCell := v.(Cell)
			if !isCell {
				if n, isInt := v.(int); isInt {
					v = float64(n)
				}
				c = Cell{Value: v}
			}
			out[i] = append(out[i], c)
		}
	}
	return out
}

// Key is the JSON file of the service account.
func Key(t *testing.T) string {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, keyBits)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.MarshalIndent(map[string]string{
		"type": "service_account", "client_email": Email, "private_key_id": "k1",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"token_uri":   "https://oauth2.googleapis.com/token",
	}, "", "  ")
	return string(data)
}

// Client sends each request to this server.
func (g *Google) Client() *http.Client { return &http.Client{Transport: g} }

// RoundTrip implements [http.RoundTripper].
func (g *Google) RoundTrip(r *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	g.ServeHTTP(w, r)
	out := w.Result()
	out.Request = r
	return out, nil
}

// Next gives these answers in place of the next ones of the API.
func (g *Google) Next(answers ...Answer) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.answers = append(g.answers, answers...)
}

// Serve gives a file for a download with this query, such as format=xlsx.
func (g *Google) Serve(query string, file File) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.files[query] = file
}

// Calls are the requests, such as "GET sheets.googleapis.com/...".
func (g *Google) Calls() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string{}, g.calls...)
}

// Tab is a sheet as it is now, or nil.
func (g *Google) Tab(title string) *Tab {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, t := range g.tabs {
		if t.Title == title {
			return t
		}
	}
	return nil
}

// Plain is the values of the rows, without the empty rows and cells at the end.
func (t *Tab) Plain() [][]any {
	out := [][]any{}
	for _, r := range t.Rows {
		values := []any{}
		for _, c := range r {
			v := c.Value
			if c.Formula != "" {
				v = c.Formula
			}
			values = append(values, v)
		}
		for len(values) > 0 && values[len(values)-1] == nil {
			values = values[:len(values)-1]
		}
		out = append(out, values)
	}
	for len(out) > 0 && len(out[len(out)-1]) == 0 {
		out = out[:len(out)-1]
	}
	return out
}

func (g *Google) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.calls = append(g.calls, r.Method+" "+r.URL.Host+r.URL.Path)
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.URL.Host == "docs.google.com":
		g.download(w, r)
	case len(g.answers) > 0 && (r.URL.Host != "oauth2.googleapis.com" || g.answers[0].Status < 0):
		next := g.answers[0]
		g.answers = g.answers[1:]
		w.WriteHeader(max(next.Status, -next.Status))
		fmt.Fprint(w, next.Body)
	case r.URL.Host == "oauth2.googleapis.com":
		fmt.Fprint(w, `{"access_token": "google-token-1", "token_type": "Bearer", "expires_in": 3600}`)
	case r.Header.Get("Authorization") != "Bearer google-token-1" || !strings.Contains(r.URL.Path, ID):
		w.WriteHeader(http.StatusNotFound)
	case strings.HasSuffix(r.URL.Path, ":batchUpdate"):
		if err := g.batch(body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).
				Encode(map[string]any{"error": map[string]any{"code": http.StatusBadRequest, "message": err.Error()}})
			return
		}
		fmt.Fprint(w, `{}`)
	case r.URL.Query().Has("ranges"):
		g.cells(w, r.URL.Query().Get("ranges"))
	default:
		g.book(w)
	}
}

func (g *Google) download(w http.ResponseWriter, r *http.Request) {
	file, found := g.files[r.URL.RawQuery]
	if !found {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", file.Type)
	if file.Name != "" {
		w.Header().Set("Content-Disposition", `attachment; filename="x.csv"; filename*=UTF-8''`+
			strings.ReplaceAll(file.Name, " ", "%20"))
	}
	if file.Status != 0 {
		w.WriteHeader(file.Status)
	}
	_, _ = w.Write(file.Body)
}

func (g *Google) book(w io.Writer) {
	sheets := []any{}
	for _, t := range g.tabs {
		properties := map[string]any{"sheetId": t.ID, "title": t.Title, "sheetType": t.Kind, "hidden": t.Hidden}
		if t.Kind == "GRID" {
			properties["gridProperties"] = map[string]any{"rowCount": t.MaxRows, "columnCount": t.MaxCols}
		}
		sheets = append(sheets, map[string]any{"properties": properties})
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"properties": map[string]any{"title": "Orders"}, "sheets": sheets})
}

func (g *Google) cells(w io.Writer, area string) {
	title := strings.ReplaceAll(strings.Trim(area, "'"), "''", "'")
	for _, t := range g.tabs {
		if t.Title != title {
			continue
		}
		data := map[string]any{}
		if len(t.Rows) > 0 {
			rows := []any{}
			for _, r := range t.Rows {
				values := []any{}
				for _, c := range r {
					values = append(values, c.json())
				}
				rows = append(rows, map[string]any{"values": values})
			}
			data["rowData"] = rows
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"sheets": []any{map[string]any{"data": []any{data}}}})
		return
	}
	fmt.Fprint(w, `{}`)
}

func (c Cell) json() map[string]any {
	out := map[string]any{}
	switch v := c.Value.(type) {
	case string:
		if name, isError := strings.CutPrefix(v, "#"); isError {
			out["effectiveValue"] = map[string]any{"errorValue": map[string]any{"type": name}}
			break
		}
		out["effectiveValue"] = map[string]any{"stringValue": v}
	case float64:
		out["effectiveValue"] = map[string]any{"numberValue": v}
	case bool:
		out["effectiveValue"] = map[string]any{"boolValue": v}
	}
	if c.Kind != "" {
		out["effectiveFormat"] = map[string]any{"numberFormat": map[string]any{"type": c.Kind, "pattern": c.Pattern}}
	}
	return out
}

// Add puts rows below the ones of the first sheet, as a person does.
func (g *Google) Add(rows ...[]any) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.tabs[0].Rows = append(g.tabs[0].Rows, Values(rows...)...)
}

// Set changes one cell of the first sheet. Rows and columns count from 1.
func (g *Google) Set(row, column int, value any) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.tabs[0].Rows[row-1][column-1].Value = value
}
