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
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return data
}

// zipped is an archive of parts: name, content, name, content.
func zipped(t *testing.T, parts ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for i := 0; i < len(parts); i += 2 {
		f, err := w.Create(parts[i])
		require.NoError(t, err)
		_, err = f.Write([]byte(parts[i+1]))
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	return b.Bytes()
}

func TestDetect(t *testing.T) {
	for file, kind := range map[string]Kind{
		"orders.xlsx": XLSX, "contract.docx": DOCX, "plan.pptx": PPTX,
		"orders.ods": ODS, "contract.odt": ODT, "plan.odp": ODP, "orders.xls": None,
	} {
		assert.Equal(t, kind, Detect(fixture(t, file)), file)
		assert.Equal(t, kind != None, IsName(file), file)
	}
	assert.True(t, IsName("A.XLSM"))
	assert.False(t, IsName("xlsx"))
	assert.Equal(t, None, Detect([]byte("PK\x03\x04 broken")))
	assert.Equal(t, None, Detect(zipped(t, "a.txt", "x")))
	assert.Equal(t, None, Detect([]byte("text")))
}

func TestWorkbook_ValuesAsExcelShowsThem(t *testing.T) {
	// openpyxl wrote orders.xlsx, and LibreOffice wrote the other two from it.
	for _, file := range []string{"orders.xlsx", "orders-calculated.xlsx", "orders.ods"} {
		t.Run(file, func(t *testing.T) {
			book, err := OpenWorkbook(fixture(t, file))
			require.NoError(t, err)
			assert.Equal(t, []string{"Orders", "Cities", "Old"}, book.Names)
			assert.Equal(t, []string{"Old"}, book.Hidden)

			sheet, err := book.Sheet("")
			require.NoError(t, err)
			table, err := sheet.Table(0)
			require.NoError(t, err)
			assert.Equal(t, []int{2, 3, 4}, table.Numbers)
			assert.Equal(t, "customer", table.Columns[0])
			first := table.Rows[0]
			if file == "orders.xlsx" { // Excel did not see this one yet
				assert.Equal(t, 3, sheet.NoResult)
				assert.Nil(t, first["double"])
			} else {
				assert.Zero(t, sheet.NoResult)
				assert.Equal(t, 2501, first["double"])
			}
			delete(first, "double")
			assert.Equal(t, map[string]any{
				"customer": "Ann", "city": "Delft", "total": 1250.5, "date": "2026-12-01", "paid": true, "code": "007",
				"at": "2026-12-01T10:30:00", "start": "09:15:00", "took": "26:30:00", "share": 0.25,
			}, first)
			assert.Equal(t, "2026-12-03", table.Rows[1]["date"], "its format is dd-mm-yyyy")
			assert.InDelta(t, 0.3, table.Rows[1]["share"], 0, "not 0.30000000000000004")
			assert.Nil(t, table.Rows[2]["code"])

			cities, err := book.Sheet("cities ")
			require.NoError(t, err)
			assert.Equal(t, "city,people\nDelft,105000\n", cities.CSV())
			_, err = book.Sheet("Clients")
			require.EqualError(t, err, `the file has no sheet "Clients": it has Orders, Cities, Old`)
		})
	}
}

func TestOldAndOtherFiles(t *testing.T) {
	_, err := OpenWorkbook(fixture(t, "orders.xls"))
	require.ErrorIs(t, err, ErrOldFile)
	_, err = Text(fixture(t, "orders.xls"))
	require.ErrorIs(t, err, ErrOldFile)
	_, err = OpenWorkbook(fixture(t, "contract.docx"))
	require.ErrorContains(t, err, "not an Excel")
	_, err = Text(zipped(t, "a.txt", "x"))
	require.ErrorContains(t, err, "not a Word, Excel")
	_, err = Text([]byte("text"))
	require.ErrorContains(t, err, "damaged")
	for _, name := range []string{"xl/workbook.xml", "word/document.xml", "ppt/presentation.xml"} {
		_, err = Text(zipped(t, name, "<a><b></a>"))
		require.ErrorContains(t, err, "damaged", name)
	}
	_, err = Text(zipped(t, "word/document.xml", strings.Repeat("<a>", maxDepth+1)))
	require.ErrorContains(t, err, "too many levels")
	_, err = Text(zipped(t, "word/document.xml", "<document/>"))
	require.ErrorContains(t, err, "it has no text")
}

const contractBody = `## Terms

The price is 100 euro.

- first point
- second point

| item | price | note |
|---|---|---|
| Bike | 100 | a\|b |

Signed in Delft.`

func TestText(t *testing.T) {
	const slides = "Slide 1:\n# Plan 2027\n\nOpen in Ghent\n\nHire two people\n\nNotes: Say thanks first.\n\n" +
		"Slide 2:\n# Numbers\n\n| city | total |\n|---|---|\n| Delft | 4250 |"
	for file, want := range map[string]string{
		"contract.docx": "# Contract\n\n" + contractBody,
		"contract.odt":  "# Contract\n\n" + contractBody,
		"plan.pptx":     slides,
		"plan.odp":      strings.Replace(slides, "Open in Ghent\n\nHire", "- Open in Ghent\n- Hire", 1),
	} {
		text, err := Text(fixture(t, file))
		require.NoError(t, err, file)
		assert.Equal(t, want, text, file)
	}
	text, err := Text(fixture(t, "orders.xlsx"))
	require.NoError(t, err)
	assert.Contains(t, text, "Sheet \"Orders\":\ncustomer,city,total")
	assert.Contains(t, text, "(3 formulas have no result yet: open the file in Excel and save it)")
	assert.Contains(t, text, "Sheet \"Cities\":\ncity,people\nDelft,105000")
}

func TestWordText_Details(t *testing.T) {
	const w = `<w:document xmlns:w="ns"><w:body>`
	doc := func(body string, more ...string) string {
		text, err := Text(
			zipped(t, append([]string{"word/document.xml", w + body + "</w:body></w:document>"}, more...)...),
		)
		require.NoError(t, err)
		return text
	}
	assert.Equal(t, "# Kop", doc(
		`<w:p><w:pPr><w:pStyle w:val="Kop1"/></w:pPr><w:r><w:t>Kop</w:t></w:r></w:p>`,
		"word/styles.xml", `<styles><style styleId="Kop1"><name val="heading 1"/></style></styles>`), "a Dutch Word")
	assert.Equal(t, "new", doc(
		`<w:p><w:del><w:r><w:t>old</w:t></w:r></w:del><w:ins><w:r><w:t>new</w:t></w:r></w:ins></w:p>`,
	), "tracked changes")
	assert.Equal(t, "a\tb\nc-d", doc(
		`<w:p><w:r><w:t>a</w:t><w:tab/><w:t>b</w:t><w:br/><w:t>c</w:t><w:noBreakHyphen/><w:t>d</w:t></w:r></w:p>`))
	assert.Equal(t, "Price (without tax)", doc(
		`<w:p><w:r><w:t>Price</w:t><w:footnoteReference w:id="2"/></w:r></w:p>`,
		"word/footnotes.xml", `<footnotes><footnote id="2"><p><r><t>without tax</t></r></p></footnote></footnotes>`))
	assert.Equal(t, "line\n\nin a box", doc(
		`<w:p><w:r><w:t>line</w:t><AlternateContent><Choice><txbxContent><w:p><w:r><w:t>in a box</w:t></w:r></w:p>`+
			`</txbxContent></Choice><Fallback><txbxContent><w:p><w:r><w:t>in a box</w:t></w:r></w:p></txbxContent>`+
			`</Fallback></AlternateContent></w:r></w:p>`), "once")
	assert.Equal(t, "- a\n  - b", doc(
		`<w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t>a</w:t></w:r></w:p>`+
			`<w:p><w:pPr><w:numPr><w:ilvl w:val="1"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t>b</w:t></w:r></w:p>`))
	assert.Equal(t, "| a |  | b |\n|---|---|---|\n| 1 | 2 | 3 |", doc(
		`<w:tbl><w:tr><w:tc><w:tcPr><w:gridSpan w:val="2"/></w:tcPr><w:p><w:r><w:t>a</w:t></w:r></w:p></w:tc>`+
			`<w:tc><w:p><w:r><w:t>b</w:t></w:r></w:p></w:tc></w:tr><w:tr>`+
			`<w:tc><w:p><w:r><w:t>1</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>2</w:t></w:r></w:p></w:tc>`+
			`<w:tc><w:p><w:r><w:t>3</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`))
}

func TestFormatOf(t *testing.T) {
	date, clock := cellFormat{date: true}, cellFormat{clock: true}
	for code, want := range map[string]cellFormat{
		"dd-mm-yyyy": date, "mmm yy": date, "[$-413]d mmmm yyyy": date, "yyyy-mm-dd hh:mm": {date: true, clock: true},
		"h:mm": clock, "mm:ss": clock, "[h]:mm:ss": {duration: true}, "[mm]:ss": {duration: true},
		"General": {}, "0.00": {}, `#,##0 "days"`: {}, "[Red]0": {}, `0\d`: {}, "@": {}, "0.0E+00": {}, `"open`: {},
	} {
		assert.Equal(t, want, formatOf(code), code)
	}
}

func TestXLSX_DaysAndRefs(t *testing.T) {
	r := &xlsxReader{from: base1900(), lotus: true}
	for number, want := range map[float64]string{1: "1900-01-01", 59: "1900-02-28", 61: "1900-03-01", 46382: "2026-12-26"} {
		got, isDate := r.date(number, cellFormat{date: true})
		assert.True(t, isDate)
		assert.Equal(t, want, got)
	}
	got, _ := (&xlsxReader{from: base1904()}).date(44920, cellFormat{date: true})
	assert.Equal(t, "2026-12-26", got, "a file of an old Mac")
	_, isDate := r.date(-1, cellFormat{date: true})
	assert.False(t, isDate)
	for ref, want := range map[string][2]int{
		"A1": {0, 1}, "aa10": {26, 10}, "XFD1048576": {16383, 1048576}, "XFE1": {-1, 0}, "A0": {-1, 0}, "12": {-1, 0}, "A": {-1, 0},
	} {
		column, row := splitRef(ref)
		assert.Equal(t, want, [2]int{column, row}, ref)
	}
}

func TestXLSX_OddSheets(t *testing.T) {
	const rel = `xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"`
	book, err := OpenWorkbook(zipped(
		t,
		"xl/workbook.xml",
		`<workbook `+rel+`><sheets><sheet name="A" sheetId="1" r:id="r1"/>`+
			`<sheet name="Chart" sheetId="2" r:id="r2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels",
		`<Relationships><Relationship Id="r1" Target="/xl/worksheets/s.xml"/>`+
			`<Relationship Id="r2" Target="chartsheets/c.xml"/><Relationship Id="r3" TargetMode="External" Target="x"/></Relationships>`,
		"xl/sharedStrings.xml",
		`<sst><si><r><t>to</t></r><r><t>tal</t></r><rPh><t>x</t></rPh></si></sst>`,
		"xl/worksheets/s.xml",
		`<worksheet><sheetData><row><c t="s"><v>0</v></c><c t="inlineStr"><is><t>total</t></is></c></row>`+
			`<row/><row><c><v>1</v></c><c t="e"><v>#N/A</v></c><c t="b"><v>1</v></c><c r="ZZZZ3"><v>9</v></c><c t="s"><v>7</v></c></row>`+
			`</sheetData></worksheet>`,
	))
	require.NoError(t, err)
	assert.Equal(t, []string{"A"}, book.Names, "a chart has no cells")
	sheet, err := book.Sheet("a")
	require.NoError(t, err)
	table, err := sheet.Table(1)
	require.NoError(t, err)
	assert.Equal(t, []string{"total", "total_2", "column3"}, table.Columns)
	assert.Equal(t, []map[string]any{{"total": 1, "total_2": "#N/A", "column3": true}}, table.Rows)
	assert.Equal(t, []int{3}, table.Numbers)
	_, err = sheet.Table(2)
	require.ErrorContains(t, err, "row 2 of sheet \"A\" is empty")
	empty, err := (&Sheet{}).Table(0)
	require.NoError(t, err)
	assert.Empty(t, empty.Rows)
}

func TestODS_LimitsRepeatedCells(t *testing.T) {
	ods := func(row string) error {
		_, err := Text(zipped(t, "mimetype", "application/vnd.oasis.opendocument.spreadsheet",
			"content.xml", `<spreadsheet><table name="A">`+row+`</table></spreadsheet>`))
		return err
	}
	require.NoError(
		t,
		ods(`<table-row number-rows-repeated="1048576"><table-cell number-columns-repeated="16384"/></table-row>`),
	)
	require.ErrorContains(
		t,
		ods(`<table-row number-rows-repeated="1048576"><table-cell><p>x</p></table-cell></table-row>`),
		"too many cells",
	)
}
