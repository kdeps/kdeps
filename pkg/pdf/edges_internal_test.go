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
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/go-fonts/liberation/liberationsansregular"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// spot is a place in the objects of a file: the keys that lead to a value.
type spot struct {
	object int
	path   []any
}

// spots are the places of all values in the objects of a file.
func spots(file *File) []spot {
	var out []spot
	var walk func(at spot, value types.Object)
	walk = func(at spot, value types.Object) {
		out = append(out, at)
		if stream, isStream := value.(types.StreamDict); isStream {
			value = stream.Dict
		}
		switch v := value.(type) {
		case types.Dict:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				walk(spot{at.object, append(slices.Clone(at.path), key)}, v[key])
			}
		case types.Array:
			for i := range v[:min(len(v), 2)] {
				walk(spot{at.object, append(slices.Clone(at.path), i)}, v[i])
			}
		}
	}
	for _, number := range slices.Sorted(maps.Keys(file.doc.Table)) {
		if entry := file.doc.Table[number]; entry != nil && entry.Object != nil {
			walk(spot{object: number}, entry.Object)
		}
	}
	return out
}

// damage puts another value in a place.
func damage(file *File, at spot, value types.Object) {
	entry := file.doc.Table[at.object]
	if len(at.path) == 0 {
		entry.Object = value
		return
	}
	holder := entry.Object
	for i, key := range at.path {
		if stream, isStream := holder.(types.StreamDict); isStream {
			holder = stream.Dict
		}
		last := i == len(at.path)-1
		switch v := holder.(type) {
		case types.Dict:
			if last {
				v[key.(string)] = value
			}
			holder = v[key.(string)]
		case types.Array:
			if last {
				v[key.(int)] = value
			}
			holder = v[key.(int)]
		}
	}
}

// Each value of a file can be missing, or have a wrong type. kdeps then gives
// an error or what it can read: it does not stop.
func TestDamagedValues(t *testing.T) {
	t.Parallel()
	const most = 40 // places for each file and kind of damage
	wrong := []types.Object{
		nil, types.Integer(-1), types.Name("Wrong"), types.Array{}, types.Dict{}, *types.NewIndirectRef(99999, 0),
	}
	for _, name := range []string{"order-form.pdf", "form.pdf", "table.pdf", "right-to-left.pdf"} {
		data, err := os.ReadFile("testdata/" + name)
		require.NoError(t, err)
		first, err := Open(t.Context(), data, "")
		require.NoError(t, err)
		all := spots(first)
		for kind, value := range wrong {
			t.Run(fmt.Sprint(name, " ", kind), func(t *testing.T) {
				t.Parallel()
				for i := kind; i < len(all); i += max(1, len(all)/most) {
					useAll(t, data, all[i], value)
				}
			})
		}
	}
}

func useAll(t *testing.T, data []byte, at spot, value types.Object) {
	t.Helper()
	open := func() *File {
		file, err := Open(t.Context(), data, "")
		require.NoError(t, err)
		damage(file, at, value)
		return file
	}
	assert.NotPanics(t, func() {
		_, _ = open().Pages(t.Context())
		flat := at.object%2 == 0
		_, _, _ = open().Fill(t.Context(), order(), flat)
		_ = guarded(func() error {
			file := open()
			joined, err := together(t.Context(), []pagesOf{
				{name: "a", file: file, numbers: []int{1}}, {name: "b", file: file, numbers: []int{1}, rotate: 90},
			})
			if err == nil {
				_, err = joined.mark(t.Context(), "DRAFT", "{page}")
			}
			return err
		})
	}, "%v = %v", at, value)
}

