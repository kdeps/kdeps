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
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	stdhttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/ask"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/formpage"
	"github.com/kdeps/kdeps/v3/pkg/testcert"
)

const askWorkflow = `apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: shop, version: "1.0.0", targetActionId: out}
deploy:
  apiServer:
    routes:
      - {path: /chat, methods: [POST]}
      - {path: /in, methods: [POST]}
resources:
  - actionId: chat
    validations: {routes: [/chat], required: [q]}
    apiResponse: {response: {answer: "{{ get('q') }}"}}
  - actionId: in
    validations:
      routes: [/in]
      required: [name, doc]
      rules: [{field: doc, type: file}]
    apiResponse: {response: {answer: ok}}
  - actionId: out
    flow: {requires: [chat, in]}
    apiResponse: {response: "{{ get('chat') ?? get('in') }}"}
`

// askShop makes this process the agent of the project in the current folder,
// with handler as its server.
func askShop(t *testing.T, handler stdhttp.HandlerFunc) *httptest.Server {
	t.Helper()
	onShell(t, "linux", "/bin/bash")
	shop := backgroundHome(t)
	t.Setenv("KDEPS_API_AUTH_TOKEN", "tok")
	path := filepath.Join(shop, "workflow.yaml")
	require.NoError(t, os.WriteFile(path, []byte(askWorkflow), 0o600))
	workflow, err := ParseWorkflowFile(path)
	require.NoError(t, err)
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	runHere(t, func(*api.Endpoint) {})
	describeRun(workflow, path, &RunFlags{DevMode: true})
	announceReady(s.URL)
	return s
}

// echo answers with the path, the session and the body of the request.
func echo(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	body, _ := io.ReadAll(r.Body)
	w.Header().Set("Content-Type", "application/json")
	if r.Header.Get("Authorization") != "Bearer tok" {
		w.WriteHeader(stdhttp.StatusUnauthorized)
		fmt.Fprint(w, `{"error":{"message":"no token"}}`)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{
		"answer": r.URL.Path + " " + string(body), "session": r.Header.Get("X-Session-Id"),
	}})
}

func TestAsk(t *testing.T) {
	s := askShop(t, echo)
	out, err := runCmd(t, "ask", "/chat", "Hi!")
	require.NoError(t, err)
	assert.Equal(t, "/chat {\"q\":\"Hi!\"}\nsession: \n", out)

	out, err = runCmd(t, "ask", "Hi!", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `{"data":{`)

	first, err := runCmd(t, "ask", "Hi!", "--session", "ada")
	require.NoError(t, err)
	again, err := runCmd(t, "ask", "Hi!", "--session", "ada", "--agent", "shop")
	require.NoError(t, err)
	assert.Equal(t, first, again)
	other, err := runCmd(t, "ask", "Hi!", "--session", "bob")
	require.NoError(t, err)
	assert.NotEqual(t, first, other)

	out, err = runCmd(t, "ask", "/chat", "--data", `{"q": 1}`)
	require.NoError(t, err)
	assert.Contains(t, out, `/chat {"q": 1}`)
	require.NoError(t, os.WriteFile("b.json", []byte(`[2]`), 0o600))
	out, err = runCmd(t, "ask", "/chat", "--data", "@b.json", "--output", "a.txt")
	require.NoError(t, err)
	assert.Equal(t, "Saved a.txt (10 B)\n", out)
	saved, err := os.ReadFile("a.txt")
	require.NoError(t, err)
	assert.Equal(t, "/chat [2]\n", string(saved))

	out, err = runCmd(t, "ask", "/in", "name=it's", "b.json", "--curl")
	require.NoError(t, err)
	assert.Contains(t, out, "curl -X POST "+s.URL+"/in")
	assert.Contains(t, out, `-F 'name=it'\''s' -F 'doc=@b.json'`)
	assert.NotContains(t, out, "Bearer tok", "the command never shows the token")
	t.Setenv("SHELL", "")
	shellGOOS = goosWindows // onShell puts it back
	out, err = runCmd(t, "ask", "it's", "--curl")
	require.NoError(t, err)
	assert.Contains(t, out, `{"q":"it''s"}`)

	elsewhere := t.TempDir()
	t.Chdir(elsewhere)
	out, err = runCmd(t, "ask", "Hi!")
	require.NoError(t, err)
	assert.Contains(t, out, "Asking shop at "+s.URL)
}

