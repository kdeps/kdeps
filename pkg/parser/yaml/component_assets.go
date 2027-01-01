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
	"maps"
	"path"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// The components asset set holds kdeps's own components (ocr, ...): one
// directory per component with its component.yaml, installed by kdeps upgrade
// like any asset. A workflow calls them with component: {name: ...}.
const (
	componentsSet  = "components"
	componentsFile = "component.yaml"
)

//nolint:gochecknoinits // registers kdeps's components as a versioned asset set
func init() {
	assets.Register(componentsSet, assets.Spec{Validate: validateComponentBundle, Context: componentContext})
}

// validateComponentBundle checks a downloaded component bundle: it must
// hold a component.yaml that parses as a Component with a name.
func validateComponentBundle(data []byte, name string) error {
	b, err := assets.ValidateBundle(data, componentsFile)
	if err != nil {
		return err
	}
	c, err := decodeComponent([]byte(b.Files[componentsFile]))
	if err != nil {
		return err
	}
	if c.Metadata.Name != name {
		return fmt.Errorf("component.yaml names %q, not %q", c.Metadata.Name, name)
	}
	return nil
}

// componentContext is what a component sends the model when it is an agent
// tool: its name, description and input schema.
func componentContext(data []byte, _ string) string {
	b, err := assets.ValidateBundle(data, componentsFile)
	if err != nil {
		return ""
	}
	c, err := decodeComponent([]byte(b.Files[componentsFile]))
	if err != nil {
		return ""
	}
	var inputs []byte
	if c.Interface != nil {
		inputs, _ = yaml.Marshal(c.Interface.Inputs)
	}
	return c.Metadata.Name + "\n" + c.Metadata.Description + "\n" + string(inputs)
}

func decodeComponent(data []byte) (*domain.Component, error) {
	var c domain.Component
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	if c.Kind != "Component" || c.Metadata.Name == "" {
		return nil, errors.New("component.yaml is not a named Component")
	}
	return &c, nil
}

// olderPartsAdvice follows the schema error of a component that kdeps
// downloaded. The component is a part of kdeps, not a file of the project, so
// the error is not in the project: parts of another kdeps are on the computer.
const olderPartsAdvice = "This component is a part of kdeps, and it does not agree with the other parts " +
	"on this computer. To get the parts of this kdeps, run: kdeps upgrade"

// loadAssetComponents adds the asset components workflow calls but does not
// provide itself (local and global components win). Only components it calls
// or offers to a model are loaded, and their resources run through the component call, so they
// are not merged into the workflow's own resources.
//
//kdeps:flow components: a resource names a component (or the model calls it as a tool) > [the component's own resources run] > its output goes back to the caller
func (p *Parser) loadAssetComponents(workflow *domain.Workflow) error {
	for _, name := range componentNames(workflow) {
		if _, ok := workflow.Components[name]; ok {
			continue
		}
		file := path.Join(componentsSet, name, componentsFile)
		data, err := assets.Open(componentsSet).ReadFile(file)
		if err != nil && assets.InstallOnDemand(assets.ID(componentsSet, name)) {
			data, err = assets.Open(componentsSet).ReadFile(file)
		}
		if err != nil {
			continue // not a kdeps component: the call reports it as not found
		}
		comp, err := p.parseComponentData(data)
		if err != nil {
			// The component is a part of kdeps, not a file of the project: the
			// usual cause is parts of an older kdeps on this computer.
			return fmt.Errorf("kdeps component %s: %w\n%s", name, err, olderPartsAdvice)
		}
		workflow.Components[name] = comp
		mergeComponentPackages(workflow, comp)
	}
	return nil
}

// componentNames lists the components that the steps of workflow call, also in
// before: and after:, and the ones its chats offer as tools (tools.components).
func componentNames(workflow *domain.Workflow) []string {
	// A step of a component is not in workflow.Resources when another one has
	// its actionId.
	steps := slices.Clone(workflow.Resources)
	for _, name := range slices.Sorted(maps.Keys(workflow.Components)) {
		if comp := workflow.Components[name]; comp != nil {
			steps = append(steps, comp.Resources...)
		}
	}
	var names []string
	for _, r := range steps {
		for _, call := range r.ComponentCalls() {
			names = append(names, call.Name)
		}
		for _, chat := range r.Chats() {
			names = append(names, chat.ComponentTools...)
		}
	}
	return names
}

// parseComponentData parses and schema-checks a component.yaml held in memory.
func (p *Parser) parseComponentData(data []byte) (*domain.Component, error) {
	if p.schemaValidator != nil {
		var raw map[string]interface{}
		if err := yaml.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		if err := p.schemaValidator.ValidateComponent(raw); err != nil {
			return nil, domain.NewError(domain.ErrCodeValidationFailed, "", err) // err names the failure
		}
	}
	return decodeComponent(data)
}

// AssetComponent reads the kdeps component name from the components asset
// set, downloading it first when it is not on this computer.
func AssetComponent(name string) (*domain.Component, error) {
	file := path.Join(componentsSet, name, componentsFile)
	data, err := assets.Open(componentsSet).ReadFile(file)
	if err != nil && assets.InstallOnDemand(assets.ID(componentsSet, name)) {
		data, err = assets.Open(componentsSet).ReadFile(file)
	}
	if err != nil {
		return nil, fmt.Errorf("no kdeps component named %q", name)
	}
	return decodeComponent(data)
}

// InstalledAssetComponent reads the kdeps component name when it is on this
// computer, and downloads nothing.
func InstalledAssetComponent(name string) (*domain.Component, error) {
	data, err := assets.Open(componentsSet).ReadFile(path.Join(componentsSet, name, componentsFile))
	if err != nil {
		return nil, err
	}
	return decodeComponent(data)
}

// InstalledAssetComponents reads every kdeps component that is on this
// computer, by name, and downloads nothing. The set is opened once: under a
// source directory each open reads every file of the set again, which took
// most of the time of kdeps explain.
func InstalledAssetComponents() map[string]*domain.Component {
	out := map[string]*domain.Component{}
	names := AssetComponentNames()
	if len(names) == 0 {
		return out
	}
	set := assets.Open(componentsSet)
	for _, name := range names {
		data, err := set.ReadFile(path.Join(componentsSet, name, componentsFile))
		if err != nil {
			continue
		}
		if comp, decodeErr := decodeComponent(data); decodeErr == nil {
			out[name] = comp
		}
	}
	return out
}

// AssetComponentNames lists the kdeps components on this computer.
func AssetComponentNames() []string {
	items, err := assets.Items(componentsSet, assets.Root())
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if !it.Removed {
			out = append(out, it.Name)
		}
	}
	return out
}
