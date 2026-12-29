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

package picture

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
)

// The ways a file holds a picture, as a camera writes them (Exif orientation).
const (
	upright    = 1
	mirrored   = 2
	upsideDown = 3
	flipped    = 4
	transposed = 5 // from here on the picture lies on its side
	quarter    = 6
	transverse = 7
	threeQuart = 8
)

// The fields of the notes of a camera (Exif) that this package reads.
const (
	tagMake        = 0x010F
	tagModel       = 0x0110
	tagOrientation = 0x0112
	tagChanged     = 0x0132
	tagExif        = 0x8769
	tagGPS         = 0x8825
	tagTaken       = 0x9003
	tagOffset      = 0x9011

	gpsLatitudeSide  = 1
	gpsLatitude      = 2
	gpsLongitudeSide = 3
	gpsLongitude     = 4
	gpsBelowSea      = 5
	gpsAltitude      = 6
)

// The kinds of value of a field.
const (
	kindByte     = 1
	kindText     = 2
	kindShort    = 3
	kindLong     = 4
	kindRational = 5
)

const exifStart = "Exif\x00\x00"

// notes is the block of a file with the notes of a camera, in the layout of a
// TIFF file.
type notes struct {
	data  []byte
	order binary.ByteOrder
}

// field is one note: its kind, how many values it has, and their bytes.
type field struct {
	kind  int
	count int
	raw   []byte
}

// readExif adds the notes of a camera to info, when the file has them.
func readExif(info *Info, data []byte) {
	n, ok := openNotes(exifBlock(info.Format, data))
	if !ok {
		return
	}
	const first = 4
	main := n.fields(n.long(first))
	if turn := n.number(main[tagOrientation]); turn >= upright && turn <= threeQuart {
		info.Turn = turn
	}
	info.Camera = camera(n.text(main[tagMake]), n.text(main[tagModel]))
	shot := n.fields(n.number(main[tagExif]))
	info.Taken = moment(n.text(shot[tagTaken]), n.text(shot[tagOffset]))
	if info.Taken == "" {
		info.Taken = moment(n.text(main[tagChanged]), "")
	}
	info.Place = n.place(n.fields(n.number(main[tagGPS])))
}

// exifBlock finds the notes of a camera in a file.
func exifBlock(format string, data []byte) []byte {
	switch format {
	case JPEG:
		return jpegExif(data)
	case PNG:
		return pngExif(data)
	case WebP:
		return webpExif(data)
	case TIFF:
		return data
	}
	return nil
}

// jpegExif walks the parts of a JPEG file to the one with the notes.
func jpegExif(data []byte) []byte {
	const (
		marker, sizeLen = 2, 2
		app1, scan      = 0xE1, 0xDA
	)
	for at := marker; at+marker+sizeLen <= len(data) && data[at] == 0xFF; {
		size := int(binary.BigEndian.Uint16(data[at+marker:]))
		end := at + marker + size
		if size < sizeLen || end > len(data) || data[at+1] == scan {
			return nil
		}
		part := data[at+marker+sizeLen : end]
		if data[at+1] == app1 && bytes.HasPrefix(part, []byte(exifStart)) {
			return part[len(exifStart):]
		}
		at = end
	}
	return nil
}

// pngExif walks the chunks of a PNG file to the one with the notes.
func pngExif(data []byte) []byte {
	const signature, sizeLen, nameLen, sumLen = 8, 4, 4, 4
	for at := signature; at+sizeLen+nameLen <= len(data); {
		size := int(binary.BigEndian.Uint32(data[at:]))
		start := at + sizeLen + nameLen
		if size < 0 || start+size > len(data) {
			return nil
		}
		if string(data[at+sizeLen:start]) == "eXIf" {
			return data[start : start+size]
		}
		at = start + size + sumLen
	}
	return nil
}

// webpExif walks the chunks of a WebP file to the one with the notes.
func webpExif(data []byte) []byte {
	const head, nameLen, sizeLen = 12, 4, 4
	for at := head; at+nameLen+sizeLen <= len(data); {
		size := int(binary.LittleEndian.Uint32(data[at+nameLen:]))
		start := at + nameLen + sizeLen
		if size < 0 || start+size > len(data) {
			return nil
		}
		if string(data[at:at+nameLen]) == "EXIF" {
			return bytes.TrimPrefix(data[start:start+size], []byte(exifStart))
		}
		at = start + size + size&1 // a chunk ends on an even place
	}
	return nil
}

// openNotes reads the start of a block of notes, which says its byte order.
func openNotes(data []byte) (notes, bool) {
	const head, magic = 8, 42
	if len(data) < head {
		return notes{}, false
	}
	n := notes{data: data}
	switch string(data[:2]) {
	case "II":
		n.order = binary.LittleEndian
	case "MM":
		n.order = binary.BigEndian
	default:
		return notes{}, false
	}
	return n, n.order.Uint16(data[2:]) == magic
}

