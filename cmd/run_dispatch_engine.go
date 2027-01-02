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

package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	stdhttp "net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	agentMemory "github.com/kdeps/kdeps/v3/pkg/agent"
	"github.com/kdeps/kdeps/v3/pkg/config"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	executorEmbedding "github.com/kdeps/kdeps/v3/pkg/executor/embedding"
	executorExec "github.com/kdeps/kdeps/v3/pkg/executor/exec"
	executorHTTP "github.com/kdeps/kdeps/v3/pkg/executor/http"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
	executorLoader "github.com/kdeps/kdeps/v3/pkg/executor/loader"
	executorPython "github.com/kdeps/kdeps/v3/pkg/executor/python"
	executorSearchLocal "github.com/kdeps/kdeps/v3/pkg/executor/searchlocal"
	executorVectorStore "github.com/kdeps/kdeps/v3/pkg/executor/vectorstore"
	"github.com/kdeps/kdeps/v3/pkg/formpage"
	"github.com/kdeps/kdeps/v3/pkg/infra/http"
	"github.com/kdeps/kdeps/v3/pkg/infra/logging"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// printRoutesTo writes the API routes to w.
func printRoutesTo(w io.Writer, serverConfig *domain.APIServerConfig) {
	kdeps_debug.Log("enter: printRoutesTo")
	fmt.Fprintln(w, "\nRoutes:")
	if serverConfig != nil {
		for _, route := range serverConfig.Routes {
			methods := route.Methods
			if len(methods) == 0 {
				methods = domain.StandardHTTPMethods()
			}
			for _, method := range methods {
				fmt.Fprintf(w, "  %s %s\n", method, route.Path)
			}
		}
	}
}

// printTryIt prints the TryIt text, its kdeps ask command and the web pages, if any.
func printTryIt(workflow *domain.Workflow, addr string) {
	fmt.Fprint(
		os.Stdout,
		TryIt(workflow, addr)+tryAsk(workflow, addr)+mcpAddress(workflow, addr)+webPages(workflow, addr),
	)
}

// mcpAddress is where MCP clients call the server, or "" without apiServer.mcp.
func mcpAddress(workflow *domain.Workflow, addr string) string {
	if workflow == nil || workflow.Settings.APIServer == nil || workflow.Settings.APIServer.MCP == nil {
		return ""
	}
	host, port, err := callAddress(addr)
	if err != nil {
		return ""
	}
	path := workflow.Settings.APIServer.MCP.PathOrDefault()
	return "\nMCP address, for an app that connects over HTTP:\n  " + serverURL(workflow, host, port) + path + "\n"
}

// webPages lists the address of each webServer route, on the host of addr, or
// "" when the workflow serves no web route.
func webPages(workflow *domain.Workflow, addr string) string {
	if workflow == nil || workflow.Settings.WebServer == nil || len(workflow.Settings.WebServer.Routes) == 0 {
		return ""
	}
	host, port, err := callAddress(addr)
	if err != nil {
		return ""
	}
	if workflow.Settings.HasDistinctWebPort() {
		port = strconv.Itoa(workflow.Settings.GetWebPortNum())
	}
	var b strings.Builder
	b.WriteString("\nOpen in a browser:\n")
	for _, route := range workflow.Settings.WebServer.Routes {
		b.WriteString("  " + serverURL(workflow, host, port) + route.Path + "\n")
	}
	return b.String()
}

// signInLink is a link that opens the project's page signed in, or "" for a page
// that has no sign-in or is not on this computer.
func signInLink(server *http.Server, web *http.WebServer, workflow *domain.Workflow, addr string) string {
	host, port, err := callAddress(addr)
	if err != nil || !executorLLM.IsLoopbackHost(host) {
		return ""
	}
	page := web.SignInPage()
	if page == "" {
		return ""
	}
	code, err := server.OfferSignIn()
	if err != nil {
		return ""
	}
	scheme := "http://"
	if workflow.Settings.ServesHTTPS() {
		scheme = "https://"
	}
	return "\n" + notices.Text("run.signin", "link", scheme+net.JoinHostPort(host, port)+page+"#code="+code) + "\n"
}

