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

package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/manifest"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// connectorKind is the COMPONENT of kdeps add that makes a new connector.
const connectorKind = "connector"

// connectorNamePattern is what a folder of components/ is called for the
// connector in it.
var connectorNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// addConnector writes components/NAME/tool.yaml and a step that calls it.
func addConnector(w io.Writer, dir, name string) error {
	if name == "" {
		return errors.New("give the connector a name: kdeps add connector crm")
	}
	if !connectorNamePattern.MatchString(name) {
		return fmt.Errorf("%q is not a name for a connector: use letters, digits, _ and -", name)
	}
	if manifest.Workflow(dir) == "" {
		return noWorkflowError(dir)
	}
	folder := filepath.Join(dir, "components", name)
	if _, err := os.Stat(folder); err == nil {
		return fmt.Errorf("%s already exists (kdeps add %s adds a step that calls it)", relPath(dir, folder), name)
	}
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return err
	}
	file := filepath.Join(folder, "tool.yaml")
	if err := os.WriteFile(file, []byte(connectorYAML(name)), 0o600); err != nil {
		return err
	}
	fmt.Fprintln(w, notices.Text("add.connector", "file", relPath(dir, file)))
	return addStep(w, dir, name, "")
}

// connectorYAML is the tool.yaml of a new connector: a GET with a token.
func connectorYAML(name string) string {
	upper := strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
	lower := strings.ToLower(upper)
	return `# One call of one service. The step gets the answer, parsed when it is JSON.
# Every field: https://kdeps.com/reference/resources/connectors#your-own-connector
version: 1.0.0
description: Read something from ` + name + `   # a model reads this to decide when to call it
parameters:
  path:
    type: string
    required: true
    description: The part of the address after the fixed one, for example contacts?limit=10
http:
  method: GET                  # GET, POST, PUT, PATCH or DELETE
  url: 'https://api.example.com/{{apiPath .args.path "https://api.example.com"}}'
  env:
    # The first one with a value: the environment (.env too), then kdeps secret set ` + lower + `_token
    TOKEN: [` + upper + `_TOKEN, "secret:` + lower + `_token"]
  headers:
    Accept: application/json
    Authorization: 'Bearer {{.env.TOKEN}}'
  # A body for POST, PUT and PATCH (add body to parameters, type: object):
  # body: '{{json .args.body}}'
`
}
