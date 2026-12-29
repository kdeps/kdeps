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

// Package marktext turns Markdown into HTML, HTML into Markdown, and reads the
// parts of a Markdown text: its front matter, headings, links and tables.
package marktext

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

// HTMLOptions says how ToHTML writes its HTML.
type HTMLOptions struct {
	// Page asks for a whole page, with a head and a style, and not for a part
	// to put in a page.
	Page bool
	// Title is the title of the page. Empty is the title of the front matter,
	// or the first heading.
	Title string
	// Lang is the language of the page, such as "en" or "nl".
	Lang string
	// Raw keeps every piece of HTML that the Markdown holds, also a script.
	Raw bool
}

// Written is what WritePage made.
type Written struct {
	HTML     string
	Title    string
	Pictures int      // the pictures that are inside the page
	Notes    []string // what is not as asked, such as a picture that was not found
}

// WritePage writes Markdown as a whole web page that is one file: the picture
// files that the text names are inside the page. read gives the bytes of such
// a file; with no read, the pictures stay links.
func WritePage(markdown string, options HTMLOptions, read func(name string) ([]byte, error)) (Written, error) {
	meta, body := FrontMatter(markdown)
	part, err := htmlPart(body, options.Raw)
	if err != nil {
		return Written{}, err
	}
	done := Written{Title: options.Title}
	if done.Title == "" {
		done.Title = titleOf(meta, body)
	}
	if read != nil {
		part, done.Pictures, done.Notes = EmbedPictures(part, read)
	}
	done.HTML = pageOf(part, done.Title, langOf(options, meta))
	return done, nil
}

// pageStyle is the look of a page: one column that reads well on a phone and
// on paper, in light and in dark.
const pageStyle = `:root{color-scheme:light dark}` +
	`body{font-family:system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;line-height:1.55;` +
	`max-width:46rem;margin:2rem auto;padding:0 1rem}` +
	`h1,h2,h3{line-height:1.25}` +
	`img{max-width:100%;height:auto}` +
	`pre{overflow-x:auto;padding:.8rem;border:1px solid #8884;border-radius:6px}` +
	`code{font-family:ui-monospace,Menlo,Consolas,monospace;font-size:.92em}` +
	`table{border-collapse:collapse;margin:1rem 0}` +
	`th,td{border:1px solid #8886;padding:.35rem .7rem;text-align:left}` +
	`th{background:#8882}` +
	`blockquote{margin:1rem 0;padding:0 1rem;border-left:4px solid #8886}` +
	`hr{border:0;border-top:1px solid #8886}` +
	`li>input{margin-right:.4rem}`

func markdownEngine() goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(
			extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
			extension.Strikethrough,
			extension.Linkify,
			extension.TaskList,
			extension.Footnote,
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(gmhtml.WithUnsafe()),
	)
}

var (
	codeClass     = regexp.MustCompile(`^language-[\w+#.-]+$`)
	footnoteClass = regexp.MustCompile(`^(footnotes|footnote-ref|footnote-backref)$`)
	checkboxType  = regexp.MustCompile(`^checkbox$`)
	footnoteRole  = regexp.MustCompile(`^doc-[a-z]+$`)
)

// safeHTML returns the rules for the HTML of a text that someone else wrote:
// a model, a user, a web page. Text, tables, links and pictures stay; a script,
// a style, a form and a link that runs a script go.
func safeHTML() *bluemonday.Policy {
	policy := bluemonday.UGCPolicy()
	policy.RequireNoFollowOnLinks(false)
	policy.AllowAttrs("class").Matching(codeClass).OnElements("code")
	policy.AllowAttrs("class").Matching(footnoteClass).OnElements("div", "a", "sup")
	policy.AllowAttrs("type").Matching(checkboxType).OnElements("input")
	policy.AllowAttrs("checked", "disabled").OnElements("input")
	policy.AllowAttrs("role").Matching(footnoteRole).OnElements("a", "div", "section")
	return policy
}

// ToHTML writes Markdown as HTML: headings, lists, tables, links, pictures,
// code, task lists and footnotes. Front matter at the top is left out.
func ToHTML(markdown string, options HTMLOptions) (string, error) {
	meta, body := FrontMatter(markdown)
	part, err := htmlPart(body, options.Raw)
	if err != nil {
		return "", err
	}
	if !options.Page && options.Title == "" {
		return part, nil
	}
	title := options.Title
	if title == "" {
		title = titleOf(meta, body)
	}
	return pageOf(part, title, langOf(options, meta)), nil
}

// htmlPart gives the HTML of a Markdown text without front matter.
func htmlPart(body string, raw bool) (string, error) {
	var out bytes.Buffer
	if err := markdownEngine().Convert([]byte(body), &out); err != nil {
		return "", fmt.Errorf("the Markdown cannot be read: %w", err)
	}
	if raw {
		return out.String(), nil
	}
	return safeHTML().Sanitize(out.String()), nil
}

func langOf(options HTMLOptions, meta map[string]any) string {
	if options.Lang != "" {
		return options.Lang
	}
	lang, _ := meta["lang"].(string)
	return lang
}

// pageOf puts a head with a title and a style around the HTML of a text.
func pageOf(part, title, lang string) string {
	var page strings.Builder
	page.WriteString("<!doctype html>\n<html")
	if lang != "" {
		page.WriteString(` lang="` + html.EscapeString(strings.ReplaceAll(lang, `"`, "")) + `"`)
	}
	page.WriteString(">\n<head>\n<meta charset=\"utf-8\">\n" +
		"<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	page.WriteString("<title>" + html.EscapeString(title) + "</title>\n")
	page.WriteString("<style>" + pageStyle + "</style>\n</head>\n<body>\n")
	page.WriteString(part)
	page.WriteString("</body>\n</html>\n")
	return page.String()
}

// titleOf gives the title of a Markdown text: the one of its front matter, or
// its first heading.
func titleOf(meta map[string]any, body string) string {
	return titleFrom(meta, Read(body).Headings)
}
