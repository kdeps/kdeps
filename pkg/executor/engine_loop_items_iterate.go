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
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"sync"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/parallel"
)

// enterItems stores item iteration metadata on the execution context and marks
// the list of resource as the one that runs. The function it returns ends it,
// also after an error, and gives back the item of the list around it.
func (ctx *ExecutionContext) enterItems(resource *domain.Resource, evaluatedItems []interface{}) func() {
	outer, restore := ctx.itemsOf, saveItems(ctx, "item", itemKeyIndex, itemKeyCount, itemKeyCurrent,
		itemKeyPrev, itemKeyNext, itemKeyItems, itemKeyAll)
	ctx.itemsOf = resource
	ctx.Items[itemKeyCount] = len(evaluatedItems)
	ctx.Items[itemKeyItems] = evaluatedItems
	ctx.Items[itemKeyAll] = evaluatedItems
	ctx.mu.Lock()
	ctx.ItemValues[resource.ActionID] = evaluatedItems
	ctx.mu.Unlock()
	return func() {
		restore()
		ctx.itemsOf = outer
	}
}

// inItemsOf reports whether the list of resource runs, so an item must not
// start the list again.
func (ctx *ExecutionContext) inItemsOf(resource *domain.Resource) bool {
	if ctx.itemsOf != nil {
		return ctx.itemsOf == resource
	}
	_, inItems := ctx.Items["item"]
	return inItems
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

// executeItemsIteration runs the resource once per evaluated item: one after
// the other, or with flow.parallel at the same time. onError applies to each
// item, so one failed item does not replace the results of the others. The
// results are in the order of the items, nil for a skipped one.
func (e *Engine) executeItemsIteration(
	resource *domain.Resource,
	ctx *ExecutionContext,
	evaluatedItems []interface{},
	list *itemList,
) ([]interface{}, error) {
	atOnce := resource.ItemsAtOnce(parallel.Limit())
	if atOnce > 1 && len(evaluatedItems) > 1 {
		return e.executeItemsAtOnce(resource, ctx, evaluatedItems, atOnce, list)
	}
	results := make([]interface{}, 0, len(evaluatedItems))
	for i := range evaluatedItems {
		result, err := e.executeListItem(resource, ctx, evaluatedItems, i, list)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

// executeItemsAtOnce runs the items at the same time, atOnce of them at most.
// Each item has a context of its own, so none reads what another one saves with
// set(). After the last item, the values are saved in the order of the items.
// The first failed item stops the others.
func (e *Engine) executeItemsAtOnce(
	resource *domain.Resource,
	ctx *ExecutionContext,
	evaluatedItems []interface{},
	atOnce int,
	list *itemList,
) ([]interface{}, error) {
	runCtx, stop := context.WithCancelCause(cmp.Or(ctx.Ctx, e.ctx))
	defer stop(nil)

	n := len(evaluatedItems)
	children, results := make([]*ExecutionContext, n), make([]interface{}, n)
	var first error
	var once sync.Once
	_ = parallel.RunN(n, atOnce, nil, func(i int) error {
		child := ctx.forItem()
		child.Ctx = runCtx
		children[i] = child
		var err error
		if results[i], err = e.forContext(child).executeListItem(resource, child, evaluatedItems, i, list); err != nil {
			once.Do(func() { first = err })
			stop(err)
		}
		return err
	})
	if first != nil {
		return nil, first
	}
	for _, child := range children {
		child.Memory.Merge()
		if child.LLMMetadata != nil {
			ctx.LLMMetadata = child.LLMMetadata
		}
	}
	return results, nil
}

// executeListItem gives the result of item i: the one that an earlier run kept
// (flow.resume), or what the resource gives now.
func (e *Engine) executeListItem(
	resource *domain.Resource,
	ctx *ExecutionContext,
	evaluatedItems []interface{},
	i int,
	list *itemList,
) (interface{}, error) {
	before := list.before(ctx)
	if result, done := list.earlier(ctx, i, before); done {
		list.progress(ctx, true, false)
		return result, nil
	}
	ctx.itemFailed = false
	outer := ctx.Memory
	if list.keeps() {
		ctx.Memory = outer.Fork() // what this item saves with set()
	}
	result, err := e.executeItem(resource, ctx, evaluatedItems, i)
	own := ctx.Memory
	if list.keeps() {
		own.Merge()
		ctx.Memory = outer
	}
	if err != nil {
		return nil, err
	}
	if result != nil && !ctx.itemFailed {
		list.keep(i, before, result, own)
	}
	list.progress(ctx, false, ctx.itemFailed)
	return result, nil
}

// executeItem runs the resource for item i. The result is nil for an item that
// validations.skip leaves out.
func (e *Engine) executeItem(
	resource *domain.Resource,
	ctx *ExecutionContext,
	evaluatedItems []interface{},
	i int,
) (interface{}, error) {
	totalCount := len(evaluatedItems)
	e.setItemIterationContext(ctx, evaluatedItems, i, totalCount)
	if e.debugMode {
		e.logger.Debug("Executing resource for item",
			"actionID", resource.ActionID,
			"index", i,
			"item", redactValue(ctx.Items["item"]))
	}
	result, err := e.executeCheckedItem(resource, ctx, i)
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
		return result, nil
	}
	return mergeLLMItemIntoResult(resource, evaluatedItems[i], result), nil
}

// executeCheckedItem runs the resource for the current item after the skip and
// check conditions that read it.
func (e *Engine) executeCheckedItem(
	resource *domain.Resource, ctx *ExecutionContext, i int,
) (interface{}, error) {
	if i > 0 && ctx.Ctx != nil && ctx.Ctx.Err() != nil {
		return nil, ctx.Ctx.Err() // a stopped run starts no other item
	}
	skip, err := e.ShouldSkipResource(resource, ctx)
	if err != nil {
		return nil, fmt.Errorf("skip condition: %w", err)
	}
	if skip {
		var skipped interface{}
		return skipped, nil
	}
	if err = e.RunPreflightCheck(resource, ctx); err != nil {
		return nil, err
	}
	return e.executeResourceWithErrorHandling(resource, ctx)
}

// readsItem finds a condition that reads the current item of a list.
var readsItem = regexp.MustCompile(`\bitem\b|\bget\(\s*['"](?:current|prev|next|index)['"]`)

// conditionsNow are the skip or check conditions of resource to look at now. A
// step with items: has two kinds. The ones that read the item count for each
// item. The others count once, before the list.
func conditionsNow(
	resource *domain.Resource, ctx *ExecutionContext, conditions []domain.Expression,
) []domain.Expression {
	if len(resource.Items) == 0 {
		return conditions
	}
	inItem := ctx != nil && ctx.inItemsOf(resource)
	var now []domain.Expression
	for _, c := range conditions {
		if readsItem.MatchString(c.Raw) == inItem {
			now = append(now, c)
		}
	}
	return now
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
