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

package validator

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/xeipuuv/gojsonschema"

	kdepsconfig "github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/intake"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
	"github.com/kdeps/kdeps/v3/pkg/translation"
)

// chatBackendLocal is a server on this machine that the user starts.
const chatBackendLocal = "local"

// plainParsers are the values of harness.output.parser that take no argument.
func plainParsers() []string { return []string{"simple", "boolean", "csv", "structured"} }

// argParsers are the ones with an argument after a colon.
func argParsers() []string { return []string{"enum", "regex", "regex_dict", "combining"} }

// detectModelMistakes reports the model and output settings of a chat that
// would fail at the first request, or have no effect.
func detectModelMistakes(workflow *domain.Workflow) []AnalysisIssue {
	var issues []AnalysisIssue
	for _, r := range workflow.Resources {
		for _, chat := range r.Chats() {
			for _, problem := range chatModelProblems(chat) {
				issues = append(issues, AnalysisIssue{ActionID: r.ActionID, Severity: severityError, Message: problem})
			}
			if chat.FewShotEmbeddingModel != "" && chat.FewShotSelectK == 0 {
				issues = append(issues, AnalysisIssue{
					ActionID: r.ActionID,
					Severity: severityWarning,
					Message:  "chat.fewShot.embeddingModel has no effect without selectK, the number of examples to pick",
				})
			}
		}
	}
	return issues
}

func chatModelProblems(chat *domain.ChatConfig) []string {
	var problems []string
	if problem := unknownBackend(chat); problem != "" {
		problems = append(problems, problem)
	}
	if t := chat.Timeout; t != "" && !isExpression(t) {
		if _, err := time.ParseDuration(t); err != nil {
			problems = append(problems, fmt.Sprintf(
				"chat.model.timeout: %q is not a duration: write a number and a unit, such as 60s or 5m", t))
		}
	}
	if !isExpression(chat.Cache) {
		if _, _, err := domain.StepDuration("chat.model.cache", chat.Cache); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if chat.OutputParser != "" {
		if err := checkOutputParser(chat.OutputParser); err != nil {
			problems = append(problems, "chat.harness.output.parser: "+err.Error())
		}
	}
	if len(chat.JSONSchema) > 0 {
		if _, err := gojsonschema.NewSchema(gojsonschema.NewGoLoader(chat.JSONSchema)); err != nil {
			problems = append(problems, "chat.harness.output.schema is not a JSON schema: "+err.Error())
		}
	}
	problems = append(problems, choiceProblems(chat)...)
	problems = append(problems, translateProblems(chat)...)
	return append(problems, collectProblems(chat)...)
}

// maxVotes is the most calls for one answer.
const maxVotes = 25

// choiceProblems reports the settings that do not go with harness.output.choices.
func choiceProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output"
	if chat.Choices.IsZero() {
		var problems []string
		if chat.ManyChoices {
			problems = append(problems, key+".many needs "+key+".choices, the labels to choose from")
		}
		if chat.Votes != 0 {
			problems = append(problems, key+".votes needs "+key+".choices, the labels to choose from")
		}
		return problems
	}
	var problems []string
	if problem := chat.Choices.Problem(); problem != "" {
		problems = append(problems, key+".choices: "+problem)
	}
	for _, other := range []struct {
		name string
		set  bool
	}{
		{key + ".schema", len(chat.JSONSchema) > 0},
		{key + ".keys", len(chat.JSONResponseKeys) > 0},
		{key + ".parser", chat.OutputParser != ""},
		{"chat.rag.chunk", chat.InParts()},
	} {
		if other.set {
			problems = append(problems, fmt.Sprintf(
				"%s does not go with %s.choices, which sets the form of the answer: use a chat step for each",
				other.name, key))
		}
	}
	if chat.Votes < 0 || chat.Votes > maxVotes {
		problems = append(problems, fmt.Sprintf("%s.votes: %d is not from 1 to %d", key, chat.Votes, maxVotes))
	}
	if chat.Votes > 1 && chat.ManyChoices {
		problems = append(problems, key+".votes does not go with many: votes are for one choice")
	}
	return problems
}

