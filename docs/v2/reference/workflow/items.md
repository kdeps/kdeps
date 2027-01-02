---
title: Items reference
description: Every form of item and get() in a step with items, where a list can come from, and the rules of parallel and resume.
searchWords: get current item previous item next item index count all items item.values item.current item object parallel resume kept result load_document
---

# Items reference

The details of [`items:`](/workflow/items), which runs a step one time for each entry of a list.

## The item and its place {#the-item-object}

`item` is the current entry. When the entry is an object, `item.name` reads its field `name`. An object in a longer text becomes JSON. The two forms of the others give the same value:

| `get()` | `item` | Value |
|---|---|---|
| `get('current')` | `item`, `item.current()` | The current entry |
| `get('prev')` | `item.prev()` | The entry before it (null for the first) |
| `get('next')` | `item.next()` | The entry after it (null for the last) |
| `get('index')` | `item.index()` | Its number, from 0 |
| `get('count')` | `item.count()` | How many entries there are |
| `get('all')` | none | The list of all entries |

They also work in `before:` and `after:`:

<div v-pre>

```yaml
# resources/example.yaml
actionId: example
flow:
  items: ["first", "second", "third"]
before:
  - set('position', "Item " + string(item.index() + 1) + " of " + string(item.count()))
chat:
  context:
    prompt: |
      {{ get('position') }}
      Current: {{ item }}
```

</div>

## Results and items in a later step {#accessing-all-item-values}

| You want | Use |
|---|---|
| The results, one for each item | `get('processItems')` |
| The items that the step ran on | `item.values('processItems')` |

```yaml
# resources/collect-results.yaml
actionId: collectResults
flow:
  requires:
    - processItems
before:
  - set('allItems', item.values('processItems'))   # the items
  - set('allResults', get('processItems'))         # the results
apiResponse:
  response:
    items: get('allItems')
    results: get('allResults')
    count: len(get('allResults'))
```

`item.values()` needs the id of a step. In the step that has the `items:`, use `get('all')`.

## More sources of a list {#dynamic-items}

<div v-pre>

```yaml
items:
  - "{{ split(get('csv_data'), ',') }}"           # a text with commas
```

```yaml
items:
  - "{{ fromJSON(get('load')).documents }}"       # every document of a load_document step
```

</div>

### Index every loaded document

This step puts each loaded document into an index:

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

If an expression in `with:` fails for an item (for example `get('current').content` on an item that is text), the step fails with the error. The component never gets the text of the template in its place.

## Conditions

A `skip` or `check` condition that reads the item (`item`, `get('current')`, `get('prev')`, `get('next')` or `get('index')`) counts for each item. A skipped item has no entry in the results, and the log says which items were left out. A condition that does not read the item counts once, for the full step. When a `check` fails for an item, the run stops with `validations.error`.

## `parallel`

| Value | Effect |
|---|---|
| not set, `false` | One item after the other |
| `true` | As many at once as the [`parallel` event](/reference/workflow/execution-flow#independent-resources) allows (4) |
| a number, such as `8` | That many at once |

- Each item keeps what it saves with `set()` to itself, so `before:` and `after:` work as they do one at a time. After the last item, a later step reads the value of the last item that saved one.
- An item does not read what an earlier item saved.
- The first item that fails stops the other items. With [`onError`](/workflow/items#when-an-item-fails), the others go on.
- When two items write to the same file, the last one replaces the first, and kdeps gives a warning. Put `get('index')` in the name of the file.

## When a kept result counts

With [`resume:`](/workflow/items#long-lists-that-stop), kdeps writes each result to disk as soon as its item is done, so a crash loses only the items that were in progress. The results are in `~/.kdeps/items`.

A kept result counts only while all of this is the same. If not, the item runs again, and the log says what changed:

- the item itself. When the step reads `get('index')`, `get('count')`, `get('prev')`, `get('next')` or `get('all')`, that value too
- the step: its prompt, its command, its model, its `scriptFile`
- what the step reads from other steps, from the request and from `set()`, such as <code v-pre>{{ get('rules').text }}</code>
- a file that the result names, such as a picture that the step made: it must still be there

- **An item that failed** and got the [`onError`](/workflow/items#when-an-item-fails) fallback has no kept result. Run the workflow again, and only the failed items run. Until no item fails, `true` keeps the results of the others, for 7 days at most.
- **When a later step fails,** the results of the list stay too.
- **A value that an item saves with `set()`** comes back with its result.
- **kdeps does not see a change** in what the step reads in another way: a web page, a database, a file that a script opens, or a model that you set in `config.yaml`. To start the list again, run `kdeps clean items`.
- **In `kdeps test`,** `resume` does nothing.

## See also

- [Items iteration](/workflow/items) - the guide
- [Error handling reference](/reference/workflow/error-handling) - `onError` for each item
- [Expression functions](/reference/expression-functions) - functions for lists
