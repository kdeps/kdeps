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
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// runPath is the address of a run that a route with background: true starts.
const runPath = "/_kdeps/runs/{run}"

// runsInBackground reports whether a route has background: true.
func runsInBackground(api *domain.APIServerConfig, method, path string) bool {
	return slices.ContainsFunc(api.Routes, func(r domain.Route) bool {
		return r.Background && r.Path == path && slices.ContainsFunc(r.Methods, func(m string) bool {
			return strings.EqualFold(m, method)
		})
	})
}

func jsonResponse(description string, properties map[string]*OpenAPISchema) *OpenAPIResponse {
	return &OpenAPIResponse{
		Description: description,
		Content: map[string]*OpenAPIMediaType{
			mediaTypeJSON: {Schema: &OpenAPISchema{Type: schemaTypeObject, Properties: properties}},
		},
	}
}

// acceptedResponse is the 202 of a route with background: true.
func acceptedResponse() *OpenAPIResponse {
	return jsonResponse("The run started. status is its address", map[string]*OpenAPISchema{
		"run":    {Type: fieldTypeString},
		"status": {Type: fieldTypeString},
	})
}

// addRunPaths adds the addresses of a background run, when a route has
// background: true.
func addRunPaths(spec *OpenAPISpec, api *domain.APIServerConfig) {
	if api == nil || !slices.ContainsFunc(api.Routes, func(r domain.Route) bool { return r.Background }) {
		return
	}
	security := routeSecurity(api, runPath)
	for _, r := range api.Routes {
		if r.Background && r.Public {
			security = routeSecurity(api, r.Path) // the id of its runs is enough
		}
	}
	run := &OpenAPIParameter{Name: "run", In: "path", Required: true, Schema: &OpenAPISchema{Type: fieldTypeString}}
	wait := &OpenAPIParameter{Name: "wait", In: "query", Schema: &OpenAPISchema{
		Type: fieldTypeString, Description: "How long to wait for the end of the run, such as 30s; 55s at most",
	}}
	operation := func(id, summary string, ok *OpenAPIResponse, params ...*OpenAPIParameter) *OpenAPIOperation {
		return &OpenAPIOperation{
			OperationID: id, Summary: summary, Parameters: params,
			Responses: map[string]*OpenAPIResponse{
				"200": ok,
				"401": errorResponse("The API token is missing or wrong"),
				"404": errorResponse("No such run, or it expired"),
			},
			Security: security,
		}
	}
	text := func() *OpenAPISchema { return &OpenAPISchema{Type: fieldTypeString} }
	state := func(description string) *OpenAPIResponse {
		return jsonResponse(description, map[string]*OpenAPISchema{
			"id": text(),
			"state": {
				Type: fieldTypeString, Enum: []any{"queued", "running", "waiting", "done", "failed", "cancelled"},
			},
			"queued": text(), "started": text(), "finished": text(), "error": text(),
			"result": {Description: "The data of the answer; may be any JSON value"},
		})
	}
	spec.Paths[runPath] = OpenAPIPathItem{
		"get": operation("getRun", "The state of a background run", state("The run"), run, wait),
	}
	result := operation("getRunResult", "What the route answered", successResponse(), run, wait)
	result.Responses["202"] = state("The run is in progress")
	result.Responses["409"] = errorResponse("The run was cancelled")
	spec.Paths[runPath+"/result"] = OpenAPIPathItem{"get": result}
	cancel := operation("cancelRun", "Stop a background run", jsonResponse("The run stops", map[string]*OpenAPISchema{
		"run": text(), "decision": text(),
	}), run)
	cancel.Responses["409"] = errorResponse("The run is already over")
	spec.Paths[runPath+"/cancel"] = OpenAPIPathItem{"post": cancel}
}

// feedbackPath is where a person says if an answer was good.
const feedbackPath = "/_kdeps/feedback/{answer}"

// addFeedbackPath adds the address that each answer has in meta.feedback, when
// the server has feedback: true.
func addFeedbackPath(spec *OpenAPISpec, api *domain.APIServerConfig) {
	if api == nil || !api.Feedback {
		return
	}
	properties := map[string]*OpenAPISchema{
		"good":    {Type: "boolean"},
		"comment": {Type: fieldTypeString, Description: "What was wrong, 2000 characters at most"},
	}
	body := &OpenAPISchema{Type: schemaTypeObject, Properties: properties, Required: []string{"good"}}
	spec.Paths[feedbackPath] = OpenAPIPathItem{"post": &OpenAPIOperation{
		OperationID: "rateAnswer",
		Summary:     "Say if an answer was good. meta.feedback of the answer is this address",
		Parameters: []*OpenAPIParameter{
			{Name: "answer", In: "path", Required: true, Schema: &OpenAPISchema{Type: fieldTypeString}},
		},
		RequestBody: &OpenAPIRequestBody{Required: true, Content: map[string]*OpenAPIMediaType{
			mediaTypeJSON: {Schema: body},
		}},
		Responses: map[string]*OpenAPIResponse{
			"200": jsonResponse("What kdeps kept", properties),
			"400": errorResponse("good is missing"),
			"404": errorResponse("No such answer, or it is too old to rate"),
		},
		// The address is the right to rate the answer: no token.
		Security: []map[string][]string{{}},
	}}
}
