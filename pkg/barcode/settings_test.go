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

package barcode

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The settings take the words that people use for them.
func TestFromMap_NamesAndValues(t *testing.T) {
	for given, want := range map[string]string{
		"QR code": TypeQR, "EAN": TypeEAN13, "ean-13": TypeEAN13, "UPC": TypeUPCA, "ITF-14": TypeITF,
		"Interleaved 2 of 5": TypeITF, "dm": TypeDataMatrix, "Code 128": TypeCode128, "data_matrix": TypeDataMatrix,
	} {
		spec, err := FromMap(map[string]any{"text": "12345678901231", "type": given}, TypeQR)
		require.NoError(t, err, given)
		assert.Equal(t, want, spec.Type, given)
	}
	for given, want := range map[string]string{
		"l": "L", "low": "L", "Medium": "M", "q": "Q", "quartile": "Q", "HIGH": "H",
	} {
		spec, err := FromMap(map[string]any{"text": "a", "level": given}, TypeQR)
		require.NoError(t, err, given)
		assert.Equal(t, want, spec.Level, given)
	}

	// Keys in camel case, numbers of every kind, and colour names.
	spec, err := FromMap(map[string]any{
		"Text": "a", "size": int64(100), "margin": "2", "color": "black", "background": "White",
	}, TypeQR)
	require.NoError(t, err)
	assert.Equal(t, 100, spec.Width)
	assert.Equal(t, 100, spec.Height)
	assert.Equal(t, 2, spec.Margin)
	assert.Equal(t, uint32(black), spec.Color)
	assert.Equal(t, uint32(white), spec.Background)

	// A QR code takes width or height as its size, and a barcode takes size as its width.
	spec, err = FromMap(map[string]any{"text": "a", "width": 150}, TypeQR)
	require.NoError(t, err)
	assert.Equal(t, 150, spec.Height)
	spec, err = FromMap(map[string]any{"text": "a", "size": 400}, TypeCode128)
	require.NoError(t, err)
	assert.Equal(t, 400, spec.Width)
	assert.Equal(t, defaultHeight, spec.Height)
	assert.Equal(t, marginBars, spec.Margin)
	spec, err = FromMap(map[string]any{"text": "a"}, TypeDataMatrix)
	require.NoError(t, err)
	assert.Equal(t, marginMatrix, spec.Margin)

	for _, tc := range []struct {
		in   map[string]any
		want string
	}{
		{map[string]any{"text": "a", "size": 1.5}, "size is 1.5: it must be a whole number"},
		{map[string]any{"text": "a", "size": []any{1}}, "size is [1]: it must be a whole number"},
		{map[string]any{"text": "a", "margin": 500}, "margin is 500: it is a number of modules from 0 to 100"},
		{map[string]any{"text": "a", "margin": "wide"}, `margin is "wide": it must be a whole number`},
		{map[string]any{"text": "a", "background": "#12"}, `background "#12" is not a colour`},
		{map[string]any{"text": "a", "color": "#zzzzzz"}, `color "#zzzzzz" is not a colour`},
		{map[string]any{"text": "  "}, "the text of the code is empty"},
		{map[string]any{"wifi": map[string]any{"password": "x"}}, "wifi needs ssid, the name of the network"},
		{map[string]any{"wifi": map[string]any{"ssid": "a", "security": "WPA9"}}, `wifi security "WPA9" is not known`},
		{map[string]any{"sms": map[string]any{"text": "hi"}}, "sms needs to, the phone number"},
		{map[string]any{"sms": map[string]any{"number": "1"}}, `"number" is not a field of sms`},
		{map[string]any{"email": map[string]any{"cc": "a@example.com"}}, `"cc" is not a field of email`},
		{map[string]any{"contact": "Ada"}, "contact needs its fields"},
		{map[string]any{"geo": "here"}, "geo needs its fields"},
	} {
		_, err = FromMap(tc.in, TypeQR)
		require.ErrorContains(t, err, tc.want, "%v", tc.in)
	}
}

// Notes say which setting a code does not use, and when colours are close.
func TestFromMap_Notes(t *testing.T) {
	spec, err := FromMap(map[string]any{"text": "a", "level": "H"}, TypeCode128)
	require.NoError(t, err)
	assert.Equal(t, []string{"level is a setting of a QR code: this code does not use it"}, spec.Notes)

	spec, err = FromMap(map[string]any{"text": "a", "label": "x"}, TypeQR)
	require.NoError(t, err)
	assert.Equal(t, []string{"label is a setting of a barcode: a qr code has no text under it"}, spec.Notes)
	assert.Empty(t, spec.Label)

	spec, err = FromMap(map[string]any{"text": "a", "color": "#777777", "background": "#bbbbbb"}, TypeQR)
	require.NoError(t, err)
	require.Len(t, spec.Notes, 1)
	assert.Contains(t, spec.Notes[0], "close to each other")

	for label, want := range map[any]string{
		true: "a", "yes": "a", "no": "", "false": "", "Order 7": "Order 7",
	} {
		spec, err = FromMap(map[string]any{"text": "a", "label": label}, TypeCode128)
		require.NoError(t, err)
		assert.Equal(t, want, spec.Label, "%v", label)
	}
}

