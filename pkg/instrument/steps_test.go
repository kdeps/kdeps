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

package instrument

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedact(t *testing.T) {
	in := map[string]any{
		"url": "http://x/prices",
		"headers": map[string]any{
			"Authorization": "Bearer abc", "X-Api-Key": "k", "Accept": "application/json",
		},
		"env":   map[string]any{"DB_PASSWORD": "p", "BODY": "{}"},
		"items": []any{map[string]any{"token": "t", "n": 1}},
	}
	got := Redact(in).(map[string]any)
	assert.Equal(t, "http://x/prices", got["url"])
	h := got["headers"].(map[string]any)
	assert.Equal(t, Redacted, h["Authorization"])
	assert.Equal(t, Redacted, h["X-Api-Key"])
	assert.Equal(t, "application/json", h["Accept"])
	env := got["env"].(map[string]any)
	assert.Equal(t, Redacted, env["DB_PASSWORD"])
	assert.Equal(t, "{}", env["BODY"])
	item := got["items"].([]any)[0].(map[string]any)
	assert.Equal(t, Redacted, item["token"])
	assert.Equal(t, 1, item["n"])
	assert.Equal(t, "Bearer abc", in["headers"].(map[string]any)["Authorization"], "the input is not changed")
	assert.Equal(t, "text", Redact("text"))
}

func TestStepEvents(t *testing.T) {
	StepOutput("fetch", "no session: nothing, no panic")
	t.Setenv(RootEnv, t.TempDir())
	s, err := Start("steps", nil, time.Now())
	require.NoError(t, err)
	StepInput("fetch", "http_request", map[string]any{
		"url": "http://x", "headers": map[string]any{"Authorization": "Bearer abc"},
	})
	StepOutput("fetch", map[string]any{"statusCode": 200, "data": map[string]any{"products": []any{}}})
	StepOutput("big", strings.Repeat("y", maxField+5))
	require.NoError(t, s.Close(nil))

	f, err := os.Open(filepath.Join(s.Dir, EventsFile))
	require.NoError(t, err)
	defer f.Close()
	byKind := map[string][]map[string]any{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 1<<20)
	for sc.Scan() {
		var ev map[string]any
		require.NoError(t, json.Unmarshal(sc.Bytes(), &ev))
		byKind[ev["kind"].(string)] = append(byKind[ev["kind"].(string)], ev)
	}
	in := byKind["step_input"][0]
	assert.Equal(t, "fetch", in["actionId"])
	assert.Equal(t, "http_request", in["component"])
	inputs := in["inputs"].(map[string]any)
	assert.Equal(t, "http://x", inputs["url"])
	assert.Equal(t, Redacted, inputs["headers"].(map[string]any)["Authorization"])

	out := byKind["step_output"]
	require.Len(t, out, 2)
	assert.Equal(t, float64(200), out[0]["output"].(map[string]any)["statusCode"], "an object stays JSON")
	assert.Contains(t, out[1]["output"].(string), "more bytes cut]", "a huge output is cut")

	sum, _ := os.ReadFile(filepath.Join(s.Dir, SessionFile))
	assert.Contains(t, string(sum), "step_output")
}

// A count of tokens is a number, not a credential: it stays in a recording.
func TestRedact_KeepsTokenCounts(t *testing.T) {
	out, _ := Redact(map[string]any{
		"usage":      map[string]any{"promptTokens": 12, "completionTokens": float64(3), "totalTokens": json.Number("15")},
		"max_tokens": int64(4096),
		"tokens":     "abc", // text under such a name is still hidden
		"token":      7,
		"apiTokens":  []any{"a"},
	}).(map[string]any)
	assert.Equal(t, map[string]any{
		"promptTokens": 12, "completionTokens": float64(3), "totalTokens": json.Number("15"),
	}, out["usage"])
	assert.Equal(t, int64(4096), out["max_tokens"])
	assert.Equal(t, Redacted, out["tokens"])
	assert.Equal(t, Redacted, out["token"])
	assert.Equal(t, Redacted, out["apiTokens"])
}

func TestSensitive(t *testing.T) {
	assert.True(t, Sensitive("X-Api-Key"))
	assert.False(t, Sensitive("X-Trace"))
}
