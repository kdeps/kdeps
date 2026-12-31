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

package yaml

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/templates"
	"github.com/kdeps/kdeps/v3/pkg/version"
	"github.com/kdeps/kdeps/v3/pkg/yamlutil"
)

// preprocessing, unmarshals into a raw map, and optionally calls validate.
// readPreprocessAndValidateYAML reads the file at path, evaluates its
// templates, and checks the result with validate.
func (p *Parser) readPreprocessAndValidateYAML(
	path string,
	readErrMsg string,
	preprocessErrMsg string,
	validate func(map[string]interface{}) error,
) (*templates.Rendered, error) {
	kdeps_debug.Log("enter: readPreprocessAndValidateYAML")
	data, err := afero.ReadFile(AppFS, path)
	if err != nil {
		return nil, domain.NewError(domain.ErrCodeParseError, readErrMsg, err)
	}

	// Apply Jinja2 preprocessing.
	rendered, preprocessErr := templates.RenderYAML(string(data), filepath.Dir(path), buildJinja2Context())
	if preprocessErr != nil {
		return nil, domain.NewError(domain.ErrCodeParseError, preprocessErrMsg, preprocessErr)
	}

	// Parse YAML into generic map first for schema validation.
	var rawData map[string]interface{}
	if unmarshalErr := decodeText(rendered.Text, &rawData); unmarshalErr != nil {
		return nil, domain.NewError(
			domain.ErrCodeParseError, "failed to parse YAML", rendered.Error(notKeys(unmarshalErr)),
		)
	}

	// Before the schema: a newer project can have keys that this kdeps does
	// not know, and the version is what the user has to change.
	if versionErr := checkKdepsVersion(rawData); versionErr != nil {
		return nil, versionErr
	}

	// Call optional schema validator.
	if validate != nil {
		if rawData == nil {
			return nil, domain.NewError(domain.ErrCodeParseError,
				"the file has no content yet: write the YAML in it, or delete it", nil)
		}
		if validateErr := validate(rawData); validateErr != nil {
			var doc yaml.Node
			if yaml.Unmarshal([]byte(rendered.Text), &doc) == nil {
				rendered.SetLines(&doc)
				domain.LocateSchemaErrors(validateErr, &doc)
			}
			return nil, validateErr
		}
	}

	return rendered, nil
}

// decodeText decodes YAML, with each date as the text that the file has.
func decodeText(text string, out any) error {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(text), &doc); err != nil || doc.Kind == 0 {
		return err
	}
	yamlutil.KeepDates(&doc)
	return doc.Decode(out)
}

// checkKdepsVersion fails when kdeps: asks for a newer kdeps than this one. A
// text that is no range is for the schema to report.
func checkKdepsVersion(rawData map[string]interface{}) error {
	text, _ := rawData["kdeps"].(string)
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, ">=") || assets.Compatible(text) {
		return nil
	}
	return domain.NewError(domain.ErrCodeParseError, fmt.Sprintf(
		"this project needs kdeps %s, and this is kdeps %s: run kdeps upgrade --self", text, version.Version), nil)
}

// ParseResource parses a resource YAML file.
func (p *Parser) ParseResource(path string) (*domain.Resource, error) {
	kdeps_debug.Log("enter: ParseResource")
	var validate func(map[string]interface{}) error
	if p.schemaValidator != nil {
		validate = p.schemaValidator.ValidateResource
	}
	return parseManifest[domain.Resource](p, path, "resource", "failed to read file", validate)
}

// loadResources loads and parses all resource files referenced by the workflow.
func (p *Parser) loadResources(workflow *domain.Workflow, workflowPath string) error {
	kdeps_debug.Log("enter: loadResources")
	// Convert to absolute path to ensure correct resource directory resolution
	absWorkflowPath, err := filepathAbs(workflowPath)
	if err != nil {
		// If absolute path conversion fails, use original path
		absWorkflowPath = workflowPath
	}

	// Determine resources directory (usually ./resources/ relative to workflow)
	workflowDir := filepath.Dir(absWorkflowPath)
	resourcesDir := filepath.Join(workflowDir, "resources")

	// Check if resources directory exists
	if _, statErr := os.Stat(resourcesDir); os.IsNotExist(statErr) {
		// Resources directory doesn't exist, which is fine - workflow might not have resources
		return nil
	}

	// Find all .yaml and .yml files in resources directory
	entries, err := afero.ReadDir(AppFS, resourcesDir)
	if err != nil {
		return domain.NewError(domain.ErrCodeParseError, "failed to read resources directory", err)
	}

	// Initialize workflow.Resources if nil
	if workflow.Resources == nil {
		workflow.Resources = make([]*domain.Resource, 0)
	}

	// Parse each resource file, and go on after a mistake to find the others.
	var problems []error
	for _, entry := range entries {
		name, ok := p.resourceFileToLoad(resourcesDir, entry)
		if !ok {
			continue
		}

		resourcePath := filepath.Join(resourcesDir, name)
		resource, parseErr := p.ParseResource(resourcePath)
		if parseErr != nil {
			problems = append(problems, domain.NewError(
				domain.ErrCodeParseError,
				"failed to parse resource file "+path.Join("resources", name),
				parseErr,
			))
			continue
		}

		resource.SourceFile = path.Join("resources", name)
		workflow.Resources = append(workflow.Resources, resource)
	}

	return oneError(errors.Join(problems...))
}

// notAMap is what the YAML library says of a file that is a text or a list.
var notAMap = regexp.MustCompile(
	"cannot unmarshal !!(str|seq|int|float|bool)( `[^`]*`)? into map\\[string\\]interface \\{\\}",
)

// notKeys says in plain words that a file is not a set of keys. The text of
// the YAML library names types of Go.
func notKeys(err error) error {
	text := err.Error()
	plain := notAMap.ReplaceAllString(text, notices.Text("yaml.not_keys"))
	if plain == text {
		return err
	}
	return errors.New(plain)
}
