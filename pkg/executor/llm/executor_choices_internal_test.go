// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// This project is licensed under Apache 2.0.

package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func ticketLabels() domain.Choices {
	return domain.Choices{List: []domain.Choice{
		{Label: "billing", Meaning: "a payment"}, {Label: "bug", Meaning: "something is broken"}, {Label: "bug report"},
	}}
}

func TestChoices_OneLabel(t *testing.T) {
	s := newChatServer(t, `{"choice": "BUG"}`)
	out, err := s.run(t, &domain.ChatConfig{
		Prompt: "It crashes", Choices: ticketLabels(),
		FewShot: []domain.ScenarioItem{{Role: "user", Prompt: "I paid"}, {Role: "assistant", Prompt: "Billing"}},
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"choice": "bug"}, out)
	texts := s.texts(t, 0)
	assert.Contains(t, texts[0], "Choose the one label that fits it best. The labels:\n- billing: a payment\n"+
		"- bug: something is broken\n- bug report\n")
	assert.Equal(t, []string{"user: I paid", `assistant: {"choice":"billing"}`, "user: It crashes"}, texts[1:])
	format, err := json.Marshal(s.bodies[0]["response_format"])
	require.NoError(t, err)
	assert.Contains(t, string(format), `"enum":["billing","bug","bug report"]`)
}

func TestChoices_AnswersOfAModelThatKeepsNoForm(t *testing.T) {
	for reply, want := range map[string]string{
		"bug":                                 "bug",
		"**Billing.**":                        "billing",
		`"bug report"`:                        "bug report",
		"This is a bug report.":               "bug report",
		"The label is: billing":               "billing",
		"```json\n{\"choice\": \"bug\"}\n```": "bug",
		`{"choice": ["bug"]}`:                 "bug",
		`["bug"]`:                             "bug",
	} {
		out, err := newChatServer(t, reply).run(t, &domain.ChatConfig{Prompt: "x", Choices: ticketLabels()}, nil)
		require.NoError(t, err, reply)
		assert.Equal(t, map[string]any{"choice": want}, out, reply)
	}
}

func TestChoices_AsksAgain(t *testing.T) {
	s := newChatServer(t, "I like debugging", `{"choice": "bug"}`)
	out, err := s.run(t, &domain.ChatConfig{Prompt: "x", Choices: ticketLabels()}, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"choice": "bug"}, out)
	assert.Len(t, s.bodies, 2)

	for _, reply := range []string{"billing or bug", `{"choice": "refund"}`, `{"label": "bug"}`, "I do not know"} {
		s = newChatServer(t, reply)
		_, err = s.run(t, &domain.ChatConfig{Prompt: "x", Choices: ticketLabels()}, nil)
		require.ErrorIs(t, err, errNoChoice, reply)
		require.ErrorContains(t, err, "none of harness.output.choices (billing, bug, bug report): ")
		assert.Len(t, s.bodies, choiceTries)
	}
}

func TestChoices_PyBotCannotChoose(t *testing.T) {
	_, err := chosen(&domain.ChatConfig{Model: "pybot", Choices: ticketLabels()}, "Hello there")
	require.ErrorContains(t, err, "run: kdeps model ministral3")
}

func TestChoices_Many(t *testing.T) {
	for reply, want := range map[string][]any{
		`{"choices": ["bug", "Billing", "bug"]}`: {"bug", "billing"},
		`{"choices": []}`:                        {},
		"billing and bug":                        {"billing", "bug"},
	} {
		s := newChatServer(t, reply)
		out, err := s.run(t, &domain.ChatConfig{
			Prompt: "x", Choices: ticketLabels(), ManyChoices: true,
			FewShot: []domain.ScenarioItem{{Role: "assistant", Prompt: "bug, billing"}},
		}, nil)
		require.NoError(t, err, reply)
		assert.Equal(t, map[string]any{"choices": want}, out, reply)
		assert.Equal(t, `assistant: {"choices":["billing","bug"]}`, s.texts(t, 0)[1])
	}
	_, err := newChatServer(t, "nothing fits").run(t, &domain.ChatConfig{
		Prompt: "x", Choices: ticketLabels(), ManyChoices: true,
	}, nil)
	require.ErrorIs(t, err, errNoChoice)
}

// firstLabelServer answers with the first label of the request, except that it
// knows a bug when bug comes before billing.
func firstLabelServer(t *testing.T) (*chatServer, *sync.Map) {
	t.Helper()
	s, seen := &chatServer{}, &sync.Map{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Temperature float64 `json:"temperature"`
			Messages    []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, labels, _ := strings.Cut(body.Messages[0].Content, "The labels:\n- ")
		first, _, _ := strings.Cut(labels, "\n")
		first, _, _ = strings.Cut(first, ":")
		count, _ := seen.LoadOrStore(first, new(sync.Map))
		count.(*sync.Map).Store(body.Temperature, true)
		answer := map[string]string{"billing": "billing", "bug": "bug", "bug report": "bug"}[first]
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"message": map[string]any{"role": "assistant", "content": `{"choice": "` + answer + `"}`},
		}}})
	}))
	t.Cleanup(s.Close)
	t.Setenv("OPENAI_API_KEY", "sk-test")
	return s, seen
}

