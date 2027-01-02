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

package ask

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/formpage"
)

func testForms() []formpage.Form {
	return []formpage.Form{
		{Method: "POST", Path: "/quote", Fields: []formpage.Field{
			{Name: "city", Kind: formpage.KindText, Required: true},
			{Name: "days", Kind: formpage.KindInteger, Required: true},
			{Name: "size", Kind: formpage.KindText, Options: []any{"small", "big"}},
			{Name: "price", Kind: formpage.KindNumber},
			{Name: "gift", Kind: formpage.KindCheckbox},
			{Name: "tags", Kind: formpage.KindList},
			{Name: "extra", Kind: formpage.KindJSON},
		}},
		{Method: "GET", Path: "/orders/:id", Fields: []formpage.Field{
			{Name: "id", Kind: formpage.KindText, Required: true, InPath: true},
			{Name: "lang", Kind: formpage.KindText},
		}},
		{Method: "DELETE", Path: "/orders/:id", Fields: []formpage.Field{
			{Name: "id", Kind: formpage.KindText, Required: true, InPath: true},
		}},
		{Method: "POST", Path: "/upload", Fields: []formpage.Field{
			{Name: "doc", Kind: formpage.KindFile, Required: true, Multiple: true},
			{Name: "note", Kind: formpage.KindText},
		}},
		{Method: "POST", Path: "/chat", Fields: []formpage.Field{
			{Name: "q", Kind: formpage.KindLongText, Required: true},
			{Name: "tone", Kind: formpage.KindText},
		}},
		{Method: "GET", Path: "/files/*", Fields: []formpage.Field{}},
	}
}

func choose(t *testing.T, args ...string) (*Draft, error) {
	t.Helper()
	return Choose(testForms(), Parse(args), Options{Stdin: strings.NewReader("from stdin\n")})
}

func TestChoose_Values(t *testing.T) {
	d, err := choose(t, "city=São Paulo = big", "days=3", "size=BIG", "price=1.50", "gift=yes",
		"tags=a", `tags=["b","c"]`, `extra={"x": 1}`)
	require.NoError(t, err)
	assert.Equal(t, "/quote", d.Form.Path)
	assert.Empty(t, d.Missing())
	target, body, err := d.Target("http://h:1/")
	require.NoError(t, err)
	assert.Equal(t, "http://h:1/quote", target)
	assert.JSONEq(t, `{"city":"São Paulo = big","days":3,"size":"big","price":1.5,"gift":true,
		"tags":["a","b","c"],"extra":{"x":1}}`, string(body))
}

func TestChoose_Route(t *testing.T) {
	d, err := choose(t, "/orders/a%2Fb?lang=nl")
	require.NoError(t, err)
	assert.Equal(t, "GET", d.Form.Method)
	target, body, err := d.Target("http://h")
	require.NoError(t, err)
	assert.Equal(t, "http://h/orders/a%2Fb?lang=nl", target)
	assert.Nil(t, body)

	d, err = Choose(testForms(), Parse([]string{"/orders/7"}), Options{Method: "delete"})
	require.NoError(t, err)
	assert.Equal(t, "DELETE", d.Form.Method)

	d, err = choose(t, "/orders/:id", "id=a b", "lang=en")
	require.NoError(t, err)
	target, _, err = d.Target("http://h")
	require.NoError(t, err)
	assert.Equal(t, "http://h/orders/a%20b?lang=en", target)

	d, err = choose(t, "/orders/:id")
	require.NoError(t, err)
	assert.Equal(t, "id", d.Missing()[0].Name)

	d, err = choose(t, "/files/a/b.txt")
	require.NoError(t, err)
	assert.Equal(t, "/files/a/b.txt", d.Path)
}

func TestChoose_Text(t *testing.T) {
	d, err := choose(t, "What", "is", "this?")
	require.NoError(t, err)
	assert.Equal(t, "/chat", d.Form.Path, "the only route that needs nothing more")
	assert.Equal(t, "What is this?", d.Values["q"])

	d, err = choose(t, "/chat", "-")
	require.NoError(t, err)
	assert.Equal(t, "from stdin", d.Values["q"])
}