// callAddress splits the bind address addr into the host and port the user
// calls: a wildcard or empty bind host is localhost.
func callAddress(addr string) (string, string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", "", err
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "localhost"
	}
	return host, port, nil
}

// serverURL is the address of the workflow's server. A Let's Encrypt
// certificate is only good for its own domain, so that replaces localhost.
func serverURL(workflow *domain.Workflow, host, port string) string {
	settings := &workflow.Settings
	if !settings.ServesHTTPS() {
		return "http://" + net.JoinHostPort(host, port)
	}
	if hosts := settings.LetsEncrypt.Hosts(); len(hosts) > 0 && settings.CertFile == "" && host == "localhost" {
		host = hosts[0]
	}
	if port == "443" {
		return "https://" + host
	}
	return "https://" + net.JoinHostPort(host, port)
}

// TryIt returns the "Try it" curl command for the first API route, on the
// address the user calls, or "" when the workflow serves no route. A
// wildcard or empty bind host prints as localhost.
func TryIt(workflow *domain.Workflow, addr string) string {
	if workflow == nil {
		return ""
	}
	serverConfig := workflow.Settings.APIServer
	if serverConfig == nil || len(serverConfig.Routes) == 0 {
		return ""
	}
	host, port, err := callAddress(addr)
	if err != nil {
		return ""
	}
	command := tryItAt(workflow, serverURL(workflow, host, port), tryItToken)
	if command == "" {
		return ""
	}
	return "\nTry it:\n" + command
}

// tryItAt is the command of TryIt for the server at base, with two spaces
// before each line.
func tryItAt(workflow *domain.Workflow, base string, token func() string) string {
	serverConfig := workflow.Settings.APIServer
	route := serverConfig.Routes[0]
	method := "POST"
	if len(route.Methods) > 0 {
		method = strings.ToUpper(route.Methods[0])
	}
	data := shellRequestData{
		Method: method,
		URL:    base + route.Path,
	}
	if !route.Public {
		data.Token = token()
	}
	if method != "GET" && method != "HEAD" && method != "DELETE" {
		data.Body = tryItBody(workflow.Resources, route.Path)
		if data.Body == emptyBody {
			data.Body = evalBody(workflow.Tests, method, route.Path)
		}
	}
	files := routeUploads(workflow, method, route.Path)
	if len(files) > 0 {
		data.Body = "" // a file goes in a form, not in JSON
	}
	command := shellRequest(data)
	if command == "" {
		return ""
	}
	if len(files) > 0 {
		command += formFields(workflow.Resources, route.Path, files)
	}
	var b strings.Builder
	for _, line := range strings.Split(command, "\n") {
		b.WriteString("  " + line + "\n")
	}
	return b.String()
}

// routeUploads are the fields in which a route takes a file.
func routeUploads(workflow *domain.Workflow, method, path string) []formpage.Field {
	var files []formpage.Field
	for _, form := range validator.Forms(workflow) {
		if form.Method != method || form.Path != path {
			continue
		}
		for _, field := range form.Fields {
			if field.Kind == formpage.KindFile {
				files = append(files, field)
			}
		}
	}
	return files
}

// formFields is the end of a curl command that sends the required fields and
// the files of a route as a form. It is on the last line of the command: each
// shell has its own way to go on to a next line.
func formFields(resources []*domain.Resource, path string, files []formpage.Field) string {
	var body map[string]any
	_ = json.Unmarshal([]byte(tryItBody(resources, path)), &body) // it is the JSON that tryItBody made
	for _, file := range files {
		delete(body, file.Name)
	}
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(body)) {
		fmt.Fprintf(&b, " -F '%s=%v'", name, body[name])
	}
	for _, file := range files {
		ending := ".pdf"
		for _, kind := range slices.Backward(file.Accept) {
			if group, _, isMime := strings.Cut(kind, "/"); !isMime {
				ending = kind
			} else if group == "image" {
				ending = ".png"
			}
		}
		fmt.Fprintf(&b, " -F '%s=@your-file%s'", file.Name, ending)
	}
	return b.String()
}

// tryItSample is the sample value of a required field with no enum. A field
// that names an address gets an address, so that the printed command does
// not fail in the step that reads it.
func tryItSample(field string) string {
	name := strings.ToLower(field)
	switch {
	case strings.HasSuffix(name, "url"):
		return "https://example.com"
	case strings.HasSuffix(name, "email"):
		return "you@example.com"
	default:
		return "Hello!"
	}
}

