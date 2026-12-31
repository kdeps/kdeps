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

package events

import (
	"errors"
	"strings"
)

type failureClassRule struct {
	class      FailureClass
	substrings []string
}

func failureClassRules() []failureClassRule {
	return []failureClassRule{
		{
			class:      FailureClassTimeout,
			substrings: []string{"timeout", "timed out", "deadline exceeded", "context deadline"},
		},
		{
			// Before the provider rule: an expression names its steps, and a
			// step is often named llm or model.
			class:      FailureClassCompile,
			substrings: []string{expressionMark},
		},
		{
			class: FailureClassProvider,
			substrings: []string{
				"provider", "llm", "model", "openai", "anthropic", "ollama", "gemini", "groq",
			},
		},
		{
			class:      FailureClassValidation,
			substrings: []string{"validation", "invalid input", "required field", "schema"},
		},
		{
			class: FailureClassPreflight,
			substrings: []string{
				"preflight", "unauthorized", "forbidden", "authentication", "authorization",
			},
		},
		{
			class:      FailureClassCompile,
			substrings: []string{"compile", "syntax", "parse error", "expression compilation"},
		},
		{
			class: FailureClassInfra,
			substrings: []string{
				"connection refused", "no route to host", "dial tcp", "network", "dns",
			},
		},
	}
}

// expressionMark stands in the text for an error that is an expressionFailure.
const expressionMark = "<expression failure>"

// expressionFailure is implemented by expression.EvalError: an expression that
// did not compile or run. Declared here so that events imports no parser.
type expressionFailure interface {
	error
	ExpressionFailure()
}

// ClassifyError maps an error to the closest FailureClass.
// The matching is intentionally broad — it looks for substrings that
// commonly appear in kdeps error messages for each failure domain.
func ClassifyError(err error) FailureClass {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	failure := expressionFailure(nil)
	if errors.As(err, &failure) {
		msg += " " + expressionMark
	}
	return classifyErrorMessage(msg)
}

func classifyErrorMessage(msg string) FailureClass {
	for _, rule := range failureClassRules() {
		if containsAny(msg, rule.substrings...) {
			return rule.class
		}
	}
	return FailureClassToolRuntime
}

func containsAny(s string, substrings ...string) bool {
	for _, sub := range substrings {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}
