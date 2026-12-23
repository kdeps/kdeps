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

package llm

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
	lcopenai "github.com/tmc/langchaingo/llms/openai"
)

// imageForm gives each client an image in the form that it can send. The
// OpenAI client sends an image only as a URL, and a data URI is one. The
// others (Anthropic, Google, Bedrock, native Ollama) take only the bytes.
type imageForm struct {
	llms.Model

	urls bool
}

func withImageForm(model llms.Model) llms.Model {
	_, urls := model.(*lcopenai.LLM)
	return &imageForm{Model: model, urls: urls}
}

func (m *imageForm) GenerateContent(
	ctx context.Context, messages []llms.MessageContent, options ...llms.CallOption,
) (*llms.ContentResponse, error) {
	converted := make([]llms.MessageContent, len(messages))
	for i, message := range messages {
		parts := make([]llms.ContentPart, len(message.Parts))
		for j, part := range message.Parts {
			parts[j] = m.convert(part)
		}
		converted[i] = llms.MessageContent{Role: message.Role, Parts: parts}
	}
	return m.Model.GenerateContent(ctx, converted, options...)
}

func (m *imageForm) convert(part llms.ContentPart) llms.ContentPart {
	switch p := part.(type) {
	case llms.BinaryContent:
		if m.urls && strings.HasPrefix(p.MIMEType, "image/") {
			return llms.ImageURLPart(dataURI(p.MIMEType, p.Data))
		}
	case llms.ImageURLContent:
		if mimeType, data, ok := parseDataURI(p.URL); ok && !m.urls {
			return llms.BinaryPart(mimeType, data)
		}
	}
	return part
}

func dataURI(mimeType string, data []byte) string {
	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(data))
}

func parseDataURI(uri string) (string, []byte, bool) {
	rest, ok := strings.CutPrefix(uri, "data:")
	if !ok {
		return "", nil, false
	}
	mimeType, encoded, ok := strings.Cut(rest, ";base64,")
	if !ok {
		return "", nil, false
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	return mimeType, data, err == nil
}
