# Items reference

Use cases, dynamic items, collecting results, and best practices for the [`items:` field](/workflow/items).

## Use cases

### Batch LLM processing

<div v-pre>

```yaml
# resources/batch-queries.yaml
actionId: batchQueries
flow:
  items:
    - "What is machine learning?"
    - "Explain neural networks"
    - "What is deep learning?"

chat:
  context:
    prompt: "{{ get('current') }}"
  harness:
    output:
      json: true
      keys:
        - answer
```

</div>

### Data enrichment

<div v-pre>

```yaml
# resources/enrich-products.yaml
actionId: enrichProducts
flow:
  requires: [fetchProducts]
  items:
    - "{{ get('fetchProducts') }}"   # a list: one run for each entry

component:
  name: http_request
  with:
    method: GET
    url: "https://api.example.com/details/{{ get('current') }}"
```

</div>

### Report generation

<div v-pre>

```yaml
# resources/generate-report.yaml
actionId: generateReport
flow:
  items:
    - "executive_summary|Executive Summary"
    - "analysis|Market Analysis"
    - "recommendations|Recommendations"
    - "conclusion|Conclusion"

chat:
  context:
    prompt: |
      Generate the "{{ split(get('current'), '|')[1] }}" section of the report.
      Data: {{ get('reportData') }}

      {{ get('prev') ? 'Previous section: ' + get('prev') : '' }}
  harness:
    output:
      json: true
      keys:
        - content
        - key_points
```

</div>

### Multi-language translation

<div v-pre>

```yaml
# resources/translate.yaml
actionId: translate
flow:
  items:
    - "es|Spanish"
    - "fr|French"
    - "de|German"
    - "ja|Japanese"

chat:
  context:
    prompt: |
      Translate to {{ split(get('current'), '|')[1] }}:
      "{{ get('originalText') }}"
  harness:
    output:
      json: true
      keys:
        - translation
        - language_code
```

</div>

### Sequential processing

<div v-pre>

```yaml
# resources/chained-process.yaml
actionId: chainedProcess
flow:
  items:
    - "1|gather_requirements"
    - "2|design_solution"
    - "3|implement"
    - "4|test"

chat:
  context:
    prompt: |
      Step {{ split(get('current'), '|')[0] }}: {{ split(get('current'), '|')[1] }}

      {{ get('prev') ? 'Previous step output: ' + get('prev') : 'Starting fresh.' }}

      Complete this step.
```

</div>

### Image batch processing

<div v-pre>

```yaml
# resources/analyze-images.yaml
actionId: analyzeImages
flow:
  items:
    - "/uploads/image1.jpg"
    - "/uploads/image2.jpg"
    - "/uploads/image3.jpg"

chat:
  context:
    prompt: "Describe this image"
    files:
      - "{{ get('current') }}"
```

</div>

## Collecting results

kdeps collects item results into an array:

<div v-pre>

```yaml
# Processing resource
actionId: processItems
flow:
  items:
    - "Item 1"
    - "Item 2"

chat:
  context:
    prompt: "Process {{ get('current') }}"

---
# Response resource
actionId: response
flow:
  requires: [processItems]
apiResponse:
  response:
    results: get('processItems')      # All results as array
    first: get('processItems')[0]     # First result
    count: len(get('processItems'))   # Result count
```

</div>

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
  - "{{ fromJSON(output('load')).documents }}"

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
    - "{{ fromJSON(output('load')).documents }}"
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
```

</div>

With no `fallback`, the entry is `{"_error": {"message": "...", "handled": true, "item": ...}}`. With no `onError`, the first failed item stops the step, and the error names it: `item execution failed (item 2 of 5): ...`.

## Performance considerations

- Items process sequentially - each waits for the previous to complete
- Set `timeout` to account for total processing time across all items
- For large datasets, Python batch processing is more efficient than items

## Best practices

- Use skip conditions to avoid processing items that do not qualify
- Use `prev` / `next` accessors to pass context between items
- For large batches, use the `python` component with pandas

## See also

- [Items](/workflow/items) - Core items concept and syntax
- [Expressions](/workflow/expressions) - Dynamic item expressions
- [Python resource](/workflow/resources/python) - Batch processing alternative
