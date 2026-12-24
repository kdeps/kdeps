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

package recipe

import (
	"strings"
	"testing"
)

func TestModelFileFormat(t *testing.T) {
	for kind, want := range map[string]string{
		string(EngineLlamaServer): "/models/model.gguf",
		string(EngineLlamafile):   "/models/model.llamafile",
		string(EngineVLLM):        "",
	} {
		r := Recipe{Engine: EngineConfig{Kind: EngineKind(kind)}, Models: ModelsConfig{Strategy: ModelCopy}}
		if got := r.ModelFilePath(); got != want {
			t.Errorf("%s: %q, want %q", kind, got, want)
		}
	}
	r := Recipe{Engine: EngineConfig{Kind: EngineGGUF}, Models: ModelsConfig{Strategy: ModelPull}}
	if r.ModelFileFormat() != "" {
		t.Error("an engine that pulls its model has no model file")
	}
}

func TestNeedsModel(t *testing.T) {
	for command, want := range map[string]bool{
		`serve --model "$LLM_MODEL"`:                          true,
		`serve --model "${LLM_MODEL}"`:                        true,
		`if [ -n "${LLM_MODEL:-}" ]; then serve "$LLM_MODEL"`: false,
		"serve": false,
	} {
		r := Recipe{Engine: EngineConfig{Kind: EngineCustom, Command: []string{"sh", "-c", command}}}
		if got := r.NeedsModel(); got != want {
			t.Errorf("%s: %v, want %v", command, got, want)
		}
		r.Models.Default = "m"
		if r.NeedsModel() {
			t.Errorf("%s: a default model is enough", command)
		}
	}
	r := Recipe{Engine: EngineConfig{Kind: EngineGGUF}, Models: ModelsConfig{Strategy: ModelCopy}}
	if !r.NeedsModel() {
		t.Error("an engine with a model file needs it")
	}
}

func TestValidateAPIKey(t *testing.T) {
	r := validRecipe()
	r.Engine.APIKey = "sometimes"
	if err := Validate(r); err == nil || !strings.Contains(err.Error(), "must be native or gateway") {
		t.Errorf("wrong value: %v", err)
	}
	r.Engine.APIKey = APIKeyGateway
	r.Engine.InternalPort = r.API.Port
	if err := Validate(r); err == nil || !strings.Contains(err.Error(), "engine.internal_port") {
		t.Errorf("gateway on the same port: %v", err)
	}
	r.Engine.InternalPort = r.API.Port + 1
	if err := Validate(r); err != nil {
		t.Error(err)
	}
}
