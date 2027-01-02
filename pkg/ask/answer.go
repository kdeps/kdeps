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

package ask

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"slices"
	"strings"
)

// answerNames are the fields of an answer that hold its text, as on the page of
// kdeps add page.
func answerNames() []string {
	return []string{"answer", "message", "reply", "text", "summary", "result"}
}

// Shown is an answer for a person.
type Shown struct {
	// Text is the answer itself.
	Text string
	// Rest are the other fields of an answer whose text is in one field.
	Rest []string
}

// IsFile reports whether the answer is a file, and not a value.
func (a *Answer) IsFile() bool { return a.Type != typeJSON || a.Name != "" }

// FileName is the name of the file, or one from its type.
func (a *Answer) FileName() string {
	if a.Name != "" {
		return SavedName(a.Name)
	}
	// The list of the computer has more than one ending for a type, in the order
	// of the alphabet.
	common := map[string]string{
		"text/plain": ".txt", "text/html": ".html", "text/markdown": ".md", "image/jpeg": ".jpg",
		"audio/mpeg": ".mp3", "video/mp4": ".mp4", "application/octet-stream": ".bin",
	}
	if ending := common[a.Type]; ending != "" {
		return "answer" + ending
	}
	if endings, err := mime.ExtensionsByType(a.Type); err == nil && len(endings) > 0 {
		return "answer" + endings[0]
	}
	return "answer.bin"
}

// IsText reports whether a person can read the file in a terminal.
func (a *Answer) IsText() bool { return a.Name == "" && strings.HasPrefix(a.Type, "text/") }

// Show is the answer as a person reads it: the text when the answer has one,
// else JSON with two spaces.
func (a *Answer) Show() Shown {
	if a.IsFile() {
		return Shown{Text: string(a.Body)}
	}
	data := json.RawMessage(a.Body)
	var doc map[string]json.RawMessage
	if json.Unmarshal(a.Body, &doc) == nil && doc["data"] != nil {
		data = doc["data"]
	}
	if text, ok := textOf(data); ok {
		return Shown{Text: text}
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil {
		return Shown{Text: indented(data)}
	}
	if len(fields) == 1 {
		for _, only := range fields {
			if text, ok := textOf(only); ok {
				return Shown{Text: text}
			}
			return Shown{Text: indented(only)}
		}
	}
	for _, name := range answerNames() {
		text, ok := textOf(fields[name])
		if !ok {
			continue
		}
		shown := Shown{Text: text}
		for other, value := range fields {
			if other != name {
				shown.Rest = append(shown.Rest, fmt.Sprintf("%s: %s", other, short(value)))
			}
		}
		slices.Sort(shown.Rest)
		return shown
	}
	return Shown{Text: indented(data)}
}

// textOf is the text of a JSON string, or of null.
func textOf(data json.RawMessage) (string, bool) {
	var text *string
	if len(data) == 0 || json.Unmarshal(data, &text) != nil {
		return "", false
	}
	if text == nil {
		return "", true
	}
	return *text, true
}

// short is one line for a field next to the text.
func short(data json.RawMessage) string {
	text, ok := textOf(data)
	if !ok {
		text = indented(data)
	}
	const most = 200
	text = strings.Join(strings.Fields(text), " ")
	if runes := []rune(text); len(runes) > most {
		return string(runes[:most]) + "..."
	}
	return text
}

func indented(data json.RawMessage) string {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var value any
	if dec.Decode(&value) != nil {
		return string(data)
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if enc.Encode(value) != nil {
		return string(data)
	}
	return strings.TrimSpace(b.String())
}