func TestChoose_Files(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("a.txt", []byte("one\r\ntwo\n"), 0o600))
	d, err := choose(t, "a.txt")
	require.NoError(t, err)
	assert.Equal(t, []File{{"doc", "a.txt"}}, d.Files, "a file goes to the route that takes one")

	d, err = choose(t, "/upload", "doc=@a.txt", "please", "read")
	require.NoError(t, err)
	assert.Equal(t, "please read", d.Values["note"])
	assert.Equal(t, []string{"note=please read", "doc=@a.txt"}, d.FormParts())

	d, err = choose(t, "q=@a.txt")
	require.NoError(t, err)
	assert.Equal(t, "one\r\ntwo\n", d.Values["q"])
	assert.Nil(t, d.FormParts())
	d, err = choose(t, "city=x", "days=1", "tags=@a.txt")
	require.NoError(t, err)
	assert.Equal(t, []any{"one", "two"}, d.Values["tags"], "one value on each line")

	for value, want := range map[string]string{"@@ann": "@ann", "@ann wrote this": "@ann wrote this", "@": "@"} {
		d, err = choose(t, "q="+value)
		require.NoError(t, err)
		assert.Equal(t, want, d.Values["q"])
	}
}

func TestChoose_Problems(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"city=x", "days=two"}, `days needs a whole number, not "two"`},
		{[]string{"city=x", "price=NaN"}, `price needs a number`},
		{[]string{"city=x", "gift=maybe"}, `gift needs yes or no`},
		{[]string{"city=x", "extra={"}, `extra needs JSON`},
		{[]string{"city=x", "size=bgi"}, `The choices: small, big`},
		{[]string{"city=x", "city=y"}, `city takes one value, and it has 2`},
		{[]string{"city=x", "dayz=1"}, `has no field dayz; did you mean "days". Its fields: city, days, size (optional)`},
		{[]string{"/chat", "x=1"}, `To send it as a text: q='x=...'`},
		{[]string{"/chat", "q=a", "more"}, `q has a value already`},
		{[]string{"/quote", "text"}, ""},
		{[]string{"/upload", "nofile.pdf"}, ""},
		{[]string{"doc=nofile.pdf"}, "there is no file nofile.pdf"},
		{[]string{"q=@nofile"}, "To send the text @nofile, write @@nofile"},
		{[]string{"/files/x", "text"}, "It takes no values"},
		{[]string{"/nope"}, "the agent has no route /nope"},
		{[]string{"/chat?%zz"}, "wrong query"},
		{nil, "more than one route"},
		{[]string{"zzz=1"}, "no route takes these values"},
	} {
		_, err := choose(t, c.args...)
		if c.want == "" {
			require.NoError(t, err, c.args)
			continue
		}
		require.ErrorContains(t, err, c.want, c.args)
	}
	_, err := Choose(testForms(), Parse([]string{"/chat"}), Options{Method: "PUT"})
	require.ErrorContains(t, err, "no such route takes PUT")
	_, err = Choose(testForms()[5:], Parse(nil), Options{})
	require.ErrorContains(t, err, "is not fixed")
	var route *RouteError
	require.ErrorAs(t, err, &route)
}

func TestExample(t *testing.T) {
	quote := func(s string) string { return "<" + s + ">" }
	forms := testForms()
	assert.Equal(t, "kdeps ask /quote <city=Hello!> <days=1>", Example(forms[0], true, quote))
	assert.Equal(t, "kdeps ask /orders/:id", Example(forms[1], true, quote))
	assert.Equal(t, "kdeps ask <doc=@your-file.pdf>", Example(forms[3], false, quote))
	assert.Equal(t, "kdeps ask <Hello!>", Example(forms[4], false, quote))
	least := 2.5
	for want, field := range map[string]formpage.Field{
		"3":                   {Kind: formpage.KindNumber, Min: &least},
		"yes":                 {Kind: formpage.KindCheckbox},
		"2027-01-31":          {Kind: formpage.KindDate},
		"you@example.com":     {Kind: formpage.KindEmail},
		"https://example.com": {Kind: formpage.KindURL},
		"{}":                  {Kind: formpage.KindJSON},
		"small":               {Options: []any{"small"}},
		"@your-file.csv":      {Kind: formpage.KindFile, Accept: []string{".csv"}},
		"@your-file.png":      {Kind: formpage.KindFile, Accept: []string{"image/*"}},
	} {
		assert.Equal(t, want, Sample(field))
	}
}

func TestSavedName(t *testing.T) {
	for name, want := range map[string]string{
		"../../etc/passwd": "passwd", `C:\x\our offer.pdf`: "our offer.pdf", ".bashrc": "bashrc", "": "answer.bin",
		"a:b\n.txt": "a_b_.txt", "..": "answer.bin",
	} {
		assert.Equal(t, want, SavedName(name), name)
	}
	assert.Equal(t, "x", SavedName(filepath.Join("a", "x")))
}

