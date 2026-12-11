// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/cmd"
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

// TestGoldenPath_TryItAnswers: for each template that serves an API, kdeps
// new writes a project, TryIt prints a curl command, and that exact request
// gets a 200 answer from a server built from the project.
func TestGoldenPath_TryItAnswers(t *testing.T) {
	model := httptest.NewServer(stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		_, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"MOCK REPLY"},`+
			`"finish_reason":"stop"}]}`)
	}))
	defer model.Close()

	for tpl, want := range map[string]string{"api-service": "MOCK REPLY", "sql-agent": "ada"} {
		t.Run(tpl, func(t *testing.T) {
			rootEntryEnv(t)
			t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
			t.Setenv("KDEPS_ASSETS_URL", "off")
			t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
			t.Setenv("KDEPS_LLM_OVERRIDE_URL", model.URL)
			require.NoError(t, runRoot(t, "new", "p", "--template", tpl))
			dir, err := filepath.Abs("p")
			require.NoError(t, err)
			if tpl == "sql-agent" {
				db := filepath.Join(dir, "app.db")
				conn, openErr := sql.Open("sqlite3", db)
				require.NoError(t, openErr)
				_, execErr := conn.ExecContext(t.Context(), "create table users(id integer, name text, status text);"+
					"insert into users values(1,'ada','active'),(2,'bob','pending')")
				require.NoError(t, execErr)
				require.NoError(t, conn.Close())
				t.Setenv("KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION", "sqlite://"+db)
			}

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
			registry.SetLLMExecutor(executorLLM.NewAdapter(t.Context(), model.URL))
			engine.SetRegistry(registry)
			srv, err := httppkg.NewServer(wf, &cmd.RequestContextAdapter{Engine: engine}, slog.Default())
			require.NoError(t, err)
			srv.SetupRoutes()
			ts := httptest.NewServer(httppkg.DebugModeMiddleware(true)(srv.Router.ServeHTTP))
			defer ts.Close()

			req, err := stdhttp.NewRequestWithContext(t.Context(), m[1], ts.URL+m[2], strings.NewReader(m[3]))
			require.NoError(t, err)
			req.Header.Set("Authorization", "Bearer tok")
			req.Header.Set("Content-Type", "application/json")
			resp, err := stdhttp.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			assert.Equal(t, stdhttp.StatusOK, resp.StatusCode, string(body))
			assert.Contains(t, string(body), want)
		})
	}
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
