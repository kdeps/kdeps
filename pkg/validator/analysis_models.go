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
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
	"github.com/kdeps/kdeps/v3/pkg/translation"
	"github.com/kdeps/kdeps/v3/pkg/valuetext"
	"github.com/kdeps/kdeps/v3/pkg/writing"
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
	problems = append(problems, collectProblems(chat)...)
	problems = append(problems, extractProblems(chat)...)
	problems = append(problems, citeProblems(chat)...)
	problems = append(problems, writeProblems(chat)...)
	problems = append(problems, queryProblems(chat)...)
	problems = append(problems, themesProblems(chat)...)
	problems = append(problems, scoreProblems(chat)...)
	problems = append(problems, matchProblems(chat)...)
	problems = append(problems, correctProblems(chat)...)
	problems = append(problems, tasksProblems(chat)...)
	return append(problems, summaryProblems(chat)...)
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
	return append(problems, formProblems(chat, "translate")...)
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
		problems = append(problems, limitProblems(&chat.Collect.Fields[i], key+".collect: fields.")...)
	}
	return append(problems, formProblems(chat, "collect")...)
}

// extractProblems reports the settings that do not go with
// harness.output.extract.
func extractProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output"
	if chat.Extract == nil {
		return nil
	}
	var problems []string
	if problem := chat.Extract.Problem(); problem != "" {
		problems = append(problems, key+".extract: "+problem)
	}
	for i := range chat.Extract.Fields {
		field := &chat.Extract.Fields[i]
		problems = append(problems, limitProblems(&field.CollectField, key+".extract: fields.")...)
		for n := range field.Fields {
			path := key + ".extract: fields." + field.Name + ".fields."
			problems = append(problems, limitProblems(&field.Fields[n].CollectField, path)...)
		}
	}
	return append(problems, formProblems(chat, "extract")...)
}

// citeProblems reports the settings that do not go with harness.output.cite.
func citeProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.cite"
	if chat.Cite == nil {
		return nil
	}
	var problems []string
	if text, isText := chat.Cite.From.(string); chat.Cite.From == nil && len(chat.Files) == 0 {
		problems = append(problems, key+": it needs from, the texts that the answer comes from, "+
			"such as \"{{ get('search') }}\", or the files of the chat")
	} else if isText && !strings.Contains(text, "{{") {
		problems = append(problems, fmt.Sprintf(
			"%s: from: %q is a text and not the name of a step: write \"{{ get('...') }}\"", key, text))
	}
	for name, set := range map[string]bool{
		"chat.tools": len(chat.Tools) > 0, "chat.rag.retriever": len(chat.RetrieverContext) > 0,
	} {
		if set {
			problems = append(problems, name+" does not go with "+key+", which gives the model the texts of from")
		}
	}
	slices.Sort(problems)
	return append(problems, formProblems(chat, "cite")...)
}

// writeProblems reports the settings that do not go with harness.output.write.
func writeProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.write"
	if chat.Write == nil {
		return nil
	}
	var problems []string
	if problem := chat.Write.Problem(); problem != "" {
		problems = append(problems, key+"."+problem)
	}
	rules := writing.Rules{}
	known := true
	for _, one := range []struct {
		name  string
		value any
		into  *[]writing.Limit
	}{{"max", chat.Write.Max, &rules.Max}, {"min", chat.Write.Min, &rules.Min}} {
		if hasExpression(one.value) {
			known = false
			continue
		}
		var err error
		if *one.into, err = writing.Limits(one.value); err != nil {
			problems = append(problems, fmt.Sprintf("%s.%s: %s", key, one.name, err))
		}
	}
	if !hasExpression(chat.Write.Use) && !hasExpression(chat.Write.Avoid) {
		rules.Use, _ = writing.Texts(chat.Write.Use)
		rules.Avoid, _ = writing.Texts(chat.Write.Avoid)
	}
	if problem := rules.Problem(); problem != "" && known {
		problems = append(problems, key+"."+problem)
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key+", which writes from the facts that it gets: "+
			"get the facts in a step before it, and give them in from")
	}
	return append(problems, formProblems(chat, "write")...)
}

