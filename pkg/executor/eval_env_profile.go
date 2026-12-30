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

package executor

import (
	"encoding/json"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"
)

// EvalEnvProfile selects which layers compose an expression evaluation environment.
type EvalEnvProfile int

const (
	// EvalEnvBasic exposes request metadata and prior resource outputs.
	EvalEnvBasic EvalEnvProfile = iota
	// EvalEnvRequest adds request body as input and raw loop item context.
	EvalEnvRequest
	// EvalEnvResource exposes core resource output accessors and a copied item env.
	EvalEnvResource
	// EvalEnvLLM combines Basic, Resource, and LLM media input fields.
	EvalEnvLLM
	// EvalEnvEngine is the full workflow engine environment.
	EvalEnvEngine
)

// BuildEvalEnv builds the expression environment for the given profile.
func BuildEvalEnv(ctx *ExecutionContext, profile EvalEnvProfile) map[string]interface{} {
	kdeps_debug.Log("enter: BuildEvalEnv")
	if ctx == nil {
		return make(map[string]interface{})
	}

	env := evalEnvLayers(ctx, profile)
	addMemoryFunctions(env, ctx)
	return env
}

func evalEnvLayers(ctx *ExecutionContext, profile EvalEnvProfile) map[string]interface{} {
	switch profile {
	case EvalEnvBasic, EvalEnvRequest:
		return buildSubExecutorEvalEnv(ctx, profile)
	case EvalEnvResource:
		return buildResourceEvalEnv(ctx)
	case EvalEnvLLM:
		return buildLLMEvalEnv(ctx)
	case EvalEnvEngine:
		return buildEngineEvalEnv(ctx)
	}
	return make(map[string]interface{})
}

func buildSubExecutorEvalEnv(ctx *ExecutionContext, profile EvalEnvProfile) map[string]interface{} {
	env := make(map[string]interface{})
	env["outputs"] = ctx.outputsNow()
	addBasicRequestEnv(env, ctx)
	if profile == EvalEnvRequest {
		addRequestBodyInputEnv(env, ctx)
		addRawItemEnv(env, ctx)
	}
	return env
}

func buildResourceEvalEnv(ctx *ExecutionContext) map[string]interface{} {
	env := make(map[string]interface{})
	addCoreResourceAccessors(env, ctx)
	env["item"] = buildItemAccessorEnv(ctx)
	return env
}

func buildLLMEvalEnv(ctx *ExecutionContext) map[string]interface{} {
	env := buildSubExecutorEvalEnv(ctx, EvalEnvBasic)
	env["inputTranscript"] = ctx.InputTranscript
	env["inputMedia"] = ctx.InputMediaFile
	for k, v := range buildResourceEvalEnv(ctx) {
		env[k] = v
	}
	return env
}

func buildEngineEvalEnv(ctx *ExecutionContext) map[string]interface{} {
	env := make(map[string]interface{})
	addExtendedResourceAccessors(env, ctx)
	addEngineInputEnv(env, ctx)
	addRichRequestEnv(env, ctx)
	env["item"] = buildItemAccessorEnv(ctx)
	addProcessorInputEnv(env, ctx)
	return env
}

// addMemoryFunctions registers memory_save, memory_search, memory_list, and
// memory_delete, which read and write the long-term memory of the project. A
// step has them in every field, and an engine with no store (a component of
// its own, a test) has none of them.
func addMemoryFunctions(env map[string]interface{}, ctx *ExecutionContext) {
	if ctx.AgentMemoryStore == nil {
		return
	}
	ms := ctx.AgentMemoryStore

	env["memory_save"] = func(key string, value any) bool {
		text, err := memoryText(value)
		if err == nil {
			err = ms.Set(key, text)
		}
		if err != nil {
			kdepslog.Warn("memory_save did not save", "key", key, "error", err)
		}
		return err == nil
	}

	env["memory_search"] = func(query string) []any {
		return memoryRows(ms.Search(query))
	}

	env["memory_list"] = func() []any {
		return memoryRows(ms.List())
	}

	env["memory_delete"] = func(key string) bool {
		return ms.Delete(key) == nil
	}
}

// memoryText is value as the memory keeps it: a text as it is, anything else
// as JSON.
func memoryText(value any) (string, error) {
	if text, ok := value.(string); ok {
		return text, nil
	}
	data, err := json.Marshal(value)
	return string(data), err
}

