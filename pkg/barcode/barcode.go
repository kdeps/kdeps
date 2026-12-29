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

// Package barcode makes QR codes and barcodes as SVG text or PNG pictures,
// and reads the codes in a picture. It needs no other program.
package barcode

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// The kinds of code that Encode makes.
const (
	TypeQR         = "qr"
	TypeDataMatrix = "datamatrix"
	TypeCode128    = "code128"
	TypeCode39     = "code39"
	TypeCode93     = "code93"
	TypeEAN13      = "ean13"
	TypeEAN8       = "ean8"
	TypeUPCA       = "upca"
	TypeUPCE       = "upce"
	TypeITF        = "itf"
	TypeCodabar    = "codabar"
)

// The names of the settings.
const (
	keyText       = "text"
	keyType       = "type"
	keySize       = "size"
	keyWidth      = "width"
	keyHeight     = "height"
	keyMargin     = "margin"
	keyLevel      = "level"
	keyColor      = "color"
	keyBackground = "background"
	keyLabel      = "label"
)

// The limits and defaults of a picture, in pixels and modules.
const (
	defaultSize   = 300
	defaultHeight = 120
	minSize       = 20
	maxSize       = 4000
	maxMargin     = 100
	barScale      = 2 // pixels for the thinnest bar when no width is given
	marginQR      = 4
	marginMatrix  = 2
	marginBars    = 10
	black         = 0x000000
	white         = 0xffffff
)

// Types lists the kinds of code, QR first.
func Types() []string {
	return []string{
		TypeQR, TypeDataMatrix, TypeCode128, TypeCode39, TypeCode93, TypeEAN13, TypeEAN8,
		TypeUPCA, TypeUPCE, TypeITF, TypeCodabar,
	}
}

// Keys lists the settings of FromMap: the look first, then the helpers that
// make the text of a QR code.
func Keys() []string {
	return append([]string{
		keyText, keyType, keySize, keyWidth, keyHeight, keyMargin, keyLevel, keyColor, keyBackground, keyLabel,
	}, contentKeys()...)
}

// Spec is a code to draw.
type Spec struct {
	// Text is what a scanner reads from the code.
	Text string
	// Type is one of Types.
	Type string
	// Width and Height are the size of the picture in pixels. A QR code and a
	// Data Matrix code are square.
	Width, Height int
	// Margin is the white border, in modules (the smallest squares or bars).
	Margin int
	// Level is how much of a QR code can be dirty or hidden: L, M, Q or H.
	Level string
	// Color is the colour of the code, Background the colour behind it.
	Color, Background uint32
	// Label is the text under the bars of a barcode. Empty: no text.
	Label string
	// Notes say what the picture had to change.
	Notes []string
}

// Square reports whether the code is a square of modules, not a row of bars.
func (s *Spec) Square() bool { return s.Type == TypeQR || s.Type == TypeDataMatrix }

// FromMap reads the settings of a code and checks them. A key can be written
// as file_path or filePath. The type is defaultType when the map names none.
func FromMap(in map[string]any, defaultType string) (*Spec, error) {
	raw := map[string]any{}
	for key, value := range in {
		if value == nil || value == "" {
			continue
		}
		name := snake(key)
		if !slices.Contains(Keys(), name) {
			return nil, fmt.Errorf("%q is not a setting of a code: the settings are %s",
				key, strings.Join(Keys(), ", "))
		}
		raw[name] = value
	}
	spec := &Spec{Type: defaultType, Color: black, Background: white}
	if given, ok := raw[keyType]; ok {
		spec.Type = typeName(fmt.Sprint(given))
		if !slices.Contains(Types(), spec.Type) {
			return nil, fmt.Errorf("type %q is not a kind of code: the kinds are %s",
				fmt.Sprint(given), strings.Join(Types(), ", "))
		}
	}
	var err error
	if spec.Text, err = content(raw); err != nil {
		return nil, err
	}
	spec.Text = withCheckDigit(spec.Type, spec.Text)
	if err = spec.readSize(raw); err != nil {
		return nil, err
	}
	if err = spec.readLook(raw); err != nil {
		return nil, err
	}
	return spec, nil
}

// typeName is the kind of code as Types writes it: "QR code", "EAN-13" and
// "Code 128" are qr, ean13 and code128.
func typeName(given string) string {
	name := strings.ToLower(strings.NewReplacer(" ", "", "-", "", "_", "").Replace(given))
	switch name {
	case "qrcode":
		return TypeQR
	case "ean":
		return TypeEAN13
	case "upc":
		return TypeUPCA
	case "itf14", "interleaved2of5", "2of5":
		return TypeITF
	case "dm":
		return TypeDataMatrix
	}
	return name
}

// pixelSizes reads size, width and height.
func pixelSizes(raw map[string]any) (map[string]int, error) {
	sizes := map[string]int{}
	for _, name := range []string{keySize, keyWidth, keyHeight} {
		value, given := raw[name]
		if !given {
			continue
		}
		n, err := whole(name, value)
		if err != nil {
			return nil, err
		}
		if n < minSize || n > maxSize {
			return nil, fmt.Errorf("%s is %d: it is a number of pixels from %d to %d", name, n, minSize, maxSize)
		}
		sizes[name] = n
	}
	return sizes, nil
}

