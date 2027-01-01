# Items iteration

`items:` runs a resource one time for each list entry. Each iteration is a full resource execution with its own output. The entries run in order, one at a time, or [at the same time](#items-at-the-same-time).

An entry can be an expression that returns a list, such as <code v-pre>"{{ input.items }}"</code>: the resource runs one time for each element. When the expression has no value, for example because the request has no `items` field, the resource does not run for it and the log has a warning.

It is a workflow step.

## Basic usage

<div v-pre>

```yaml
# resources/process-items.yaml

actionId: processItems
flow:
  items:
    - "Item 1"
    - "Item 2"
    - "Item 3"

chat:
  context:
    prompt: "Process: {{ get('current') }}"
```

</div>

## Item context

When kdeps processes items, special getters are available:

| Getter | Description |
|--------|-------------|
| `get('current')` | Current item value |
| `get('prev')` | Previous item (null if first) |
| `get('next')` | Next item (null if last) |
| `get('index')` | Current index (0-based) |
| `get('count')` | Total number of items |
| `get('all')` | Array of all items |

## The `item` object

`item` alone is the current entry, the same as `get('current')`: a text, a number, a list or an object. When the entry is an object, `item.name` reads its field `name`. An object in a longer text becomes JSON.

<div v-pre>

```yaml
# resources/describe.yaml
flow:
  items: ["apple", "banana"]
chat:
  model:
    name: ministral3
  context:
    prompt: "Describe {{ item }}"       # "Describe apple", then "Describe banana"
```

</div>

`item` also has methods for the item context:

### Method syntax

```yaml
# resources/example.yaml
before:
  # Method-style access
  - set('curr', item.current())
  - set('prev', item.prev())
  - set('next', item.next())
  - set('idx', item.index())
  - set('cnt', item.count())
  - set('all', get('all'))        # item.values() needs the id of a step: see below
```

### Comparison: get() vs item.method()

| get() Style | item.method() Style | Description |
|-------------|---------------------|-------------|
| `get('current')` | `item.current()` | Current item |
| `get('prev')` | `item.prev()` | Previous item |
| `get('next')` | `item.next()` | Next item |
| `get('index')` | `item.index()` | Current index |
| `get('count')` | `item.count()` | Total items |
| `get('all')` | none: `item.values()` needs the id of a step | All items array |

The two forms give the same value. Use the one that is easier to read.

### Example: using item object

<div v-pre>

```yaml
# resources/process-with-item-object.yaml
actionId: processWithItemObject
flow:
  items:
    - "first"
    - "second"
    - "third"
before:
  # Using item object methods
  - set('position', "Item " + string(item.index() + 1) + " of " + string(item.count()))
  - set('hasPrevious', item.prev() != nil)
  - set('hasNext', item.next() != nil)
chat:
  context:
    prompt: |
      {{ get('position') }}
      Current: {{ item.current() }}
      {{ get('hasPrevious') ? 'After: ' + item.prev() : 'First item' }}
```

</div>

## Items at the same time

`parallel` runs the items at the same time. Ten model calls of 2 seconds take about 6 seconds, not 20. The example uses `harness.output.choices`:

<div v-pre>

```yaml
# resources/classify.yaml
actionId: classify
flow:
  items: ["{{ input('tickets') }}"]
  parallel: true
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ item }}"
  harness:
    output:
      choices: [billing, bug, question]     # the output of each item is {choice: LABEL}
```

</div>

| Value | Effect |
|---|---|
| not set, `false` | One item after the other. |
| `true` | As many at once as the [`parallel` event](/reference/workflow/execution-flow#independent-resources) allows (4). |
| a number, such as `8` | That many at once. Use it when the service you call allows more, or fewer, calls. |

- The results stay in the order of the items.
- Each item keeps what it saves with `set()` to itself, so `before:` and `after:` work as they do one at a time. After the last item, a later step reads the value of the last item that saved one.
- An item does not read what an earlier item saved. Do not use `parallel` for a list that adds up a total with `set()`, or that uses the answer to the item before.
- The first item that fails stops the other items. With [`onError`](/workflow/items#when-an-item-fails), the others go on.
- A local model answers as many calls at once as it has slots. Other calls wait, and the time that they wait counts for `timeout`. See [Parallel requests](/reference/start/local-models#parallel-requests).

## Accessing all item values

A later step can read the results of a step that uses items, and the list of its items:

| You want | Use |
|---|---|
| the results, one for each item | `get('processItems')` |
| the items that the step ran on | `item.values('processItems')` |

### Using `item.values(actionID)`

Pass an action ID to `item.values()` to get the list of items of that step:

```yaml
# resources/collect-results.yaml
actionId: collectResults
flow:
  requires:
    - processItems
before:
  - set('allItems', item.values('processItems'))   # the items
  - set('allResults', get('processItems'))         # the results
  - set('resultCount', len(get('allResults')))

apiResponse:
  response:
    items: get('allItems')
    results: get('allResults')
    count: get('resultCount')
```

**Note:** `item.values()` with no action ID is an error. In the step that has the `items:`, use `get('all')` for the list of its items.

## Dynamic items

Items can come from expressions or previous resources. The `items:` field is always a YAML list. Write an expression inside `{{ }}`. kdeps expands one expression that returns an array into many iterations:

<div v-pre>

```yaml
# From expression - evaluates to array, each element becomes one iteration
items:
  - "{{ split(get('csv_data'), ',') }}"

# From previous resource output
items:
  - "{{ get('fetchItems') }}"

# Every Document a load_document step returned
items:
  - "{{ fromJSON(get('load')).documents }}"

# Filtered items
items:
  - "{{ filter(get('allItems'), .status == 'active') }}"
```

</div>

An entry without `{{ }}` is plain text: `- "get('fetchItems')"` runs the resource one time, with that text as the item. `kdeps validate` warns about an entry that looks like an expression without `{{ }}`. If an expression in a step's `with:` fails for an item (for example `get('current').content` on an item that is text), the step fails with the error. The component never gets the template text in its place.

### Index every loaded document

<div v-pre>

```yaml
# resources/index.yaml
actionId: index
flow:
  requires: [load]               # load: a load_document step
  items:
    - "{{ fromJSON(get('load')).documents }}"
component:
  name: embedding
  with:
    operation: upsert
    text: "{{ get('current').content }}"
    source: "{{ get('current').metadata.source }}"   # search returns it in sources
    collection: docs
```

</div>

## When an item fails

[`onError`](/reference/workflow/error-handling) applies to each item. With `action: continue`, a failed item gets the fallback, and the results of the other items stay in the list. With `action: retry`, only the failed item runs again.

<div v-pre>

```yaml
# resources/fetch.yaml
actionId: fetch
flow:
  items: ["{{ input('urls') }}"]
  onError:
    action: continue
    fallback:
      failed: "{{ item }}"       # which entry failed
component:
  name: http_request
  with:
    url: "{{ item }}"
    method: GET
    failOnError: true            # an answer such as 404 is a failure too
```

</div>

With no `fallback`, the entry is `{"_error": {"message": "...", "handled": true, "item": ...}}`. With no `onError`, the first failed item stops the step, and the error names it: `item execution failed (item 2 of 5): ...`.

The `timeout` of a step counts for each item, not for the full list.

## Examples

### Simple processing

<div v-pre>

```yaml
# resources/example.yaml
flow:
  items:
    - "apple"
    - "banana"
    - "cherry"

chat:
  context:
    prompt: |
      Item {{ get('index') + 1 }} of {{ get('count') }}: {{ get('current') }}
      Describe this fruit.
```

</div>

### With context

<div v-pre>

```yaml
# resources/example.yaml
flow:
  items:
    - "Introduction"
    - "Main Content"
    - "Conclusion"

chat:
  context:
    prompt: |
      Write the {{ get('current') }} section.
      {{ get('prev') ? 'Previous section was: ' + get('prev') : 'This is the first section.' }}
      {{ get('next') ? 'Next section will be: ' + get('next') : 'This is the last section.' }}
```

</div>

### Skip specific items

<div v-pre>

```yaml
# resources/example.yaml
flow:
  items:
    - "process"
    - "skip_this"
    - "process"

validations:
  skip:
  - get('current') == 'skip_this'

chat:
  context:
    prompt: "Processing: {{ get('current') }}"
```

</div>

A `skip` or `check` condition that reads the item (`item`, `get('current')`, `get('prev')`, `get('next')` or `get('index')`) counts for each item. A skipped item has no entry in the results, and the log says which items were left out. A condition that does not read the item counts once, for the full step. When a `check` fails for an item, the run stops with `validations.error`.

When two items write to the same file, the last one replaces the first, and kdeps gives a warning. Put `get('index')` in the name of the file.

### Conditional processing

To run only some of the items, use `skip` on the value:

<div v-pre>

```yaml
# resources/example.yaml
flow:
  items:
    - "Task 1|high"
    - "Task 2|low"
    - "Task 3|high"

validations:
  skip:
    - "!(get('current') contains '|high')"

chat:
  context:
    prompt: "Handle high-priority task: {{ split(get('current'), '|')[0] }}"
```

</div>

## Use cases

- Run the same LLM prompt over each row of a dataset (summarize each document,
  classify each ticket, translate each string).
- Generate a multi-section document one section at a time, using `get('prev')`
  and `get('next')` for continuity.
- Fan a fixed list of URLs, files, or IDs through the `http_request`, `web_scraper`,
  or `sql` component and collect the results.

## See also

- [Resources overview](/workflow/resources) - Resource configuration
- [Expressions](/workflow/expressions) - Expression syntax
- [Expression functions reference](/reference/expression-functions) - Complete function reference
- [Python resource](/workflow/resources/python) - For complex batch processing
