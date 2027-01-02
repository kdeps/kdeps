// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
	"github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	executorExec "github.com/kdeps/kdeps/v3/pkg/executor/exec"
	executorHTTP "github.com/kdeps/kdeps/v3/pkg/executor/http"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
	executorPython "github.com/kdeps/kdeps/v3/pkg/executor/python"
	httppkg "github.com/kdeps/kdeps/v3/pkg/infra/http"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

var tryItCurl = regexp.MustCompile(`curl -X (\w+) http://[^/\s]+(\S+) \\[\s\S]*?-d '([^']*)'`)

// writeModelReply answers as a model server does: in parts when the request
// asks for a stream, and as one JSON object when it does not.
func writeModelReply(w stdhttp.ResponseWriter, request []byte, text string) {
	var req struct {
		Stream bool `json:"stream"`
	}
	_ = json.Unmarshal(request, &req)
	reply, _ := json.Marshal(text)
	if req.Stream {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, `data: {"choices":[{"index":0,"delta":{"role":"assistant","content":`+
			string(reply)+"}}]}\n\n"+`data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`+
			"\n\ndata: [DONE]\n\n")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":`+
		string(reply)+`},"finish_reason":"stop"}]}`)
}

// TestGoldenPath_TryItAnswers: for each template that serves an API, kdeps
// new writes a project, TryIt prints a curl command, and that exact request
// gets a 200 answer from a server built from the project.
func TestGoldenPath_TryItAnswers(t *testing.T) {
	model := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		raw, _ := io.ReadAll(r.Body)
		writeModelReply(w, raw, "MOCK REPLY")
	}))
	defer model.Close()

	for tpl, want := range map[string]string{"api-service": "MOCK REPLY", "sql-agent": "ada"} {
		t.Run(tpl, func(t *testing.T) {
			ts, m := tryItServer(t, tpl, model.URL)
			code, body := tryItSend(t, ts.URL, m, m[2])
			assert.Equal(t, stdhttp.StatusOK, code, body)
			assert.Contains(t, body, want)
		})
	}
}

// tryItPowerShell is the Try it command in PowerShell: the body on stdin.
var tryItPowerShell = regexp.MustCompile("'([^']*)' \\| curl\\.exe -X (\\w+) http://[^/\\s]+(\\S+) `")

