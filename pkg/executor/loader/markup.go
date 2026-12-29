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

package loader

import (
	"fmt"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/marktext"
	"github.com/kdeps/kdeps/v3/pkg/textenc"
)

const (
	typeMarkdown = "markdown"
	typeHTML     = "html"

	metaTitle    = "title"
	metaHeading  = "heading"
	metaHeadings = "headings"
	metaLevel    = "level"

	headingMarks = "######"
)

// loadMarkdown reads a Markdown file. The values of its front matter go to the
// metadata, and its text is the Markdown without that block.
func loadMarkdown(source string, sections bool) ([]Document, error) {
	data, err := readSourceBytes(source)
	if err != nil {
		return nil, fmt.Errorf("loader markdown: %w", err)
	}
	text, isText := textenc.Read(data, "")
	if !isText {
		return nil, notText(source, data)
	}
	return markdownDocuments(text, sections), nil
}

// loadHTML reads a web page as Markdown, so that its headings, lists, tables
// and links stay apart. Its title goes to the metadata.
func loadHTML(source string, sections bool) ([]Document, error) {
	data, err := readSourceBytes(source)
	if err != nil {
		return nil, fmt.Errorf("loader html: %w", err)
	}
	docs, err := htmlDocuments(textenc.Text(data, "text/html"), sections)
	if err != nil {
		return nil, fmt.Errorf("loader html: parse %s: %w", source, err)
	}
	return docs, nil
}

func htmlDocuments(text string, sections bool) ([]Document, error) {
	page, err := marktext.ToMarkdown(text, "")
	if err != nil {
		return nil, err
	}
	docs := markdownDocuments(page.Markdown, sections)
	for i := range docs {
		if page.Title != "" {
			docs[i].Metadata[metaTitle] = page.Title
		}
	}
	return docs, nil
}

// markdownDocuments gives one document for a Markdown text, or with sections
// one for each heading that has text below it.
func markdownDocuments(text string, sections bool) []Document {
	doc := marktext.Read(text)
	meta := func() map[string]interface{} {
		out := map[string]interface{}{}
		for name, value := range doc.Meta {
			// The source is the path of the file, also when the file names another.
			if name != "source" {
				out[name] = value
			}
		}
		if doc.Title != "" {
			out[metaTitle] = doc.Title
		}
		return out
	}
	if !sections {
		return []Document{{Content: doc.Body, Metadata: meta()}}
	}
	var docs []Document
	var above []string // the titles of the headings that a section is under
	for _, section := range doc.Sections {
		if section.Level > 0 {
			above = append(
				above[:min(len(above), section.Level-1)],
				make([]string, max(0, section.Level-1-len(above)))...)
			above = append(above, section.Title)
		}
		if section.Text == "" {
			continue
		}
		content := section.Text
		values := meta()
		if section.Level > 0 {
			content = headingMarks[:section.Level] + " " + section.Title + "\n\n" + section.Text
			values[metaHeading] = section.Title
			values[metaLevel] = section.Level
			values[metaHeadings] = strings.Join(named(above), " > ")
		}
		docs = append(docs, Document{Content: content, Metadata: values})
	}
	if len(docs) == 0 {
		return []Document{{Content: doc.Body, Metadata: meta()}}
	}
	return docs
}

// named leaves out the levels that have no heading.
func named(titles []string) []string {
	out := make([]string, 0, len(titles))
	for _, title := range titles {
		if title != "" {
			out = append(out, title)
		}
	}
	return out
}

// isMarkdownName reports a file name that ends as a Markdown file does.
func isMarkdownName(name string) bool {
	return extensionLoaderTypes[strings.ToLower(extOf(name))] == typeMarkdown
}

// extOf gives the extension of a path with either kind of slash.
func extOf(name string) string {
	base := name[strings.LastIndexAny(name, `/\`)+1:]
	if dot := strings.LastIndex(base, "."); dot > 0 {
		return base[dot:]
	}
	return ""
}