func TestAsk_Problems(t *testing.T) {
	askShop(t, echo)
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "more than one route"},
		{[]string{"/in", "name=x"}, "POST /in needs doc. For example: kdeps ask /in"},
		{[]string{"/nope", "--agent", "shop"}, "kdeps ask /chat 'Hello!' --agent shop"},
		{[]string{"/chat", "--data", "{"}, "not valid JSON"},
		{[]string{"/chat", "x", "--data", "{}"}, "leave out the other values"},
		{[]string{"/chat", "--data", "@gone"}, "gone"},
		{[]string{"x", "--agent", "shp"}, `no agent shp runs; did you mean "shop"?`},
		{[]string{"x", "--url", "example.com"}, "--url needs an address"},
		{[]string{"/chat"}, "POST /chat needs q"}, // stdin has nothing
	} {
		root := createRootCommand()
		root.SetIn(strings.NewReader(""))
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		root.SetArgs(append([]string{"ask"}, c.args...))
		err := root.ExecuteContext(t.Context())
		require.ErrorContains(t, err, c.want, c.args)
	}
}

func TestAsk_URL(t *testing.T) {
	s := askShop(t, echo)
	t.Setenv(askToken, "")
	_, err := runCmd(t, "ask", "x", "--url", s.URL)
	require.ErrorContains(t, err, "AGENT_TOKEN", "the token of this computer stays here")
	_, err = runCmd(t, "ask", "x", "--url", s.URL, "--session", "a")
	require.ErrorContains(t, err, "--session needs the token")
	t.Setenv(askToken, "tok")
	out, err := runCmd(t, "ask", "x", "--url", s.URL, "--session", "a")
	require.NoError(t, err)
	assert.Contains(t, out, `/chat {"q":"x"}`)
	out, err = runCmd(t, "ask", "x", "--url", s.URL, "--curl")
	require.NoError(t, err)
	assert.Contains(t, out, "Bearer $AGENT_TOKEN")
	t.Chdir(t.TempDir())
	_, err = runCmd(t, "ask", "x", "--url", s.URL)
	require.ErrorContains(t, err, "needs the project")
}

func TestAsk_Errors(t *testing.T) {
	status := 0
	askShop(t, func(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, `{"error":{"message":"no price"},"meta":{"requestID":"r1"}}`)
	})
	fails := func(want string) {
		t.Helper()
		out, err := runCmd(t, "ask", "x", "--json")
		require.ErrorContains(t, err, want)
		assert.Contains(t, out, `"requestID":"r1"`)
	}
	status = stdhttp.StatusInternalServerError
	fails("no price\nWhat each step returned: kdeps replay --show")
	require.NoError(t, api.Describe(func(ep *api.Endpoint) { ep.Mode = "" }))
	fails("at request_id r1")
	require.NoError(t, api.Describe(func(ep *api.Endpoint) { ep.Log = "x.log" }))
	fails("kdeps logs shop")
	status = stdhttp.StatusBadRequest
	_, err := runCmd(t, "ask", "x")
	require.EqualError(t, err, "no price")
}

func TestAsk_NotReady(t *testing.T) {
	askShop(t, echo)
	set := func(change func(ep *api.Endpoint)) string {
		require.NoError(t, api.Describe(change))
		_, err := runCmd(t, "ask", "x")
		require.Error(t, err)
		return err.Error()
	}
	assert.Contains(t, set(func(ep *api.Endpoint) { ep.URL, ep.Ready = "", false }), "still starts")
	assert.Contains(t, set(func(ep *api.Endpoint) { ep.Ready = true }), "has no API")
	assert.Contains(t, set(func(ep *api.Endpoint) { ep.Name = "" }), "older kdeps")
}

func TestChooseAsked(t *testing.T) {
	shop := backgroundHome(t)
	agent := func(name, folder, port string) api.Endpoint {
		return api.Endpoint{
			Name:    name,
			Project: filepath.Join(folder, "workflow.yaml"),
			URL:     "http://localhost:" + port,
		}
	}
	here, far, far2 := agent("shop", shop, "1"), agent("far", t.TempDir(), "2"), agent("far", t.TempDir(), "3")
	chat := here
	chat.URL = ""
	ep, err := chooseAsked([]api.Endpoint{chat, here, far}, "")
	require.NoError(t, err)
	assert.Equal(t, here.URL, ep.URL)
	ep, err = chooseAsked([]api.Endpoint{here, far}, "2")
	require.NoError(t, err)
	assert.Equal(t, "far", ep.Name)
	_, err = chooseAsked([]api.Endpoint{far, far2}, "far")
	require.ErrorContains(t, err, "kdeps ask --agent 2, kdeps ask --agent 3")
	_, err = chooseAsked([]api.Endpoint{far}, "")
	require.ErrorContains(t, err, "the agent of this folder does not run")
	require.ErrorContains(t, err, "To ask another one: kdeps ask --agent far")
	t.Chdir(t.TempDir())
	_, err = chooseAsked([]api.Endpoint{here, far}, "")
	require.ErrorContains(t, err, "more than one agent runs")
	_, err = chooseAsked(nil, "")
	require.ErrorContains(t, err, "no agent runs on this computer")
}

