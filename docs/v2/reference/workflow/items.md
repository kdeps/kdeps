# Items iteration reference

This page lists every field and option. The [overview](/workflow/items) shows what it does and a first example.


`items:` runs a resource one time for each list entry. Each iteration is a full resource execution with its own output. The entries run in order, one at a time.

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
  - set('all', item.values())
```

### Comparison: get() vs item.method()

| get() Style | item.method() Style | Description |
|-------------|---------------------|-------------|
| `get('current')` | `item.current()` | Current item |
| `get('prev')` | `item.prev()` | Previous item |
| `get('next')` | `item.next()` | Next item |
| `get('index')` | `item.index()` | Current index |
| `get('count')` | `item.count()` | Total items |
| `get('all')` | `item.values()` | All items array |

Both syntaxes are equivalent. Use whichever is more readable for your use case.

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

## Accessing all item values

After the items run, you can access all collected values from a resource that uses items:

### Using `item.values(actionID)`

Pass an action ID to `item.values()` to get all iteration values from a specific resource:

```yaml
# resources/collect-results.yaml
actionId: collectResults
flow:
  requires:
    - processItems
before:
  # Get all values from processItems resource
  - set('allResults', item.values('processItems'))
  - set('resultCount', len(get('allResults')))

apiResponse:
  response:
    results: get('allResults')
    count: get('resultCount')
```

**Note:** `item.values()` without arguments returns all items for the current iteration context (equivalent to `get('all')`). With an action ID, it returns all values from that specific resource's items iteration.

## Examples

### Simple processing

<div v-pre>

```yaml
flow:
  # resources/example.yaml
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
flow:
  # resources/example.yaml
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
flow:
  # resources/example.yaml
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

### Conditional processing

Items iterate over expressions that evaluate to strings. To filter, use `skip` on the value:

<div v-pre>

```yaml
flow:
  # resources/example.yaml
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

- [Items reference](/reference/items) - dynamic items, performance, best practices
- [Resources overview](/workflow/resources) - Resource configuration
- [Expressions](/workflow/expressions) - Expression syntax
- [Expression functions reference](/reference/expression-functions) - Complete function reference
- [Python resource](/workflow/resources/python) - For complex batch processing
