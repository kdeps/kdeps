// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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

package barcode

import (
	"image"
	"math"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/aztec"
	"github.com/makiuchi-d/gozxing/datamatrix"
	multiqr "github.com/makiuchi-d/gozxing/multi/qrcode"
	"github.com/makiuchi-d/gozxing/oned"
	"github.com/makiuchi-d/gozxing/qrcode"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// Found is a code that Read found in a picture.
type Found struct {
	// Type is one of Types, or aztec.
	Type string `json:"type"`
	// Text is what the code holds.
	Text string `json:"text"`
	// Kind says what a phone does with the text: url, wifi, contact, email,
	// phone, sms, geo or text.
	Kind string `json:"kind"`
	// Fields are the parts of a text that is not plain, such as the ssid and
	// the password of a Wi-Fi code.
	Fields map[string]string `json:"fields,omitempty"`
}

// The sizes at which Read looks at a picture again, in pixels of its longer side.
const (
	smallSide = 400  // below it a picture is also read at twice its size
	largeSide = 1600 // above it a picture is also read at this size
	grow      = 2

	turnStep    = 15 // degrees between two tries for a barcode at an angle
	quarterTurn = 90
	halfTurn    = 180
)

// Read finds the QR codes and the barcode of a picture. It gives every QR
// code, and one code of each other kind. No code is an empty list.
func Read(img image.Image) []Found {
	for _, view := range views(img) {
		for _, inverted := range []bool{false, true} {
			source := gozxing.NewLuminanceSourceFromImage(view)
			if inverted {
				source = source.Invert()
			}
			if out := readSource(source); len(out) > 0 {
				return out
			}
		}
	}
	return readTurned(img)
}

// readTurned looks for a barcode that lies at an angle. A reader follows a
// straight line through the bars, so the picture is turned in steps until a
// line fits. Only the kinds with a check sum are read: at so many angles a
// row of stripes would be read as a code of the other kinds now and then.
func readTurned(img image.Image) []Found {
	all := views(img)
	if len(all) == 0 {
		return nil
	}
	view := all[len(all)-1]
	if b := view.Bounds(); max(b.Dx(), b.Dy()) > largeSide {
		return nil
	}
	hints := make(map[gozxing.DecodeHintType]any)
	hints[gozxing.DecodeHintType_TRY_HARDER] = true
	for angle := turnStep; angle < halfTurn; angle += turnStep {
		if angle == quarterTurn {
			continue // the readers try this one themselves
		}
		bitmap, err := gozxing.NewBinaryBitmapFromImage(turn(view, float64(angle)))
		if err != nil {
			continue
		}
		for _, reader := range []gozxing.Reader{
			oned.NewMultiFormatUPCEANReader(hints), oned.NewCode128Reader(), oned.NewCode93Reader(),
		} {
			if one, rErr := reader.Decode(bitmap, hints); rErr == nil && one.GetText() != "" {
				return found([]*gozxing.Result{one})
			}
		}
	}
	return nil
}

// turn is the picture turned by an angle in degrees, on a white ground that
// holds all of it.
func turn(img image.Image, degrees float64) image.Image {
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	sin, cos := math.Sincos(degrees * math.Pi / halfTurn)
	side := int(math.Ceil(math.Abs(w*cos) + math.Abs(h*sin)))
	high := int(math.Ceil(math.Abs(w*sin) + math.Abs(h*cos)))
	dst := image.NewRGBA(image.Rect(0, 0, side, high))
	xdraw.Draw(dst, dst.Bounds(), image.White, image.Point{}, xdraw.Src)
	// Turn around the middle of the picture, then move it to the middle of dst.
	cx, cy := w/half+float64(b.Min.X), h/half+float64(b.Min.Y)
	matrix := f64.Aff3{
		cos, -sin, float64(side)/half - cos*cx + sin*cy,
		sin, cos, float64(high)/half - sin*cx - cos*cy,
	}
	xdraw.ApproxBiLinear.Transform(dst, matrix, img, b, xdraw.Over, nil)
	return dst
}

// readSource reads a picture in two ways of telling dark from light.
func readSource(source gozxing.LuminanceSource) []Found {
	for _, binarize := range []func(gozxing.LuminanceSource) gozxing.Binarizer{
		gozxing.NewHybridBinarizer, gozxing.NewGlobalHistgramBinarizer,
	} {
		bitmap, err := gozxing.NewBinaryBitmap(binarize(source))
		if err != nil {
			continue
		}
		if out := found(readBitmap(bitmap)); len(out) > 0 {
			return out
		}
	}
	return nil
}

// found gives each code once, with what its text is for.
func found(results []*gozxing.Result) []Found {
	var out []Found
	seen := map[string]bool{}
	for _, r := range results {
		if r == nil {
			continue
		}
		f := Found{Type: formatName(r.GetBarcodeFormat()), Text: r.GetText()}
		if f.Type == TypeEAN13 && strings.HasPrefix(f.Text, "0") {
			// An EAN-13 code that starts with 0 is a UPC-A code of 12 digits.
			f.Type, f.Text = TypeUPCA, f.Text[1:]
		}
		if key := f.Type + "\x00" + f.Text; !seen[key] {
			seen[key] = true
			f.Kind, f.Fields = Parse(f.Text)
			out = append(out, f)
		}
	}
	return out
}

// views are the picture, and the picture at a size that is easier to read: a
// small code larger, a large photo smaller.
func views(img image.Image) []image.Image {
	b := img.Bounds()
	side := max(b.Dx(), b.Dy())
	out := []image.Image{img}
	switch {
	case side == 0:
		return nil
	case side < smallSide:
		out = append(out, resize(img, grow*b.Dx(), grow*b.Dy()))
	case side > largeSide:
		out = append(out, resize(img, b.Dx()*largeSide/side, b.Dy()*largeSide/side))
	}
	return out
}

func resize(img image.Image, w, h int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	xdraw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, img.Bounds(), xdraw.Src, nil)
	return dst
}

// readBitmap tries each reader. A reader that finds nothing is not an error.
func readBitmap(bitmap *gozxing.BinaryBitmap) []*gozxing.Result {
	hints := make(map[gozxing.DecodeHintType]any)
	hints[gozxing.DecodeHintType_TRY_HARDER] = true
	var out []*gozxing.Result
	if many, err := multiqr.NewQRCodeMultiReader().DecodeMultiple(bitmap, hints); err == nil {
		out = append(out, many...)
	}
	if len(out) == 0 {
		if one, err := qrcode.NewQRCodeReader().Decode(bitmap, hints); err == nil {
			out = append(out, one)
		}
	}
	for _, reader := range []gozxing.Reader{datamatrix.NewDataMatrixReader(), aztec.NewAztecReader()} {
		if one, err := reader.Decode(bitmap, hints); err == nil && strings.TrimSpace(one.GetText()) != "" {
			out = append(out, one)
		}
	}
	// The first kind of barcode that reads wins: a row of bars can look like
	// a short code of another kind.
	for _, reader := range []gozxing.Reader{
		oned.NewMultiFormatUPCEANReader(hints), oned.NewCode128Reader(), oned.NewCode39Reader(),
		oned.NewCode93Reader(), oned.NewITFReader(), oned.NewCodaBarReader(),
	} {
		if one, err := reader.Decode(bitmap, hints); err == nil && one.GetText() != "" {
			out = append(out, one)
			break
		}
	}
	return out
}

func formatName(f gozxing.BarcodeFormat) string {
	for name, k := range kinds() {
		if k.format == f {
			return name
		}
	}
	return strings.ToLower(strings.ReplaceAll(f.String(), "_", ""))
}
