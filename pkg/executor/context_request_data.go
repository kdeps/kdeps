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

package executor

import (
	"maps"
	"slices"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

func mergeFilteredInterfaceMap(
	dest, source map[string]interface{},
	allowed []string,
) {
	if source == nil {
		return
	}
	if len(allowed) > 0 {
		for _, key := range allowed {
			if val, ok := source[key]; ok {
				dest[key] = val
			}
		}
		return
	}
	for k, v := range source {
		dest[k] = v
	}
}

func mergeFilteredStringMap(
	dest map[string]interface{},
	source map[string]string,
	allowed []string,
) {
	if source == nil {
		return
	}
	if len(allowed) > 0 {
		allowedMap := make(map[string]bool, len(allowed))
		for _, allowedKey := range allowed {
			allowedMap[strings.ToLower(allowedKey)] = true
		}
		for k, v := range source {
			if allowedMap[strings.ToLower(k)] {
				dest[k] = v
			}
		}
		return
	}
	for k, v := range source {
		dest[k] = v
	}
}

// GetRequestData returns all request data (body, query, headers) as a map for validation.
// Respects allowedHeaders and allowedParams filtering if set.
func (ctx *ExecutionContext) GetRequestData() map[string]interface{} {
	kdeps_debug.Log("enter: GetRequestData")
	data := make(map[string]interface{})

	if ctx.Request == nil {
		return data
	}

	// In the order of get(): a header does not hide a field.
	mergeFilteredStringMap(data, ctx.Request.Headers, ctx.allowedHeaders)
	mergeFilteredInterfaceMap(data, ctx.Request.Body, ctx.allowedParams)
	mergeFilteredStringMap(data, ctx.Request.Query, ctx.allowedParams)

	return data
}

// requestDataFor is GetRequestData for the rules of a step: a number or
// boolean field that came in the URL or in a form, where every value is text,
// is that number or boolean. In a JSON body, "20" stays text.
func (ctx *ExecutionContext) requestDataFor(rules []domain.FieldRule) map[string]interface{} {
	data := ctx.GetRequestData()
	if ctx.Request == nil {
		return data
	}
	form := isFormRequest(ctx.Request.Headers)
	for _, rule := range rules {
		text, isText := data[rule.Field].(string)
		_, inURL := ctx.Request.Query[rule.Field]
		_, inBody := ctx.Request.Body[rule.Field]
		switch {
		case !isText || !inURL && (!form || !inBody):
		case text == "":
			// A form sends an input that the user left empty: no value.
			delete(data, rule.Field)
		default:
			data[rule.Field] = validator.ReadText(rule.Type, text)
		}
	}
	return data
}

// addUploads gives data the files that came in the form, under their fields,
// so that required: and a rule with type: file see them. A field that is also
// a text of the request keeps the text. A file in an optional field with a rule
// of another type stays out: that rule was never for a file.
func (ctx *ExecutionContext) addUploads(data map[string]interface{}, v *domain.ValidationsConfig) {
	if ctx.Request == nil {
		return
	}
	uploads := map[string]validator.UploadedFiles{}
	for _, file := range ctx.Request.Files {
		field := strings.TrimSuffix(file.FieldName, "[]")
		uploads[field] = append(uploads[field], validator.UploadedFile{Name: file.Name, MimeType: file.MimeType})
	}
	for field, files := range uploads {
		otherType := slices.ContainsFunc(v.Rules, func(rule domain.FieldRule) bool {
			return rule.Field == field && rule.Type != "" && rule.Type != domain.FieldTypeFile
		})
		if !validator.IsEmpty(data[field]) || otherType && !slices.Contains(v.Required, field) {
			continue
		}
		data[field] = files
	}
}

// readLists makes a list of each field in the URL or in a form that a step has
// a rule with type: array for: tags=a&tags=b, tags[]=a, and one tags=a. For
// every other field, the first value counts. req is not changed.
func readLists(workflow *domain.Workflow, req *RequestContext) *RequestContext {
	if req == nil || len(req.Values) == 0 {
		return req
	}
	lists := map[string]interface{}{}
	for _, res := range workflow.Resources {
		if res.Validations == nil {
			continue
		}
		for _, rule := range res.Validations.Rules {
			if list, ok := req.list(rule.Field); ok && rule.Type == domain.FieldTypeArray {
				lists[rule.Field] = list
			}
		}
	}
	if len(lists) == 0 {
		return req
	}
	out := *req
	out.Query, out.Body = maps.Clone(req.Query), maps.Clone(req.Body)
	if out.Body == nil {
		out.Body = map[string]interface{}{}
	}
	for field, list := range lists {
		delete(out.Query, field)
		out.Body[field] = list
	}
	return &out
}

// list is the values of field in the URL or a form, without the empty ones.
func (r *RequestContext) list(field string) ([]interface{}, bool) {
	values, ok := r.Values[field]
	if !ok {
		values, ok = r.Values[field+"[]"]
	}
	list := make([]interface{}, 0, len(values))
	for _, value := range values {
		if value != "" {
			list = append(list, value)
		}
	}
	return list, ok
}

// isFormRequest reports whether the body of the request came as a form.
func isFormRequest(headers map[string]string) bool {
	for name, value := range headers {
		if strings.EqualFold(name, "Content-Type") {
			return strings.Contains(strings.ToLower(value), "form")
		}
	}
	return false
}

// SetAllowedHeaders sets the allowed headers filter for this context.
func (ctx *ExecutionContext) SetAllowedHeaders(headers []string) {
	kdeps_debug.Log("enter: SetAllowedHeaders")
	ctx.allowedHeaders = headers
}

// SetAllowedParams sets the allowed params filter for this context.
func (ctx *ExecutionContext) SetAllowedParams(params []string) {
	kdeps_debug.Log("enter: SetAllowedParams")
	ctx.allowedParams = params
}