// queryProblems reports the settings that do not go with harness.output.query.
func queryProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.query"
	if chat.Query == nil {
		return nil
	}
	var problems []string
	if problem := chat.Query.Problem(); problem != "" {
		problems = append(problems, key+" "+problem)
	}
	if len(chat.Files) > 0 {
		problems = append(problems, "chat.context.files does not go with "+key+": give the tables in its files")
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key+", which reads the tables itself")
	}
	return append(problems, formProblems(chat, "query")...)
}

// themesProblems reports the settings that do not go with harness.output.themes.
func themesProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.themes"
	if chat.Themes == nil {
		return nil
	}
	var problems []string
	if problem := chat.Themes.Problem(); problem != "" {
		problems = append(problems, key+" "+problem)
	}
	if text, isText := chat.Themes.From.(string); isText && text != "" && !strings.Contains(text, "{{") &&
		!strings.Contains(text, "\n") {
		problems = append(problems, fmt.Sprintf("%s: from is one text. For the rows of a file, write "+
			"\"{{ fromCSV(file('%s')) }}\"", key, text))
	}
	if len(chat.Files) > 0 {
		problems = append(problems, "chat.context.files does not go with "+key+": give the comments in its from")
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key)
	}
	return append(problems, formProblems(chat, "themes")...)
}

// scoreProblems reports the settings that do not go with harness.output.score.
func scoreProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.score"
	if chat.Score == nil {
		return nil
	}
	var problems []string
	if problem := chat.Score.Problem(); problem != "" {
		problems = append(problems, key+" "+problem)
	}
	if text, isText := chat.Score.From.(string); isText && reTableFile.MatchString(text) {
		problems = append(problems, fmt.Sprintf("%s: from is the name of a file, and the model would judge the name. "+
			"For its rows, write \"{{ fromCSV(file('%s')) }}\"", key, text))
	}
	if len(chat.Files) > 0 {
		problems = append(problems, "chat.context.files does not go with "+key+": give the texts in its from")
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key)
	}
	return append(problems, formProblems(chat, "score")...)
}

// matchProblems reports the settings that do not go with harness.output.match.
func matchProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.match"
	if chat.Match == nil {
		return nil
	}
	var problems []string
	if problem := chat.Match.Problem(); problem != "" {
		problems = append(problems, key+" "+problem)
	}
	for _, list := range []struct {
		name  string
		value any
	}{{"from", chat.Match.From}, {"to", chat.Match.To}} {
		if text, isText := list.value.(string); isText && reTableFile.MatchString(text) {
			problems = append(
				problems,
				fmt.Sprintf("%s: %s is the name of a file, and the model would match the name. "+
					"For its rows, write \"{{ fromCSV(file('%s')) }}\"", key, list.name, text),
			)
		}
	}
	if len(chat.Files) > 0 {
		problems = append(problems, "chat.context.files does not go with "+key+": give the texts in its from")
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key)
	}
	return append(problems, formProblems(chat, "match")...)
}

// reTableFile matches the name of a file with no expression around it.
var reTableFile = regexp.MustCompile(`^[^\s{}]+\.(?:csv|tsv|txt|json|jsonl|xlsx)$`)

// hasExpression reports whether a setting, or one of its list, is known only
// when the agent runs.
func hasExpression(value any) bool {
	if list, isList := value.([]any); isList {
		return slices.ContainsFunc(list, hasExpression)
	}
	text, isText := value.(string)
	return isText && isExpression(text)
}

// limitProblems reports a min or max that is not a value of the field.
func limitProblems(field *domain.CollectField, path string) []string {
	var problems []string
	for _, limit := range []struct {
		name  string
		value any
	}{{"min", field.Min}, {"max", field.Max}} {
		if problem := intake.LimitProblem(field, limit.value); problem != "" {
			problems = append(problems, fmt.Sprintf("%s%s: %s: %s", path, field.Name, limit.name, problem))
		}
	}
	return problems
}