// typedAsker is an asker for a person that types text in a terminal.
func typedAsker(text string) (*asker, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	return &asker{in: bufio.NewReader(strings.NewReader(text)), out: &out, err: &errOut, person: true, screen: true},
		&out, &errOut
}

func TestAsker_Chat(t *testing.T) {
	askShop(t, func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "bad") {
			w.WriteHeader(stdhttp.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: text\ndata: {\"text\":\"Hel\\u001b[1m\"}\n\nevent: restart\ndata: {}\n\n"+
			"event: text\ndata: {\"text\":\"Hello\"}\n\n"+
			"event: done\ndata: {\"data\":{\"answer\":\"Hello\",\"model\":\"m\"}}\n\n")
	})
	a, out, errOut := typedAsker("one\nbad\ntwo\n\nnever\n")
	require.NoError(t, a.run(t.Context(), []string{"/chat"}))
	assert.Equal(t, "Hel[1m\n\nHello\nHel[1m\n\nHello\n", out.String())
	assert.Equal(t, 1, strings.Count(errOut.String(), "model: m"), "the same note one time")
	assert.Contains(t, errOut.String(), "Error: the agent answered 400 Bad Request")
	assert.NotEmpty(t, a.server.Session, "a chat is one conversation")
}

func TestAsker_Fields(t *testing.T) {
	askShop(t, echo)
	require.NoError(t, os.WriteFile("a.txt", []byte("x"), 0o600))
	a, out, errOut := typedAsker("\ngone.txt\na.txt\nAda")
	require.NoError(t, a.run(t.Context(), []string{"/in"}))
	assert.Contains(t, errOut.String(), "doc (a file): doc (a file):   doc needs a file, and there is no file gone.txt")
	assert.Contains(t, out.String(), `name="name"`)
	a, _, _ = typedAsker("a.txt\n")
	require.ErrorContains(t, a.run(t.Context(), []string{"/in"}), "needs name", "Ctrl+D")

	assert.Equal(t, "size (small, big): ", fieldQuestion(formpage.Field{Name: "size", Options: []any{"small", "big"}}))
	assert.Equal(t, "ok (yes, no): ", fieldQuestion(formpage.Field{Name: "ok", Kind: formpage.KindCheckbox}))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	silent, w := io.Pipe()
	defer w.Close()
	a.in = bufio.NewReader(silent)
	_, more := a.readLine(ctx)
	assert.False(t, more)
	require.EqualError(t, a.failed(ctx, ctx.Err()), "stopped")
}

func TestAsker_ShowFile(t *testing.T) {
	t.Chdir(t.TempDir())
	a, out, errOut := typedAsker("")
	pdf := &ask.Answer{Type: "application/pdf", Name: "../offer.pdf", Body: []byte("%PDF")}
	require.NoError(t, a.show(pdf, ""))
	require.NoError(t, a.show(pdf, ""))
	assert.Equal(t, "Saved offer.pdf (4 B)\nSaved offer-2.pdf (4 B)\n", errOut.String())
	a.screen = false
	require.NoError(t, a.show(pdf, ""))
	require.NoError(t, a.show(&ask.Answer{Type: "text/plain", Body: []byte("plain\n")}, ""))
	assert.Equal(t, "%PDFplain\n", out.String())
	require.NoError(t, a.show(&ask.Answer{}, ""))
	assert.Contains(t, errOut.String(), "sent no text")
	out.Reset()
	require.NoError(t, a.show(&ask.Answer{Type: "text/plain", Body: []byte("all of it")}, "a part"))
	assert.Equal(t, "\n\nall of it\n", out.String())
	a.output = filepath.Join("gone", "x")
	require.Error(t, a.show(pdf, ""))
}

func TestWaitLine(t *testing.T) {
	var out bytes.Buffer
	l := newWaitLine(&out, true)
	l.say("1 of 4 done")
	time.Sleep(askTick + askTick/2)
	l.end()
	l.end()
	l.say("nothing any more")
	assert.Contains(t, out.String(), "1s: 1 of 4 done")
	assert.True(t, strings.HasSuffix(out.String(), "\r\x1b[K"))
	quiet := newWaitLine(&out, false)
	quiet.say("x")
	quiet.end()
}

