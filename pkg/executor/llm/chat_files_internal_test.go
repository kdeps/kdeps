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

package llm

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmc/langchaingo/llms"
	lcopenai "github.com/tmc/langchaingo/llms/openai"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
)

const pngMagic = "\x89PNG\r\n\x1a\n"

// chatFilesCtx is a request with an upload for each name, and the same files
// in the project folder.
func chatFilesCtx(t *testing.T, contents map[string]string) *executor.ExecutionContext {
	t.Helper()
	ctx, err := executor.NewExecutionContext(
		t.Context(), &domain.Workflow{Metadata: domain.WorkflowMetadata{Name: "t"}})
	require.NoError(t, err)
	ctx.FSRoot = t.TempDir()
	ctx.Request = &executor.RequestContext{}
	for name, content := range contents {
		require.NoError(t, os.WriteFile(filepath.Join(ctx.FSRoot, name), []byte(content), 0o600))
		upload := filepath.Join(t.TempDir(), "0a1b_"+name)
		require.NoError(t, os.WriteFile(upload, []byte(content), 0o600))
		ctx.Request.Files = append(ctx.Request.Files, executor.FileUpload{
			Name: "up-" + name, Path: upload, MimeType: "image/png",
		})
	}
	return ctx
}

func readFiles(t *testing.T, ctx *executor.ExecutionContext, entries ...string) (chatFiles, error) {
	t.Helper()
	return NewExecutor("").readChatFiles(expression.NewEvaluator(ctx.API), ctx, entries)
}

func TestReadChatFiles_ImagesAndText(t *testing.T) {
	ctx := chatFilesCtx(t, map[string]string{
		"a.png": "png", "b.JPG": "jpg", "c.gif": "gif", "d.webp": "webp", "noext": pngMagic, "n.md": "# Hi\n",
	})
	files, err := readFiles(t, ctx, "a.png", "./b.JPG", "c.gif", "d.webp", "noext", "data:image/png;base64,eA==")
	require.NoError(t, err)
	assert.Equal(t, []string{
		"data:image/png;base64,cG5n", "data:image/jpeg;base64,anBn", "data:image/gif;base64,Z2lm",
		"data:image/webp;base64,d2VicA==", "data:image/png;base64,iVBORw0KGgo=", "data:image/png;base64,eA==",
	}, files.images)
	assert.Equal(t, "ask", files.prompt("ask"))

	t.Setenv("HOME", ctx.FSRoot)
	t.Setenv("USERPROFILE", ctx.FSRoot)
	files, err = readFiles(t, ctx, "~/n.md", "up-n.md")
	require.NoError(t, err)
	assert.Empty(t, files.images)
	want := "<file name=\"n.md\">\n# Hi\n</file>\n\n<file name=\"up-n.md\">\n# Hi\n</file>"
	assert.Equal(t, "ask\n\n"+want, files.prompt("ask"))
	assert.Equal(t, want, files.prompt(""))
}

func TestReadChatFiles_Expressions(t *testing.T) {
	ctx := chatFilesCtx(t, map[string]string{"n.txt": "note"})
	for entry, want := range map[string]int{
		`{{ ["n.txt", "n.txt"] }}`: 2,
		`{{ "" }}`:                 0,
		`{{ "n" + ".txt" }}`:       1,
	} {
		files, err := readFiles(t, ctx, entry)
		require.NoError(t, err, entry)
		assert.Len(t, files.texts, want, entry)
	}
	for _, entry := range []string{`{{ nil }}`, `{{ [nil] }}`} {
		_, err := readFiles(t, ctx, entry)
		var appErr *domain.AppError
		require.ErrorAs(t, err, &appErr, entry)
		assert.Equal(t, domain.ErrCodeValidation, appErr.Code)
	}
	_, err := readFiles(t, ctx, `{{ "a" + nil }}`)
	require.ErrorContains(t, err, "failed to evaluate file path")
	_, err = NewExecutor("").readChatFiles(nil, ctx, []string{"{{ x }}"})
	require.ErrorContains(t, err, "expression evaluation not available")
}