func (n notes) long(at int) int {
	const size = 4
	if at < 0 || at+size > len(n.data) {
		return 0
	}
	return int(n.order.Uint32(n.data[at:]))
}

// fields reads the list of notes that starts at a place of the block.
func (n notes) fields(at int) map[int]field {
	const countLen, entry, inPlace = 2, 12, 4
	const tagLen, kindLen = 2, 2
	out := map[int]field{}
	if at <= 0 || at+countLen > len(n.data) {
		return out
	}
	count := int(n.order.Uint16(n.data[at:]))
	for i := range count {
		start := at + countLen + i*entry
		if start+entry > len(n.data) {
			break
		}
		f := field{
			kind:  int(n.order.Uint16(n.data[start+tagLen:])),
			count: n.long(start + tagLen + kindLen),
		}
		size := f.count * sizeOf(f.kind)
		from := start + entry - inPlace
		if size > inPlace {
			from = n.long(from)
		}
		if size <= 0 || from <= 0 || from+size > len(n.data) {
			continue
		}
		f.raw = n.data[from : from+size]
		out[int(n.order.Uint16(n.data[start:]))] = f
	}
	return out
}

// sizeOf is the number of bytes of one value of a kind.
func sizeOf(kind int) int {
	const short, long, rational = 2, 4, 8
	switch kind {
	case kindByte, kindText:
		return 1
	case kindShort:
		return short
	case kindLong:
		return long
	case kindRational:
		return rational
	}
	return 0
}

// number is the first whole number of a field.
func (n notes) number(f field) int {
	switch {
	case f.kind == kindShort && len(f.raw) >= sizeOf(kindShort):
		return int(n.order.Uint16(f.raw))
	case f.kind == kindLong && len(f.raw) >= sizeOf(kindLong):
		return int(n.order.Uint32(f.raw))
	case f.kind == kindByte && len(f.raw) > 0:
		return int(f.raw[0])
	}
	return 0
}

// text is the text of a field, without the zero at its end.
func (n notes) text(f field) string {
	if f.kind != kindText {
		return ""
	}
	text, _, _ := strings.Cut(string(f.raw), "\x00")
	return strings.TrimSpace(strings.ToValidUTF8(text, ""))
}

// fractions are the numbers of a field that holds one or more of them as a
// count above a count.
func (n notes) fractions(f field) []float64 {
	const half = 4
	if f.kind != kindRational {
		return nil
	}
	var out []float64
	for at := 0; at+half+half <= len(f.raw); at += half + half {
		below := n.order.Uint32(f.raw[at+half:])
		if below == 0 {
			return nil
		}
		out = append(out, float64(n.order.Uint32(f.raw[at:]))/float64(below))
	}
	return out
}

// place is the point of the earth that the notes of a camera name.
func (n notes) place(gps map[int]field) *Place {
	latitude, okLat := degrees(n.fractions(gps[gpsLatitude]), n.text(gps[gpsLatitudeSide]), "S")
	longitude, okLon := degrees(n.fractions(gps[gpsLongitude]), n.text(gps[gpsLongitudeSide]), "W")
	const flat, round = 90, 180
	if !okLat || !okLon || math.Abs(latitude) > flat || math.Abs(longitude) > round {
		return nil
	}
	place := &Place{Latitude: latitude, Longitude: longitude}
	if height := n.fractions(gps[gpsAltitude]); len(height) == 1 {
		metres := math.Round(height[0]*tenth) / tenth
		if n.number(gps[gpsBelowSea]) == 1 {
			metres = -metres
		}
		place.Altitude = &metres
	}
	return place
}

const tenth = 10

// degrees makes one number of degrees, minutes and seconds. The side of the
// earth that counts as negative is S or W.
func degrees(parts []float64, side, negative string) (float64, bool) {
	const whole, perDegree, precise = 3, 60, 1e6
	if len(parts) != whole || side == "" {
		return 0, false
	}
	value := parts[0] + parts[1]/perDegree + parts[2]/(perDegree*perDegree)
	if strings.EqualFold(side, negative) {
		value = -value
	}
	return math.Round(value*precise) / precise, true
}

// camera is the maker and the model as one name.
func camera(maker, model string) string {
	if maker == "" || strings.HasPrefix(strings.ToLower(model), strings.ToLower(maker)) {
		return model
	}
	return strings.TrimSpace(maker + " " + model)
}

// moment turns the date of a camera (2026:12:24 18:30:00) into the usual
// form (2026-12-24T18:30:00), with the offset of its clock when there is one.
func moment(text, offset string) string {
	const length, date = 19, 10
	if len(text) != length || text[4] != ':' || text[7] != ':' || strings.HasPrefix(text, "0000") {
		return ""
	}
	out := strings.ReplaceAll(text[:date], ":", "-") + "T" + text[date+1:]
	const offsetLength = 6
	if len(offset) == offsetLength && (offset[0] == '+' || offset[0] == '-') {
		out += offset
	}
	return out
}
