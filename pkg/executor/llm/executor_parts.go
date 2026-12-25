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

package llm

import (
	"cmp"
	"fmt"
	"maps"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/overflow"
	"github.com/kdeps/kdeps/v3/pkg/parallel"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
)

// A part of a text takes at most half of the context: the prompt and the
// answer need the rest. maxPartChars is the size for a model with a large or
// an unknown context: a longer part gets a less exact answer.
const (
	partContextShare  = 2
	partCharsPerToken = 3
	maxPartChars      = 40000
	minPartChars      = 1000
)

const combineInstruction = "The text was too long for one answer, so each part of it has its own answer. " +
	"Make one final answer from them, as if you had read the whole text at once. Do not mention the parts."

// partsJob is a chat that asks the model about each part of a long text.
type partsJob struct {
	e      *Executor
	ctx    *executor.ExecutionContext
	config *domain.ChatConfig // with no parts: the settings of each call
	size   int                // characters of answers in one call that combines them
	usage  usageMeter
	cutOff bool
	run    chatRun
}

// executeChunks splits a long text into parts of rag.chunk.size and asks the
// model about each part: the text is rag.chunk.text, or the prompt itself. The
// answer is one final answer (rag.chunk.combine), or all replies in order:
// joined as text, or a list when the chat answers in JSON.
func (e *Executor) executeChunks(
	ctx *executor.ExecutionContext, config *domain.ChatConfig,
) (interface{}, chatRun, error) {
	evaluator := expression.NewEvaluator(ctx.API)
	prompt := config.Prompt
	if !config.LiteralPrompt {
		var err error
		if prompt, err = e.evaluateText(evaluator, ctx, config, prompt); err != nil {
			return nil, chatRun{}, fmt.Errorf("failed to evaluate prompt: %w", err)
		}
	}
	task, text := "", prompt
	if config.ChunkText != "" {
		long, err := e.evaluateText(evaluator, ctx, config, config.ChunkText)
		if err != nil {
			return nil, chatRun{}, fmt.Errorf("rag.chunk.text: %w", err)
		}
		task, text = prompt, long
	}
	passages, err := e.resolvePassages(evaluator, ctx, config.RetrieverContext)
	if err != nil {
		return nil, chatRun{}, err
	}
	call := *config
	call.ChunkSize, call.ChunkText, call.LiteralPrompt, call.RetrieverContext = 0, "", true, passages
	job := &partsJob{e: e, ctx: ctx, config: &call, size: partSize(config)}
	answers, err := job.askParts(config, task, text)
	if err != nil {
		return nil, chatRun{}, err
	}
	combine := config.ChunkCombine.On()
	var result any
	switch {
	case !combine:
		result = joinAnswers(answers, config.JSONResponse)
	case len(answers) == 1:
		result = answers[0]
	default:
		instruction := cmp.Or(config.ChunkCombine.Prompt(), strings.TrimSpace(task+"\n\n"+combineInstruction))
		result, err = job.combine(instruction, answers)
	}
	if err != nil {
		return nil, chatRun{}, err
	}
	if m, ok := result.(map[string]any); ok && !config.JSONResponse {
		job.usage.addTo(m)
		if job.cutOff {
			m[fieldTruncated] = true
		}
	}
	job.run.prompt = strings.TrimSpace(task + "\n\n" + text)
	if task == "" {
		job.run.prompt = text
	}
	return result, job.run, nil
}

// partSize is how many characters of a long text go in one call to the model
// of config.
func partSize(config *domain.ChatConfig) int {
	backend := resolveBackend(config)
	window := askedContext(config, backend)
	if window == 0 && isLocalBackend(backend) {
		window = LocalContextSize()
	}
	window = cmp.Or(window, overflow.Learned(backend, config.Model), ModelContextWindow(config.Model))
	if window == 0 {
		return maxPartChars
	}
	return min(window/partContextShare*partCharsPerToken, maxPartChars)
}

