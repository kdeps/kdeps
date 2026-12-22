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

package http

import (
	"mime/multipart"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// collectUploadFiles stores every file of the form: the fields file[], files
// and file first, then the other fields by name. Files of one field keep the
// order of the request.
func (h *UploadHandler) collectUploadFiles(
	formFiles map[string][]*multipart.FileHeader,
) ([]*domain.UploadedFile, error) {
	uploadedFiles := emptyUploadFiles()
	for _, fieldName := range uploadFieldOrder(formFiles) {
		uploaded, err := h.processFileHeaders(fieldName, formFiles[fieldName])
		if err != nil {
			return nil, err
		}
		uploadedFiles = append(uploadedFiles, uploaded...)
	}
	return uploadedFiles, nil
}

func (h *UploadHandler) processFileHeaders(
	fieldName string,
	files []*multipart.FileHeader,
) ([]*domain.UploadedFile, error) {
	uploadedFiles := make([]*domain.UploadedFile, 0, len(files))
	for _, fileHeader := range files {
		file, err := h.processFileHeader(fileHeader, fieldName)
		if err != nil {
			if isSingleStandardUpload(fieldName, len(files)) {
				return nil, uploadProcessFileFailed(err)
			}
			return nil, processNamedUploadFileError(
				fileHeader.Filename,
				uploadFieldSuffix(fieldName),
				err,
			)
		}
		uploadedFiles = append(uploadedFiles, file)
	}
	return uploadedFiles, nil
}

func (h *UploadHandler) uploadTooLargeError(filename string, size int64) *domain.AppError {
	return domain.NewAppError(
		domain.ErrCodeRequestTooLarge,
		fileTooLargeMessage(size, h.maxFileSize),
	).WithDetails("filename", filename).
		WithDetails("size", size).
		WithDetails("maxSize", h.maxFileSize)
}