// correctProblems reports the settings that do not go with
// harness.output.correct.
func correctProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.correct"
	if chat.Correct == nil {
		return nil
	}
	var problems []string
	format := strings.TrimSpace(chat.Correct.Format)
	if format != "" && !isExpression(format) && !slices.Contains(translation.Formats(), format) {
		problems = append(problems, fmt.Sprintf("%s.format: there is no format %q%s (formats: %s)", key, format,
			suggest.Hint(format, translation.Formats()), strings.Join(translation.Formats(), ", ")))
	}
	if len(chat.Files) > 0 {
		problems = append(problems, "chat.context.files does not go with "+key+
			": give the text in the prompt, such as \"{{ file('letter.md') }}\"")
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key)
	}
	return append(problems, formProblems(chat, "correct")...)
}

// tasksProblems reports the settings that do not go with harness.output.tasks.
func tasksProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.tasks"
	if chat.Tasks == nil {
		return nil
	}
	var problems []string
	if date, isText := chat.Tasks.Date.(string); isText && date != "" && !isExpression(date) {
		if _, err := expression.ParseTime(date, time.UTC); err != nil {
			problems = append(problems, fmt.Sprintf("%s.date: %q is not a date: write the day of the meeting, "+
				"such as 2027-01-04", key, date))
		}
	}
	if len(chat.Files) > 0 {
		problems = append(problems, "chat.context.files does not go with "+key+
			": give the text in the prompt, such as \"{{ file('meeting.vtt') }}\"")
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key)
	}
	return append(problems, formProblems(chat, "tasks")...)
}

// summaryProblems reports the settings that do not go with
// harness.output.summary.
func summaryProblems(chat *domain.ChatConfig) []string {
	const key = "chat.harness.output.summary"
	if chat.Summary == nil {
		return nil
	}
	var problems []string
	if points := valuetext.Of(chat.Summary.Points); chat.Summary.Points != nil && !isExpression(points) {
		if _, err := domain.SummaryPoints(points); err != nil {
			problems = append(problems, fmt.Sprintf("%s.points: %v", key, err))
		}
	}
	if len(chat.Tools) > 0 {
		problems = append(problems, "chat.tools does not go with "+key)
	}
	return append(problems, formProblems(chat, "summary")...)
}

// formProblems reports the settings that do not go with own, a key of
// harness.output that sets the form of the answer.
func formProblems(chat *domain.ChatConfig, own string) []string {
	const key = "chat.harness.output."
	var problems []string
	for _, other := range []struct {
		name string
		set  bool
	}{
		{key + "choices", !chat.Choices.IsZero()},
		{key + "translate", chat.Translate != nil},
		{key + "collect", chat.Collect != nil && own != "translate"}, // it is reported for collect
		{key + "extract", chat.Extract != nil && slices.Contains([]string{"cite", "write", "query", "themes", "score", "match", "correct", "tasks", "summary"}, own)},
		{key + "cite", chat.Cite != nil && slices.Contains([]string{"write", "query", "themes", "score", "match", "correct", "tasks", "summary"}, own)},
		{key + "write", chat.Write != nil && slices.Contains([]string{"query", "themes", "score", "match", "correct", "tasks", "summary"}, own)},
		{key + "query", chat.Query != nil && slices.Contains([]string{"themes", "score", "match", "correct", "tasks", "summary"}, own)},
		{key + "themes", chat.Themes != nil && slices.Contains([]string{"score", "match", "correct", "tasks", "summary"}, own)},
		{key + "score", chat.Score != nil && slices.Contains([]string{"match", "correct", "tasks", "summary"}, own)},
		{key + "match", chat.Match != nil && slices.Contains([]string{"correct", "tasks", "summary"}, own)},
		{key + "correct", chat.Correct != nil && (own == "tasks" || own == "summary")},
		{key + "tasks", chat.Tasks != nil && own == "summary"},
		{key + "schema", len(chat.JSONSchema) > 0},
		{key + "keys", len(chat.JSONResponseKeys) > 0},
		{key + "parser", chat.OutputParser != ""},
		{"chat.rag.chunk", chat.InParts()},
		{"chat.loop", chat.Loop != nil},
	} {
		if other.set && other.name != key+own {
			problems = append(problems, fmt.Sprintf(
				"%s does not go with %s%s, which sets the form of the answer: use a chat step for each",
				other.name, key, own))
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