// askParts splits text and asks about each part. With no rag.chunk.size, a
// part that is longer than the context of the model makes all parts smaller.
func (j *partsJob) askParts(config *domain.ChatConfig, task, text string) ([]any, error) {
	for {
		parts, err := SplitText(config.ChunkSplitter, text, cmp.Or(config.ChunkSize, j.size), config.ChunkOverlap)
		if err != nil {
			return nil, fmt.Errorf("rag.chunk: %w", err)
		}
		if len(parts) == 0 {
			parts = []string{text}
		}
		prompts := make([]string, len(parts))
		for i, part := range parts {
			prompts[i] = partPrompt(task, part, i+1, len(parts))
		}
		answers, err := j.askAll(prompts, config.ChunkCombine.On() && len(parts) > 1)
		smaller := j.size / partContextShare
		if n := overflow.Limit(err); n > 0 {
			smaller = min(smaller, n/partContextShare*partCharsPerToken)
		}
		if config.ChunkSize > 0 || !overflow.Is(err) || smaller < minPartChars {
			return answers, err
		}
		j.size = smaller
	}
}

func partPrompt(task, part string, n, of int) string {
	switch {
	case task == "":
		return part
	case of == 1:
		return task + "\n\n" + part
	}
	return fmt.Sprintf("%s\n\nThis is part %d of %d of the text:\n\n%s", task, n, of, part)
}

// askAll sends the prompts, some at the same time, and returns the answers in
// order. internal answers are not the reply of the chat, so they do not stream.
func (j *partsJob) askAll(prompts []string, internal bool) ([]any, error) {
	call := *j.config
	if internal {
		call.Streaming = false
	}
	atOnce := parallel.Limit()
	switch {
	case call.Streaming:
		atOnce = 1 // the parts of the reply go out in order
	case isLocalBackend(resolveBackend(&call)):
		atOnce = min(atOnce, max(modelSlots(), 1)) // more would wait, and time out
	}
	answers, runs := make([]any, len(prompts)), make([]chatRun, len(prompts))
	err := parallel.RunN(len(prompts), atOnce, nil, func(i int) error {
		one := call
		one.Prompt = prompts[i]
		var err error
		if answers[i], runs[i], err = j.e.executeChat(j.ctx, &one); err != nil && len(prompts) > 1 {
			return fmt.Errorf("part %d of %d: %w", i+1, len(prompts), err)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	for _, a := range answers {
		if m, ok := a.(map[string]any); ok && !j.config.JSONResponse {
			j.usage.add(m)
			_, truncated := m[fieldTruncated]
			j.cutOff = j.cutOff || truncated
		}
	}
	j.run = runs[len(runs)-1]
	return answers, nil
}

// combine asks for one answer from answers. Answers that are too long for one
// call are combined in groups first.
func (j *partsJob) combine(instruction string, answers []any) (any, error) {
	for {
		groups := groupAnswers(answers, j.size)
		prompts := make([]string, len(groups))
		for i, group := range groups {
			prompts[i] = instruction + "\n\n" + strings.Join(group, "\n\n")
		}
		next, err := j.askAll(prompts, len(groups) > 1)
		if err != nil {
			return nil, fmt.Errorf("rag.chunk.combine: %w", err)
		}
		if len(next) == 1 {
			return next[0], nil
		}
		answers = next
	}
}

// groupAnswers puts answers in groups of at most size characters, but of two
// answers or more, so that each round has fewer answers.
func groupAnswers(answers []any, size int) [][]string {
	const least = 2
	var groups [][]string
	used := 0
	for i, a := range answers {
		text := fmt.Sprintf("Answer %d of %d:\n%s", i+1, len(answers), resultText(a))
		last := len(groups) - 1
		if last < 0 || (used+len(text) > size && len(groups[last]) >= least) {
			groups, used, last = append(groups, nil), 0, last+1
		}
		groups[last] = append(groups[last], text)
		used += len(text)
	}
	return groups
}

func joinAnswers(answers []any, asList bool) any {
	last, ok := answers[len(answers)-1].(map[string]any)
	if asList || !ok {
		return answers
	}
	texts := make([]string, len(answers))
	for i, a := range answers {
		m, _ := a.(map[string]any)
		texts[i] = resultText(m)
	}
	last = maps.Clone(last)
	last[jsonFieldMessage] = map[string]any{
		jsonFieldRole: roleAssistant, jsonFieldContent: strings.Join(texts, "\n\n"),
	}
	return last
}
