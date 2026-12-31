// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/infra/http"
)

func tryItHome(t *testing.T, cfg string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	path := filepath.Join(home, ".kdeps", "config.yaml")
	t.Setenv("KDEPS_CONFIG_PATH", path)
	if cfg != "" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(cfg), 0o600))
	}
}

// tryItWorkflow is a workflow that serves api, with the given resources.
func tryItWorkflow(api *domain.APIServerConfig, resources ...*domain.Resource) *domain.Workflow {
	w := &domain.Workflow{Resources: resources}
	w.Settings.APIServer = api
	return w
}

func TestPrintTryIt(t *testing.T) {
	tryItHome(t, "")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "from-shell")
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/api/v1/chat", Methods: []string{"post"}}}}

	out := captureStdout(t, func() { printTryIt(tryItWorkflow(api), "[::]:16395") })
	assert.Contains(t, out, "Try it:")
	assert.Contains(t, out, "curl -X POST http://localhost:16395/api/v1/chat")
	assert.Contains(t, out, `-H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"`)
	assert.Contains(t, out, `-d '{}'`)
	assert.NotContains(t, out, "from-shell")

	out = captureStdout(t, func() { printTryIt(tryItWorkflow(api), "0.0.0.0:8080") })
	assert.Contains(t, out, "http://localhost:8080/api/v1/chat")

	out = captureStdout(t, func() { printTryIt(tryItWorkflow(api), "10.0.0.5:8080") })
	assert.Contains(t, out, "http://10.0.0.5:8080/api/v1/chat")

	get := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/status", Methods: []string{"GET"}}}}
	out = captureStdout(t, func() { printTryIt(tryItWorkflow(get), "127.0.0.1:9") })
	assert.Contains(t, out, "curl -X GET http://127.0.0.1:9/status")
	assert.NotContains(t, out, "-d '{}'")

	noMethods := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/x"}}}
	out = captureStdout(t, func() { printTryIt(tryItWorkflow(noMethods), "127.0.0.1:9") })
	assert.Contains(t, out, "curl -X POST http://127.0.0.1:9/x")
}

// A public route needs no token, so the command has no Authorization header.
func TestTryIt_PublicRoute(t *testing.T) {
	tryItHome(t, "")
	api := &domain.APIServerConfig{Routes: []domain.Route{
		{Path: "/chat", Methods: []string{"POST"}, Public: true},
	}}
	onShell(t, "linux", "/bin/bash")
	assert.Equal(t, "\nTry it:\n"+
		"  curl -X POST http://localhost:16395/chat \\\n"+
		"    -H \"Content-Type: application/json\" -d '{}'\n",
		TryIt(tryItWorkflow(api), "0.0.0.0:16395"))
	onShell(t, "windows", "")
	assert.NotContains(t, TryIt(tryItWorkflow(api), "0.0.0.0:16395"), "Authorization")
}

// A workflow with a web page says where to open it.
func TestPrintTryIt_WebPages(t *testing.T) {
	w := tryItWorkflow(nil)
	w.Settings.WebServer = &domain.WebServerConfig{Routes: []domain.WebRoute{{Path: "/"}, {Path: "/docs"}}}
	out := captureStdout(t, func() { printTryIt(w, "0.0.0.0:16395") })
	assert.Equal(t, "\nOpen in a browser:\n  http://localhost:16395/\n  http://localhost:16395/docs\n", out)
	assert.Empty(t, webPages(w, "no-port"))

	// webServer.portNum next to an apiServer: the page is on its own port.
	w.Settings.APIServer = &domain.APIServerConfig{PortNum: 16395}
	w.Settings.WebServer.PortNum = 8080
	assert.Contains(t, webPages(w, "0.0.0.0:16395"), "http://localhost:8080/\n")
}

func TestServerURL_HTTPS(t *testing.T) {
	w := tryItWorkflow(nil)
	w.Settings.CertFile, w.Settings.KeyFile = "c.pem", "k.pem"
	assert.Equal(t, "https://localhost:8443", serverURL(w, "localhost", "8443"))
	assert.Equal(t, "https://localhost", serverURL(w, "localhost", "443"))
	w.Settings.CertFile, w.Settings.KeyFile = "", ""
	w.Settings.LetsEncrypt = &domain.LetsEncryptConfig{Domain: "api.example.com"}
	assert.Equal(t, "https://api.example.com", serverURL(w, "localhost", "443"))
}

func TestPrintTryIt_NothingToPrint(t *testing.T) {
	assert.Empty(t, captureStdout(t, func() { printTryIt(nil, "127.0.0.1:9") }))
	assert.Empty(t, captureStdout(t, func() { printTryIt(tryItWorkflow(nil), "127.0.0.1:9") }))
	assert.Empty(t, captureStdout(t, func() { printTryIt(tryItWorkflow(&domain.APIServerConfig{}), "127.0.0.1:9") }))
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/x"}}}
	assert.Empty(t, captureStdout(t, func() { printTryIt(tryItWorkflow(api), "no-port") }))
}

