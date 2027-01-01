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

package loader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/schema"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/website"
)

// oldOffice is the start of a Word 97 file.
const oldOffice = "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"

// usualPath has the tools of a shell script, for a test that changes PATH.
const usualPath = "/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin"

// fakeTool puts a shell script in an otherwise empty PATH.
func fakeTool(t *testing.T, name, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake tool is a shell script")
	}
	dir := t.TempDir()
	// The script gets the usual PATH back for cat and the like.
	body := "#!/bin/sh\nPATH='" + usualPath + "'\n" + script + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755))
	t.Setenv("PATH", dir)
}

func TestTools_ConvertFile(t *testing.T) {
	plain := map[string]string{ // type -> tool that prints the text
		"pandoc": "pandoc", "epub": "pandoc", "rtf": "pandoc", "html_lynx": "lynx",
	}
	for kind, tool := range plain {
		t.Run(kind, func(t *testing.T) {
			source := writeTempFileExt(t, "the text", ".rtf")
			fakeTool(t, tool, `for last; do :; done; echo "read: $(cat "$last")"`)
			docs, err := loadDocuments(t.Context(), &domain.LoaderConfig{Source: source, Type: kind})
			require.NoError(t, err)
			require.Len(t, docs, 1)
			assert.Equal(t, "read: the text\n", docs[0].Content)
			assert.Equal(t, tool, docs[0].Metadata["parser"])

			fakeTool(t, tool, `echo "cannot read it" >&2; exit 3`)
			_, err = loadDocuments(t.Context(), &domain.LoaderConfig{Source: source, Type: kind})
			require.ErrorContains(t, err, "exit status 3: cannot read it")

			t.Setenv("KDEPS_LOADER_MAX_BYTES", "3")
			_, err = loadDocuments(t.Context(), &domain.LoaderConfig{Source: source, Type: kind})
			require.ErrorContains(t, err, "loader input limit")
		})
	}
}

// textutil takes -output FILE and then the file to read. In the other order it
// wrote the text over the file of the user.
func TestTextutil_KeepsSource(t *testing.T) {
	// As the real one reads its arguments: -convert txt -output OUT SOURCE.
	const textutil = `[ "$1 $2 $3" = "-convert txt -output" ] || exit 2
cat "$5" > "$4"`
	for _, kind := range []string{"textutil", "rtf"} {
		source := writeTempFileExt(t, "the text", ".rtf")
		fakeTool(t, "textutil", textutil)
		docs, err := loadDocuments(t.Context(), &domain.LoaderConfig{Source: source, Type: kind})
		require.NoError(t, err)
		require.Len(t, docs, 1)
		assert.Equal(t, "the text", docs[0].Content)
		kept, err := os.ReadFile(source)
		require.NoError(t, err)
		assert.Equal(t, "the text", string(kept))
	}
}

func TestTextutil_Errors(t *testing.T) {
	source := writeTempFileExt(t, "the text", ".rtf")
	load := func() error {
		_, err := loadTextutil(t.Context(), source)
		return err
	}
	fakeTool(t, "textutil", `echo "bad file"; exit 1`)
	require.ErrorContains(t, load(), "loader textutil: exit status 1: bad file")
	fakeTool(t, "textutil", `exit 0`)
	require.ErrorContains(t, load(), "output.txt")

	t.Setenv("KDEPS_LOADER_MAX_BYTES", "20")
	fakeTool(t, "textutil", `echo "much more text than the limit allows" > "$4"`)
	require.ErrorContains(t, load(), "loader input limit")
	t.Setenv("KDEPS_LOADER_MAX_BYTES", "2")
	require.ErrorContains(t, load(), "loader input limit")

	t.Setenv("KDEPS_LOADER_MAX_BYTES", "")
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))
	require.ErrorContains(t, load(), "loader textutil: temp dir: ")
}

func TestLoad_MissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")
	for _, kind := range []string{"text", "csv", "pdf", "email", "zip"} {
		_, err := loadDocuments(t.Context(), &domain.LoaderConfig{Source: missing, Type: kind})
		require.ErrorIs(t, err, os.ErrNotExist, kind)
	}
}

func TestExecute_BadExpression(t *testing.T) {
	ctx := newTestCtx(t)
	const bad = "{{ 1 + }}"
	for field, cfg := range map[string]*domain.LoaderConfig{
		"type":          {Type: bad},
		"source":        {Source: bad},
		"password":      {Password: bad},
		"records":       {Records: bad},
		"chunkSplitter": {ChunkSplitter: bad},
		"columns[1]":    {Columns: []string{"name", bad}},
	} {
		_, err := NewExecutor().Execute(ctx, cfg)
		require.ErrorContains(t, err, "failed to evaluate "+field+": ")
	}
}