func TestContent_OtherForms(t *testing.T) {
	for _, tc := range []struct {
		in   map[string]any
		text string
	}{
		{map[string]any{"wifi": map[string]any{"name": "Old", "password": "12345", "security": "wep"}}, "WIFI:T:WEP;S:Old;P:12345;;"},
		{map[string]any{"wifi": map[string]any{"ssid": "New", "password": "x", "security": "WPA2/WPA3"}}, "WIFI:T:WPA;S:New;P:x;;"},
		{map[string]any{"wifi": map[string]any{"ssid": "Free", "security": "open"}}, "WIFI:T:nopass;S:Free;;"},
		{map[string]any{"sms": "+31 6 1234"}, "sms:+3161234"},
		{map[string]any{"sms": map[string]any{"to": "123"}}, "sms:123"},
		{map[string]any{"geo": map[string]any{"lat": "52.1", "lon": "4.3"}}, "geo:52.1,4.3"},
		{map[string]any{"contact": map[string]any{"first_name": "Ada", "lastName": "Lovelace", "note": "a\nb"}},
			"BEGIN:VCARD\nVERSION:3.0\nN:Lovelace;Ada\nFN:Ada Lovelace\nNOTE:a\\nb\nEND:VCARD"},
		{map[string]any{"contact": map[string]any{"name": "Cher"}}, "BEGIN:VCARD\nVERSION:3.0\nN:;Cher\nFN:Cher\nEND:VCARD"},
	} {
		spec, err := FromMap(tc.in, TypeQR)
		require.NoError(t, err, "%v", tc.in)
		assert.Equal(t, tc.text, spec.Text)
	}
}

func TestParse_OtherForms(t *testing.T) {
	kind, fields := Parse("MECARD:N:Lovelace,Ada;TEL:123;EMAIL:ada@example.com;;")
	assert.Equal(t, KindContact, kind)
	assert.Equal(t, map[string]string{"name": "Lovelace,Ada", "phone": "123", "email": "ada@example.com"}, fields)

	kind, fields = Parse("BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Ada\r\nTEL;TYPE=CELL:123\r\nno colon here\r\nEND:VCARD")
	assert.Equal(t, KindContact, kind)
	assert.Equal(t, map[string]string{"name": "Ada", "phone": "123"}, fields)

	kind, fields = Parse("sms:123")
	assert.Equal(t, KindSMS, kind)
	assert.Equal(t, map[string]string{"to": "123"}, fields)

	kind, fields = Parse("geo:52.1,4.3,10?z=5")
	assert.Equal(t, KindGeo, kind)
	assert.Equal(t, map[string]string{"latitude": "52.1", "longitude": "4.3"}, fields)

	kind, fields = Parse("WIFI:;")
	assert.Equal(t, KindWifi, kind)
	assert.Nil(t, fields)

	kind, fields = Parse("just text")
	assert.Equal(t, KindText, kind)
	assert.Nil(t, fields)
}

// A long text is cut in an error and in the name of an SVG, at a whole letter.
func TestShortAndLabels(t *testing.T) {
	long := strings.Repeat("é", 30)
	assert.Equal(t, strings.Repeat("é", 20)+"...", short(long))
	assert.Equal(t, "abc", short("abc"))

	// A label with letters that the font of a PNG does not have gets a note.
	spec, err := FromMap(map[string]any{"text": "A1", "label": "注文 A1"}, TypeCode128)
	require.NoError(t, err)
	_, err = PNG(spec)
	require.NoError(t, err)
	require.Len(t, spec.Notes, 1)
	assert.Contains(t, spec.Notes[0], "use .svg for other letters")

	// A barcode that is too narrow for its bars grows.
	spec, err = FromMap(map[string]any{"text": "Order-12345", "width": 30}, TypeCode128)
	require.NoError(t, err)
	_, err = SVG(spec)
	require.NoError(t, err)
	assert.Greater(t, spec.Width, 30)
	require.Len(t, spec.Notes, 1)
	assert.Contains(t, spec.Notes[0], "the bars need")

	_, err = SVG(&Spec{Type: "nothing", Text: "a"})
	require.ErrorContains(t, err, `type "nothing" is not a kind of code`)
	_, err = PNG(&Spec{Type: TypeQR, Text: "\xff", Level: "M"})
	require.ErrorContains(t, err, "not valid UTF-8")
}
