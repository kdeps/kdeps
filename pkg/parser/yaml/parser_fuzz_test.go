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

package yaml_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// benchWorkflowPath is a copy of an example, so an edit of the example does not
// look like a slower parser.
const benchWorkflowPath = "testdata/bench-workflow.yaml"

func newRealParser(tb testing.TB) *yaml.Parser {
	tb.Helper()
	sv, err := validator.NewSchemaValidator()
	if err != nil {
		tb.Fatalf("schema validator: %v", err)
	}
	return yaml.NewParser(sv, expression.NewParser())
}

// FuzzParseWorkflow writes arbitrary bytes as workflow.yaml and parses them
// with the production validator. Malformed input must give an error, never a
// panic.
func FuzzParseWorkflow(f *testing.F) {
	if seed, err := os.ReadFile(benchWorkflowPath); err == nil {
		f.Add(seed)
	}
	f.Add([]byte("apiVersion: v2\nkind: Workflow\nmetadata: {name: x}\n"))
	f.Add([]byte("{% if true %}\nkind: Workflow\n{% endif %}\n"))
	f.Add([]byte("{% if 1 % 0 %}\nkind: Workflow\n{% endif %}\n"))
	f.Add([]byte("a: &a [*a]\n"))
	f.Add([]byte(""))
	p := newRealParser(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		path := filepath.Join(t.TempDir(), "workflow.yaml")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		_, _ = p.ParseWorkflow(path)
	})
}

func BenchmarkParseWorkflow(b *testing.B) {
	p := newRealParser(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := p.ParseWorkflow(benchWorkflowPath); err != nil {
			b.Fatal(err)
		}
	}
}