func TestLoadAddress_Edges(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/about", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>Us</title><meta name="description" content="Who we are">` +
			`</head><body><p>We sell bikes.</p></body></html>`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	cfg := &domain.LoaderConfig{Source: server.URL + "/about"}
	docs, err := loadDocuments(t.Context(), cfg)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, "Who we are", docs[0].Metadata["description"])

	t.Setenv("KDEPS_LOADER_MAX_BYTES", "10")
	_, err = loadDocuments(t.Context(), cfg)
	require.ErrorContains(t, err, "KDEPS_LOADER_MAX_BYTES to raise it")
}

func TestReplyText(t *testing.T) {
	reply := &website.Reply{
		URL:  "https://example.com/prices.csv",
		Kind: "text/csv",
		Body: []byte("name,price\nCity,499\nRoad,899\n"),
	}
	text, err := ReplyText(t.Context(), reply)
	require.NoError(t, err)
	assert.Equal(t, "name: City\nprice: 499\n\nname: Road\nprice: 899", text)

	_, err = ReplyText(t.Context(), &website.Reply{URL: "https://example.com/a.pdf", Body: []byte("%PDF-1.4 no")})
	require.Error(t, err)
	assert.False(t, strings.HasPrefix(err.Error(), "loader "), err)

	assert.Equal(t, ".gz", replyExt(&website.Reply{URL: "https://example.com/files.tar.gz", Kind: "application/zip"}))

	old := AppFS
	t.Cleanup(func() { AppFS = old })
	AppFS = afero.NewReadOnlyFs(old)
	_, err = ReplyText(t.Context(), reply)
	require.ErrorContains(t, err, "loader: operation not permitted")
}

func TestLoadArchive_FilesWithoutText(t *testing.T) {
	scan := blankPDF()
	files := []any{
		"a.doc", oldOffice + strings.Repeat("\x00", 600),
		"b.docx", zipBytes(t, "word/document.xml", "<broken"),
		"c.pdf", "%PDF-1.4 no",
		"d.pdf", scan,
		"e.zip", "PK\x03\x04broken",
		"f.7z", "7z\xBC\xAF\x27\x1C\x00\x04",
		"g.msg", oldOffice + strings.Repeat("\x00", 600),
	}
	why := map[string]string{}
	for _, whole := range []bool{false, true} {
		docs, notRead, err := partReader{ctx: t.Context(), whole: whole}.archive("all.zip", zipBytes(t, files...), 1)
		require.NoError(t, err)
		assert.Empty(t, docs)
		for _, n := range notRead {
			why[n.Name] = n.Why
		}
		require.Len(t, notRead, 7)
	}
	assert.Contains(t, why["a.doc"], "old")
	assert.Contains(t, why["d.pdf"], "probably a scan")
	assert.Equal(t, "kdeps does not read 7z files", why["f.7z"])

	path := filepath.Join(t.TempDir(), "many.zip")
	var many []any
	for i := range maxNotReadNamed + 3 {
		many = append(many, strings.Repeat("x", i+1)+".txt", "")
	}
	require.NoError(t, os.WriteFile(path, zipBytes(t, many...), 0o600))
	_, _, err := loadArchive(t.Context(), path, nil)
	require.ErrorContains(t, err, "and 3 more")
}

// blankPDF is a PDF of one page with nothing on it.
func blankPDF() string {
	return "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n" +
		"2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj\n" +
		"3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj\n" +
		"trailer<</Root 1 0 R/Size 4>>\n%%EOF\n"
}

func TestDocumentText_Mailbox(t *testing.T) {
	const mbox = "From ann@example.com Fri Jan  1 09:00:00 2027\nFrom: ann@example.com\nSubject: One\n\nFirst.\n\n" +
		"From bob@example.com Fri Jan  1 10:00:00 2027\nFrom: bob@example.com\nSubject: Two\n\nSecond.\n"
	text, isDocument, err := DocumentText(t.Context(), "box.mbox", []byte(mbox))
	require.NoError(t, err)
	assert.True(t, isDocument)
	assert.Contains(t, text, "First.\n\n---\n\nFrom: bob@example.com")

	_, err = mailFileText(context.Background(), "a.msg", []byte(oldOffice))
	require.Error(t, err)
}

func TestMetadata_AlwaysThere(t *testing.T) {
	docs := fromSchemaDocuments([]schema.Document{{PageContent: "a"}})
	assert.NotNil(t, docs[0].Metadata)
	named := []Document{{Content: "a"}, {Metadata: map[string]any{"source": "b"}}}
	nameSource(named, "a.txt")
	assert.Equal(t, "a.txt", named[0].Metadata["source"])
	assert.Equal(t, "b", named[1].Metadata["source"])
}
