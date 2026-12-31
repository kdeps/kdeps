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

package events_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/events"
)

func TestClassifyError(t *testing.T) {
	cases := []struct {
		err  string
		want events.FailureClass
	}{
		{"context deadline exceeded", events.FailureClassTimeout},
		{"timeout: 60s expired", events.FailureClassTimeout},
		{"llm provider returned 503", events.FailureClassProvider},
		{"openai API error", events.FailureClassProvider},
		{"validation: required field missing", events.FailureClassValidation},
		{"invalid input: must be non-empty", events.FailureClassValidation},
		{"preflight check failed: unauthorized", events.FailureClassPreflight},
		{"failed to compile: syntax error", events.FailureClassCompile},
		{"connection refused: dial tcp 127.0.0.1", events.FailureClassInfra},
		{"unknown resource execution failure", events.FailureClassToolRuntime},
	}
	for _, tc := range cases {
		got := events.ClassifyError(errors.New(tc.err))
		if got != tc.want {
			t.Errorf("ClassifyError(%q) = %q, want %q", tc.err, got, tc.want)
		}
	}
}

func TestClassifyNilError(t *testing.T) {
	if got := events.ClassifyError(nil); got != "" {
		t.Errorf("ClassifyError(nil) should return empty string, got %q", got)
	}
}

// expressionError is an error as expression.EvalError is one.
type expressionError struct{ text string }

func (e expressionError) Error() string    { return e.text }
func (expressionError) ExpressionFailure() {}

// An expression names its steps, and a step is often named llm or model: the
// error is one of the expression, not of a provider.
func TestClassifyError_ExpressionFailure(t *testing.T) {
	cause := expressionError{"cannot fetch content from <nil> (1:19)\n | get('llm').mesage.content"}
	err := fmt.Errorf("response field %q has an error: %w", "answer", cause)
	if got := events.ClassifyError(err); got != events.FailureClassCompile {
		t.Errorf("ClassifyError(%q) = %q, want compile", err, got)
	}
	if got := events.ClassifyError(errors.New(cause.text)); got != events.FailureClassProvider {
		t.Errorf("the same text with no mark = %q, want provider", got)
	}
	late := fmt.Errorf("step: %w", expressionError{"context deadline exceeded"})
	if got := events.ClassifyError(late); got != events.FailureClassTimeout {
		t.Errorf("a timeout in an expression = %q, want timeout", got)
	}
}
