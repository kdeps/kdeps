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

package selftest

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// checkSteps compares the steps that a case ran with its assert.steps.
func checkSteps(log *domain.StepLog, want map[string]domain.TestStepAssert) error {
	for _, id := range slices.Sorted(maps.Keys(want)) {
		if err := checkStep(log, id, want[id]); err != nil {
			return fmt.Errorf("step %s: %w", id, err)
		}
	}
	return nil
}

// checkPrompt passes when a prompt of chat step id contains text.
func checkPrompt(log *domain.StepLog, id, text string) error {
	prompts, err := log.Prompts(id)
	if err != nil {
		return err
	}
	if len(prompts) == 0 {
		return errors.New("it did not run")
	}
	if slices.ContainsFunc(prompts, func(p string) bool { return strings.Contains(p, text) }) {
		return nil
	}
	return fmt.Errorf("the prompt does not contain %q, got %q", text, prompts[len(prompts)-1])
}

func checkStep(log *domain.StepLog, id string, want domain.TestStepAssert) error {
	ran, calls, err := log.Step(id)
	if want.Ran != nil && *want.Ran != ran {
		if ran {
			return errors.New("it ran, expected ran: false")
		}
		return errors.New("it did not run")
	}
	if want.Prompt != "" {
		if promptErr := checkPrompt(log, id, want.Prompt); promptErr != nil {
			return promptErr
		}
	}
	if want.With == nil {
		return nil
	}
	if err != nil {
		return err
	}
	if len(calls) == 0 {
		return errors.New("it did not run")
	}
	// A step in a loop calls its component several times: one match is enough,
	// and the last call explains a mismatch.
	for _, got := range calls {
		if err = matchValue("with", got, want.With); err == nil {
			return nil
		}
	}
	return err
}

// matchValue compares got with want: a map needs only the keys that want
// names, a list needs the same items.
func matchValue(path string, got, want any) error {
	mismatch := fmt.Errorf("%s: expected %s, got %s", path, shownValue(want), shownValue(got))
	switch w := want.(type) {
	case map[string]any:
		if g, ok := got.(map[string]any); ok {
			return matchMap(path, g, w)
		}
		return mismatch
	case []any:
		if g, ok := got.([]any); ok && len(g) == len(w) {
			return matchList(path, g, w)
		}
		return mismatch
	}
	// A component input is text unless it declares a type, so 42 matches "42".
	if valuesEqual(got, want) || fmt.Sprint(got) == fmt.Sprint(want) {
		return nil
	}
	return mismatch
}

// shownValue is a value of a message: a list or a map as JSON.
func shownValue(value any) string { return plainText(asDecodedJSON(value)) }

func matchMap(path string, got, want map[string]any) error {
	for _, key := range slices.Sorted(maps.Keys(want)) {
		value, has := got[key]
		if !has {
			return fmt.Errorf("%s.%s: not set, expected %v", path, key, want[key])
		}
		if err := matchValue(path+"."+key, value, want[key]); err != nil {
			return err
		}
	}
	return nil
}

func matchList(path string, got, want []any) error {
	for i := range want {
		if err := matchValue(fmt.Sprintf("%s[%d]", path, i), got[i], want[i]); err != nil {
			return err
		}
	}
	return nil
}