// TestGoldenPath_TryItNoShell: a terminal with no SHELL and no MSYSTEM gets
// PowerShell on Windows and the POSIX form elsewhere. The command names
// curl.exe and $env: on Windows, and its request answers on each system.
func TestGoldenPath_TryItNoShell(t *testing.T) {
	model := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		raw, _ := io.ReadAll(r.Body)
		writeModelReply(w, raw, "MOCK REPLY")
	}))
	defer model.Close()
	ts, _ := tryItServer(t, "api-service", model.URL)
	t.Setenv("SHELL", "")
	wf, err := yaml.NewParser(nil, expression.NewParser()).ParseWorkflow(filepath.Join("p", "workflow.yaml"))
	require.NoError(t, err)
	text := cmd.TryIt(wf, "0.0.0.0:16395")

	var m []string
	if runtime.GOOS == "windows" {
		assert.Contains(t, text, `-H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN" `+"`")
		p := tryItPowerShell.FindStringSubmatch(text)
		require.Len(t, p, 4, text)
		m = []string{p[2], p[3], p[1]}
	} else {
		assert.Contains(t, text, `-H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \`)
		m = tryItCurl.FindStringSubmatch(text)
		require.Len(t, m, 4, text)
		m = m[1:]
	}
	assert.Equal(t, `{"q":"Hello!"}`, m[2])
	code, body := tryItSend(t, ts.URL, m, m[2])
	assert.Equal(t, stdhttp.StatusOK, code, body)
	assert.Contains(t, body, "MOCK REPLY")
}

// TestGoldenPath_ParallelTryItKeepsEachAnswer: a served project gets
// overlapping requests. Each answer has its own input, never the input of
// another request (#1891). Run with -race.
func TestGoldenPath_ParallelTryItKeepsEachAnswer(t *testing.T) {
	// The model echoes the last user message after a delay, so the runs overlap.
	model := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &req)
		last := ""
		for _, msg := range req.Messages {
			if msg.Role == "user" {
				last = msg.Content
			}
		}
		time.Sleep(50 * time.Millisecond)
		writeModelReply(w, raw, "ECHO "+last)
	}))
	defer model.Close()

	const n = 16
	cases := map[string]func(i int) (body, want, notWant string){
		"api-service": func(i int) (string, string, string) {
			q := fmt.Sprintf("question-%02d", i)
			return `{"q":"` + q + `"}`, "ECHO " + q, ""
		},
		"sql-agent": func(i int) (string, string, string) {
			if i%2 == 0 {
				return `{"status":"active"}`, "ada", "bob"
			}
			return `{"status":"pending"}`, "bob", "ada"
		},
	}
	for tpl, input := range cases {
		t.Run(tpl, func(t *testing.T) {
			ts, m := tryItServer(t, tpl, model.URL)
			var wg sync.WaitGroup
			for i := range n {
				wg.Go(func() {
					body, want, notWant := input(i)
					code, got := tryItSend(t, ts.URL, m, body)
					assert.Equal(t, stdhttp.StatusOK, code, got)
					assert.Contains(t, got, want, "request %d", i)
					if notWant != "" {
						assert.NotContains(t, got, notWant, "request %d has another answer", i)
					}
				})
			}
			wg.Wait()
		})
	}
}

// tryItServer writes a project from tpl with kdeps new and serves it. It
// returns the server and the parts of the printed Try it command: method,
// path and body.
func tryItServer(t *testing.T, tpl, modelURL string) (*httptest.Server, []string) {
	t.Helper()
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Setenv("KDEPS_LLM_OVERRIDE_URL", modelURL)
	t.Setenv("SHELL", "/bin/bash") // the POSIX form; TestGoldenPath_TryItNoShell covers the others
	t.Setenv("MSYSTEM", "")
	require.NoError(t, runRoot(t, "new", "p", "--template", tpl))
	dir, err := filepath.Abs("p")
	require.NoError(t, err)
	t.Setenv("KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION", "") // sql-agent has its own database

	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	wf, err := yaml.NewParser(sv, expression.NewParser()).ParseWorkflow(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)

	text := cmd.TryIt(wf, "0.0.0.0:16395")
	assert.Contains(t, text, "http://localhost:16395/")
	assert.NotContains(t, text, "tok", "the printed command never shows the token")
	m := tryItCurl.FindStringSubmatch(text)
	require.Len(t, m, 4, text)

	engine := executor.NewEngine(context.Background(), slog.Default())
	registry := executor.NewRegistry()
	registry.SetExecExecutor(executorExec.NewAdapter())
	registry.SetHTTPExecutor(executorHTTP.NewAdapter())
	registry.SetPythonExecutor(executorPython.NewAdapter())
	registry.SetLLMExecutor(executorLLM.NewAdapter(t.Context(), modelURL))
	engine.SetRegistry(registry)
	installLoopRunner(t, registry)
	srv, err := httppkg.NewServer(wf, &cmd.RequestContextAdapter{Engine: engine}, slog.Default())
	require.NoError(t, err)
	srv.SetupRoutes()
	ts := httptest.NewServer(httppkg.DebugModeMiddleware(true)(srv.Router.ServeHTTP))
	t.Cleanup(ts.Close)
	return ts, m[1:]
}

// installLoopRunner does what kdeps run does for a chat with loop:, which the
// api-service template has.
func installLoopRunner(t *testing.T, registry *executor.Registry) {
	t.Helper()
	executorLLM.SetLoopRunner(agent.LoopResourceRunner(func() *executor.Engine {
		engine := executor.NewEngine(context.Background(), slog.Default())
		engine.SetRegistry(registry)
		return engine
	}, agent.NewSessionStore(t.TempDir())))
}

// tryItSend sends the Try it request with body and returns the status and
// body. It is safe in a goroutine: it reports an error, it does not stop t.
func tryItSend(t *testing.T, base string, m []string, body string) (int, string) {
	t.Helper()
	req, err := stdhttp.NewRequestWithContext(t.Context(), m[0], base+m[1], strings.NewReader(body))
	if !assert.NoError(t, err) {
		return 0, ""
	}
	req.Header.Set("Authorization", "Bearer tok")
	req.Header.Set("Content-Type", "application/json")
	resp, err := stdhttp.DefaultClient.Do(req)
	if !assert.NoError(t, err) {
		return 0, ""
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// TestGoldenPath_NewProjectPage: a new project serves its page with no token
// and with no secret in it. The page calls the printed Try it route, and that
// route still refuses a request with no token.
func TestGoldenPath_NewProjectPage(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Setenv("SHELL", "/bin/bash")
	t.Setenv("MSYSTEM", "")
	require.NoError(t, runRoot(t, "new", "p"))
	dir, err := filepath.Abs("p")
	require.NoError(t, err)
	path := filepath.Join(dir, "workflow.yaml")
	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	wf, err := yaml.NewParser(sv, expression.NewParser()).ParseWorkflow(path)
	require.NoError(t, err)
	m := tryItCurl.FindStringSubmatch(cmd.TryIt(wf, "0.0.0.0:16395"))
	require.Len(t, m, 4)

	raw, err := os.ReadFile(filepath.Join(dir, "public", "index.html"))
	require.NoError(t, err)
	page := string(raw)
	assert.Contains(t, page, "<title>p</title>", "the page has the project name")
	assert.NotContains(t, page, "{{", "every template tag is rendered")
	assert.Contains(t, page, "fetch('"+m[2]+"'", "the page calls the Try it route")
	assert.Contains(t, page, "kdeps config --token", "the page says where the token is")
	response, err := os.ReadFile(filepath.Join(dir, "resources", "response.yaml"))
	require.NoError(t, err)
	assert.Contains(t, page, "body.data.answer")
	// The answer is shown as Markdown, by elements that the page makes itself:
	// nothing from a model is ever read as HTML.
	assert.Contains(t, page, "showAnswer(body.data.answer)")
	assert.Contains(t, page, "function renderMarkdown(text, box)")
	for _, unsafe := range []string{"innerHTML", "outerHTML", "insertAdjacentHTML", "document.write", "eval("} {
		assert.NotContains(t, page, unsafe, "the page must not read text as HTML or code")
	}
	assert.Contains(t, string(response), "\n    answer: ", "the response has the field that the page reads")

	// The page says when PyBot answered: the response names the model of the chat step.
	assert.Contains(t, string(response), "\n    model: get('llm').model\n")
	llm, err := os.ReadFile(filepath.Join(dir, "resources", "llm.yaml"))
	require.NoError(t, err)
	assert.Contains(t, string(llm), "\n    name: pybot\n")
	assert.Contains(t, page, "body.data.model !== 'pybot'")
	assert.Contains(t, page, "kdeps model llama3.2")

	require.NotNil(t, wf.Settings.WebServer)
	require.Len(t, wf.Settings.WebServer.Routes, 1)
	assert.Equal(t, "/", wf.Settings.WebServer.Routes[0].Path)

	exec := &failingExecutor{}
	srv, err := httppkg.NewServer(wf, exec, slog.Default())
	require.NoError(t, err)
	handler, err := srv.Handler(false)
	require.NoError(t, err)
	ts := httptest.NewServer(handler)
	defer ts.Close()
	req, err := stdhttp.NewRequestWithContext(t.Context(), m[1], ts.URL+m[2], strings.NewReader(m[3]))
	require.NoError(t, err)
	resp, err := stdhttp.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, stdhttp.StatusUnauthorized, resp.StatusCode, "the API route still needs the token")
	assert.Empty(t, exec.seenID, "no step runs without the token")
}

type failingExecutor struct{ seenID string }

func (f *failingExecutor) Execute(_ *domain.Workflow, req interface{}) (interface{}, error) {
	f.seenID = req.(*httppkg.RequestContext).ID
	return nil, errors.New("llm call failed")
}

// TestGoldenPath_FailedTryItNamesItsRequestID: without --dev, a failed Try it
// request answers a 500 with a requestID only. The server log line for the
// failure names the same ID, so the user can find the cause.
func TestGoldenPath_FailedTryItNamesItsRequestID(t *testing.T) {
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("DEBUG", "")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	require.NoError(t, runRoot(t, "new", "p", "--template", "api-service"))
	dir, err := filepath.Abs("p")
	require.NoError(t, err)
	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	wf, err := yaml.NewParser(sv, expression.NewParser()).ParseWorkflow(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)
	m := tryItCurl.FindStringSubmatch(cmd.TryIt(wf, "0.0.0.0:16395"))
	require.Len(t, m, 4)

	exec := &failingExecutor{}
	var logs strings.Builder
	srv, err := httppkg.NewServer(wf, exec, slog.New(slog.NewTextHandler(&logs, nil)))
	require.NoError(t, err)
	handler, err := srv.Handler(false)
	require.NoError(t, err)
	ts := httptest.NewServer(handler)
	defer ts.Close()

	req, err := stdhttp.NewRequestWithContext(t.Context(), m[1], ts.URL+m[2], strings.NewReader(m[3]))
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer tok")
	req.Header.Set("Content-Type", "application/json")
	resp, err := stdhttp.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Meta struct {
			RequestID string `json:"requestID"`
		} `json:"meta"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	assert.Equal(t, stdhttp.StatusInternalServerError, resp.StatusCode)
	assert.Equal(t, "Internal server error", body.Error.Message)
	id := body.Meta.RequestID
	require.NotEmpty(t, id)
	assert.Equal(t, id, resp.Header.Get("X-Request-ID"))
	assert.Equal(t, id, exec.seenID)
	assert.Contains(t, logs.String(), "request_id="+id)
	assert.Contains(t, logs.String(), `error="llm call failed"`)
}

// TestGoldenPath_EditLoop: the edits a user makes after the first answer,
// each followed by a reload of the served project: add a step, rename the
// route, then delete a step that another step still requires. The last
// edit is refused, and the last good workflow keeps answering.
func TestGoldenPath_EditLoop(t *testing.T) {
	model := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		raw, _ := io.ReadAll(r.Body)
		writeModelReply(w, raw, "MOCK REPLY")
	}))
	defer model.Close()
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	t.Setenv("KDEPS_MANAGEMENT_TOKEN", "mgmt")
	t.Setenv("KDEPS_LLM_OVERRIDE_URL", model.URL)
	require.NoError(t, runRoot(t, "new", "p"))
	dir, err := filepath.Abs("p")
	require.NoError(t, err)
	path := filepath.Join(dir, "workflow.yaml")

	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	parser := yaml.NewParser(sv, expression.NewParser())
	wf, err := parser.ParseWorkflow(path)
	require.NoError(t, err)
	engine := executor.NewEngine(context.Background(), slog.Default())
	registry := executor.NewRegistry()
	registry.SetLLMExecutor(executorLLM.NewAdapter(t.Context(), model.URL))
	engine.SetRegistry(registry)
	installLoopRunner(t, registry)
	srv, err := httppkg.NewServer(wf, &cmd.RequestContextAdapter{Engine: engine}, slog.Default())
	require.NoError(t, err)
	srv.SetWorkflowPath(path)
	srv.SetParser(parser)
	h, err := srv.Handler(true)
	require.NoError(t, err)
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	ask := func(route string) (int, string) {
		return tryItSend(t, ts.URL, []string{"POST", route}, `{"q":"Hello!"}`)
	}
	reload := func() (int, string) {
		req, reqErr := stdhttp.NewRequestWithContext(t.Context(), "POST", ts.URL+"/_kdeps/reload", nil)
		require.NoError(t, reqErr)
		req.Header.Set("Authorization", "Bearer mgmt")
		resp, doErr := stdhttp.DefaultClient.Do(req)
		require.NoError(t, doErr)
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}
	edit := func(file, from, to string) {
		p := filepath.Join(dir, file)
		raw, readErr := os.ReadFile(p)
		require.NoError(t, readErr)
		require.Contains(t, string(raw), from, file)
		require.NoError(t, os.WriteFile(p, []byte(strings.Replace(string(raw), from, to, 1)), 0o600))
	}

	code, body := ask("/api/v1/chat")
	require.Equal(t, stdhttp.StatusOK, code, body)

	// Add a step: a second chat step that the response also requires.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "resources", "title.yaml"), []byte(
		"actionId: title\nname: Title\nchat:\n  model:\n    name: pybot\n  context:\n    role: user\n"+
			"    prompt: \"A title for: {{ get('q') }}\"\n"), 0o600))
	edit("resources/response.yaml", "    - llm\n", "    - llm\n    - title\n")
	edit("resources/response.yaml", "    answer: get('llm').message.content",
		"    answer: get('llm').message.content\n    title: get('title').message.content")
	code, body = reload()
	require.Equal(t, stdhttp.StatusOK, code, body)
	code, body = ask("/api/v1/chat")
	assert.Equal(t, stdhttp.StatusOK, code, body)
	assert.Contains(t, body, `"title":"MOCK REPLY"`, "the new step answers")

	// Rename the route.
	for _, f := range []string{"workflow.yaml", "resources/llm.yaml", "resources/response.yaml"} {
		edit(f, "/api/v1/chat", "/api/v1/talk")
	}
	code, body = reload()
	require.Equal(t, stdhttp.StatusOK, code, body)
	code, body = ask("/api/v1/talk")
	assert.Equal(t, stdhttp.StatusOK, code, body)
	code, _ = ask("/api/v1/chat")
	assert.Equal(t, stdhttp.StatusNotFound, code, "the old route is gone")

	// Delete a step that the response still requires: refused, last good kept.
	require.NoError(t, os.Remove(filepath.Join(dir, "resources", "title.yaml")))
	code, body = reload()
	assert.Equal(t, stdhttp.StatusUnprocessableEntity, code, body)
	assert.Contains(t, body, "invalid workflow, the previous one is still served")
	assert.Contains(t, body, "depends on unknown resource 'title'")
	code, body = ask("/api/v1/talk")
	assert.Equal(t, stdhttp.StatusOK, code, body)
	assert.Contains(t, body, `"title":"MOCK REPLY"`, "the last good workflow answers")
}