// translateProblems reports the settings that do not go with
// harness.output.translate.
func translateProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output"
	if chat.Translate == nil {
		return nil
	}
	var problems []string
	if problem := chat.Translate.Problem(); problem != "" {
		problems = append(problems, key+".translate: "+problem)
	}
	format := strings.TrimSpace(chat.Translate.Format)
	if format != "" && !isExpression(format) && !slices.Contains(translation.Formats(), format) {
		problems = append(
			problems,
			fmt.Sprintf("%s.translate.format: there is no format %q%s (formats: %s)", key, format,
				suggest.Hint(format, translation.Formats()), strings.Join(translation.Formats(), ", ")),
		)
	}
	for _, other := range []struct {
		name string
		set  bool
	}{
		{key + ".choices", !chat.Choices.IsZero()},
		{key + ".schema", len(chat.JSONSchema) > 0},
		{key + ".keys", len(chat.JSONResponseKeys) > 0},
		{key + ".parser", chat.OutputParser != ""},
		{"chat.rag.chunk", chat.InParts()},
		{"chat.loop", chat.Loop != nil},
	} {
		if other.set {
			problems = append(problems, fmt.Sprintf(
				"%s does not go with %s.translate, which sets the form of the answer: use a chat step for each",
				other.name, key))
		}
	}
	return problems
}

// collectProblems reports the settings that do not go with
// harness.output.collect.
func collectProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output"
	if chat.Collect == nil {
		return nil
	}
	var problems []string
	if problem := chat.Collect.Problem(); problem != "" {
		problems = append(problems, key+".collect: "+problem)
	}
	for i := range chat.Collect.Fields {
		field := &chat.Collect.Fields[i]
		for _, limit := range []struct {
			name  string
			value any
		}{{"min", field.Min}, {"max", field.Max}} {
			if problem := intake.LimitProblem(field, limit.value); problem != "" {
				problems = append(
					problems,
					fmt.Sprintf("%s.collect: fields.%s: %s: %s", key, field.Name, limit.name, problem),
				)
			}
		}
	}
	for _, other := range []struct {
		name string
		set  bool
	}{
		{key + ".choices", !chat.Choices.IsZero()},
		{key + ".translate", chat.Translate != nil},
		{key + ".schema", len(chat.JSONSchema) > 0},
		{key + ".keys", len(chat.JSONResponseKeys) > 0},
		{key + ".parser", chat.OutputParser != ""},
		{"chat.rag.chunk", chat.InParts()},
		{"chat.loop", chat.Loop != nil},
	} {
		if other.set {
			problems = append(problems, fmt.Sprintf(
				"%s does not go with %s.collect, which sets the form of the answer: use a chat step for each",
				other.name, key))
		}
	}
	return problems
}

func isExpression(value string) bool { return strings.Contains(value, "{{") }

// unknownBackend says that no provider has the name in chat's backend:. With
// a base URL the name is free: kdeps calls that server.
func unknownBackend(chat *domain.ChatConfig) string {
	backend := strings.TrimSpace(chat.Backend)
	if backend == "" || backend == chatBackendLocal || isExpression(backend) || domain.IsSystemSentinel(backend) ||
		chat.BaseURL != "" || kdepsconfig.DefaultBaseURL(backend) != "" {
		return ""
	}
	names := []string{chatBackendLocal}
	for _, name := range chatBackendEnum() {
		names = append(names, fmt.Sprint(name))
	}
	if slices.Contains(names, backend) {
		return ""
	}
	slices.Sort(names)
	return fmt.Sprintf("chat.model.backend: there is no backend %q%s (backends: %s)",
		backend, suggest.Hint(backend, names), strings.Join(names, ", "))
}

// checkOutputParser reports why kdeps cannot use a harness.output.parser.
func checkOutputParser(parser string) error {
	name, arg, hasArg := strings.Cut(parser, ":")
	switch {
	case !hasArg && slices.Contains(plainParsers(), name):
		return nil
	case slices.Contains(argParsers(), name) && strings.TrimSpace(arg) == "":
		return fmt.Errorf("%s needs a value after a colon, such as %s", name, parserExample(name))
	case !hasArg || !slices.Contains(argParsers(), name):
		all := slices.Concat(plainParsers(), argParsers())
		return fmt.Errorf("there is no parser %q%s (parsers: %s)",
			parser, suggest.Hint(name, all), strings.Join(all, ", "))
	}
	switch name {
	case "regex":
		if _, err := regexp.Compile(arg); err != nil {
			return err
		}
	case "regex_dict":
		if !strings.Contains(arg, "=") {
			return fmt.Errorf("regex_dict needs key=Label pairs, such as %s", parserExample(name))
		}
	case "combining":
		for _, part := range strings.Split(arg, ",") {
			if err := checkOutputParser(strings.TrimSpace(part)); err != nil {
				return err
			}
		}
	}
	return nil
}

func parserExample(name string) string {
	switch name {
	case "enum":
		return "enum:red,blue"
	case "regex":
		return `regex:(?P<year>\d{4})`
	case "regex_dict":
		return "regex_dict:city=City"
	}
	return "combining:boolean,simple"
}
