// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package schema_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/schema"
)

func TestGenerateOpenAPI_BackgroundRoute(t *testing.T) {
	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: &domain.APIServerConfig{
		Routes: []domain.Route{
			{Path: "/report", Methods: []string{"POST"}, Background: true},
			{Path: "/now", Methods: []string{"POST"}},
		},
	}}}
	spec := schema.GenerateOpenAPI(workflow)
	report := spec.Paths["/report"]["post"]
	require.NotNil(t, report)
	assert.Contains(t, report.Responses, "202")
	assert.NotContains(t, report.Responses, "200")
	assert.Contains(t, spec.Paths["/now"]["post"].Responses, "200")
	assert.Contains(t, spec.Paths["/_kdeps/runs/{run}"], "get")
	assert.Contains(t, spec.Paths["/_kdeps/runs/{run}/result"]["get"].Responses, "202")
	assert.Contains(t, spec.Paths["/_kdeps/runs/{run}/cancel"], "post")
	tokenNeeded := spec.Paths["/_kdeps/runs/{run}"]["get"].Security

	workflow.Settings.APIServer.Routes[0].Public = true
	open := schema.GenerateOpenAPI(workflow).Paths["/_kdeps/runs/{run}"]["get"].Security
	assert.Len(t, open, len(tokenNeeded)+1, "the id of a public run is enough")

	workflow.Settings.APIServer.Routes[0].Background = false
	assert.NotContains(t, schema.GenerateOpenAPI(workflow).Paths, "/_kdeps/runs/{run}")
}

func TestGenerateOpenAPI_Feedback(t *testing.T) {
	api := &domain.APIServerConfig{Routes: []domain.Route{{Path: "/ask", Methods: []string{"POST"}}}}
	workflow := &domain.Workflow{Settings: domain.WorkflowSettings{APIServer: api}}
	assert.NotContains(t, schema.GenerateOpenAPI(workflow).Paths, "/_kdeps/feedback/{answer}")
	api.Feedback = true
	rate := schema.GenerateOpenAPI(workflow).Paths["/_kdeps/feedback/{answer}"]["post"]
	require.NotNil(t, rate)
	assert.Equal(t, []string{"good"}, rate.RequestBody.Content["application/json"].Schema.Required)
	assert.Equal(t, []map[string][]string{{}}, rate.Security)
}
