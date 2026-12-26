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

// Package office reads and writes the files of office programs: Excel, Word,
// PowerPoint and OpenDocument. They are ZIP archives of XML, so kdeps needs no
// other program for them.
package office

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"
)

// Kind is a type of office file.
type Kind string

// The kinds of files that this package reads. None is any other file.
const (
	None Kind = ""
	XLSX Kind = "xlsx"
	DOCX Kind = "docx"
	PPTX Kind = "pptx"
	ODS  Kind = "ods"
	ODT  Kind = "odt"
	ODP  Kind = "odp"
)

// Kinds is every kind that this package reads.
func Kinds() []Kind { return []Kind{XLSX, DOCX, PPTX, ODS, ODT, ODP} }

// ErrOldFile is a file of Excel, Word or PowerPoint 97-2003, or a newer one
// with a password: both have the same container, and kdeps reads neither.
var ErrOldFile = errors.New("this is an old Office file (.xls, .doc, .ppt) or it has a password: " +
	"open it in Excel, Word or PowerPoint and save it as .xlsx, .docx or .pptx, without a password")

const (
	// maxPartBytes stops an archive that is small on disk and huge in memory.
	maxPartBytes = 256 << 20
	// maxDepth is far more than the nesting of any real document.
	maxDepth = 500

	contentPart = "content.xml"
)

// IsOld reports a file that has the container of ErrOldFile.
func IsOld(data []byte) bool {
	return bytes.HasPrefix(data, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1})
}

// Detect is the kind of a file. It reads the bytes, because an upload often
// has no extension.
func Detect(data []byte) Kind {
	if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return None
	}
	files, err := openArchive(data)
	if err != nil {
		return None
	}
	switch {
	case files.has("xl/workbook.xml"):
		return XLSX
	case files.has("word/document.xml"):
		return DOCX
	case files.has("ppt/presentation.xml"):
		return PPTX
	}
	media, _ := files.read("mimetype")
	switch name := strings.TrimSpace(string(media)); {
	case strings.HasPrefix(name, "application/vnd.oasis.opendocument.spreadsheet"):
		return ODS
	case strings.HasPrefix(name, "application/vnd.oasis.opendocument.text"):
		return ODT
	case strings.HasPrefix(name, "application/vnd.oasis.opendocument.presentation"):
		return ODP
	}
	return None
}

// IsName reports a file name with the extension of a file that this package
// reads.
func IsName(name string) bool {
	ext := Kind(strings.TrimPrefix(strings.ToLower(path.Ext(name)), "."))
	return ext == "xlsm" || slices.Contains(Kinds(), ext)
}

// Section is a part of a file that stands on its own: a sheet, a slide, or
// the whole of a document.
type Section struct {
	// Sheet is the name of a sheet, and Slide the number of a slide.
	Sheet string
	Slide int
	// Text is Markdown, and CSV for a sheet.
	Text string
}

// Sections is the text of a file.
func Sections(data []byte) ([]Section, error) {
	if IsOld(data) {
		return nil, ErrOldFile
	}
	kind := Detect(data)
	files, err := openArchive(data)
	if err != nil {
		return nil, err
	}
	switch kind {
	case XLSX, ODS:
		return sheetSections(data)
	case DOCX:
		return documentSection(wordText(files))
	case ODT:
		return documentSection(odfText(files))
	case PPTX:
		return slideSections(files)
	case ODP:
		return odfSlides(files)
	case None:
	}
	return nil, errors.New("this is not a Word, Excel, PowerPoint or OpenDocument file")
}

func documentSection(text string, err error) ([]Section, error) {
	if err != nil {
		return nil, err
	}
	return []Section{{Text: text}}, nil
}

