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
	"errors"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

func (s *Server) ensureWorkflowParser() error {
	if hasWorkflowParser(s.parser) {
		return nil
	}
	parser, err := workflowParserFactory()
	if err != nil {
		return err
	}
	s.parser = parser
	return nil
}

func (s *Server) ensureReloadReady() error {
	if err := s.ensureWorkflowParser(); err != nil {
		return err
	}

	if s.workflowPath != "" {
		return nil
	}

	absPath, absErr := filepathAbs(resolveDefaultWorkflowPath())
	if absErr != nil {
		return hotReloadResolvePathFailed(absErr)
	}
	s.workflowPath = absPath
	return nil
}

//nolint:gochecknoglobals // test-replaceable
var (
	workflowParserFactory  = newWorkflowParser
	schemaValidatorFactory = validator.NewSchemaValidator
)

func newWorkflowParser() (*yaml.Parser, error) {
	schemaValidator, schemaErr := schemaValidatorFactory()
	if schemaErr != nil {
		return nil, workflowParserSchemaValidatorFailed(schemaErr)
	}
	return yaml.NewParser(schemaValidator, expression.NewParser()), nil
}

// validateReloadedWorkflow runs the workflow checks of kdeps validate. An
// unknown key often explains the error, so its warning joins the error.
func validateReloadedWorkflow(workflow *domain.Workflow) error {
	schemaValidator, err := schemaValidatorFactory()
	if err != nil {
		return workflowParserSchemaValidatorFailed(err)
	}
	validateErr := validator.NewWorkflowValidator(schemaValidator).Validate(workflow)
	if validateErr == nil {
		return nil
	}
	var found *validator.IssuesError
	if errors.As(validateErr, &found) {
		found.Issues = append(found.Issues, validator.Deprecations(workflow)...)
	}
	return validateErr
}
