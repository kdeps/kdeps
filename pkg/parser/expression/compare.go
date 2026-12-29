// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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

package expression

import (
	"errors"
	"fmt"

	"github.com/kdeps/kdeps/v3/pkg/compare"
)

// addCompareHelpers registers diff, changes and similarity.
func addCompareHelpers(evalEnv map[string]interface{}) {
	evalEnv["diff"] = diffText
	evalEnv["changes"] = changesOf
	evalEnv["similarity"] = similarityOf
}

// compared runs compare.Values for diff and changes.
func compared(name string, args []any) (*compare.Result, *compare.Options, error) {
	usage := fmt.Errorf("invalid arguments for %s: write %s(old, new) or %s(old, new, {ignore_case: true})",
		name, name, name)
	const withSettings = 3
	if len(args) < 2 || len(args) > withSettings {
		return nil, nil, usage
	}
	var settings map[string]any
	if len(args) == withSettings {
		var isMap bool
		if settings, isMap = args[2].(map[string]any); !isMap {
			return nil, nil, usage
		}
	}
	opts, err := compare.FromMap(settings)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	result, err := compare.Values(args[0], args[1], opts)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	return result, opts, nil
}

// diffText is diff(old, new) and diff(old, new, {format: 'markdown'}): what
// changed between two texts as one text, with a - before a removed line and a
// + before an added one, or with marks around the changed words. For two
// lists or records it gives one line for each field that changed.
func diffText(args ...any) (string, error) {
	result, opts, err := compared("diff", args)
	if err != nil {
		return "", err
	}
	if result.Kind != "text" {
		return result.Lines(), nil
	}
	before, _ := args[0].(string)
	after, _ := args[1].(string)
	return compare.Diff(before, after, opts), nil
}

// changesOf is changes(old, new) and changes(old, new, {key: 'id'}): what
// changed, as a record with same, added, removed, changed and the list
// changes. See compare.Result.
func changesOf(args ...any) (map[string]any, error) {
	result, _, err := compared("changes", args)
	if err != nil {
		return nil, err
	}
	return result.Map(), nil
}

// similarityOf is similarity(a, b): how much of two texts is the same, from 0
// (nothing) to 1 (equal).
func similarityOf(args ...any) (float64, error) {
	usage := errors.New("invalid arguments for similarity: write similarity(a, b) or " +
		"similarity(a, b, {ignore_case: true})")
	const withSettings = 3
	if len(args) < 2 || len(args) > withSettings {
		return 0, usage
	}
	var settings map[string]any
	if len(args) == withSettings {
		var isMap bool
		if settings, isMap = args[2].(map[string]any); !isMap {
			return 0, usage
		}
	}
	opts, err := compare.FromMap(settings)
	if err != nil {
		return 0, fmt.Errorf("similarity: %w", err)
	}
	return compare.Similarity(similarText(args[0]), similarText(args[1]), opts), nil
}

// similarText is the text of a value for similarity: "" for a value that is
// not there.
func similarText(value any) string {
	if value == nil {
		return ""
	}
	return textOf(value)
}