// memoryRows are entries as expressions read them: memory_list()[0].key.
func memoryRows(entries []AgentMemoryEntry) []any {
	rows := make([]any, len(entries))
	for i, e := range entries {
		rows[i] = map[string]any{
			"key": e.Key, "value": e.Value, "type": e.Type,
			"createdAt": e.CreatedAt, "updatedAt": e.UpdatedAt,
		}
	}
	return rows
}

func addBasicRequestEnv(env map[string]interface{}, ctx *ExecutionContext) {
	if ctx.Request == nil {
		return
	}
	req := ctx.Request
	env["request"] = map[string]interface{}{
		"method":         req.Method,
		"path":           req.Path,
		"headers":        req.Headers,
		"query":          req.Query,
		contextFieldBody: req.Body,
		"rawBody":        req.RawBody,
		"url":            req.URL,
		"baseUrl":        req.BaseURL,
	}
}

func addRequestBodyInputEnv(env map[string]interface{}, ctx *ExecutionContext) {
	if ctx.Request == nil || ctx.Request.Body == nil {
		return
	}
	env["input"] = inputFunc(ctx)
}

// inputFunc is input('name') for expressions: the same lookup as ctx.Input
// (input processors, query, headers, body, component inputs); nil when absent.
func inputFunc(ctx *ExecutionContext) func(string, ...string) interface{} {
	return func(name string, inputType ...string) interface{} {
		val, err := ctx.Input(name, inputType...)
		if err != nil {
			return nil
		}
		return val
	}
}

func addRawItemEnv(env map[string]interface{}, ctx *ExecutionContext) {
	if item, ok := ctx.Items["item"]; ok {
		env["item"] = item
	}
}

func addCoreResourceAccessors(env map[string]interface{}, ctx *ExecutionContext) {
	for k, v := range buildCoreResourceAccessorEnv(ctx) {
		env[k] = v
	}
}

func addExtendedResourceAccessors(env map[string]interface{}, ctx *ExecutionContext) {
	addCoreResourceAccessors(env, ctx)
	env["http"] = buildHTTPAccessorEnv(ctx)
}

func addEngineInputEnv(env map[string]interface{}, ctx *ExecutionContext) {
	if ctx.Request == nil {
		return
	}
	env["input"] = inputFunc(ctx)
}

func addRichRequestEnv(env map[string]interface{}, ctx *ExecutionContext) {
	if ctx.Request == nil {
		return
	}
	req := ctx.Request
	env["request"] = map[string]interface{}{
		"method":         req.Method,
		"path":           req.Path,
		"headers":        req.Headers,
		"query":          req.Query,
		contextFieldBody: req.Body,
		"rawBody":        req.RawBody,
		"url":            req.URL,
		"baseUrl":        req.BaseURL,
		"IP":             req.IP,
		"ID":             req.ID,
		"file": func(name string) interface{} {
			val, err := ctx.GetRequestFileContent(name)
			if err != nil {
				return nil
			}
			return val
		},
		"filepath": func(name string) interface{} {
			val, err := ctx.GetRequestFilePath(name)
			if err != nil {
				return nil
			}
			return val
		},
		"filetype": func(name string) interface{} {
			val, err := ctx.GetRequestFileType(name)
			if err != nil {
				return nil
			}
			return val
		},
		"filecount": func() interface{} {
			val, _ := ctx.Info("filecount")
			return val
		},
		"files": func() interface{} {
			val, _ := ctx.Info("files")
			return val
		},
		"filetypes": func() interface{} {
			val, _ := ctx.Info("filetypes")
			return val
		},
		"filesByType": func(mimeType string) interface{} {
			val, _ := ctx.GetRequestFilesByType(mimeType)
			return val
		},
		contextFieldData: func() interface{} {
			if req.Body != nil {
				return req.Body
			}
			return map[string]interface{}{}
		},
		"params": func(name string) interface{} {
			if val, ok := req.Query[name]; ok {
				return val
			}
			return nil
		},
		"header": func(name string) interface{} {
			if val, ok := req.Headers[name]; ok {
				return val
			}
			return nil
		},
	}
}

func addProcessorInputEnv(env map[string]interface{}, ctx *ExecutionContext) {
	addInputProcessorEnv(env, ctx)
}
