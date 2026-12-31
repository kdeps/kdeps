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

package llm

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xeipuuv/gojsonschema"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// errNotJSON fails a chat with harness.output.json or schema whose answer has
// no JSON object or list.
var errNotJSON = errors.New("the answer of the model is not JSON")

// answerExcerpt is how much of a wrong answer an error shows.
const answerExcerpt = 200

// withJSONSchemaOutput is config with a JSON answer when it has a schema:
// harness.output.schema implies harness.output.json.
func withJSONSchemaOutput(config *domain.ChatConfig) *domain.ChatConfig {
	if len(config.JSONSchema) == 0 || config.JSONResponse {
		return config
	}
	out := *config
	out.JSONResponse = true
	return &out
}

// parseJSONResponse is the JSON answer in response: checked against the
// schema of the chat, with only the chat's keys.
func (e *Executor) parseJSONResponse(
	response map[string]interface{},
	config *domain.ChatConfig,
) (interface{}, error) {
	kdeps_debug.Log("enter: parseJSONResponse")
	message, ok := response[jsonFieldMessage].(map[string]interface{})
	if !ok {
		return nil, errors.New("invalid response format: missing message")
	}

	content, ok := message[jsonFieldContent].(string)
	if !ok {
		return nil, errors.New("invalid response format: missing content")
	}

	if !config.Choices.IsZero() {
		return chosen(config, content)
	}
	answer, err := jsonAnswer(content)
	if err != nil {
		return nil, err
	}
	if answer == nil {
		return nil, nil //nolint:nilnil // intentional: nil result signals ExecuteWithItems to skip this item
	}
	if config.AnswerForm != "" {
		return answer, nil // who asks looks at each part of it
	}
	if err = matchSchema(config.JSONSchema, answer); err != nil {
		return nil, err
	}
	return e.pickKeys(answer, config.JSONResponseKeys), nil
}

// jsonAnswer is the JSON object or list in a model's answer. Many models put
// a code fence or some words around it.
func jsonAnswer(content string) (any, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, fmt.Errorf("%w: it is empty", errNotJSON)
	}
	var whole any
	if err := json.Unmarshal([]byte(content), &whole); err == nil {
		switch whole.(type) {
		case nil, map[string]any, []any:
			return whole, nil
		}
		return nil, fmt.Errorf("%w object: %s", errNotJSON, excerpt(content))
	}
	return embeddedJSON(content)
}

// embeddedJSON is the longest JSON object or list inside text. A broken or
// cut off value is an error: a value inside it is not the answer.
func embeddedJSON(text string) (any, error) {
	var (
		best    any
		bestLen int64
	)
	for i := 0; i < len(text); i++ {
		if !startsJSON(text[i:]) {
			continue
		}
		dec := json.NewDecoder(strings.NewReader(text[i:]))
		var value any
		err := dec.Decode(&value)
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, fmt.Errorf("%w: it is cut off, so a higher model.maxTokens can help: %s",
				errNotJSON, excerpt(text))
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w: %s", errNotJSON, err, excerpt(text))
		}
		if size := dec.InputOffset(); size > bestLen {
			best, bestLen = value, size
		}
		i += int(dec.InputOffset()) - 1
	}
	if best == nil {
		return nil, fmt.Errorf("%w: %s", errNotJSON, excerpt(text))
	}
	return best, nil
}

// startsJSON reports whether text starts like a JSON object or a list of
// values, and not like a word in brackets.
func startsJSON(text string) bool {
	if text[0] != '{' && text[0] != '[' {
		return false
	}
	next := strings.TrimLeft(text[1:], " \t\r\n")
	if next == "" {
		return false
	}
	if text[0] == '{' {
		return next[0] == '"' || next[0] == '}'
	}
	return strings.ContainsRune(`{["]`, rune(next[0]))
}

func excerpt(text string) string {
	if runes := []rune(text); len(runes) > answerExcerpt {
		return string(runes[:answerExcerpt]) + "..."
	}
	return text
}

// matchSchema checks a JSON answer against harness.output.schema. Only some
// providers keep to a schema by themselves.
func matchSchema(schema map[string]any, answer any) error {
	if len(schema) == 0 {
		return nil
	}
	result, err := gojsonschema.Validate(gojsonschema.NewGoLoader(schema), gojsonschema.NewGoLoader(answer))
	if err != nil {
		return fmt.Errorf("harness.output.schema: %w", err)
	}
	if result.Valid() {
		return nil
	}
	problems := make([]string, 0, len(result.Errors()))
	for _, problem := range result.Errors() {
		problems = append(problems, problem.String())
	}
	return fmt.Errorf("the answer of the model does not match harness.output.schema: %s", strings.Join(problems, "; "))
}

// pickKeys keeps keys of a JSON answer, or of each object in a list. An
// object that has none of them stays whole.
func (e *Executor) pickKeys(answer any, keys []string) any {
	if len(keys) == 0 {
		return answer
	}
	if list, ok := answer.([]any); ok {
		out := make([]any, len(list))
		for i, item := range list {
			out[i] = e.pickKeys(item, keys)
		}
		return out
	}
	object, ok := answer.(map[string]any)
	if !ok {
		return answer
	}
	picked := make(map[string]any, len(keys))
	var missing []string
	for _, key := range keys {
		if value, found := object[key]; found {
			picked[key] = value
		} else {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 && e.logger != nil {
		e.logger.Warn("the JSON answer does not have all keys of harness.output.keys",
			"missing", strings.Join(missing, ", "))
	}
	if len(picked) == 0 {
		return object
	}
	return picked
}