// The body fills every field that validations.required names on a resource
// of the route, so the printed command passes the validation.
func TestPrintTryIt_RequiredFields(t *testing.T) {
	tryItHome(t, "")
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/api/v1/chat", Methods: []string{"POST"}}}}
	onRoute := &domain.Resource{Validations: &domain.ValidationsConfig{
		Routes: []string{"/api/v1/chat"}, Required: []string{"q", "lang"},
	}}
	anyRoute := &domain.Resource{Validations: &domain.ValidationsConfig{Required: []string{"q", "user"}}}
	otherRoute := &domain.Resource{Validations: &domain.ValidationsConfig{
		Routes: []string{"/other"}, Required: []string{"secret"},
	}}
	out := captureStdout(t, func() {
		printTryIt(tryItWorkflow(api, onRoute, nil, &domain.Resource{}, anyRoute, otherRoute), "127.0.0.1:9")
	})
	assert.Contains(t, out, `-d '{"lang":"Hello!","q":"Hello!","user":"Hello!"}'`)
	assert.NotContains(t, out, "secret")
}

// A route with no required field gets the body of the first eval that calls it
// and expects success.
func TestPrintTryIt_EvalBody(t *testing.T) {
	tryItHome(t, "")
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/process", Methods: []string{"POST"}}}}
	eval := func(method, path string, status int, body any) domain.TestCase {
		return domain.TestCase{
			Request: domain.TestRequest{Method: method, Path: path, Body: body},
			Assert:  domain.TestAssert{Status: status},
		}
	}
	w := tryItWorkflow(api)
	w.Tests = []domain.TestCase{
		eval("GET", "/process", 200, map[string]any{"n": 1}),
		eval("POST", "/other", 200, map[string]any{"n": 2}),
		eval("POST", "/process", 400, map[string]any{"n": 3}),
		eval("POST", "/process", 200, nil),
		eval("POST", "/process", 200, map[string]any{"n": 5}),
		eval("POST", "/process", 200, map[string]any{"n": 6}),
	}
	out := captureStdout(t, func() { printTryIt(w, "127.0.0.1:9") })
	assert.Contains(t, out, `-d '{"n":5}'`)

	// The required fields of the route come first.
	w.Resources = []*domain.Resource{{Validations: &domain.ValidationsConfig{Required: []string{"q"}}}}
	out = captureStdout(t, func() { printTryIt(w, "127.0.0.1:9") })
	assert.Contains(t, out, `-d '{"q":"Hello!"}'`)
}

// A required field with an enum rule gets the first enum value, so the
// printed command passes the rule.
func TestPrintTryIt_EnumSample(t *testing.T) {
	tryItHome(t, "")
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/api/query", Methods: []string{"POST"}}}}
	res := &domain.Resource{Validations: &domain.ValidationsConfig{
		Routes:   []string{"/api/query"},
		Required: []string{"status", "q"},
		Rules: []domain.FieldRule{
			{Field: "status", Enum: []any{"active", "inactive"}},
			{Field: "limit", Enum: []any{10}},
		},
	}}
	out := captureStdout(t, func() { printTryIt(tryItWorkflow(api, res), "127.0.0.1:9") })
	assert.Contains(t, out, `-d '{"q":"Hello!","status":"active"}'`)
}

// A required field with a typed rule gets a value of that type: "Hello!" as a
// number answers 400.
func TestPrintTryIt_TypedSample(t *testing.T) {
	tryItHome(t, "")
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/convert", Methods: []string{"POST"}}}}
	res := &domain.Resource{Validations: &domain.ValidationsConfig{
		Required: []string{"value", "from", "ok", "tags", "opts", "site", "mail"},
		Rules: []domain.FieldRule{
			{Field: "value", Type: domain.FieldTypeNumber},
			{Field: "from", Type: domain.FieldTypeString},
			{Field: "ok", Type: domain.FieldTypeBoolean},
			{Field: "tags", Type: domain.FieldTypeArray},
			{Field: "opts", Type: domain.FieldTypeObject},
			{Field: "site", Type: domain.FieldTypeURL},
			{Field: "mail", Type: domain.FieldTypeEmail},
		},
	}}
	out := captureStdout(t, func() { printTryIt(tryItWorkflow(api, res), "127.0.0.1:9") })
	assert.Contains(t, out, `"value":1`)
	assert.Contains(t, out, `"from":"Hello!"`)
	assert.Contains(t, out, `"ok":true`)
	assert.Contains(t, out, `"tags":[]`)
	assert.Contains(t, out, `"opts":{}`)
	assert.Contains(t, out, `"site":"https://example.com"`)
	assert.Contains(t, out, `"mail":"you@example.com"`)
}

