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
	"errors"
	"fmt"
	"maps"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// setupItemsContext stores item iteration metadata on the execution context.
func (e *Engine) setupItemsContext(
	resource *domain.Resource,
	ctx *ExecutionContext,
	evaluatedItems []interface{},
) {
	totalCount := len(evaluatedItems)
	ctx.Items["count"] = totalCount
	ctx.Items["items"] = evaluatedItems
	ctx.Items["all"] = evaluatedItems
	ctx.mu.Lock()
	ctx.ItemValues[resource.ActionID] = evaluatedItems
	ctx.mu.Unlock()
}

// itemError is the error of one item that onError did not handle. It stops
// the step: onError has seen it already, so it does not apply to the list.
type itemError struct {
	resource *domain.Resource
	position int
	total    int
	err      error
}

func (e *itemError) Error() string {
	return fmt.Sprintf("item execution failed (item %d of %d): %v", e.position, e.total, e.err)
}

func (e *itemError) Unwrap() error { return e.err }

// failedItemOf reports whether err is the error of an item of resource itself,
// not of a list inside a component that it calls.
func failedItemOf(resource *domain.Resource, err error) bool {
	var failed *itemError
	return errors.As(err, &failed) && failed.resource == resource
}

// executeItemsIteration runs the resource once per evaluated item. onError
// applies to each item, so one failed item does not replace the results of
// the others.
func (e *Engine) executeItemsIteration(
	resource *domain.Resource,
	ctx *ExecutionContext,
	evaluatedItems []interface{},
) ([]interface{}, error) {
	totalCount := len(evaluatedItems)
	results := make([]interface{}, 0, totalCount)
	for i, itemValue := range evaluatedItems {
		e.setItemIterationContext(ctx, evaluatedItems, i, totalCount)
		if e.debugMode {
			e.logger.Debug("Executing resource for item",
				"actionID", resource.ActionID,
				"index", i,
				"item", redactValue(ctx.Items["item"]))
		}

		var result interface{}
		var err error
		if i > 0 && ctx.Ctx != nil {
			err = ctx.Ctx.Err() // a stopped run starts no other item
		}
		if err == nil {
			result, err = e.executeResourceWithErrorHandling(resource, ctx)
		}
		if err != nil {
			return nil, &itemError{resource: resource, position: i + 1, total: totalCount, err: err}
		}
		if e.debugMode {
			e.logger.Debug("Item execution result",
				"actionID", resource.ActionID,
				"index", i,
				"result", redactValue(result))
		}
		if result == nil {
			continue
		}

		result = mergeLLMItemIntoResult(resource, itemValue, result)
		results = append(results, result)
	}
	return results, nil
}

// setItemIterationContext sets index, item, prev, and next values for the current iteration.
func (e *Engine) setItemIterationContext(
	ctx *ExecutionContext,
	evaluatedItems []interface{},
	index int,
	totalCount int,
) {
	ctx.Items["index"] = index
	ctx.Items["item"] = evaluatedItems[index]
	ctx.Items["current"] = evaluatedItems[index]
	if index > 0 {
		ctx.Items["prev"] = evaluatedItems[index-1]
	} else {
		delete(ctx.Items, "prev")
	}
	if index < totalCount-1 {
		ctx.Items["next"] = evaluatedItems[index+1]
	} else {
		delete(ctx.Items, "next")
	}
}

// mergeLLMItemIntoResult overlays original item fields onto LLM map results.
func mergeLLMItemIntoResult(
	resource *domain.Resource,
	itemValue interface{},
	result interface{},
) interface{} {
	if resource.Chat == nil {
		return result
	}
	resultMap, okResult := result.(map[string]interface{})
	if !okResult {
		return result
	}
	itemMap, okItem := itemValue.(map[string]interface{})
	if !okItem {
		return result
	}
	merged := maps.Clone(resultMap) // the result can be the fallback of the workflow
	maps.Copy(merged, itemMap)
	return merged
}

// clearItemsContext removes item iteration keys from the execution context.
func (e *Engine) clearItemsContext(ctx *ExecutionContext) {
	delete(ctx.Items, "item")
	delete(ctx.Items, "index")
	delete(ctx.Items, "count")
	delete(ctx.Items, "current")
	delete(ctx.Items, "prev")
	delete(ctx.Items, "next")
	delete(ctx.Items, "items")
	delete(ctx.Items, "all")
}