func TestChoices_VotesSeeTheLabelsInAnotherOrder(t *testing.T) {
	s, seen := firstLabelServer(t)
	out, err := s.run(t, &domain.ChatConfig{
		Prompt: "x", Choices: ticketLabels(), Votes: 4, Cache: "1h", UseCache: true,
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"choice": "billing", "confidence": 0.5, "votes": map[string]any{"billing": 2, "bug": 2},
	}, out, "with as many votes, the first label of the workflow wins")
	temperatures, _ := seen.Load("billing")
	for _, temperature := range []float64{0, 1} { // vote 1, and vote 4 that has its order again
		_, asked := temperatures.(*sync.Map).Load(temperature)
		assert.True(t, asked, temperature)
	}

	out, err = s.run(t, &domain.ChatConfig{Prompt: "x", Choices: ticketLabels(), Votes: 3}, nil)
	require.NoError(t, err)
	assert.Equal(t, "bug", out.(map[string]any)["choice"])
	assert.InDelta(t, 0.67, out.(map[string]any)["confidence"], 0)

	_, err = newPartsServer(t, func(string) (string, string) { return "?", "stop" }).run(t,
		&domain.ChatConfig{Prompt: "x", Choices: ticketLabels(), Votes: 3}, nil)
	require.ErrorIs(t, err, errNoChoice)
}

func TestChoices_FromAnExpression(t *testing.T) {
	for name, value := range map[string]any{
		"labels":  []any{"billing", "bug"},
		"records": []any{map[string]any{"label": "billing", "meaning": "money"}, map[string]any{"label": "bug"}},
		"record":  map[string]any{"bug": nil, "billing": "money"},
		"json":    `["billing", "bug"]`,
		"texts":   []string{"billing", "bug"},
	} {
		s := newChatServer(t, "bug")
		out, err := s.run(t, &domain.ChatConfig{Prompt: "x", Choices: domain.Choices{From: "{{ get('labels') }}"}},
			map[string]any{"labels": value})
		require.NoError(t, err, name)
		assert.Equal(t, map[string]any{"choice": "bug"}, out, name)
		assert.Contains(t, s.texts(t, 0)[0], "- billing", name)
	}
	for from, want := range map[string]string{
		"{{ get('labels') }}": "harness.output.choices: it needs two or more labels",
		"{{ nope( }}":         "harness.output.choices: ",
	} {
		_, err := newChatServer(t).run(t, &domain.ChatConfig{Prompt: "x", Choices: domain.Choices{From: from}},
			map[string]any{"labels": "bug"})
		require.ErrorContains(t, err, want)
	}
}

func TestChoices_Mock(t *testing.T) {
	reply := func(text string) *string { return &text }
	s := newChatServer(t)
	for _, tc := range []struct {
		text  string
		votes int
		want  map[string]any
	}{
		{"bug", 0, map[string]any{"choice": "bug"}},
		{"bug", 3, map[string]any{"choice": "bug", "confidence": 1.0, "votes": map[string]any{"bug": 1}}},
		{`{"choice": "bug", "confidence": 0.4}`, 3, map[string]any{"choice": "bug", "confidence": 0.4}},
	} {
		out, err := s.run(t, &domain.ChatConfig{
			Prompt: "x", Choices: ticketLabels(), Votes: tc.votes, MockReply: reply(tc.text),
		}, nil)
		require.NoError(t, err)
		assert.Equal(t, tc.want, out)
	}
	assert.Empty(t, s.bodies)
}

func TestExamplesFrom(t *testing.T) {
	rows := []any{
		map[string]any{"prompt": "I paid", "answer": "billing"}, map[string]any{"prompt": "Broken", "answer": "bug"},
	}
	s := newChatServer(t, "bug")
	_, err := s.run(t, &domain.ChatConfig{Prompt: "x", FewShotFrom: "{{ get('rows') }}"}, map[string]any{"rows": rows})
	require.NoError(t, err)
	assert.Equal(t, []string{"user: I paid", "assistant: billing", "user: Broken", "assistant: bug", "user: x"},
		s.texts(t, 0))

	for want, value := range map[string]any{
		"context.fewShot.from: give a list of records":                                       "text",
		"context.fewShot.from: example 1 needs a prompt and an answer; its fields are: text": []any{map[string]any{"text": "x"}},
		`the answer "refund" of an example is none of harness.output.choices (billing, bug`:  []any{map[string]any{"prompt": "x", "answer": "refund"}},
	} {
		_, err = s.run(t, &domain.ChatConfig{Prompt: "x", FewShotFrom: "{{ get('rows') }}", Choices: ticketLabels()},
			map[string]any{"rows": value})
		require.ErrorContains(t, err, want)
	}
	_, err = s.run(t, &domain.ChatConfig{Prompt: "x", FewShotFrom: "{{ nope( }}"}, nil)
	require.ErrorContains(t, err, "context.fewShot.from: ")
}

