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

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestTools_ListAndCall(t *testing.T) {
	registerTestReadTool(t)
	s := startTest(t, "tool-token")
	client := s.Client()
	list := do(t, client, http.MethodGet, "http://kdeps.invalid"+toolsPrefix, "")
	defer list.Body.Close()
	if list.StatusCode != http.StatusOK {
		t.Fatalf("list %d", list.StatusCode)
	}
	var doc toolListDoc
	if err := json.NewDecoder(list.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(doc.Items))
	var read toolItem
	for _, item := range doc.Items {
		names = append(names, item.Name)
		if item.Name == testReadTool {
			read = item
		}
	}
	wantNames := []string{
		toolApprovalGrant,
		toolApprovalList,
		toolApprovalRequest,
		toolApprovalRevoke,
		toolArchiveRead,
		toolArchiveWrite,
		toolBashExec,
		toolBashJobList,
		toolBashJobStop,
		toolBashJobWait,
		toolCalendarFree,
		toolCalendarRead,
		toolCalendarWrite,
		toolChartWrite,
		toolCompareFiles,
		toolDataRead,
		toolDataWrite,
		toolEmbedding,
		toolEmbeddingSearch,
		toolEmbeddingVectorize,
		toolExec,
		toolFileServerDelete,
		toolFileServerGet,
		toolFileServerList,
		toolFileServerMove,
		toolFileServerPut,
		toolGitHubAnswer,
		toolGitHubRead,
		toolGoogleSheetRead,
		toolGoogleSheetWrite,
		toolHTMLWrite,
		toolHTTPRequest,
		toolImageRead,
		toolImageWrite,
		toolInstruct,
		toolKnowledgeRecall,
		toolLaterAdd,
		toolLaterCancel,
		toolLaterList,
		toolLoadDocument,
		toolMemoryDelete,
		toolMemoryQuery,
		toolMemorySave,
		toolMemorySearch,
		toolOfficeTexts,
		toolPDFFormFill,
		toolPDFFormRead,
		toolPDFPages,
		toolPDFWrite,
		toolPython,
		toolQRRead,
		toolQRWrite,
		toolSearchLocal,
		toolSheetRead,
		toolSheetWrite,
		toolSiteCheck,
		toolSitePages,
		toolSiteRead,
		toolSQLOps,
		toolSQLRead,
		toolTableQuery,
		testReadTool,
		toolVectorStore,
		toolWordWrite,
	}
	if doc.Kind != kindToolList || doc.APIVersion != groupTools+"/v1" || !slices.Equal(names, wantNames) {
		t.Fatalf("names %v", names)
	}
	if !strings.Contains(read.Description, "Read a file") {
		t.Fatalf("item %+v", read)
	}
	if read.Parameters[argFilePath].Type != "string" || read.Parameters[argFilePath].Required {
		t.Fatalf("params %+v", read.Parameters[argFilePath])
	}

	path := writeTemp(t, "line 1\n")
	body := doJSON(t, client, toolCallURL(testReadTool), map[string]any{argFilePath: path})
	defer body.Body.Close()
	if body.StatusCode != http.StatusOK || body.Header.Get("Content-Type") != contentTypeText {
		t.Fatalf("call %d %s", body.StatusCode, body.Header.Get("Content-Type"))
	}
	got := mustText(t, body.Body)
	if got != "line 1" {
		t.Fatalf("body %q", got)
	}
	if strings.Contains(got, "tool-token") {
		t.Fatal("body contained the token")
	}
}

