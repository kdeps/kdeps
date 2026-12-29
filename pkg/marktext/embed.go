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

package marktext

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"path"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// MaxPictureBytes is the largest picture file that EmbedPictures puts in a page.
const MaxPictureBytes = 8 << 20

// EmbedPictures puts the picture files that a piece of HTML names inside it,
// so that the page is one file that shows its pictures on any computer. read
// gives the bytes of a file by the name in the HTML. A picture with an address
// on the web stays a link. It returns the HTML, the number of pictures that
// are now inside it, and a note for each file that is not.
func EmbedPictures(part string, read func(name string) ([]byte, error)) (string, int, []string) {
	body := &html.Node{Type: html.ElementNode, DataAtom: atom.Body, Data: "body"}
	nodes, err := html.ParseFragment(strings.NewReader(part), body)
	if err != nil {
		return part, 0, nil
	}
	e := &embedder{read: read, seen: map[string]string{}}
	for _, node := range nodes {
		e.walk(node)
	}
	if e.count == 0 {
		return part, 0, e.notes
	}
	var out strings.Builder
	for _, node := range nodes {
		if err = html.Render(&out, node); err != nil {
			return part, 0, e.notes
		}
	}
	return out.String(), e.count, e.notes
}

type embedder struct {
	read  func(string) ([]byte, error)
	seen  map[string]string // the data address of each file that was read
	count int
	notes []string
}

func (e *embedder) walk(n *html.Node) {
	if n.Type == html.ElementNode && n.Data == "img" {
		for i, a := range n.Attr {
			if a.Key == "src" {
				n.Attr[i].Val = e.address(a.Val)
			}
		}
	}
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		e.walk(child)
	}
}

// address gives the data address of a picture file, or the address as it is.
func (e *embedder) address(src string) string {
	name, isFile := fileOf(src)
	if !isFile {
		return src
	}
	if done, isDone := e.seen[name]; isDone {
		if done == "" {
			return src
		}
		e.count++
		return done
	}
	e.seen[name] = ""
	data, err := e.read(name)
	if err != nil {
		e.notes = append(e.notes, name+" is not in the page, it stays a link: "+err.Error())
		return src
	}
	kind := pictureType(name, data)
	switch {
	case kind == "":
		e.notes = append(e.notes, name+" is not a picture, it stays a link")
		return src
	case len(data) > MaxPictureBytes:
		e.notes = append(e.notes, name+" is larger than 8 MB, it stays a link: make it smaller with image_write")
		return src
	}
	e.seen[name] = "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data)
	e.count++
	return e.seen[name]
}

// fileOf gives the file that the address of a picture names, and false for an
// address on the web or one that holds its data.
func fileOf(src string) (string, bool) {
	src = strings.TrimSpace(src)
	if src == "" || strings.HasPrefix(src, "//") {
		return "", false
	}
	if len(src) > 2 && src[1] == ':' && (src[2] == '\\' || src[2] == '/') {
		return src, true // a Windows path such as C:\pictures\a.png
	}
	parsed, err := url.Parse(src)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" || parsed.Path == "" {
		return "", false
	}
	return parsed.Path, true
}

// pictureType gives the media type of a picture, or "" for another file.
func pictureType(name string, data []byte) string {
	if strings.EqualFold(path.Ext(name), ".svg") {
		return "image/svg+xml"
	}
	kind, _, _ := strings.Cut(http.DetectContentType(data), ";")
	if strings.HasPrefix(kind, "image/") {
		return kind
	}
	return ""
}
