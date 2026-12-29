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

package pdf

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"github.com/go-fonts/liberation/liberationmonobold"
	"github.com/go-fonts/liberation/liberationmonoregular"
	"github.com/go-fonts/liberation/liberationsansbold"
	"github.com/go-fonts/liberation/liberationsansbolditalic"
	"github.com/go-fonts/liberation/liberationsansitalic"
	"github.com/go-fonts/liberation/liberationsansregular"
	"golang.org/x/image/font/sfnt"
)

// face is a font with its styles: "", B, I and BI.
type face struct {
	name  string
	files map[string][]byte
	font  *sfnt.Font
}

// codeFace is the place of the font for code in the list of fonts.
const codeFace = 0

func (f face) has(r rune) bool {
	if r > unicode.MaxLatin1 && !unicode.IsPrint(r) || r > '\uffff' {
		return false
	}
	at, err := f.font.GlyphIndex(nil, r)
	return err == nil && at != 0
}

func newFace(name string, files map[string][]byte) (face, error) {
	parsed, err := sfnt.Parse(files[""])
	return face{name: name, files: files, font: parsed}, err
}

// fontsFor is the fonts for a document, and the signs that no font has. A
// letter that no font has is an error, because the text would be wrong.
func fontsFor(d Document) ([]face, string, error) {
	code, err := newFace("code", map[string][]byte{"": liberationmonoregular.TTF, "B": liberationmonobold.TTF})
	if err != nil {
		return nil, "", err
	}
	usual, err := newFace("text", map[string][]byte{
		"": liberationsansregular.TTF, "B": liberationsansbold.TTF,
		"I": liberationsansitalic.TTF, "BI": liberationsansbolditalic.TTF,
	})
	if err != nil {
		return nil, "", err
	}
	fonts := []face{code}
	if len(d.Font) > 0 {
		files, readErr := trueType(d.Font)
		if readErr != nil {
			return nil, "", fmt.Errorf("font: %w", readErr)
		}
		own, ownErr := newFace("own", map[string][]byte{"": files[0]})
		if ownErr != nil {
			return nil, "", fmt.Errorf("font: %w", ownErr)
		}
		fonts = append(fonts, own)
	}
	fonts = append(fonts, usual)
	all := d.Content + d.Header + d.Footer
	missing := missingIn(fonts, all)
	if script := scriptOf(all); script != "" {
		return nil, "", fmt.Errorf("kdeps cannot put %s text in a PDF, because its letters change their form. "+
			"Make a Word file with word_write", script)
	}
	if len(missing) > 0 {
		for i, data := range systemFonts(missing) {
			if more, moreErr := newFace(fmt.Sprintf("more%d", i), map[string][]byte{"": data}); moreErr == nil {
				fonts = append(fonts, more)
			}
		}
		missing = missingIn(fonts, string(missing))
	}
	if letters := slices.DeleteFunc(
		slices.Clone(missing),
		func(r rune) bool { return !unicode.IsLetter(r) },
	); len(
		letters,
	) > 0 {
		return nil, "", fmt.Errorf("no font on this computer has the letters %s: "+
			"give a TrueType font that has them in font", some(letters))
	}
	return fonts, some(missing), nil
}

func some(signs []rune) string {
	const most = 10
	if len(signs) > most {
		return string(signs[:most]) + "..."
	}
	return string(signs)
}

// missingIn is each sign of a text that the fonts do not have.
func missingIn(fonts []face, text string) []rune {
	var out []rune
	seen := map[rune]bool{}
	for _, r := range text {
		if seen[r] || unicode.IsSpace(r) || unicode.IsControl(r) ||
			unicode.In(r, unicode.Cf, unicode.Variation_Selector) {
			continue
		}
		seen[r] = true
		if !slices.ContainsFunc(fonts[1:], func(f face) bool { return f.has(r) }) {
			out = append(out, r)
		}
	}
	return out
}

// scriptOf is the name of a script whose letters change with the ones next to
// them, or go from right to left.
func scriptOf(text string) string {
	for _, name := range []string{
		"Arabic", "Hebrew", "Syriac", "Thaana", "Nko", "Devanagari", "Bengali", "Gurmukhi", "Gujarati", "Oriya",
		"Tamil", "Telugu", "Kannada", "Malayalam", "Sinhala", "Khmer", "Myanmar", "Tibetan",
	} {
		for _, r := range text {
			if unicode.Is(unicode.Scripts[name], r) {
				return name
			}
		}
	}
	return ""
}

