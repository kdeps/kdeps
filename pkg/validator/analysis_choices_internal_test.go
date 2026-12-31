// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// This project is licensed under Apache 2.0.

package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestChoiceProblems(t *testing.T) {
	labels := &domain.Choices{List: []domain.Choice{{Label: "a"}, {Label: "b"}}}
	for want, chat := range map[string]domain.ChatConfig{
		"chat.harness.output.many needs chat.harness.output.choices":                {ManyChoices: true},
		"chat.harness.output.votes needs chat.harness.output.choices":               {Votes: 3},
		"chat.harness.output.choices: it needs two or more labels":                  {Choices: &domain.Choices{List: labels.List[:1]}},
		"chat.harness.output.schema does not go with chat.harness.output.choices":   {Choices: labels, JSONSchema: map[string]any{"type": "object"}},
		"chat.harness.output.keys does not go with chat.harness.output.choices":     {Choices: labels, JSONResponseKeys: []string{"a"}},
		"chat.harness.output.parser does not go with chat.harness.output.choices":   {Choices: labels, OutputParser: "simple"},
		"chat.rag.chunk does not go with chat.harness.output.choices":               {Choices: labels, ChunkText: "x"},
		"chat.harness.output.votes: 26 is not from 1 to 25":                         {Choices: labels, Votes: 26},
		"chat.harness.output.votes does not go with many: votes are for one choice": {Choices: labels, Votes: 3, ManyChoices: true},
	} {
		problems := chatModelProblems(&chat)
		if assert.Len(t, problems, 1, want) {
			assert.Contains(t, problems[0], want)
		}
	}
	assert.Empty(t, chatModelProblems(&domain.ChatConfig{Choices: labels, Votes: 3}))
}