func TestTools_AuthMethodAndUnknown(t *testing.T) {
	registerTestReadTool(t)
	s := startTest(t, "tool-token")
	client := s.Client()
	req, err := http.NewRequestWithContext(
		t.Context(), http.MethodPost, toolCallURL(testReadTool), strings.NewReader(`{}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer nope")
	denied, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer denied.Body.Close()
	if denied.StatusCode != http.StatusUnauthorized {
		t.Fatalf("auth %d", denied.StatusCode)
	}

	getCall := do(t, client, http.MethodGet, toolCallURL(testReadTool), "")
	defer getCall.Body.Close()
	if getCall.StatusCode != http.StatusMethodNotAllowed || getCall.Header.Get("Allow") != http.MethodPost {
		t.Fatalf("GET call %d Allow %q", getCall.StatusCode, getCall.Header.Get("Allow"))
	}
	postList := do(t, client, http.MethodPost, "http://kdeps.invalid"+toolsPrefix, "")
	defer postList.Body.Close()
	if postList.StatusCode != http.StatusMethodNotAllowed || postList.Header.Get("Allow") != http.MethodGet {
		t.Fatalf("POST list %d Allow %q", postList.StatusCode, postList.Header.Get("Allow"))
	}
	unknown := doJSON(t, client, toolCallURL("missing_tool"), map[string]any{})
	defer unknown.Body.Close()
	if unknown.StatusCode != http.StatusNotFound || !strings.Contains(mustText(t, unknown.Body), msgToolNotFound) {
		t.Fatalf("unknown %d", unknown.StatusCode)
	}
	group := do(t, client, http.MethodGet, "http://kdeps.invalid/apis/"+groupTools+"/v1", "")
	defer group.Body.Close()
	if group.StatusCode != http.StatusNotFound {
		t.Fatalf("group root %d", group.StatusCode)
	}
}

func TestTools_BadBodies(t *testing.T) {
	registerTestReadTool(t)
	s := startTest(t, "tool-token")
	client := s.Client()
	for _, raw := range []string{"{", "[]"} {
		resp := postRaw(t, client, toolCallURL(testReadTool), raw)
		text := mustText(t, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(text, msgBadJSON) {
			t.Fatalf("raw %q status %d body %s", raw, resp.StatusCode, text)
		}
	}
	nullBody := postRaw(t, client, toolCallURL(testReadTool), "null")
	nullText := mustText(t, nullBody.Body)
	nullBody.Body.Close()
	if nullBody.StatusCode != http.StatusBadRequest || !strings.Contains(nullText, "file_path is required") {
		t.Fatalf("null %d %s", nullBody.StatusCode, nullText)
	}
	empty := postRaw(t, client, toolCallURL(testReadTool), "")
	defer empty.Body.Close()
	emptyText := mustText(t, empty.Body)
	if empty.StatusCode != http.StatusBadRequest || !strings.Contains(emptyText, "file_path is required") {
		t.Fatalf("empty %d %s", empty.StatusCode, emptyText)
	}
	big := postRaw(t, client, toolCallURL(testReadTool), string(bytes.Repeat([]byte("a"), maxArgsBytes+1)))
	defer big.Body.Close()
	if big.StatusCode != http.StatusBadRequest || !strings.Contains(mustText(t, big.Body), msgBodyTooLarge) {
		t.Fatalf("big %d", big.StatusCode)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, toolCallURL(testReadTool), nil)
	if err != nil {
		t.Fatal(err)
	}
	nilBody, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer nilBody.Body.Close()
	if nilBody.StatusCode != http.StatusBadRequest {
		t.Fatalf("nil body %d", nilBody.StatusCode)
	}
	_, err = decodeArgs(errReader{})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatal(err)
	}
}

func TestDecodeArgs_TextsOfManyDocuments(t *testing.T) {
	text := strings.Repeat("a", 2<<20)
	args, err := decodeArgs(strings.NewReader(`{"documents":"` + text + `"}`))
	if err != nil {
		t.Fatal(err)
	}
	if args["documents"] != text {
		t.Fatal("the texts did not arrive whole")
	}
}

func TestTools_RegisterIgnoresEmpty(t *testing.T) {
	toolMu.Lock()
	prev := maps.Clone(toolReg)
	toolMu.Unlock()
	t.Cleanup(func() {
		toolMu.Lock()
		toolReg = prev
		toolMu.Unlock()
	})
	before := len(listToolItems())
	RegisterTool(ToolSpec{})
	RegisterTool(ToolSpec{Name: "no-call"})
	if len(listToolItems()) != before {
		t.Fatal("empty spec was stored")
	}
	RegisterTool(ToolSpec{
		Name: "custom_tool",
		Call: func(context.Context, map[string]any) (string, error) {
			return "ok", nil
		},
	})
	spec, ok := LookupTool("custom_tool")
	if !ok || spec.Name != "custom_tool" {
		t.Fatal("custom tool missing")
	}
}

// testReadTool is a Go-served tool the route tests call: it returns the
// text of file_path.
const testReadTool = "test_read"

func registerTestReadTool(t *testing.T) {
	t.Helper()
	RegisterTool(ToolSpec{
		Name:        testReadTool,
		Description: "Read a file (test).",
		Parameters:  map[string]domain.ToolParam{argFilePath: {Type: "string"}},
		Call: func(_ context.Context, args map[string]any) (string, error) {
			path := stringArg(args, argFilePath)
			if path == "" {
				return "", errors.New("test_read: file_path is required")
			}
			data, err := os.ReadFile(path)
			return strings.TrimSuffix(string(data), "\n"), err
		},
	})
	t.Cleanup(func() {
		toolMu.Lock()
		delete(toolReg, testReadTool)
		toolMu.Unlock()
	})
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("boom") }

func doJSON(t *testing.T, client *http.Client, url string, args map[string]any) *http.Response {
	t.Helper()
	payload, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return postRaw(t, client, url, string(payload))
}

func postRaw(t *testing.T, client *http.Client, url, raw string) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", contentTypeJSON)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestCallTool_ClientPaths(t *testing.T) {
	registerTestReadTool(t)
	var noCtx context.Context
	if _, err := CallTool(noCtx, testReadTool, map[string]any{}); err == nil ||
		!strings.Contains(err.Error(), "nil context") {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := CallTool(ctx, testReadTool, map[string]any{}); err == nil {
		t.Fatal("cancelled call")
	}
	if _, err := CallTool(t.Context(), testReadTool, map[string]any{"bad": func() {}}); err == nil ||
		!strings.Contains(err.Error(), "encode") {
		t.Fatal(err)
	}
	if WithClient(noCtx, &http.Client{}) != nil {
		t.Fatal("nil ctx")
	}
	if WithClient(t.Context(), nil) == nil {
		t.Fatal("nil client dropped the context")
	}

	path := writeTemp(t, "via-call\n")
	out, err := CallTool(t.Context(), testReadTool, map[string]any{argFilePath: path})
	if err != nil || !strings.Contains(out, "via-call") {
		t.Fatalf("local %v %q", err, out)
	}

	s := startTest(t, "call-token")
	if !Listening() {
		t.Fatal("not listening")
	}
	out, err = CallTool(t.Context(), testReadTool, map[string]any{argFilePath: path})
	if err != nil || !strings.Contains(out, "via-call") {
		t.Fatalf("published %v %q", err, out)
	}

	fake := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("FROM-HANDLER")),
		}, nil
	})}
	out, err = CallTool(WithClient(t.Context(), fake), testReadTool, map[string]any{argFilePath: path})
	if err != nil || out != "FROM-HANDLER" {
		t.Fatalf("override %v %q", err, out)
	}
	_ = s
}

func TestCallTool_StatusErrors(t *testing.T) {
	registerTestReadTool(t)
	statusBody := `{"kind":"Status","status":"Failure","message":"read_file: nope","code":400}`
	statusClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadRequest,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(statusBody)),
		}, nil
	})}
	_, err := CallTool(WithClient(t.Context(), statusClient), testReadTool, map[string]any{})
	if err == nil || err.Error() != "read_file: nope" {
		t.Fatal(err)
	}
	plain := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadGateway,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("upstream down")),
		}, nil
	})}
	_, err = CallTool(WithClient(t.Context(), plain), testReadTool, map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "upstream down") {
		t.Fatal(err)
	}
	blank := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusBadGateway,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("  ")),
		}, nil
	})}
	_, err = CallTool(WithClient(t.Context(), blank), testReadTool, map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "status 502") {
		t.Fatal(err)
	}
	broken := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("dial failed")
	})}
	_, err = CallTool(WithClient(t.Context(), broken), testReadTool, map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "dial failed") {
		t.Fatal(err)
	}
	badBody := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       errBody{},
		}, nil
	})}
	_, err = CallTool(WithClient(t.Context(), badBody), testReadTool, map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "body read") {
		t.Fatal(err)
	}
}

func TestCallTool_RequestBuildError(t *testing.T) {
	registerTestReadTool(t)
	prev := newCallRequest
	t.Cleanup(func() { newCallRequest = prev })
	newCallRequest = func(context.Context, string, string, io.Reader) (*http.Request, error) {
		return nil, errors.New("bad url")
	}
	_, err := CallTool(t.Context(), testReadTool, map[string]any{})
	if err == nil || !strings.Contains(err.Error(), "bad url") {
		t.Fatalf("%v", err)
	}
}

func TestLocalClient_EntropyFailure(t *testing.T) {
	registerTestReadTool(t)
	procMu.Lock()
	prev := proc
	proc = procState{}
	procMu.Unlock()
	t.Cleanup(func() {
		procMu.Lock()
		proc = prev
		procMu.Unlock()
	})
	orig := readTokenEntropy
	readTokenEntropy = func([]byte) (int, error) { return 0, errors.New("no entropy") }
	t.Cleanup(func() { readTokenEntropy = orig })
	if Listening() {
		t.Fatal("cleared server still listening")
	}
	path := writeTemp(t, "local\n")
	out, err := CallTool(t.Context(), testReadTool, map[string]any{argFilePath: path})
	if err != nil || !strings.Contains(out, "local") {
		t.Fatalf("fallback token %v %q", err, out)
	}
}

func TestStart_ClearsListening(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	if _, err := Start(ctx, "listen-token", ""); err != nil {
		t.Fatal(err)
	}
	if !Listening() {
		t.Fatal("start did not publish")
	}
	cancel()
	deadline := time.Now().Add(2 * time.Second)
	for Listening() {
		if time.Now().After(deadline) {
			t.Fatal("listener stayed published")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type errBody struct{}

func (errBody) Read([]byte) (int, error) { return 0, errors.New("body read") }
func (errBody) Close() error             { return nil }

func writeTemp(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "read.txt")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRegisterTool_FillsDeclaredDefaults(t *testing.T) {
	var got map[string]any
	RegisterTool(ToolSpec{
		Name:       "defaults_probe",
		Parameters: map[string]domain.ToolParam{"limit": {Default: 3}, "q": {}},
		Call: func(_ context.Context, args map[string]any) (string, error) {
			got = args
			return "", nil
		},
	})
	spec, ok := LookupTool("defaults_probe")
	require.True(t, ok)
	_, err := spec.Call(t.Context(), map[string]any{"q": "x"})
	require.NoError(t, err)
	assert.Equal(t, 3, got["limit"], "a left-out argument gets its declared default")
	_, err = spec.Call(t.Context(), map[string]any{"limit": float64(9)})
	require.NoError(t, err)
	assert.InDelta(t, 9.0, got["limit"], 0, "a given argument is kept")
	assert.Equal(t, 3, ParamDefaultInt("defaults_probe", "limit"))
	assert.Zero(t, ParamDefaultInt("defaults_probe", "q"))
	assert.Equal(t, 3, ParamDefaultInt(toolSearchLocal, argLimit), "search_local.yaml declares limit 3")
}

// init registers its tools from one read of the tools set (toolsAtStart) and
// lets go of it: a read after the start opens the set again, so it sees a tool
// that was installed or changed since.
func TestOpenToolYAML_AfterTheStart(t *testing.T) {
	spec, ok := LookupTool(toolBashExec)
	require.True(t, ok)
	assert.NotEmpty(t, spec.Parameters, "the tool registered at the start has the parameters of its YAML")

	// After init the read opens the set again, so it sees the set of now.
	data, err := openToolYAML(toolBashExec)
	require.NoError(t, err)
	assert.Contains(t, string(data), "description:")

	// With one set held, as during init, every read comes from that set.
	held := openToolYAML
	openToolYAML = toolReader(fstest.MapFS{"tools/held.yaml": {Data: []byte("description: from the held set\n")}})
	t.Cleanup(func() { openToolYAML = held })
	data, err = openToolYAML("held")
	require.NoError(t, err)
	assert.Equal(t, "description: from the held set\n", string(data))
	assert.Equal(t, "from the held set", loadToolSpec("held", "fallback", BashExec).Description)
	_, err = openToolYAML(toolBashExec)
	require.Error(t, err, "the held set has no other tool")
}