func TestAnswer_Show(t *testing.T) {
	show := func(body string) Shown { return (&Answer{Type: typeJSON, Body: []byte(body)}).Show() }
	assert.Equal(t, Shown{Text: "Hi"}, show(`{"success":true,"data":"Hi"}`))
	assert.Equal(t, Shown{Text: "Hi"}, show(`{"data":{"anything":"Hi"}}`))
	assert.Equal(t, Shown{Text: "Hi", Rest: []string{"model: pybot", `n: [ 1, 2 ]`}},
		show(`{"data":{"model":"pybot","answer":"Hi","n":[1,2]}}`))
	assert.Equal(t, Shown{Text: "{\n  \"a\": \"<b>\",\n  \"n\": 12345678901234567890\n}"},
		show(`{"data":{"a":"\u003cb\u003e","n":12345678901234567890}}`))
	assert.Equal(t, Shown{Text: "[\n  1\n]"}, show(`{"data":{"list":[1]}}`))
	assert.Equal(t, Shown{Text: "3"}, show(`{"data":3}`))
	assert.Equal(t, Shown{}, show(`{"data":{"answer":null}}`))
	assert.Equal(t, "not JSON", show(`not JSON`).Text)
	long := show(`{"data":{"answer":"x","b":"` + strings.Repeat("é", 300) + `"}}`)
	assert.Equal(t, "b: "+strings.Repeat("é", 200)+"...", long.Rest[0])

	for kind, want := range map[string]string{
		"text/plain": "answer.txt", "application/pdf": "answer.pdf", "x/unknown": "answer.bin", "image/jpeg": "answer.jpg",
	} {
		a := Answer{Type: kind}
		assert.True(t, a.IsFile())
		assert.Equal(t, want, a.FileName())
		assert.Equal(t, kind == "text/plain", a.IsText())
	}
	named := Answer{Type: typeJSON, Name: "../a.json", Body: json.RawMessage("{}")}
	assert.True(t, named.IsFile())
	assert.Equal(t, "a.json", named.FileName())
	assert.Equal(t, "{}", named.Show().Text)
}

func TestParse_GitBash(t *testing.T) {
	t.Setenv("PATH", `C:\Windows;C:\Program Files\Git\mingw64\bin;C:\Program Files\Git\usr\bin`)
	t.Setenv("MSYSTEM", "MINGW64")
	words := Parse([]string{"C:/Program Files/Git/orders/42", "Hi!"})
	assert.Equal(t, "/orders/42", words.Route)
	assert.Equal(t, []string{"Hi!"}, words.Loose)
	assert.Empty(t, Parse([]string{"C:/Program Files/Gitea/x"}).Route, "another folder")
	assert.Equal(t, "/chat", Parse([]string{"/chat"}).Route, "MSYS_NO_PATHCONV=1 is set")

	t.Setenv("MSYSTEM", "")
	assert.Empty(t, Parse([]string{"C:/Program Files/Git/orders/42"}).Route, "not in Git Bash")
}

func TestMatchRoute_NoMatch(t *testing.T) {
	for _, route := range []string{"/orders", "/orders/%zz", "/orders/1/2"} {
		_, ok := matchRoute("/orders/:id", route)
		assert.False(t, ok, route)
	}
}

func TestChoose_OneFile(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, name := range []string{"a.txt", "b.txt"} {
		require.NoError(t, os.WriteFile(name, []byte("x"), 0o600))
	}
	forms := []formpage.Form{{Method: "POST", Path: "/scan", Fields: []formpage.Field{
		{Name: "doc", Kind: formpage.KindFile, Required: true},
	}}}
	_, err := Choose(forms, Parse([]string{"gone.pdf"}), Options{})
	require.ErrorContains(t, err, "there is no file gone.pdf")
	_, err = Choose(forms, Parse([]string{"a.txt", "b.txt"}), Options{})
	require.ErrorContains(t, err, "one")
}

func TestChoose_BrokenPipe(t *testing.T) {
	_, err := Choose(testForms(), Parse([]string{"/chat", "q=-"}),
		Options{Stdin: iotest.ErrReader(errors.New("the pipe broke"))})
	require.ErrorContains(t, err, "q from stdin: the pipe broke")
}

func TestChoose_No(t *testing.T) {
	d, err := choose(t, "city=Rome", "days=1", "gift=no")
	require.NoError(t, err)
	assert.Equal(t, false, d.Values["gift"])
}

func TestExample_OptionalText(t *testing.T) {
	form := formpage.Form{Method: "POST", Path: "/say", Fields: []formpage.Field{{Name: "q", Kind: formpage.KindText}}}
	plain := func(s string) string { return s }
	assert.Equal(t, "kdeps ask /say "+Sample(form.Fields[0]), Example(form, true, plain))
}
