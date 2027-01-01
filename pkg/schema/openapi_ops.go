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

package schema

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// buildOperation creates an OpenAPIOperation from a set of resources that
// handle the given path/method combination.
// implicitPathParams lists path-parameter names that should be injected as
// required "in: path" parameters (from ":param" segments in the path).
// usedOpIDs tracks already-assigned operationId values for uniqueness enforcement.
func buildOperation(
	method, path string,
	resources, forAllRoutes []*domain.Resource,
	implicitPathParams []string,
	usedOpIDs map[string]struct{},
) *OpenAPIOperation {
	kdeps_debug.Log("enter: buildOperation")
	op := &OpenAPIOperation{
		OperationID: operationID(method, path),
		Responses:   make(map[string]*OpenAPIResponse),
	}

	// Inject path parameters derived from ":param" / "*" segments.
	for _, pname := range implicitPathParams {
		op.Parameters = append(op.Parameters, &OpenAPIParameter{
			Name:     pname,
			In:       "path",
			Required: true,
			Schema:   &OpenAPISchema{Type: fieldTypeString},
		})
	}

	ov := collectOperationValidations(append(slices.Clone(resources), forAllRoutes...), implicitPathParams)
	op.Parameters = append(op.Parameters, ov.params...)
	upperMethod := strings.ToUpper(method)
	op.RequestBody = buildRequestBody(upperMethod, ov,
		validator.UploadFields(append(slices.Clone(resources), forAllRoutes...)))
	if !hasRequestBody(upperMethod) {
		op.Parameters = append(op.Parameters, ov.queryFields(op.Parameters)...)
	}

	if len(resources) == 0 {
		usedOpIDs[op.OperationID] = struct{}{}
		return op
	}

	// Use the first matching resource for summary / description.
	first := resources[0]
	op.Summary = first.Name
	op.Description = first.Description

	// Derive a unique operationId. Prefer the resource's actionId; use the
	// method and the path if the actionId has already been used (which can
	// happen when the same resource handles more than one method or route).
	baseID := first.ActionID
	if baseID == "" {
		baseID = operationID(method, path)
	}
	opID := baseID
	if _, taken := usedOpIDs[opID]; taken {
		opID = operationID(method, path)
	}
	usedOpIDs[opID] = struct{}{}
	op.OperationID = opID

	return op
}

// fieldRuleToSchema converts a domain.FieldRule into an OpenAPISchema.
func fieldRuleToSchema(rule *domain.FieldRule) *OpenAPISchema {
	kdeps_debug.Log("enter: fieldRuleToSchema")
	s := &OpenAPISchema{Description: cmp.Or(rule.Description, rule.Message)}
	spec := mapFieldType(rule)
	s.Type = spec.SchemaType
	s.Format = spec.Format
	s.MinLength = spec.MinLength
	s.MaxLength = spec.MaxLength
	s.Pattern = spec.Pattern
	s.Minimum = spec.Minimum
	s.Maximum = spec.Maximum
	s.MinItems = spec.MinItems
	s.MaxItems = spec.MaxItems
	if rule.Type == domain.FieldTypeArray {
		s.Items = &OpenAPISchema{} // OpenAPI and most model APIs refuse a list with no items
	}
	if len(rule.Enum) > 0 {
		s.Enum = rule.Enum
	}
	return s
}

// notIdentifier matches the characters a function name cannot have.
var notIdentifier = regexp.MustCompile(`[^A-Za-z0-9]+`)

// operationID derives a stable operation ID from the HTTP method and path
// (used when no matching resource is available).
func operationID(method, path string) string {
	kdeps_debug.Log("enter: operationID")
	// e.g. "POST /api/v1/chat/:id" → "post_api_v1_chat_id": client generators
	// make a function name of it.
	clean := strings.Trim(notIdentifier.ReplaceAllString(toOpenAPIPath(path), "_"), "_")
	return strings.ToLower(method) + "_" + clean
}
