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

package api

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/pdf"
)

const (
	toolPDFWrite    = "pdf_write"
	toolPDFFormRead = "pdf_form_read"
	toolPDFFormFill = "pdf_form_fill"
	toolPDFPages    = "pdf_pages"

	argFont = "font"
	argLogo = "logo"

	argSources = "sources"
	argFile    = "file"
)

// PDFWrite makes a PDF from Markdown.
func PDFWrite(ctx context.Context, args map[string]any) (string, error) {
	path, err := documentPath(ctx, toolPDFWrite, args)
	if err != nil {
		return "", err
	}
	if !isPDFName(path) {
		return "", fmt.Errorf("%s: %s: the name of a PDF ends with .pdf", toolPDFWrite, path)
	}
	doc := pdf.Document{
		Content: stringArg(args, argContent), Header: stringArg(args, "header"), Footer: stringArg(args, "footer"),
		Paper: stringArg(args, "paper"), Landscape: boolArg(args, "landscape"),
	}
	if strings.TrimSpace(doc.Content) == "" {
		return "", fmt.Errorf("%s: %s is required", toolPDFWrite, argContent)
	}
	if size := args["size"]; size != nil && size != "" {
		if doc.Size, err = strconv.ParseFloat(fmt.Sprint(size), 64); err != nil {
			return "", fmt.Errorf("%s: size is a number, such as 11, and not %v", toolPDFWrite, size)
		}
	}
	doc.Picture = pictureReader(ctx, toolPDFWrite, path, false)
	for name, into := range map[string]*[]byte{argFont: &doc.Font, argLogo: &doc.Logo} {
		if file := stringArg(args, name); file != "" {
			if *into, err = readDocument(ctx, toolPDFWrite, file); err != nil {
				return "", fmt.Errorf("%s: %s: %w", toolPDFWrite, name, err)
			}
		}
	}
	file, done, err := pdf.Write(doc)
	if err != nil {
		return "", fmt.Errorf("%s: %w", toolPDFWrite, err)
	}
	if err = changeDocument(path, func([]byte) ([]byte, error) { return file, nil }); err != nil {
		return "", fmt.Errorf("%s: %s: %w", toolPDFWrite, path, err)
	}
	out := map[string]any{argFilePath: path, "pages": done.Pages}
	if len(done.Notes) > 0 {
		out["notes"] = done.Notes
	}
	return marshalIndent(out)
}

func isPDFName(path string) bool { return strings.EqualFold(filepath.Ext(path), ".pdf") }

// readDocument reads a file that a call names, when the agent may read it.
func readDocument(ctx context.Context, tool, name string) ([]byte, error) {
	path, err := documentPath(ctx, tool, map[string]any{argFilePath: name})
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, bareError(err))
	}
	return data, nil
}

// pictureReader reads the picture files that the Markdown of a document
// names. A name with no folder of its own can be meant from the folder of the
// project or from the folder of the document, so it looks in both: for a web
// page first next to the page, as a browser does (nextFirst), for other
// documents first in the folder of the project.
func pictureReader(ctx context.Context, tool, document string, nextFirst bool) func(string) ([]byte, error) {
	return func(name string) ([]byte, error) {
		next := filepath.Join(filepath.Dir(document), filepath.FromSlash(name))
		if filepath.IsAbs(name) || filepath.Dir(document) == "." {
			return readDocument(ctx, tool, name)
		}
		first, second := name, next
		if nextFirst {
			first, second = next, name
		}
		data, err := readDocument(ctx, tool, first)
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return data, err
		}
		if other, otherErr := readDocument(ctx, tool, second); otherErr == nil {
			return other, nil
		}
		return nil, fmt.Errorf("%w (and not in %s)", err, filepath.Dir(second))
	}
}

// openPDF opens the PDF in an argument.
func openPDF(ctx context.Context, tool, name string, args map[string]any) (*pdf.File, error) {
	data, err := readDocument(ctx, tool, name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tool, err)
	}
	file, err := pdf.Open(ctx, data, stringArg(args, argPassword))
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", tool, name, err)
	}
	return file, nil
}

// PDFFormRead lists the fields of a form.
func PDFFormRead(ctx context.Context, args map[string]any) (string, error) {
	path, err := documentPath(ctx, toolPDFFormRead, args)
	if err != nil {
		return "", err
	}
	file, err := openPDF(ctx, toolPDFFormRead, path, args)
	if err != nil {
		return "", err
	}
	fields, err := file.Fields(ctx)
	if err != nil {
		return "", fmt.Errorf("%s: %s: %w", toolPDFFormRead, path, err)
	}
	return marshalIndent(map[string]any{argFilePath: path, "fields": fields})
}

