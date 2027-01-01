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

// Package yaml provides YAML parsing capabilities for KDeps workflows and resources.
package yaml

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/templates"
	"github.com/kdeps/kdeps/v3/pkg/yamlutil"
)

//nolint:gochecknoglobals // test-replaceable
var filepathAbs = filepath.Abs

// Parser parses YAML workflows and resources.
type Parser struct {
	schemaValidator SchemaValidator
	exprParser      ExpressionParser
	// tempDirs accumulates temporary directories created when extracting
	// .kdeps agent packages.  Call Cleanup() to remove them.
	tempDirs []string
}

// SchemaValidator validates YAML against JSON Schema.
type SchemaValidator interface {
	ValidateWorkflow(data map[string]interface{}) error
	ValidateResource(data map[string]interface{}) error
	ValidateAgency(data map[string]interface{}) error
	ValidateComponent(data map[string]interface{}) error
}

// ExpressionParser parses expressions.
type ExpressionParser interface {
	Parse(expr string) (*domain.Expression, error)
	ParseValue(value interface{}) (*domain.Expression, error)
	Detect(value string) domain.ExprType
}

// NewParser creates a new YAML parser.
func NewParser(schemaValidator SchemaValidator, exprParser ExpressionParser) *Parser {
	kdeps_debug.Log("enter: NewParser")
	return &Parser{
		schemaValidator: schemaValidator,
		exprParser:      exprParser,
	}
}

// Cleanup removes any temporary directories created during agency agent
// discovery (e.g. extracted .kdeps packages).  It is safe to call multiple times.
func (p *Parser) Cleanup() {
	kdeps_debug.Log("enter: Cleanup")
	for _, dir := range p.tempDirs {
		_ = os.RemoveAll(dir)
	}
	p.tempDirs = nil
}

// parseManifest reads, preprocesses, schema-validates, and unmarshals a YAML
// manifest of type T. kind names the manifest in error messages; validate is
// the schema-validator method to apply (nil skips schema validation).
func parseManifest[T any](
	p *Parser,
	path, kind, readMsg string,
	validate func(map[string]interface{}) error,
) (*T, error) {
	out, err := readManifest[T](p, path, kind, readMsg, validate)
	if err != nil {
		return nil, &domain.FileError{File: path, Err: err}
	}
	return out, nil
}

func readManifest[T any](
	p *Parser,
	path, kind, readMsg string,
	validate func(map[string]interface{}) error,
) (*T, error) {
	var validateFn func(map[string]interface{}) error
	if validate != nil {
		validateFn = func(rawData map[string]interface{}) error {
			if schemaErr := validate(rawData); schemaErr != nil {
				// schemaErr already starts "<kind> validation failed:".
				return domain.NewError(domain.ErrCodeValidationFailed, "", schemaErr)
			}
			return nil
		}
	}

	rendered, err := p.readPreprocessAndValidateYAML(
		path,
		readMsg,
		"failed to preprocess "+kind+" Jinja2 template",
		validateFn,
	)
	if err != nil {
		return nil, err
	}

	var out T
	if parseErr := decodeRendered(rendered, &out); parseErr != nil {
		return nil, domain.NewError(
			domain.ErrCodeParseError,
			"failed to parse "+kind,
			parseErr,
		)
	}
	keepTemplateEnv(&out, rendered.Env)
	return &out, nil
}

// keepTemplateEnv keeps what the templates of a manifest read, and a warning
// for each variable that is not set.
func keepTemplateEnv(manifest any, reads []templates.EnvRead) {
	if len(reads) == 0 {
		return
	}
	names := make([]domain.TemplateEnv, len(reads))
	for i, r := range reads {
		names[i] = domain.TemplateEnv{Name: r.Name, Optional: r.Optional}
	}
	warnings := templates.EnvWarnings(reads)
	switch m := manifest.(type) {
	case *domain.Workflow:
		m.TemplateEnv, m.KeyWarnings = names, append(m.KeyWarnings, warnings...)
	case *domain.Resource:
		m.TemplateEnv, m.KeyWarnings = names, append(m.KeyWarnings, warnings...)
	case *domain.Component:
		m.TemplateEnv, m.KeyWarnings = names, append(m.KeyWarnings, warnings...)
	case *domain.Agency:
		m.KeyWarnings = append(m.KeyWarnings, warnings...)
	}
}

// decodeRendered decodes a rendered manifest. Lines in messages, now and
// later, are those of the file, not of the text that its templates made.
func decodeRendered(rendered *templates.Rendered, out any) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(rendered.Text), &doc); err != nil {
		return rendered.Error(err)
	}
	if doc.Kind == 0 {
		return nil // an empty file
	}
	if n := countDocuments(rendered.Text); n > 1 {
		return fmt.Errorf("the file has %d YAML documents (a line with --- divides them), and kdeps reads "+
			"one from a file, so the others would be lost. Put each one in its own file", n)
	}
	rendered.SetLines(&doc)
	yamlutil.KeepDates(&doc)
	return doc.Decode(out)
}

// countDocuments is the number of YAML documents in text that have content.
// A --- at the start or the end of a file adds none.
func countDocuments(text string) int {
	if !strings.HasPrefix(text, "---") && !strings.Contains(text, "\n---") {
		return 1 // no line can divide the text: no second read of it
	}
	dec := yaml.NewDecoder(strings.NewReader(text))
	n := 0
	for {
		var doc yaml.Node
		if err := dec.Decode(&doc); err != nil {
			return n // the end, or text that the first read already accepted
		}
		if len(doc.Content) > 0 && (doc.Content[0].Kind != yaml.ScalarNode || doc.Content[0].Tag != "!!null") {
			n++
		}
	}
}

// ParseWorkflow parses a workflow YAML file.
func (p *Parser) ParseWorkflow(path string) (*domain.Workflow, error) {
	kdeps_debug.Log("enter: ParseWorkflow")
	var validate func(map[string]interface{}) error
	if p.schemaValidator != nil {
		validate = p.schemaValidator.ValidateWorkflow
	}
	workflow, err := parseManifest[domain.Workflow](p, path, "workflow", "failed to read workflow file", validate)
	if err != nil {
		// The mistakes of the other files too, so that one run shows them all.
		if pathExists(path) {
			err = errors.Join(err, p.loadResources(&domain.Workflow{}, path), p.loadEvals(&domain.Workflow{}, path))
		}
		return nil, oneError(err)
	}

	if dir, absErr := filepathAbs(filepath.Dir(path)); absErr == nil {
		workflow.Dir = dir
		workflow.InAgency = manifest.AgencyAbove(dir) != ""
	}

	if workflow.Resources == nil {
		workflow.Resources = make([]*domain.Resource, 0)
	}

	if err = errors.Join(p.loadResources(workflow, path), p.loadEvals(workflow, path)); err != nil {
		return nil, oneError(err)
	}

	if boundaryErr := checkComponentBackedActions(workflow, path); boundaryErr != nil {
		return nil, boundaryErr
	}

	if compErr := p.loadComponents(workflow, path); compErr != nil {
		return nil, compErr
	}
	domain.SwapModels(workflow.Resources)

	return workflow, nil
}

func pathExists(path string) bool {
	_, err := AppFS.Stat(path)
	return err == nil
}

// oneError takes the join off a single error.
func oneError(err error) error {
	if causes := domain.Causes(err); len(causes) == 1 {
		return causes[0]
	}
	return err
}