func TestLocalClient(t *testing.T) {
	dir := t.TempDir()
	testcert.Write(t, dir, time.Now().Add(time.Hour))
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	require.NoError(t, err)
	var cert, key string
	for _, file := range files {
		if strings.Contains(file, "key") {
			key = file
		} else {
			cert = file
		}
	}
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	s := &stdhttp.Server{Handler: stdhttp.HandlerFunc(echo), ReadHeaderTimeout: time.Second}
	go func() { _ = s.ServeTLS(ln, cert, key) }()
	defer s.Close()
	address := "https://" + ln.Addr().String()
	client, err := localClient(address, cert)
	require.NoError(t, err)
	req, err := stdhttp.NewRequestWithContext(t.Context(), stdhttp.MethodGet, address, nil)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	_ = resp.Body.Close()

	_, err = localClient(address, filepath.Join(dir, "gone"))
	require.Error(t, err)
	_, err = localClient(address, key)
	require.ErrorContains(t, err, "has none")
}

func TestAskedAgent(t *testing.T) {
	t.Setenv("KDEPS_API_AUTH_TOKEN", " tok ")
	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{CertFile: "c.pem"}}
	agent := askedAgent("x", workflow, "gone.yaml", true)
	assert.Equal(t, "tok", agent.Token)
	assert.True(t, filepath.IsAbs(agent.Certificate))
	assert.Empty(t, agent.Forms)
}

func TestTryAsk(t *testing.T) {
	onShell(t, "linux", "/bin/bash")
	assert.Equal(t, "\nThe same, from another terminal:\n  kdeps ask 'Hello!'\n", tryAsk(chatAPI(), "0.0.0.0:1"))
	assert.Empty(t, tryAsk(nil, "0.0.0.0:1"))
	two := chatAPI()
	two.Settings.APIServer.Routes = append(two.Settings.APIServer.Routes, domain.Route{Path: "/b"})
	assert.Contains(t, tryAsk(two, "0.0.0.0:1"), "kdeps ask /api/v1/chat 'Hello!'")
}

func TestCompleteAsk(t *testing.T) {
	askShop(t, echo)
	offer := func(typed string, args ...string) string {
		cmd := newAskCmd()
		cmd.SetContext(t.Context())
		out, _ := completeAsk(cmd, args, typed)
		return strings.Join(out, "|")
	}
	assert.Equal(t, "/chat\tChat|/in\tIn|doc=\tDoc|name=\tName|q=\tQ", offer(""))
	assert.Equal(t, "q=\tQ", offer("", "/chat"))
	assert.Empty(t, offer("doc=a"))
	assert.Empty(t, offer("zzz"))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", os.Getenv("HOME"))
	assert.Empty(t, offer(""))
}

func TestAsk_WhatTheAgentSays(t *testing.T) {
	askShop(t, echo)
	routes := []formpage.Form{{Method: "GET", Path: "/o"}, {Method: "DELETE", Path: "/o"}}
	says := func(agent api.Agent, args ...string) error {
		api.SetAgent(func() api.Agent { return agent })
		_, err := runCmd(t, append([]string{"ask"}, args...)...)
		return err
	}
	require.ErrorContains(t, says(api.Agent{}, "x"), "has no API")
	noCert := api.Agent{Forms: routes, Certificate: "gone.pem"}
	require.ErrorContains(t, says(noCert, "x"), "the certificate of the agent")
	require.ErrorContains(t, says(api.Agent{Forms: routes}, "/nope"), "kdeps ask /o --method DELETE")
	require.ErrorContains(t, says(api.Agent{Forms: routes}, "/o", "--session", "ada"), "no token")
	require.NoError(t, says(api.Agent{Forms: routes, Token: "tok"}, "/o"))
}

func TestAsk_URLProblems(t *testing.T) {
	s := askShop(t, echo)
	_, err := runCmd(t, "ask", "/nope", "--url", s.URL)
	require.ErrorContains(t, err, "--url "+shellPath(s.URL))
	head, _, _ := strings.Cut(askWorkflow, "deploy:")
	for content, want := range map[string]string{
		"kind: [": "workflow.yaml",
		strings.Replace(head, "out}", "a}", 1) +
			"resources:\n  - actionId: a\n    apiResponse: {response: ok}\n": "has no API",
	} {
		require.NoError(t, os.WriteFile("workflow.yaml", []byte(content), 0o600))
		_, err = runCmd(t, "ask", "x", "--url", s.URL)
		require.ErrorContains(t, err, want)
	}
}

func TestGuessedCommand_Ask(t *testing.T) {
	assert.Contains(t, guessedCommand("call"), "kdeps ask")
}
