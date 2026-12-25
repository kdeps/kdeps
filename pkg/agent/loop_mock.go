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

package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	executorLLM "github.com/kdeps/kdeps/v3/pkg/executor/llm"
)

// mockModel is the model of a chat with loop: in a kdeps test case whose
// mock: calls tools: one call per round, then the reply.
type mockModel struct {
	mu    sync.Mutex
	calls []domain.MockToolCall
	reply *string
	round int
}

// loopModel makes the model calls of one loop request.
func loopModel(req executorLLM.LoopRequest) Streamer {
	if len(req.MockCalls) > 0 {
		return &mockModel{calls: req.MockCalls, reply: req.MockReply}
	}
	return executorLLM.NewAdapter(req.Ctx, req.BaseURL)
}

// StreamChat implements Streamer.
func (m *mockModel) StreamChat(
	_ context.Context, cfg *domain.ChatConfig, w io.Writer,
) (string, []domain.StreamedToolCall, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.round < len(m.calls) {
		call := m.calls[m.round]
		m.round++
		args := []byte("{}")
		if call.Arguments != nil {
			var err error
			if args, err = json.Marshal(call.Arguments); err != nil {
				return "", nil, fmt.Errorf("mock: arguments of %s: %w", call.Name, err)
			}
		}
		return "", []domain.StreamedToolCall{{
			ID: fmt.Sprintf("mock_%d", m.round), Name: call.Name, Arguments: string(args),
		}}, nil
	}
	text := lastToolResult(cfg)
	if m.reply != nil {
		text = *m.reply
	}
	_, _ = io.WriteString(w, text)
	return text, nil, nil
}

// result is the mocked result of the call that runs now, if it has one.
func (m *mockModel) result(tool string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.round < 1 || m.round > len(m.calls) {
		return "", false, nil
	}
	if text, ok := m.calls[m.round-1].ResultText(); ok {
		return text, true, nil
	}
	if tool == toolNameSubagent {
		return "", false, domain.ErrMockSubagent
	}
	return "", false, nil
}

// lastToolResult is the text of the last tool message that cfg sends.
func lastToolResult(cfg *domain.ChatConfig) string {
	var messages []map[string]any
	if json.Unmarshal([]byte(cfg.Messages), &messages) != nil {
		return ""
	}
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i]["role"] == "tool" {
			text, _ := messages[i]["content"].(string)
			return text
		}
	}
	return ""
}