func fontFolders() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return []string{"/System/Library/Fonts", "/Library/Fonts", filepath.Join(home, "Library", "Fonts")}
	case "windows":
		return []string{
			filepath.Join(os.Getenv("WINDIR"), "Fonts"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts"),
		}
	}
	return []string{
		"/usr/share/fonts", "/usr/local/share/fonts",
		filepath.Join(home, ".local", "share", "fonts"), filepath.Join(home, ".fonts"),
	}
}

// systemFonts finds fonts of this computer that have the signs. Most often one
// is enough.
func systemFonts(signs []rune) [][]byte {
	const most, largest = 3, 60 << 20
	var paths []string
	styles := regexp.MustCompile(`(?i)bold|italic|oblique|light|thin|black|mono`)
	for _, folder := range fontFolders() {
		_ = filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
			ext := strings.ToLower(filepath.Ext(path))
			if err != nil {
				return fs.SkipDir
			}
			if entry.IsDir() || ext != ".ttf" && ext != ".ttc" || styles.MatchString(entry.Name()) {
				return nil
			}
			if info, infoErr := entry.Info(); infoErr == nil && info.Size() < largest {
				paths = append(paths, path)
			}
			return nil
		})
	}
	var out [][]byte
	for len(out) < most && len(signs) > 0 {
		best, left := bestFont(paths, signs)
		if best == nil {
			break
		}
		out, signs = append(out, best), left
	}
	return out
}

// bestFont is the font with the most of the signs, and the signs that it does
// not have.
func bestFont(paths []string, signs []rune) ([]byte, []rune) {
	var best []byte
	left := signs
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		files, err := trueType(data)
		if err != nil {
			continue
		}
		f, err := newFace("", map[string][]byte{"": files[0]})
		if err != nil {
			continue
		}
		without := slices.DeleteFunc(slices.Clone(signs), f.has)
		if len(without) < len(left) {
			best, left = files[0], without
		}
		if len(left) == 0 {
			break
		}
	}
	return best, left
}

// trueType is the fonts of a file. A collection (.ttc) has more than one.
func trueType(data []byte) ([][]byte, error) {
	const head, most = 12, 64
	order := binary.BigEndian
	if len(data) < head {
		return nil, errors.New("it is not a font")
	}
	starts := []int{0}
	if string(data[:4]) == "ttcf" {
		count := int(order.Uint32(data[8:]))
		if count == 0 || count > most || len(data) < head+4*count {
			return nil, errors.New("it is not a font")
		}
		starts = starts[:0]
		for i := range count {
			starts = append(starts, int(order.Uint32(data[head+4*i:])))
		}
	}
	var out [][]byte
	for _, start := range starts {
		font, err := fontAt(data, start)
		if err != nil {
			return nil, err
		}
		out = append(out, font)
	}
	return out, nil
}

// fontAt is the font that starts at a place of a file, as a file of its own.
func fontAt(data []byte, start int) ([]byte, error) {
	const head, record, whole = 12, 16, 4
	order := binary.BigEndian
	if start+head > len(data) {
		return nil, errors.New("the font is damaged")
	}
	if kind := string(data[start : start+4]); kind != "\x00\x01\x00\x00" && kind != "true" {
		return nil, errors.New("it is not a TrueType font (.ttf or .ttc)")
	}
	count := int(order.Uint16(data[start+4:]))
	size := head + record*count
	if start+size > len(data) {
		return nil, errors.New("the font is damaged")
	}
	font := slices.Clone(data[start : start+size])
	outlines := false
	for i := range count {
		at := head + record*i
		from, length := int(order.Uint32(font[at+8:])), int(order.Uint32(font[at+12:]))
		if from+length > len(data) {
			return nil, errors.New("the font is damaged")
		}
		outlines = outlines || string(font[at:at+4]) == "glyf"
		order.PutUint32(font[at+8:], uint32(len(font)))
		font = append(font, data[from:from+length]...)
		font = append(font, make([]byte, (whole-length%whole)%whole)...)
	}
	if !outlines {
		return nil, errors.New("it is not a TrueType font (.ttf or .ttc)")
	}
	return font, nil
}