func TestReadChatFiles_Refused(t *testing.T) {
	ctx := chatFilesCtx(t, map[string]string{"r.pdf": "%PDF-1.4", "z.zip": "PK\x03\x04\x00", "e.txt": "",
		"m.mp3": "ID3\x03\x00\x00\x00\x00\x00\x00"})
	for entry, want := range map[string]string{
		"r.pdf":              "chat.files: r.pdf: ",
		"z.zip":              "chat.files: z.zip: zip: ",
		"m.mp3":              "m.mp3 is audio/mpeg, and a chat takes images, text files, PDF and Office files, saved emails, and zip and tar",
		"e.txt":              "e.txt is empty",
		"nope.png":           "failed to read file",
		"https://x.test/a.b": "is a URL, not a path",
	} {
		_, err := readFiles(t, ctx, entry)
		require.ErrorContains(t, err, want)
		var appErr *domain.AppError
		assert.NotErrorAs(t, err, &appErr, "a file of the project is not the caller's mistake")
	}
	_, err := readFiles(t, ctx, "up-r.pdf")
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, 400, appErr.StatusCode)
}

type partsModel struct{ got []llms.ContentPart }

func (m *partsModel) Call(context.Context, string, ...llms.CallOption) (string, error) {
	return "", nil
}

func (m *partsModel) GenerateContent(
	_ context.Context, messages []llms.MessageContent, _ ...llms.CallOption,
) (*llms.ContentResponse, error) {
	m.got = messages[0].Parts
	return &llms.ContentResponse{}, nil
}

func TestImageForm(t *testing.T) {
	uri, data := llms.ImageURLPart("data:image/png;base64,cG5n"), llms.BinaryPart("image/png", []byte("png"))
	other := []llms.ContentPart{
		llms.TextPart("hi"), llms.ImageURLPart("https://x.test/a.png"), llms.ImageURLPart("data:broken"),
		llms.BinaryPart("audio/wav", []byte("x")),
	}
	for urls, want := range map[bool]llms.ContentPart{true: uri, false: data} {
		inner := &partsModel{}
		parts := append([]llms.ContentPart{uri, data}, other...)
		_, err := (&imageForm{Model: inner, urls: urls}).GenerateContent(
			t.Context(), []llms.MessageContent{{Role: llms.ChatMessageTypeHuman, Parts: parts}})
		require.NoError(t, err)
		assert.Equal(t, append([]llms.ContentPart{want, want}, other...), inner.got)
	}
	openAI, err := lcopenai.New(lcopenai.WithToken("x"))
	require.NoError(t, err)
	assert.True(t, withImageForm(openAI).(*imageForm).urls)
	assert.False(t, withImageForm(&partsModel{}).(*imageForm).urls)
}

func TestReadChatFiles_Office(t *testing.T) {
	content := map[string]string{}
	for _, name := range []string{"contract.docx", "orders.xlsx", "orders.xls"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "office", "testdata", name))
		require.NoError(t, err)
		content[name] = string(data)
	}
	ctx := chatFilesCtx(t, content)
	files, err := readFiles(t, ctx, "contract.docx", "up-orders.xlsx")
	require.NoError(t, err)
	assert.Empty(t, files.images, "the client said that it is an image")
	require.Len(t, files.texts, 2)
	assert.Contains(t, files.texts[0], "<file name=\"contract.docx\">\n# Contract\n\n## Terms")
	assert.Contains(t, files.texts[1], "Sheet \"Cities\":\ncity,people\nDelft,105000")
	_, err = readFiles(t, ctx, "up-orders.xls")
	var appErr *domain.AppError
	require.ErrorAs(t, err, &appErr, "the caller can send another file")
	assert.Contains(t, err.Error(), "save it as .xlsx")
}