// Text is the text of a whole file, with a title above each sheet and slide.
func Text(data []byte) (string, error) {
	sections, err := Sections(data)
	if err != nil {
		return "", err
	}
	var parts []string
	for _, s := range sections {
		switch {
		case s.Sheet != "":
			parts = append(parts, fmt.Sprintf("Sheet %q:\n%s", s.Sheet, strings.TrimSpace(s.Text)))
		case s.Slide > 0:
			parts = append(parts, fmt.Sprintf("Slide %d:\n%s", s.Slide, s.Text))
		default:
			parts = append(parts, s.Text)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n")), nil
}

// archive is the parts of an office file.
type archive map[string]*zip.File

func openArchive(data []byte) (archive, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("the file is damaged: %w", err)
	}
	files := make(archive, len(reader.File))
	for _, f := range reader.File {
		files[strings.TrimPrefix(f.Name, "/")] = f
	}
	return files, nil
}

func (a archive) has(name string) bool { return a[name] != nil }

// read is the content of a part.
func (a archive) read(name string) ([]byte, error) {
	f := a[name]
	if f == nil {
		return nil, fmt.Errorf("the file has no part %s", name)
	}
	r, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("the file is damaged: %s: %w", name, err)
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, maxPartBytes+1))
	if err != nil {
		return nil, fmt.Errorf("the file is damaged: %s: %w", name, err)
	}
	if len(data) > maxPartBytes {
		return nil, fmt.Errorf("the part %s of the file is too large", name)
	}
	return data, nil
}

// related maps the ids in a part to the parts that they point at.
func (a archive) related(part string) map[string]string {
	out := map[string]string{}
	root, err := a.tree(relationsOf(part))
	if err != nil {
		return out
	}
	for _, rel := range root.all("Relationship") {
		target := rel.attr("Target")
		if rel.attr("TargetMode") == "External" {
			continue
		}
		if strings.HasPrefix(target, "/") {
			target = target[1:]
		} else {
			target = path.Join(path.Dir(part), target)
		}
		out[rel.attr("Id")] = target
	}
	return out
}

// relationsOf is the part that has the relations of another part.
func relationsOf(part string) string {
	return path.Join(path.Dir(part), "_rels", path.Base(part)+".rels")
}

// node is an XML element. Text between elements is a node without a name.
type node struct {
	name     string
	text     string
	attrs    []xml.Attr
	children []*node
}

func (a archive) tree(part string) (*node, error) {
	data, err := a.read(part)
	if err != nil {
		return nil, err
	}
	return parseTree(data)
}

func parseTree(data []byte) (*node, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	root := &node{}
	open := []*node{root}
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return root, nil
		}
		if err != nil {
			return nil, fmt.Errorf("the file is damaged: %w", err)
		}
		parent := open[len(open)-1]
		switch t := token.(type) {
		case xml.StartElement:
			child := &node{name: t.Name.Local, attrs: slices.Clone(t.Attr)}
			parent.children = append(parent.children, child)
			if open = append(open, child); len(open) > maxDepth {
				return nil, errors.New("the file has too many levels")
			}
		case xml.EndElement:
			open = open[:len(open)-1]
		case xml.CharData:
			parent.children = append(parent.children, &node{text: string(t)})
		}
	}
}

func (n *node) attr(name string) string {
	for _, a := range n.attrs {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// relation is the r:id attribute, which can stand next to an id attribute.
func (n *node) relation() string {
	for _, a := range n.attrs {
		if a.Name.Local == "id" && strings.Contains(a.Name.Space, "relationships") {
			return a.Value
		}
	}
	return ""
}

// child is the first child with a name on the path, or nil.
func (n *node) child(names ...string) *node {
	for _, name := range names {
		if n == nil {
			return nil
		}
		i := slices.IndexFunc(n.children, func(c *node) bool { return c.name == name })
		if i < 0 {
			return nil
		}
		n = n.children[i]
	}
	return n
}

// value is the val attribute of the child on a path.
func (n *node) value(names ...string) string {
	if c := n.child(names...); c != nil {
		return c.attr("val")
	}
	return ""
}

// all is each element with the name, at any level.
func (n *node) all(name string) []*node {
	var out []*node
	for _, c := range n.children {
		if c.name == name {
			out = append(out, c)
			continue
		}
		out = append(out, c.all(name)...)
	}
	return out
}
