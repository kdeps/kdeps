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

package domain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockReply(t *testing.T) {
	ctx := WithMockReplies(context.Background(), map[string]interface{}{
		"llm": "Hi", "json": map[string]interface{}{"a": 1}, "empty": nil,
	})
	got, ok := MockReply(ctx, "llm")
	assert.True(t, ok)
	assert.Equal(t, "Hi", got)
	got, ok = MockReply(ctx, "json")
	assert.True(t, ok)
	assert.JSONEq(t, `{"a":1}`, got)
	got, ok = MockReply(ctx, "empty")
	assert.True(t, ok)
	assert.Empty(t, got)
	_, ok = MockReply(ctx, "other")
	assert.False(t, ok)
	_, ok = MockReply(context.Background(), "llm")
	assert.False(t, ok)
	//nolint:staticcheck // a nil context has no mocks
	_, ok = MockReply(nil, "llm")
	assert.False(t, ok)
	assert.Equal(t, context.Background(), WithMockReplies(context.Background(), nil))
}

func TestWithApprover(t *testing.T) {
	ctx := context.Background()
	assert.Nil(t, ApproverFrom(ctx))
	assert.Nil(t, ApproverFrom(nil)) //nolint:staticcheck // a nil context has no approver
	assert.Equal(t, ctx, WithApprover(ctx, nil))
	ctx = WithApprover(ctx, func(name, _ string) (bool, error) { return name == "ok", nil })
	a := ApproverFrom(ctx)
	require.NotNil(t, a)
	got, err := a("ok", "")
	require.NoError(t, err)
	assert.True(t, got)
}

func TestParseMockChat(t *testing.T) {
	for _, plain := range []interface{}{nil, "hi", map[string]interface{}{"answer": 1}} {
		_, ok, err := ParseMockChat(plain)
		require.NoError(t, err)
		assert.False(t, ok)
	}
	call := map[string]interface{}{"name": "calc", "arguments": map[string]interface{}{"n": 1}}
	mock := map[string]interface{}{"toolCalls": []interface{}{call}}
	chat, ok, err := ParseMockChat(mock)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Nil(t, chat.ReplyText())
	assert.Equal(t, []MockToolCall{{Name: "calc", Arguments: map[string]any{"n": 1.0}}}, chat.ToolCalls)

	mock["reply"] = map[string]interface{}{"answer": 42}
	chat, _, err = ParseMockChat(mock)
	require.NoError(t, err)
	assert.JSONEq(t, `{"answer": 42}`, *chat.ReplyText())

	call["result"] = "two"
	chat, _, err = ParseMockChat(mock)
	require.NoError(t, err)
	text, mocked := chat.ToolCalls[0].ResultText()
	assert.True(t, mocked)
	assert.Equal(t, "two", text)
	_, mocked = MockToolCall{Name: "calc"}.ResultText()
	assert.False(t, mocked)

	call["args"] = 1
	_, _, err = ParseMockChat(mock)
	require.ErrorContains(t, err, `unknown field "args"`)
}