// tryItBody is a JSON body with every field that validations.required names
// on a resource of the route. A field gets the first value of its rule's
// enum, else a sample string, so the printed command passes the validation
// instead of a 400 error.
func tryItBody(resources []*domain.Resource, path string) string {
	var fields []string
	samples := map[string]any{}
	for _, r := range resources {
		if r != nil && r.Validations != nil &&
			(len(r.Validations.Routes) == 0 || slices.Contains(r.Validations.Routes, path)) {
			fields = tryItFields(r.Validations, fields, samples)
		}
	}
	body := make(map[string]any, len(fields))
	for _, f := range fields {
		body[f] = tryItSample(f)
		if sample, ok := samples[f]; ok {
			body[f] = sample
		}
	}
	out, err := json.Marshal(body)
	if err != nil {
		return emptyBody
	}
	return string(out)
}

// emptyBody is the JSON body of a request with no fields.
const emptyBody = "{}"

// evalBody is the JSON body of the first eval that calls the route and expects
// success, or emptyBody. A route with no required field still gets a request
// that shows what it does: the author wrote it for kdeps test.
func evalBody(evals []domain.TestCase, method, path string) string {
	for _, tc := range evals {
		if tc.Request.Path != path || !strings.EqualFold(tc.Request.Method, method) ||
			tc.Request.Body == nil || tc.Assert.Status >= stdhttp.StatusMultipleChoices {
			continue
		}
		if out, err := json.Marshal(tc.Request.Body); err == nil {
			return string(out)
		}
	}
	return emptyBody
}

// tryItFields adds the required fields of v to fields, and the first enum
// value of each rule to samples.
func tryItFields(v *domain.ValidationsConfig, fields []string, samples map[string]any) []string {
	for _, f := range v.Required {
		if !slices.Contains(fields, f) {
			fields = append(fields, f)
		}
	}
	for _, rule := range v.Rules {
		if _, seen := samples[rule.Field]; seen {
			continue
		}
		if len(rule.Enum) > 0 {
			samples[rule.Field] = rule.Enum[0]
		} else if sample, typed := tryItTyped(rule.Type); typed {
			samples[rule.Field] = sample
		}
	}
	return fields
}

// tryItTyped is the sample value of a field whose rule has a type that is not
// text, so that the printed command passes the type check.
func tryItTyped(t domain.FieldType) (any, bool) {
	switch t {
	case domain.FieldTypeInteger, domain.FieldTypeNumber:
		return 1, true
	case domain.FieldTypeBoolean:
		return true, true
	case domain.FieldTypeEmail:
		return "you@example.com", true
	case domain.FieldTypeURL:
		return "https://example.com", true
	case domain.FieldTypeArray:
		return []any{}, true
	case domain.FieldTypeObject:
		return map[string]any{}, true
	case domain.FieldTypeString, domain.FieldTypeUUID, domain.FieldTypeDate,
		domain.FieldTypePhone, domain.FieldTypeIBAN, domain.FieldTypeFile:
		return nil, false // text: the sample of tryItSample
	default:
		return nil, false
	}
}

// tryItToken is the token text of the printed curl command. A token from
// config.yaml is not in the user's shell, so the command reads it with
// kdeps config --token and can be pasted as it is. The command never shows
// the token itself.
func tryItToken() string {
	agentName := config.ActiveAgent()
	if cfg, err := config.LoadStructWithAgent(agentName); err == nil && cfg.APIAuthToken != "" &&
		os.Getenv("KDEPS_API_AUTH_TOKEN") == cfg.APIAuthToken {
		command := tokenCommand()
		if ok, _ := config.HasAgentProfile(agentName); ok && packedProgram() == "" {
			command += " --agent " + agentName
		}
		if out := shellOutput(command); out != "" {
			return out
		}
		return "<api_auth_token in ~/.kdeps/config.yaml>"
	}
	return shellVar("KDEPS_API_AUTH_TOKEN")
}

func setupEngine(_ *domain.Workflow, debugMode bool) *executor.Engine {
	return setupEngineAt(slog.LevelInfo, debugMode)
}

