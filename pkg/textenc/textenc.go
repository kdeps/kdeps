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

// Package textenc reads text in the encoding it was written in. kdeps works
// with UTF-8 only, and files from Excel, older Windows programs and web pages
// often are something else: without this, café arrives as caf\xe9 and a model
// sees caf�.
package textenc

import (
	"bytes"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
)

// Text is data as UTF-8 text. The encoding is, in this order: the byte order
// mark, the charset of contentType (a Content-Type header, or ""), the charset
// that an HTML page or an XML file names, UTF-8 when the bytes are valid
// UTF-8, and else the one that fits the bytes best. Data that is not text,
// such as a picture, stays as it is.
func Text(data []byte, contentType string) string {
	text, _ := Read(data, contentType)
	return text
}

// Read is Text, and reports whether data is text.
func Read(data []byte, contentType string) (string, bool) {
	media, params, _ := mime.ParseMediaType(contentType)
	if !textMedia(media) {
		return string(data), false
	}
	if enc := markedEncoding(data); enc != nil {
		return decode(enc, data), true
	}
	if name := params["charset"]; name != "" {
		if enc, canonical := charset.Lookup(name); enc != nil {
			if canonical == "utf-8" && !utf8.Valid(data) {
				return Read(data, media) // the header is wrong
			}
			return decode(enc, data), true
		}
	}
	if utf8.Valid(data) && bytes.IndexByte(data, 0) < 0 {
		return string(data), true
	}
	if enc := wideEncoding(data); enc != nil {
		return decode(enc, data), true
	}
	if binary(data) {
		return string(data), false
	}
	if enc := namedEncoding(data); enc != nil {
		return decode(enc, data), true
	}
	return decode(guess(data), data), true
}

// textMedia reports a media type whose content is text. An empty one can be.
func textMedia(media string) bool {
	if media == "" || strings.HasPrefix(media, "text/") {
		return true
	}
	for _, end := range []string{"json", "xml", "yaml", "javascript", "csv", "x-www-form-urlencoded", "x-ndjson"} {
		if strings.HasSuffix(media, end) {
			return true
		}
	}
	return false
}

// markedEncoding is the encoding that a byte order mark names, or nil.
func markedEncoding(data []byte) encoding.Encoding {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return unicode.UTF8BOM
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return unicode.UTF16(unicode.LittleEndian, unicode.UseBOM)
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return unicode.UTF16(unicode.BigEndian, unicode.UseBOM)
	}
	return nil
}

// wideEncoding finds UTF-16 without a byte order mark: in text with spaces and
// line ends, every second byte of many characters is zero.
func wideEncoding(data []byte) encoding.Encoding {
	const (
		width = 2 // bytes of a character
		share = 4 // at least one character in four is ASCII
	)
	if len(data)%width != 0 || len(data) < share {
		return nil
	}
	var zero [width]int
	for i, b := range data {
		if b == 0 {
			zero[i%width]++
		}
	}
	chars := len(data) / width
	switch {
	case zero[0] == 0 && zero[1]*share >= chars:
		return unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
	case zero[1] == 0 && zero[0]*share >= chars:
		return unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM)
	}
	return nil
}

// binary reports data that is not text in any encoding: a known file type, or
// control characters that no text has.
func binary(data []byte) bool {
	for _, b := range data {
		if b < '\t' || (b > '\r' && b < ' ' && b != 0x1B && b != 0x1A) {
			return true
		}
	}
	kind := http.DetectContentType(data)
	return !strings.HasPrefix(kind, "text/") && kind != "application/octet-stream"
}

// namedEncoding is the encoding that the text itself names: <meta charset> of
// an HTML page, or encoding= of an XML declaration.
func namedEncoding(data []byte) encoding.Encoding {
	const headBytes = 1024
	head := bytes.TrimSpace(data[:min(len(data), headBytes)])
	if !bytes.HasPrefix(head, []byte("<")) {
		return nil
	}
	if rest, found := bytes.CutPrefix(head, []byte("<?xml")); found {
		declaration, _, _ := bytes.Cut(rest, []byte("?>"))
		if _, value, has := bytes.Cut(declaration, []byte("encoding=")); has {
			enc, _ := charset.Lookup(firstQuoted(string(value)))
			if enc != nil {
				return enc
			}
		}
	}
	// DetermineEncoding answers with a default when no <meta> names one.
	if !bytes.Contains(bytes.ToLower(head), []byte("charset")) {
		return nil
	}
	enc, name, _ := charset.DetermineEncoding(head, "")
	if name == "utf-8" {
		return nil // the page names UTF-8, and its bytes are something else
	}
	return enc
}

// firstQuoted is the text in the first pair of quotes of s.
func firstQuoted(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '"' || r == '\'' })
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func decode(enc encoding.Encoding, data []byte) string {
	out, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return strings.ToValidUTF8(string(data), "\uFFFD")
	}
	return string(out)
}