func TestMake_StoppedAndDamaged(t *testing.T) {
	sheets := numbered(t, 2)
	ctx, stop := context.WithCancel(t.Context())
	stop()
	_, _, _, err := Make(ctx, Bundle{Parts: []Part{{Name: "a.pdf", Data: sheets}, {Name: "b.pdf", Data: sheets}}})
	require.ErrorIs(t, err, context.Canceled)
	_, _, _, err = Make(t.Context(), Bundle{Parts: []Part{{Name: "a.pdf", Data: []byte("%PDF-1.7\nnothing")}}})
	require.ErrorContains(t, err, "a.pdf: ")
	file, err := Open(t.Context(), sheets, "")
	require.NoError(t, err)
	_, err = file.Pages(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.EqualError(t, guarded(func() error { panic("odd") }), "the PDF is damaged: odd")
}

func TestTurnOf(t *testing.T) {
	for held, want := range map[byte]int{1: 0, 3: 180, 6: 90, 8: 270} {
		assert.Equal(t, want, turnOf(photo(t, held)))
	}
	// A phone that writes the small part of a number first.
	data := photo(t, 1)
	at := bytes.Index(data, []byte("Exif\x00\x00")) + 6
	copy(data[at:], "II\x2a\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x08\x00")
	assert.Equal(t, 270, turnOf(data))
	copy(data[at:], "II\x2a\x00\xff\xff\xff\x7f")
	assert.Zero(t, turnOf(data), "a place that is not in the file")
	copy(data[at:], "MM\x00\x2a\x00\x00\x00\x08\x00\x00")
	assert.Zero(t, turnOf(data), "nothing says how it was held")
}

func TestFill_MoreKinds(t *testing.T) {
	form := openForm(t)
	fields := fieldsOf(t, form)
	fields["zip"].field["Ff"] = types.Integer(flagPassword)
	fields["notes"].widgets[0]["DA"] = types.StringLiteral("/Helv 8 Tf")
	fields["name"].widgets[0]["Rect"] = types.NewNumberArray(0, 0, 0, 0)
	fields["address.city"].widgets[0]["Rect"] = types.Array{}
	fields["color"].widgets[0]["DA"] = types.StringLiteral("/Helv 300 Tf")
	file, _, done := filled(t, form, map[string]any{
		"zip": "1234", "notes": "a\tb 日本 c", "name": "Ann", "city": "Ede", "color": "blue",
	}, false)
	got := fieldsOf(t, file)
	assert.Equal(t, "Ann", got["name"].Value, "a field without a place on the page")
	assert.Empty(t, got["zip"].Value, "a password is not shown")
	assert.NotContains(t, done.Empty, "zip")
	index, found := got["color"].field["TI"].(types.Integer)
	assert.True(t, found && index > 0, "the list starts at the option that is chosen")

	form = openForm(t)
	fieldsOf(t, form)["name2"].field["FT"] = types.Name("Sig")
	_, _, err := form.Fill(t.Context(), map[string]any{"name2": "x"}, false)
	require.ErrorContains(t, err, "kdeps cannot sign a PDF")

	on, err := yes("Gold", []string{"gold"})
	require.NoError(t, err)
	assert.True(t, on)
	many := make([]*Field, 40)
	for i := range many {
		many[i] = &Field{Name: fmt.Sprint("f", i)}
	}
	_, err = find(many, "x")
	require.ErrorContains(t, err, "f29, ...)")
}

func TestSplitWords(t *testing.T) {
	assert.Equal(t, []string{"ab ", "c", "日", "本", "d"}, splitWords("ab c日本d"))
}

func TestWrite_MoreMarkdown(t *testing.T) {
	pages, done := written(t, Document{
		Content: "1. a\n\n   more\n\n2. b\n\n| | |\n|---|---|\n| ![pic](a.png) | **b** `c` |\n\n***both*** text in it\n\n" +
			"![wide](wide.png) one\ntwo\n\n![](https://a.b/c.png) ![](https://a.b/d.png)\n\n|  | x |\n|---|---|\n|  | 1 |",
		Font:    liberationsansregular.TTF,
		Picture: func(string) ([]byte, error) { return dot(t, 30, 10), nil },
	})
	text := pages[0].Text
	assert.Contains(t, text, "1. a")
	assert.Contains(t, text, "a.png", "a picture in a table is its name")
	assert.Contains(t, text, "both text in it")
	assert.Contains(t, text, "one two")
	assert.Len(t, done.Notes, 1, "the same note once, and none about a table with short cells")
}

func TestUsablePicture_Errors(t *testing.T) {
	// The head says more pixels than a computer has room for.
	var b bytes.Buffer
	require.NoError(t, png.Encode(&b, image.NewGray(image.Rect(0, 0, 9, 9))))
	_, _, _, err := usablePicture(b.Bytes()[:60])
	require.ErrorIs(t, err, errPicture)
	gif := []byte("GIF89a\xff\xff\xff\xff\x00\x00\x00")
	_, _, _, err = usablePicture(gif)
	require.ErrorContains(t, err, "65535 x 65535 pixels, which is too many")
}

func TestFonts_Damaged(t *testing.T) {
	good, err := trueType(liberationsansregular.TTF)
	require.NoError(t, err)
	_, err = subset([]byte("\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00"), nil)
	require.ErrorContains(t, err, "the font is damaged")

	// The tables are there, and there is nothing in them.
	broken := bytes.Clone(good[0])
	head := 12 + 16*int(broken[5])
	clear(broken[head:])
	_, _, err = Write(Document{Content: "a", Font: broken})
	require.ErrorContains(t, err, "font: ")

	// A table that ends after the file.
	cut := bytes.Clone(good[0])
	cut[12+12] = 0x7f
	_, err = trueType(cut)
	require.ErrorContains(t, err, "the font is damaged")

	assert.Equal(t, "abcdefghij...", some([]rune("abcdefghijk")))
	assert.Equal(t, 0.0, (&writer{}).textWidth(piece{face: -1}))
}

func TestSystemFonts(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	folder := home + "/.fonts"
	require.NoError(t, os.MkdirAll(folder, 0o755))
	for name, data := range map[string][]byte{
		"bad.ttf": []byte("no font"), "sans.ttf": liberationsansregular.TTF, "sans-bold.ttf": []byte("x"), "a.txt": nil,
	} {
		require.NoError(t, os.WriteFile(folder+"/"+name, data, 0o600))
	}
	paths := []string{folder + "/gone.ttf", folder + "/bad.ttf", folder + "/sans.ttf", folder + "/sans.ttf"}
	font, left := bestFont(paths, []rune("aé\U00012000"))
	assert.NotNil(t, font)
	assert.Equal(t, "\U00012000", string(left))
	_, left = bestFont(paths, []rune("aé"))
	assert.Empty(t, left)
	font, _ = bestFont(paths[:2], []rune("a"))
	assert.Nil(t, font)
}

func TestPartsOf(t *testing.T) {
	part := func(flags uint16, more int) string {
		return string([]byte{byte(flags >> 8), byte(flags), 0, 7}) + strings.Repeat("\x00", more)
	}
	const words, scale, next, scaleXY, matrix = 1 << 0, 1 << 3, 1 << 5, 1 << 6, 1 << 7
	outline := "\xff\xff" + strings.Repeat(
		"\x00",
		8,
	) + part(
		words|scale|next,
		6,
	) + part(
		scaleXY|next,
		6,
	) + part(
		matrix,
		10,
	)
	assert.Equal(t, []int{7, 7, 7}, partsOf([]byte(outline)))
}

func TestFields_Buttons(t *testing.T) {
	form := openForm(t)
	fields := fieldsOf(t, form)
	pay := fields["pay"]
	require.Len(t, pay.widgets, 2)
	look := func(state string) types.Dict {
		return types.Dict{"N": types.Dict{state: types.Dict{}, "Off": types.Dict{}}}
	}
	labels := types.Array{types.StringLiteral("By card"), types.StringLiteral("In cash")}

	// The names in the file are numbers in the list of the labels.
	pay.field["Opt"] = labels
	pay.widgets[0]["AP"], pay.widgets[1]["AP"] = look("1"), look("0")
	assert.Equal(t, []string{"In cash", "By card"}, fieldsOf(t, form)["pay"].Options)
	// Or the labels have the order of the boxes.
	pay.widgets[0]["AP"], pay.widgets[1]["AP"] = look("a"), look("b")
	assert.Equal(t, []string{"By card", "In cash"}, fieldsOf(t, form)["pay"].Options)

	// A button that does something, and a kind that does not exist.
	fields["news"].field["Ff"] = types.Integer(flagButton)
	fields["zip"].field["FT"] = types.Name("None")
	now := fieldsOf(t, form)
	assert.NotContains(t, now, "news")
	assert.NotContains(t, now, "zip")
}

func TestFill_LongTextGetsSmaller(t *testing.T) {
	form := openForm(t)
	notes := fieldsOf(t, form)["notes"]
	notes.widgets[0]["DA"] = types.StringLiteral("/Helv 0 Tf 0 g")
	notes.field["MaxLen"] = types.Integer(500)
	file, _, done := filled(t, form, map[string]any{"notes": strings.Repeat("some words ", 25)}, false)
	assert.Empty(t, done.Notes)
	assert.Equal(t, strings.Repeat("some words ", 25), fieldsOf(t, file)["notes"].Value)
}

func TestMake_FieldInThePage(t *testing.T) {
	// The field is not an object of its own, and it names a page that stays behind.
	file, err := Open(t.Context(), numbered(t, 2), "")
	require.NoError(t, err)
	first, _, _, err := file.doc.PageDict(t.Context(), 1, false)
	require.NoError(t, err)
	_, second, _, err := file.doc.PageDict(t.Context(), 2, false)
	require.NoError(t, err)
	place, err := file.doc.IndRefForNewObject(types.Array{*second, types.Name("Fit")})
	require.NoError(t, err)
	first["Annots"] = types.Array{types.Dict{
		"Subtype": types.Name("Widget"), "FT": types.Name("Tx"), "T": types.StringLiteral("city"),
		"Rect": types.NewNumberArray(9, 9, 99, 30), "V": types.StringLiteral("Ede"), "A": *place,
	}}
	joined, err := together(t.Context(), []pagesOf{{name: "a", file: file, numbers: []int{1}}})
	require.NoError(t, err)
	assert.Equal(t, "Ede", fieldsOf(t, joined)["city"].Value)
}
