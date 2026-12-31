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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// wordFile gives the text of a Word file. With KDEPS_OFFICE_OUT it is also kept,
// to open it in an office program.
func wordFile(t *testing.T, data []byte) string {
	t.Helper()
	if dir := os.Getenv("KDEPS_OFFICE_OUT"); dir != "" {
		require.NoError(t, os.WriteFile(filepath.Join(dir, t.Name()+".docx"), data, 0o600))
	}
	text, err := Text(data)
	require.NoError(t, err)
	return text
}

const letter = "# Report *2026*\n\nSales went **up** by 5% &amp; more\\*, see [the site](https://kdeps.com/a?b=1&c=2) " +
	"or <https://kdeps.com>.\nSame ~~line~~ `code <x>`.  \nNext line<br>and one more.\n\n" +
	"## Steps\n\n1. First\n2. Second\n   - inside\n\n     more of inside\n   - [x] done\n\ntext\n\n3. Third\n\n" +
	"> A quote\n\n```sh\nkdeps run\n  --dev\n```\n\n---\n\n" +
	"| City | Total |\n|:---|---:|\n| Delft | **4** |\n| Ede \\| b | 5 |\n\n![A chart](chart.png) [run](javascript:x)\n\n<b>raw</b>\n"

func TestNewDocument(t *testing.T) {
	data, err := NewDocument(letter)
	require.NoError(t, err)
	assert.Equal(t, strings.Join([]string{
		"# Report 2026",
		"Sales went up by 5% & more*, see the site or https://kdeps.com. Same line code <x>.\nNext line\nand one more.",
		"## Steps",
		"- First\n- Second\n  - inside",
		"more of inside",
		"  - \u2612 done",
		"text",
		"- Third",
		"A quote",
		"kdeps run\n  --dev",
		"| City | Total |\n|---|---|\n| Delft | 4 |\n| Ede \\| b | 5 |",
		"A chart run",
		"raw",
	}, "\n\n"), wordFile(t, data))
	files := mustArchive(t, data)
	links, err := files.read("word/_rels/document.xml.rels")
	require.NoError(t, err)
	assert.Contains(t, string(links), `Target="https://kdeps.com/a?b=1&amp;c=2"`)
	assert.NotContains(t, string(links), "javascript")
	lists, err := files.read("word/numbering.xml")
	require.NoError(t, err)
	assert.Contains(t, string(lists), `<w:startOverride w:val="3"/>`, "the list that starts with 3")
	_, err = parseTree(lists)
	require.NoError(t, err)
	styles, err := files.read("word/styles.xml")
	require.NoError(t, err)
	_, err = parseTree(styles)
	require.NoError(t, err)

	empty, err := NewDocument("")
	require.NoError(t, err)
	text, err := Text(empty)
	require.NoError(t, err)
	assert.Empty(t, text)
	assert.Equal(t, lookBold+lookItalic, addLook(lookItalic, lookBold))
}

func TestFillDocument(t *testing.T) {
	values := map[string]any{
		"client": map[string]any{"name": "Ann & Co", "city": nil},
		"date":   "26 December 2026",
		"total":  1250.5,
		"items": []any{
			map[string]any{"name": "Bike", "price": 100},
			map[string]any{"name": "Lock\n(blue)", "price": 20},
		},
		"extra": 1,
	}
	data, done, err := FillDocument(fixture(t, "invoice.docx"), values)
	require.NoError(t, err)
	assert.Equal(t, &Filled{Places: 9, Unused: []string{"extra"}}, done)
	assert.Equal(t, "# Invoice\n\nDear Ann & Co in , this is of 26 December 2026.\n\n"+
		"| item | price |\n|---|---|\n| Bike | 100 |\n| Lock<br>(blue) | 20 |\n| Total | 1250.5 |\n\n"+
		"Not a place: {{ }} and {x}.", wordFile(t, data))
	header, err := mustArchive(t, data).read("word/header1.xml")
	require.NoError(t, err)
	assert.Contains(t, string(header), "Ann &amp; Co", "the top of the page too")
	body, err := mustArchive(t, data).read(wordPart)
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(string(body), "<w:b/>"), "the value has the look of its place")

	values["items"] = []any{}
	data, _, err = FillDocument(fixture(t, "invoice.docx"), values)
	require.NoError(t, err)
	assert.Contains(t, wordFile(t, data), "|---|---|\n|  |  |\n| Total |")

	delete(values, "date")
	values["client"] = map[string]any{"city": "Ede"}
	_, _, err = FillDocument(fixture(t, "invoice.docx"), values)
	require.EqualError(t, err, "the template has {{client.name}}, {{date}}, and there is no value for it")
}

func TestFillDocument_OtherFiles(t *testing.T) {
	_, _, err := FillDocument(fixture(t, "orders.xls"), nil)
	require.ErrorIs(t, err, ErrOldFile)
	_, _, err = FillDocument(fixture(t, "orders.xlsx"), nil)
	require.ErrorContains(t, err, "not a Word (.docx) file")
	_, _, err = FillDocument(zipped(t, wordPart, "<a><b"), nil)
	require.ErrorContains(t, err, "damaged")

	template := zipped(t, contentTypes, `<Types><Override ContentType="`+wordMedia+`template.main+xml"/></Types>`,
		wordPart, `<document><body><tbl><tr w14:paraId="1"><tc><p><r><t>{{a.x}}</t></r></p>`+
			`<tbl><tr><tc><p><r><t>{{ b.</t><t>y }}!</t><t/></r></p></tc></tr></tbl></tc></tr></tbl></body></document>`)
	data, _, err := FillDocument(template, map[string]any{
		"a": map[string]any{"x": 1}, "b": []any{map[string]any{"y": 2}, map[string]any{"y": 3}},
	})
	require.NoError(t, err)
	assert.Equal(t, "1\n\n2!\n\n3!", wordFile(t, data), "a table in a table")
	types, err := mustArchive(t, data).read(contentTypes)
	require.NoError(t, err)
	assert.Contains(t, string(types), "document.main+xml", "Word does not open a .docx that says it is a .dotx")
}

func TestFillText(t *testing.T) {
	values := map[string]any{
		"Name": "Ann", "First name": "Anna", "Amount": 80, "Note": nil, "client": map[string]any{"city": "Delft"},
		"items": []any{map[string]any{"name": "Bike", "price": 100}, map[string]any{"name": "Lock", "price": 20.5}},
		"none":  []any{},
	}
	for text, want := range map[string]string{
		"Dear {{Name}},\n\n{{ Amount }} from {{client.city}}.\n":             "Dear Ann,\n\n80 from Delft.\n",
		"Hello {{First name}}{{Note}}!":                                      "Hello Anna!",
		"| Item |\n|---|\n| {{items.name}}: {{items.price}} |\nEnd {{Name}}": "| Item |\n|---|\n| Bike: 100 |\n| Lock: 20.5 |\nEnd Ann",
		"A\n- {{none.name}}\nB":                                              "A\nB",
		"No places":                                                          "No places",
		"":                                                                   "",
	} {
		got, err := FillText(text, values)
		require.NoError(t, err, text)
		assert.Equal(t, want, got)
	}
	_, err := FillText(
		"Dear {{Nam}}, {{Nam}} of {{client.street}}",
		map[string]any{"Name": "Ann", "client": map[string]any{}},
	)
	require.EqualError(t, err,
		"the text has {{Nam}}, {{client.street}}, and there is no value for it: the values are Name, client")
}
