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
	"fmt"
	stdhttp "net/http"
	"path/filepath"
	"strings"

	"github.com/spf13/afero"

	"github.com/kdeps/kdeps/v3/pkg/citation"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/executor"
	"github.com/kdeps/kdeps/v3/pkg/executor/loader"
	"github.com/kdeps/kdeps/v3/pkg/homepath"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/picture"
	"github.com/kdeps/kdeps/v3/pkg/textenc"
)

// chatFiles is context.files as the model gets it: images as data URIs, and
// the contents of text files, which join the prompt.
type chatFiles struct {
	images []string
	texts  []string
	named  []citation.Passage // texts, each with the name of its file
}

// prompt is the prompt with the text files below it.
func (f chatFiles) prompt(prompt string) string {
	if len(f.texts) == 0 {
		return prompt
	}
	parts := f.texts
	if prompt != "" {
		parts = append([]string{prompt}, f.texts...)
	}
	return strings.Join(parts, "\n\n")
}

// readChatFiles reads context.files. An entry is a path or an expression that
// gives a path or a list of paths. An entry that gives an empty text is
// skipped, so that a file can be optional.
func (e *Executor) readChatFiles(
	evaluator *expression.Evaluator, ctx *executor.ExecutionContext, entries []string,
) (chatFiles, error) {
	kdeps_debug.Log("enter: readChatFiles")
	var files chatFiles
	for _, entry := range entries {
		paths, err := e.chatFilePaths(evaluator, ctx, entry)
		if err != nil {
			return chatFiles{}, err
		}
		for _, path := range paths {
			if err = e.addChatFile(&files, ctx, path); err != nil {
				return chatFiles{}, err
			}
		}
	}
	return files, nil
}

func (e *Executor) chatFilePaths(
	evaluator *expression.Evaluator, ctx *executor.ExecutionContext, entry string,
) ([]string, error) {
	if e.shouldTreatAsLiteral(entry) || !executor.ContainsExpressionSyntax(entry) {
		return []string{entry}, nil
	}
	if evaluator == nil {
		return nil, fmt.Errorf("chat.files: expression evaluation not available: cannot evaluate %q", entry)
	}
	value, err := executor.EvaluateExpression(evaluator, executor.BuildLLMSubExecutorEnv(ctx), entry)
	if err != nil {
		return nil, fmt.Errorf("chat.files: failed to evaluate file path %s: %w", entry, err)
	}
	var paths []string
	switch v := value.(type) {
	case nil:
		return nil, noChatFile(entry)
	case []string:
		paths = v
	case []any:
		for _, item := range v {
			if item == nil {
				return nil, noChatFile(entry)
			}
			paths = append(paths, fmt.Sprint(item))
		}
	default:
		paths = []string{fmt.Sprint(v)}
	}
	var found []string
	for _, path := range paths {
		if path == noValue {
			return nil, noChatFile(entry)
		}
		if path != "" {
			found = append(found, path)
		}
	}
	return found, nil
}

// noValue is what a nil in the middle of a text becomes.
const noValue = "<nil>"

// noChatFile is a request without the file that the chat needs, which the
// caller can correct.
func noChatFile(entry string) error {
	return domain.NewAppError(domain.ErrCodeValidation, fmt.Sprintf(
		"chat.files: %s gives no file: the request must have it as an upload", entry))
}

func (e *Executor) addChatFile(files *chatFiles, ctx *executor.ExecutionContext, path string) error {
	if strings.HasPrefix(path, "data:image/") {
		files.images = append(files.images, path)
		return nil
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return fmt.Errorf("chat.files: %s is a URL, not a path: download it first, "+
			"with saveTo: of an http_request step", path)
	}
	fullPath, name, mimeType, uploaded := e.findChatFile(path, ctx)
	data, err := afero.ReadFile(AppFS, fullPath)
	if err != nil {
		return fmt.Errorf("chat.files: failed to read file: %w", err)
	}
	mimeType, isText := chatFileType(name, mimeType, data)
	addText := func(text string) {
		files.named = append(files.named, citation.Passage{Text: text, Source: name})
		files.texts = append(files.texts, fmt.Sprintf("<file name=%q>\n%s\n</file>", name, strings.TrimSpace(text)))
	}
	document, isDocument, documentErr := loader.DocumentText(chatContext(ctx), name, data)
	switch {
	case isDocument && documentErr == nil:
		addText(document)
		return nil
	case isDocument:
		err = fmt.Errorf("chat.files: %s: %w", name, documentErr)
	case len(data) == 0:
		err = fmt.Errorf("chat.files: %s is empty", name)
	case isText:
		addText(textenc.Text(data, ""))
		return nil
	case picture.Unsupported(data) != "":
		err = fmt.Errorf("chat.files: %s: %s", name, picture.Unsupported(data))
	case strings.HasPrefix(mimeType, "image/"):
		if mimeType, data, err = chatPicture(name, mimeType, data); err == nil {
			files.images = append(files.images, dataURI(mimeType, data))
			return nil
		}
	default:
		err = fmt.Errorf(
			"chat.files: %s is %s, and a chat takes images, text files, PDF and Office files, saved emails, and zip and tar archives",
			name,
			mimeType,
		)
	}
	if uploaded {
		return domain.NewAppError(domain.ErrCodeValidation, err.Error())
	}
	return err
}

// findChatFile is the location, the name and the declared type of a file, and
// whether it is an upload of the request.
func (e *Executor) findChatFile(path string, ctx *executor.ExecutionContext) (string, string, string, bool) {
	if ctx == nil {
		return path, filepath.Base(path), "", false
	}
	if ctx.Request != nil {
		for _, file := range ctx.Request.Files {
			if file.Name == path || file.Path == path {
				return file.Path, file.Name, file.MimeType, true
			}
		}
		if (path == "file" || path == "file[]") && len(ctx.Request.Files) > 0 {
			file := ctx.Request.Files[0]
			return file.Path, file.Name, file.MimeType, true
		}
	}
	full := homepath.Expand(path)
	path = full
	if !filepath.IsAbs(path) && ctx.FSRoot != "" {
		full = ctx.FindFile(filepath.Join(ctx.FSRoot, path))
	}
	return full, filepath.Base(path), "", false
}

// chatFileType is the MIME type of a file and whether it is text. The bytes
// come first, because the type that a client declares can be wrong.
func chatFileType(name, declared string, data []byte) (string, bool) {
	detected, _, _ := strings.Cut(stdhttp.DetectContentType(data), ";")
	if strings.HasPrefix(detected, "image/") || detected == "application/pdf" {
		return detected, false
	}
	if format := picture.Format(data); format != "" {
		return "image/" + format, false // TIFF, which a browser does not show
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg":
		return "image/jpeg", false
	case ".png":
		return mediaTypePNG, false
	case ".gif":
		return "image/gif", false
	case ".webp":
		return "image/webp", false
	}
	if _, isText := textenc.Read(data, ""); isText {
		return "text/plain", true
	}
	if declared != "" && declared != "application/octet-stream" {
		return declared, false
	}
	return detected, false
}