// A required field that names an address gets an address: "Hello!" as a url
// fails in the step that requests it.
func TestPrintTryIt_AddressSample(t *testing.T) {
	tryItHome(t, "")
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/summary", Methods: []string{"POST"}}}}
	res := &domain.Resource{Validations: &domain.ValidationsConfig{
		Required: []string{"url", "pageUrl", "email", "q"},
	}}
	out := captureStdout(t, func() { printTryIt(tryItWorkflow(api, res), "127.0.0.1:9") })
	assert.Contains(t, out,
		`-d '{"email":"you@example.com","pageUrl":"https://example.com","q":"Hello!","url":"https://example.com"}'`)
}

// A token saved in config.yaml is not in the user's shell: the command reads
// it with kdeps config --token, so it can be pasted, and never prints it.
func TestTryItToken_FromConfig(t *testing.T) {
	tryItHome(t, "api_auth_token: saved-secret\n")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "saved-secret") // config.yaml values are exported at load
	got := tryItToken()
	assert.Equal(t, "$(kdeps config --token)", got)
	assert.NotContains(t, got, "saved-secret")
}

// An installed shell asset older than the output form still names the file.
func TestTryItToken_FromConfigOldShellAsset(t *testing.T) {
	tryItHome(t, "api_auth_token: saved-secret\n")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "saved-secret")
	orig := readShellAsset
	t.Cleanup(func() { readShellAsset = orig })
	readShellAsset = func() ([]byte, error) {
		return []byte("pick:\n  - shell: posix\nshells:\n  posix:\n    var: \"${{ .Name }}\"\n"), nil
	}
	assert.Equal(t, "<api_auth_token in ~/.kdeps/config.yaml>", tryItToken())
}

func TestTryItToken_ShellOverridesConfig(t *testing.T) {
	tryItHome(t, "api_auth_token: saved-secret\n")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "other")
	assert.Equal(t, "$KDEPS_API_AUTH_TOKEN", tryItToken())
}

// With no token, kdeps run stops with the token error before the
// scale-to-zero front holds the port and starts a worker.
func TestExecuteWorkflowSteps_NoTokenStopsBeforeFront(t *testing.T) {
	tryItHome(t, "")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	t.Setenv(scaleDirectEnv, "")
	tmp := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(tmp, "resources"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "workflow.yaml"), []byte(`apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: front
  version: "1.0.0"
  targetActionId: a
deploy:
  apiServer:
    hostIp: "127.0.0.1"
    portNum: 18998
    routes:
      - path: /a
        methods: [GET]
`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(tmp, "resources", "a.yaml"),
		[]byte("actionId: a\nname: A\napiResponse:\n  success: true\n"), 0o644))
	orig := runScaleFrontFn
	t.Cleanup(func() { runScaleFrontFn = orig })
	called := false
	runScaleFrontFn = func(_ *cobra.Command, _ *domain.Workflow, _ string, _ []frontPort) error {
		called = true
		return nil
	}
	c := &cobra.Command{}
	c.SetContext(t.Context())
	c.Flags().Bool("debug", false, "")
	err := ExecuteWorkflowStepsWithFlags(c, filepath.Join(tmp, "workflow.yaml"), &RunFlags{})
	require.ErrorContains(t, err, "KDEPS_API_AUTH_TOKEN")
	assert.False(t, called, "the front must not start without a token")
}

// The link opens the page signed in and never has the token. Another host and
// a page that does not sign in get none.
func TestSignInLink(t *testing.T) {
	t.Setenv("KDEPS_API_AUTH_TOKEN", "secret-token")
	w := tryItWorkflow(&domain.APIServerConfig{Routes: []domain.Route{{Path: "/x"}}})
	w.Settings.WebServer = &domain.WebServerConfig{Routes: []domain.WebRoute{
		{Path: "/", ServerType: "static", PublicPath: "."},
	}}
	server, err := http.NewServer(w, nil, slog.Default())
	require.NoError(t, err)
	web, err := http.NewWebServer(w, slog.Default())
	require.NoError(t, err)
	web.WorkflowDir = t.TempDir()
	assert.Empty(t, signInLink(server, web, w, "0.0.0.0:16395"), "no page")
	require.NoError(t, os.WriteFile(filepath.Join(web.WorkflowDir, "index.html"), []byte(http.SignInPath), 0o600))

	link := signInLink(server, web, w, "0.0.0.0:16395")
	assert.Regexp(t, `\n  http://localhost:16395/#code=[0-9a-f]{32}\n$`, link)
	assert.NotContains(t, link, "secret-token")
	assert.Empty(t, signInLink(server, web, w, "10.0.0.5:16395"), "not this computer")
	assert.Empty(t, signInLink(server, web, w, "no-port"))
	w.Settings.CertFile, w.Settings.KeyFile = "c.pem", "k.pem"
	assert.Contains(t, signInLink(server, web, w, "127.0.0.1:443"), "https://127.0.0.1:443/#code=")
	t.Setenv("KDEPS_API_AUTH_TOKEN", "")
	assert.Empty(t, signInLink(server, web, w, "127.0.0.1:1"), "no token")
}
