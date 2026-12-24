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

package overflow_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/overflow"
)

func TestLimit(t *testing.T) {
	for msg, want := range map[string]int{
		"This model's maximum context length is 128000 tokens. However, you requested 200000":    128000,
		"prompt is too long: 213462 tokens > 200000 maximum":                                     200000,
		"request (9000 tokens) exceeds the available context size (8192 tokens), try increasing": 8192,
		"The input token count (1196265) exceeds the maximum number of tokens allowed (1048575)": 1048575,
		"Input length (265330) exceeds model's maximum context length (262144).":                 262144,
		"This model's maximum prompt length is 131,072 but the request contains 537812 tokens":   131072,
		"input exceeds the context window of this model":                                         0,
		"maximum context length is 5 tokens but rate limit":                                      0,
	} {
		assert.Equal(t, want, overflow.Limit(errors.New(msg)), msg)
	}
	assert.Zero(t, overflow.Limit(nil))
	assert.True(t, overflow.Is(errors.New(
		"the prompt is longer than the context length currently available to the model; shorten the prompt")), "Ollama")
}

func TestLearn(t *testing.T) {
	overflow.Learn("openai", "m1", errors.New("boom"))
	assert.Zero(t, overflow.Learned("openai", "m1"))
	overflow.Learn("openai", "m1", errors.New("maximum context length is 4096 tokens"))
	assert.Equal(t, 4096, overflow.Learned("openai", "m1"))
	assert.Zero(t, overflow.Learned("groq", "m1"))
}

// fits is a summarizer that refuses a part longer than limit bytes.
func fits(limit int, parts *[]string) func(string, string) (string, error) {
	return func(part, previous string) (string, error) {
		if len(part) > limit {
			return "", errors.New("prompt is too long")
		}
		*parts = append(*parts, part)
		return fmt.Sprintf("%s+%d", previous, len(*parts)), nil
	}
}

func TestSummarize(t *testing.T) {
	text := strings.Repeat("One line of the text, with an é in it.\n", 1000)
	for _, limit := range []int{0, 4000} {
		var parts []string
		got, err := overflow.Summarize(text, limit, fits(7000, &parts))
		require.NoError(t, err)
		assert.Equal(t, text, strings.Join(parts, ""), "nothing is lost")
		assert.True(t, strings.HasSuffix(got, fmt.Sprintf("+%d", len(parts))), "each part adds to the summary: %s", got)
		for _, p := range parts[:len(parts)-1] {
			assert.True(t, strings.HasSuffix(p, "\n"), "a part ends at the end of a line")
		}
	}
	_, err := overflow.Summarize(strings.Repeat("é", 9000), 0, fits(4000, new([]string)))
	require.NoError(t, err, "text with no spaces")
}

func TestSummarize_Fails(t *testing.T) {
	_, err := overflow.Summarize(strings.Repeat("a ", 5000), 0, fits(10, new([]string)))
	require.ErrorContains(t, err, "too long", "it gives up below the least part")
	_, err = overflow.Summarize("text", 0, func(string, string) (string, error) { return " ", nil })
	require.ErrorContains(t, err, "empty summary")
	boom := errors.New("boom")
	_, err = overflow.Summarize("text", 0, func(string, string) (string, error) { return "", boom })
	require.ErrorIs(t, err, boom)
}
