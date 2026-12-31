// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package expression_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrAndNotTakeAnyValue(t *testing.T) {
	values := map[string]any{
		"name": "Ann", "empty": "", "zero": 0, "yes": true, "no": false, "user": map[string]any{"city": "Oslo"},
		"people": []any{map[string]any{"vip": true}, map[string]any{"age": 70}, map[string]any{"age": 5}},
	}
	for text, want := range map[string]any{
		// The first side that has a value.
		"get('name') || 'you'":                     "Ann",
		"get('nosuch') || 'you'":                   "you",
		"get('empty') or 'you'":                    "you",
		"get('zero') or 5":                         5,
		"nil || 'a'":                               "a",
		"'' || 'b'":                                "b",
		"get('nosuch') || get('empty') || 'third'": "third",
		"get('nosuch') || get('name')":             "Ann",
		"upper(get('nosuch') || 'x') + '!'":        "X!",
		"get('nosuch') || []":                      []any{},
		// The right side runs only when it is the result.
		"get('user') && get('user').city":       "Oslo",
		"get('nosuch') && get('nosuch').a.b":    nil,
		"get('name') || int('not a number')":    "Ann",
		"(get('nosuch') || 'a') + (nil || 'b')": "ab",
		// A question gives true or false.
		"1 > 2 || get('nosuch')":       false,
		"1 > 2 || get('name')":         true,
		"get('name') && 2 > 1":         true,
		"get('nosuch') != nil && true": false,
		"not get('nosuch')":            true,
		"!get('name')":                 false,
		"!get('nosuch') && !get('no')": true,
		// As before.
		"get('yes') || get('no')":                              true,
		"get('yes') && get('no')":                              false,
		"get('no') || get('no')":                               false,
		"true and not false":                                   true,
		"(get('nosuch') || 'x') ? 'a' : 'b'":                   "a",
		"get('nosuch') || get('no') ? 1 : 2":                   2,
		"len(filter(get('people'), .vip || (.age ?? 0) > 60))": 2,
		"map(get('people'), .age || 0)":                        []any{0, 70, 5},
	} {
		got, err := evalValues(t, values, text)
		require.NoError(t, err, text)
		assert.Equal(t, want, got, text)
	}
}