// setupEngineAt is setupEngine logging from level up (debug when debugMode).
func setupEngineAt(level slog.Level, debugMode bool) *executor.Engine {
	kdeps_debug.Log("enter: setupEngine")
	logger := logging.NewLoggerAt(level, debugMode)
	engine := executor.NewEngine(serverRunsRoot(), logger)
	engine.SetDebugMode(debugMode)
	// One log line for each run. --verbose has the lines of each step.
	engine.SetQuietSteps(!kdepslog.Detailed(serverRunsRoot()))
	engine.SetRegistry(newExecutorRegistry(serverRunsRoot()))
	engine.SetAgentMemoryStore(NewMemoryStoreAdapter(nil))
	giveAgents(engine)
	// chat resources with a loop: block run the agent loop, each request on
	// an engine of its own.
	chats := agentMemory.NewSessionStore("")
	executorLLM.SetLoopRunner(agentMemory.LoopResourceRunner(func() *executor.Engine {
		return newLoopEngine(logger, debugMode)
	}, chats))
	// A request may name a prompt or a skill. The rendered text becomes message.
	// API, MCP, and A2A all call Execute, so this one hook covers them.
	executor.SetChatForgetter(chats.ForgetChat)
	executor.SetTaskExpander(agentMemory.ExpandTaskBody)
	engine.SetSkillText(agentMemory.SkillText)
	return engine
}

// newLoopEngine is the engine of one agent loop.
func newLoopEngine(logger *slog.Logger, debugMode bool) *executor.Engine {
	engine := executor.NewEngine(serverRunsRoot(), logger)
	engine.SetDebugMode(debugMode)
	engine.SetQuietSteps(!kdepslog.Detailed(serverRunsRoot()))
	engine.SetRegistry(newExecutorRegistry(serverRunsRoot()))
	engine.SetAgentMemoryStore(NewMemoryStoreAdapter(nil))
	giveAgents(engine)
	return engine
}

// giveAgents lets the agent: steps of the engine's workflow call the agents
// of the current agency.
func giveAgents(engine *executor.Engine) {
	if r := currentAgency.Load(); r != nil {
		engine.SetNewExecutionContextForAgency(r.paths)
	}
}

// newExecutorRegistry creates an executor registry with all adapters wired up.
// Lives here (not in pkg/executor) to avoid import cycles with sub-packages.
func newExecutorRegistry(ctx context.Context) *executor.Registry {
	kdeps_debug.Log("enter: newExecutorRegistry")
	registry := executor.NewRegistry()
	registry.SetHTTPExecutor(executorHTTP.NewAdapter())
	registry.SetPythonExecutor(executorPython.NewAdapter())
	registry.SetExecExecutor(executorExec.NewAdapter())
	registry.SetEmbeddingExecutor(executorEmbedding.NewAdapter())
	registry.SetSearchLocalExecutor(executorSearchLocal.NewAdapter())
	registry.SetLoaderExecutor(executorLoader.NewAdapter())
	registry.SetVectorStoreExecutor(executorVectorStore.NewAdapter())
	registry.SetLLMExecutor(executorLLM.NewAdapter(ctx, getOllamaURL()))
	return registry
}

// localModelAlreadyCached reports whether a file/gguf model is fully on disk
// and ready to serve without a network download.
func localModelAlreadyCached(model string) bool {
	if cached := executorLLM.DownloadedModelAliases(); cached[model] {
		return true
	}
	if strings.HasPrefix(model, "/") || strings.HasPrefix(model, "./") || strings.HasPrefix(model, "../") {
		info, err := os.Stat(model)
		return err == nil && !info.IsDir()
	}
	if executorLLM.IsPybotModel(model) {
		dir, err := executorLLM.DefaultModelsDir()
		return err == nil && executorLLM.PybotInstalled(dir)
	}
	// Known alias with a complete cache file under models dir.
	if executorLLM.NeedsLlamafileDownload(model) {
		return false
	}
	dir, err := executorLLM.DefaultModelsDir()
	if err != nil {
		return false
	}
	p, ok := executorLLM.LlamafileCachedPath(model, dir)
	if !ok {
		p = filepath.Join(dir, model)
	}
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