func TestLoopAnswerFormat_Choices(t *testing.T) {
	text, err := loopAnswerFormat(&domain.ChatConfig{JSONResponse: true, Choices: ticketLabels()})
	require.NoError(t, err)
	assert.Contains(t, text, "- billing: a payment")
}

func TestOutputParser_WordsAroundTheAnswer(t *testing.T) {
	for parser, tc := range map[string][2]string{
		"enum:red,dark blue": {"It is **Dark Blue**.", "dark blue"}, "boolean": {"Yes.", "true"},
	} {
		got, err := applyOutputParser(parser, tc[0])
		require.NoError(t, err)
		assert.Equal(t, tc[1], got)
	}
	_, err := applyOutputParser("enum:red,blue", "red or blue")
	require.Error(t, err)
}

func TestChoices_YAML(t *testing.T) {
	for text, want := range map[string]domain.Choices{
		"b: money\nyes:\n1: one": {List: []domain.Choice{{Label: "b", Meaning: "money"}, {Label: "yes"}, {Label: "1", Meaning: "one"}}},
		"[no, bug]":              {List: []domain.Choice{{Label: "no"}, {Label: "bug"}}},
		`"{{ get('x') }}"`:       {From: "{{ get('x') }}"},
	} {
		var got, again domain.Choices
		require.NoError(t, yaml.Unmarshal([]byte(text), &got))
		assert.Equal(t, want, got)
		raw, err := yaml.Marshal(got)
		require.NoError(t, err)
		require.NoError(t, yaml.Unmarshal(raw, &again))
		assert.Equal(t, want, again)
	}
	for _, text := range []string{"a: [1]", "- a: b"} {
		var got domain.Choices
		require.ErrorContains(t, yaml.Unmarshal([]byte(text), &got), "harness.output.choices")
	}
	for want, labels := range map[string][]domain.Choice{
		"it needs two or more labels": {{Label: "a"}}, "a label is empty": {{Label: "a"}, {}},
		`the label "A" is there two times`: {{Label: "a"}, {Label: "A"}},
	} {
		assert.Equal(t, want, domain.Choices{List: labels}.Problem())
	}
}

// propsServer is a llama.cpp server with these /props; it records the requests.
func propsServer(t *testing.T, props string) (*httptest.Server, *[]map[string]any) {
	t.Helper()
	bodies := &[]map[string]any{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/props" {
			_, _ = w.Write([]byte(props))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		*bodies = append(*bodies, body)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{}"}}]}`))
	}))
	t.Cleanup(s.Close)
	return s, bodies
}

func TestAnswerGrammar(t *testing.T) {
	schema := map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"enum": []any{"x"}}}}
	for name, tc := range map[string]struct {
		props       string
		cfg         domain.ChatConfig
		wantGrammar string
		wantFormat  bool
	}{
		"old server, schema": {`{"default_generation_settings":{}}`, domain.ChatConfig{JSONSchema: schema}, `"\"x\""`, false},
		"old server, a schema that has no grammar": {`{"default_generation_settings":{}}`,
			domain.ChatConfig{JSONSchema: map[string]any{"$ref": "#/a"}}, "root ::= object | array", false},
		"old server, json":  {`{"default_generation_settings":{}}`, domain.ChatConfig{JSONResponse: true}, "root ::= object | array", false},
		"old server, text":  {`{"default_generation_settings":{}}`, domain.ChatConfig{}, "", false},
		"old server, tools": {`{"default_generation_settings":{}}`, domain.ChatConfig{JSONResponse: true, ComponentTools: []string{"x"}}, "", true},
		"new server":        {`{"default_generation_settings":{},"build_info":"b1"}`, domain.ChatConfig{JSONSchema: schema}, "", true},
		"not llama.cpp":     {`{}`, domain.ChatConfig{JSONSchema: schema}, "", true},
		"no json":           {`no`, domain.ChatConfig{JSONSchema: schema}, "", true},
	} {
		t.Run(name, func(t *testing.T) {
			s, bodies := propsServer(t, tc.props)
			cfg := tc.cfg
			cfg.Model = "m"
			call := langchainChatCall(t.Context(), &cfg, BackendFile, s.URL+"/v1", "m", time.Minute)
			for range 2 {
				_, err := call([]map[string]any{{"role": "user", "content": "x"}}, ChatRequestConfig{})
				require.NoError(t, err)
			}
			body := (*bodies)[1]
			grammar, _ := body["grammar"].(string)
			assert.Contains(t, grammar, tc.wantGrammar)
			assert.Equal(t, tc.wantGrammar != "", grammar != "")
			assert.Equal(t, tc.wantFormat, body["response_format"] != nil)
			assert.Equal(t, true, body["cache_prompt"])
		})
	}
	assert.True(t, readsSchema(t.Context(), "http://127.0.0.1:1", "m"))
	assert.True(t, readsSchema(t.Context(), "http://a b", "m"))
}
