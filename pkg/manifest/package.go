// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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

package manifest

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"

	"github.com/spf13/afero"
	goyaml "gopkg.in/yaml.v3"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/templates"
)

// ErrNoProject means that a folder has no workflow.yaml, agency.yaml or
// component.yaml.
var ErrNoProject = errors.New("no " + WorkflowYAML + ", " + AgencyYAML + " or component.yaml")

// projectKind is the project file of dir and the package type it makes.
func projectKind(dir string) (string, string) {
	if p := Component(dir); p != "" && !IsProjectDir(dir) {
		return p, string(KindComponent)
	}
	p, kind := ResolveDirectory(dir)
	return p, string(kind)
}

// Project describes the package that the project file of dir makes: its
// type, and the name, version and description under metadata:.
func Project(dir string) (*Manifest, error) {
	kdeps_debug.Log("enter: Project")
	path, kind := projectKind(dir)
	if path == "" {
		return nil, ErrNoProject
	}
	m := &Manifest{Type: kind}
	data, err := afero.ReadFile(AppFS, path)
	if err != nil {
		return nil, err
	}
	rendered, err := templates.RenderYAML(string(data), filepath.Dir(path), templates.BuildJinja2Context())
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	var doc struct {
		Metadata struct {
			Name        string `yaml:"name"`
			Version     string `yaml:"version"`
			Description string `yaml:"description"`
		} `yaml:"metadata"`
	}
	if err = goyaml.Unmarshal([]byte(rendered.Text), &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Base(path), rendered.Error(err))
	}
	m.Name, m.Version, m.Description = doc.Metadata.Name, doc.Metadata.Version, doc.Metadata.Description
	return m, nil
}

// Package describes the package in dir. The project file is enough; a
// kdeps.pkg.yaml adds the license and tags, and its other fields win.
func Package(dir string) (*Manifest, error) {
	kdeps_debug.Log("enter: Package")
	project, projectErr := Project(dir)
	file, err := Load(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return project, projectErr
	}
	if err != nil {
		return nil, err
	}
	if project == nil {
		return file, nil // kdeps.pkg.yaml alone describes the package
	}
	fill := func(to *string, from string) {
		if *to == "" {
			*to = from
		}
	}
	fill(&file.Name, project.Name)
	fill(&file.Version, project.Version)
	fill(&file.Type, project.Type)
	fill(&file.Description, project.Description)
	return file, nil
}

// packageName is a name that is safe as a folder name, a file name and an
// argument of kdeps install.
var packageName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ValidName reports whether name can name a package.
func ValidName(name string) bool { return packageName.MatchString(name) }