// PDFFormFill gives the fields of a form a value.
func PDFFormFill(ctx context.Context, args map[string]any) (string, error) {
	path, err := documentPath(ctx, toolPDFFormFill, args)
	if err != nil {
		return "", err
	}
	template := stringArg(args, argTemplate)
	switch {
	case !isPDFName(path):
		return "", fmt.Errorf("%s: %s: the name of a PDF ends with .pdf", toolPDFFormFill, path)
	case template == "":
		return "", fmt.Errorf("%s: %s is required: the path of the PDF with the form", toolPDFFormFill, argTemplate)
	case sameFile(path, callerFile(ctx, template)):
		return "", fmt.Errorf("%s: %s is the template: give the new file another name", toolPDFFormFill, path)
	}
	given, err := jsonArg(args, argValues)
	if err != nil {
		return "", fmt.Errorf("%s: %w", toolPDFFormFill, err)
	}
	values, _ := given.(map[string]any)
	if len(values) == 0 {
		return "", fmt.Errorf(
			"%s: values is an object with the names of fields, such as {\"name\": \"Ann\"}",
			toolPDFFormFill,
		)
	}
	form, err := openPDF(ctx, toolPDFFormFill, template, args)
	if err != nil {
		return "", err
	}
	file, done, err := form.Fill(ctx, values, boolArg(args, "flatten"))
	if err != nil {
		return "", fmt.Errorf("%s: %s: %w", toolPDFFormFill, template, err)
	}
	if err = changeDocument(path, func([]byte) ([]byte, error) { return file, nil }); err != nil {
		return "", fmt.Errorf("%s: %s: %w", toolPDFFormFill, path, err)
	}
	out := map[string]any{argFilePath: path, "filled": done.Fields}
	if len(done.Empty) > 0 {
		out["empty"] = done.Empty
	}
	if len(done.Notes) > 0 {
		out["notes"] = done.Notes
	}
	return marshalIndent(out)
}

// pdfSource is one of the files for pdf_pages.
type pdfSource struct {
	file, pages, password string
	rotate                int
}

// pdfSources reads sources: a path, or a list of paths and of objects with
// file, pages, rotate and password.
func pdfSources(args map[string]any) ([]pdfSource, error) {
	given := args[argSources]
	if text, isText := given.(string); isText && !strings.HasPrefix(strings.TrimSpace(text), "[") {
		given = []any{text} // one path
	} else if isText {
		var err error
		if given, err = jsonArg(args, argSources); err != nil {
			return nil, err
		}
	}
	list, isList := given.([]any)
	if !isList {
		list = []any{given}
	}
	var out []pdfSource
	for _, item := range list {
		one := pdfSource{password: stringArg(args, argPassword)}
		switch v := item.(type) {
		case string:
			one.file = v
		case map[string]any:
			one.file, one.pages, one.rotate = stringArg(v, argFile), pagesText(v["pages"]), intArg(v, "rotate")
			if own := stringArg(v, argPassword); own != "" {
				one.password = own
			}
		}
		if strings.TrimSpace(one.file) == "" {
			return nil, fmt.Errorf(
				`%s is a list of files, such as ["a.pdf", {"file": "b.pdf", "pages": "1-3", "rotate": 90}]`, argSources)
		}
		out = append(out, one)
	}
	return out, nil
}

// pagesText is pages as a text. A model gives one page as a number.
func pagesText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, pagesText(item))
		}
		return strings.Join(parts, ",")
	}
	return fmt.Sprint(value)
}

// pdfPagesFiles are the files that a call names, for the check of the
// workspace boundary.
func pdfPagesFiles(args map[string]any) []string {
	out := namedFiles(args, argFilePath)
	sources, _ := pdfSources(args) // the call itself reports the error
	for _, one := range sources {
		out = append(out, one.file)
	}
	return out
}

// PDFPages makes a PDF from pages of PDF files and from pictures.
func PDFPages(ctx context.Context, args map[string]any) (string, error) {
	path, err := documentPath(ctx, toolPDFPages, args)
	if err != nil {
		return "", err
	}
	if !isPDFName(path) {
		return "", fmt.Errorf("%s: %s: the name of a PDF ends with .pdf", toolPDFPages, path)
	}
	sources, err := pdfSources(args)
	if err != nil {
		return "", fmt.Errorf("%s: %w", toolPDFPages, err)
	}
	bundle := pdf.Bundle{
		Stamp: stringArg(args, "stamp"), Footer: stringArg(args, "footer"),
		Password: stringArg(args, "new_password"), Each: intArg(args, "split_every"),
	}
	if bundle.Each < 0 {
		return "", fmt.Errorf("%s: split_every is the number of pages of each new file", toolPDFPages)
	}
	for _, one := range sources {
		data, readErr := readDocument(ctx, toolPDFPages, one.file)
		if readErr != nil {
			return "", fmt.Errorf("%s: %w", toolPDFPages, readErr)
		}
		bundle.Parts = append(bundle.Parts, pdf.Part{
			Name: filepath.Base(one.file), Data: data, Pages: one.pages, Rotate: one.rotate, Password: one.password,
		})
	}
	files, counts, notes, err := pdf.Make(ctx, bundle)
	if err != nil {
		return "", fmt.Errorf("%s: %w", toolPDFPages, err)
	}
	out := map[string]any{argFilePath: path, "pages": counts[0]}
	if bundle.Each > 0 {
		names := make([]string, 0, len(files))
		base := strings.TrimSuffix(path, filepath.Ext(path))
		for i := range files {
			names = append(names, fmt.Sprintf("%s-%d%s", base, i+1, filepath.Ext(path)))
		}
		total := 0
		for _, count := range counts {
			total += count
		}
		out = map[string]any{"files": names, "pages": total}
		for i, name := range names {
			if err = changeDocument(name, func([]byte) ([]byte, error) { return files[i], nil }); err != nil {
				return "", fmt.Errorf("%s: %s: %w", toolPDFPages, name, err)
			}
		}
	} else if err = changeDocument(path, func([]byte) ([]byte, error) { return files[0], nil }); err != nil {
		return "", fmt.Errorf("%s: %s: %w", toolPDFPages, path, err)
	}
	if len(notes) > 0 {
		out["notes"] = slices.Clone(notes)
	}
	return marshalIndent(out)
}
