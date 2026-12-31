// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// This project is licensed under Apache 2.0.

package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestChoices_YAML(t *testing.T) {
	for text, want := range map[string]domain.Choices{
		"b: money\nyes:\n1: one": {List: []domain.Choice{{Label: "b", Meaning: "money"}, {Label: "yes"}, {Label: "1", Meaning: "one"}}},
		"[no, bug]":              {List: []domain.Choice{{Label: "no"}, {Label: "bug"}}},
		`"{{ get('x') }}"`:       {From: "{{ get('x') }}"},
	} {
		var got, again domain.Choices
		require.NoError(t, yaml.Unmarshal([]byte(text), &got))
		assert.Equal(t, want, got)
		raw, err := yaml.Marshal(&got)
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
		assert.Equal(t, want, (&domain.Choices{List: labels}).Problem())
	}
}

func TestChoices_Labels(t *testing.T) {
	var none *domain.Choices
	assert.True(t, none.IsZero())
	assert.Empty(t, none.Labels())
	some := &domain.Choices{List: []domain.Choice{{Label: "a"}, {Label: "b"}}}
	assert.False(t, some.IsZero())
	assert.Equal(t, []string{"a", "b"}, some.Labels())
	assert.Empty(t, some.Problem())
	assert.Empty(t, (&domain.Choices{From: "{{ x }}"}).Problem())
}
