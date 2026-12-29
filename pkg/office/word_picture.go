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

package office

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"  // the sizes of GIF pictures
	_ "image/jpeg" // the sizes of JPEG pictures
	_ "image/png"  // the sizes of PNG pictures
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
)

const (
	drawingNS = "http://schemas.openxmlformats.org/drawingml/2006/"

	// Word measures a picture in EMU: 914400 for an inch, so 9525 for a
	// pixel of a screen with 96 pixels for an inch.
	emuPerPixel = 9525
	// The room of a picture on an A4 page with the margins of NewDocument.
	maxPictureWidth  = 5760000
	maxPictureHeight = 8000000
	// MaxPictureBytes is the largest picture file that goes into a document.
	MaxPictureBytes = 8 << 20
)

// wordPicture is a picture file inside the document.
type wordPicture struct {
	name string // image1.png
	data []byte
}

// picture puts the file of a Markdown picture into the document. A picture
// that cannot go in is its description, with a note that says why.
func (w *wordWriter) picture(n *ast.Image, look string) string {
	description := w.inline(n, look)
	if w.read == nil {
		return description
	}
	address := string(n.Destination)
	name, isFile := pictureFile(address)
	if !isFile {
		w.note(address + " is not a file, the document has its description: a picture on the internet is not loaded")
		return description
	}
	data, err := w.read(name)
	if err != nil {
		w.note(name + " is not in the document, the document has its description: " + err.Error())
		return description
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	switch {
	case err != nil || config.Width <= 0 || config.Height <= 0:
		w.note(name + " is not a PNG, JPEG or GIF picture, the document has its description: " +
			"image_write changes a WebP, BMP or TIFF picture, and chart_write makes a .png")
		return description
	case len(data) > MaxPictureBytes:
		w.note(name + " is larger than 8 MB, the document has its description: make it smaller with image_write")
		return description
	}
	number := len(w.pictures) + 1
	file := "image" + strconv.Itoa(number) + "." + format
	w.pictures = append(w.pictures, wordPicture{name: file, data: data})
	w.formats[format] = true
	id := "rIdPicture" + strconv.Itoa(number)
	fmt.Fprintf(&w.relations, `<Relationship Id="%s" Type="%s/image" Target="media/%s"/>`, id, relationNS, file)

	width, height := config.Width*emuPerPixel, config.Height*emuPerPixel
	if width > maxPictureWidth {
		width, height = maxPictureWidth, height*maxPictureWidth/width
	}
	if height > maxPictureHeight {
		width, height = width*maxPictureHeight/height, maxPictureHeight
	}
	size := fmt.Sprintf(`cx="%d" cy="%d"`, max(width, 1), max(height, 1))
	label := escapeXML(strings.TrimSpace(w.plain(n)))
	return `<w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent ` + size + `/>` +
		fmt.Sprintf(`<wp:docPr id="%d" name="Picture %d" descr="%s"/>`, number, number, label) +
		`<a:graphic xmlns:a="` + drawingNS + `main"><a:graphicData uri="` + drawingNS + `picture">` +
		`<pic:pic xmlns:pic="` + drawingNS + `picture"><pic:nvPicPr>` +
		fmt.Sprintf(
			`<pic:cNvPr id="%d" name="%s"/>`,
			number,
			escapeXML(path.Base(name)),
		) + `<pic:cNvPicPr/></pic:nvPicPr>` +
		`<pic:blipFill><a:blip r:embed="` + id + `"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>` +
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext ` + size + `/></a:xfrm>` +
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic>` +
		`</wp:inline></w:drawing></w:r>`
}

// plain is the text of an element without its marks.
func (w *wordWriter) plain(parent ast.Node) string {
	var b strings.Builder
	for n := parent.FirstChild(); n != nil; n = n.NextSibling() {
		if text, isText := n.(*ast.Text); isText {
			b.WriteString(plainText(text, w.source))
		} else {
			b.WriteString(w.plain(n))
		}
	}
	return b.String()
}

func (w *wordWriter) note(text string) {
	for _, n := range w.notes {
		if n == text {
			return
		}
	}
	w.notes = append(w.notes, text)
}

// pictureFile gives the file that the address of a picture names, and false
// for an address on the internet or one that holds its data. A space can be
// %20, as in an address.
func pictureFile(address string) (string, bool) {
	address = strings.TrimSpace(address)
	if address == "" || strings.HasPrefix(address, "//") {
		return "", false
	}
	const drive = 2
	if len(address) > drive && address[1] == ':' && (address[drive] == '\\' || address[drive] == '/') {
		return address, true // a Windows path such as C:\pictures\a.png
	}
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" || parsed.Path == "" {
		return "", false
	}
	return parsed.Path, true
}