func (s *Spec) readSize(raw map[string]any) error {
	sizes, err := pixelSizes(raw)
	if err != nil {
		return err
	}
	if s.Square() {
		s.Width = defaultSize
		for _, name := range []string{keyHeight, keyWidth, keySize} {
			if n, given := sizes[name]; given {
				s.Width = n
			}
		}
		s.Height = s.Width
	} else {
		// Width 0 is "as wide as the bars need".
		s.Width, s.Height = sizes[keyWidth], defaultHeight
		if n, given := sizes[keyHeight]; given {
			s.Height = n
		}
		if n, given := sizes[keySize]; given && s.Width == 0 {
			s.Width = n
		}
	}
	s.Margin = map[bool]int{true: marginQR, false: marginBars}[s.Square()]
	if s.Type == TypeDataMatrix {
		s.Margin = marginMatrix
	}
	if value, given := raw[keyMargin]; given {
		n, mErr := whole(keyMargin, value)
		if mErr != nil {
			return mErr
		}
		if n < 0 || n > maxMargin {
			return fmt.Errorf("margin is %d: it is a number of modules from 0 to %d", n, maxMargin)
		}
		s.Margin = n
	}
	return nil
}

func (s *Spec) readLook(raw map[string]any) error {
	s.Level = "M"
	if value, given := raw[keyLevel]; given {
		level, ok := levelName(fmt.Sprint(value))
		if !ok {
			return fmt.Errorf("level %q is not a level of a QR code: the levels are L (7%% of the code can be "+
				"hidden), M (15%%), Q (25%%) and H (30%%)", fmt.Sprint(value))
		}
		s.Level = level
		if s.Type != TypeQR {
			s.Notes = append(s.Notes, "level is a setting of a QR code: this code does not use it")
		}
	}
	for name, target := range map[string]*uint32{keyColor: &s.Color, keyBackground: &s.Background} {
		value, given := raw[name]
		if !given {
			continue
		}
		c, ok := parseColor(fmt.Sprint(value))
		if !ok {
			return fmt.Errorf("%s %q is not a colour: write it as #1e40af", name, fmt.Sprint(value))
		}
		*target = c
	}
	if light(s.Color) >= light(s.Background) {
		return errors.New("color must be darker than background: a scanner reads a dark code on a light ground")
	}
	const enough = 0.4
	if light(s.Background)-light(s.Color) < enough {
		s.Notes = append(s.Notes, "color and background are close to each other: some scanners will not read the code")
	}
	if s.Square() {
		if _, given := raw[keyLabel]; given {
			s.Notes = append(s.Notes, "label is a setting of a barcode: a "+s.Type+" code has no text under it")
		}
		return nil
	}
	s.Label = s.Text
	switch typed := raw[keyLabel].(type) {
	case nil:
	case bool:
		if !typed {
			s.Label = ""
		}
	default:
		switch text := strings.TrimSpace(fmt.Sprint(typed)); strings.ToLower(text) {
		case "true", "yes":
		case "false", "no":
			s.Label = ""
		default:
			s.Label = text
		}
	}
	return nil
}

// levelName reads L, M, Q, H and the words low, medium, quartile and high.
func levelName(given string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(given)) {
	case "l", "low":
		return "L", true
	case "m", "medium":
		return "M", true
	case "q", "quartile":
		return "Q", true
	case "h", "high":
		return "H", true
	}
	return "", false
}

// light is how light a colour is to the eye, from 0 (black) to 1 (white).
func light(c uint32) float64 {
	const red, green, full = 16, 8, 255.0
	const weightR, weightG, weightB = 0.299, 0.587, 0.114
	r, g, b := float64(uint8(c>>red)), float64(uint8(c>>green)), float64(uint8(c))
	return (weightR*r + weightG*g + weightB*b) / full
}

func parseColor(s string) (uint32, bool) {
	const short, long = 3, 6
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	switch strings.ToLower(s) {
	case "black":
		return black, true
	case "white":
		return white, true
	}
	if len(s) == short {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != long {
		return 0, false
	}
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return uint32(n), true
}

// whole reads a setting that is a whole number.
func whole(name string, value any) (int, error) {
	var f float64
	switch typed := value.(type) {
	case int:
		return typed, nil
	case int64:
		return int(typed), nil
	case float64:
		f = typed
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(typed), 64)
		if err != nil {
			return 0, fmt.Errorf("%s is %q: it must be a whole number", name, typed)
		}
		f = parsed
	default:
		return 0, fmt.Errorf("%s is %v: it must be a whole number", name, value)
	}
	if f != math.Trunc(f) || math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, fmt.Errorf("%s is %v: it must be a whole number", name, value)
	}
	return int(f), nil
}

// snake writes filePath as file_path.
func snake(key string) string {
	var b strings.Builder
	for i, r := range key {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// withCheckDigit adds the last digit of an EAN or UPC number that came
// without it, so the label under the bars shows the number as a scanner
// reads it.
func withCheckDigit(kind, text string) string {
	const ean13, ean8, upca = 12, 7, 11 // digits before the check digit
	need := map[string]int{TypeEAN13: ean13, TypeEAN8: ean8, TypeUPCA: upca}[kind]
	if need == 0 || len(text) != need || strings.Trim(text, "0123456789") != "" {
		return text
	}
	const three, ten = 3, 10
	sum := 0
	for i := range need {
		digit := int(text[need-1-i] - '0')
		if i%2 == 0 {
			digit *= three
		}
		sum += digit
	}
	return text + strconv.Itoa((ten-sum%ten)%ten)
}
