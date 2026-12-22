# Batch processing

One request with a list, one step run for each entry, one answer. The workflow
gets the star count of each GitHub repository in the request.

## Run it

```bash
kdeps run examples/batch-processing/workflow.yaml
```

In another terminal:

```bash
curl -X POST http://localhost:16395/process \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d @examples/batch-processing/test-request.json
```

The answer has one line for each repository, in the order of the request:

```json
{
  "success": true,
  "data": {
    "summary": {"totalItems": 5, "message": "Successfully processed 5 repositories"},
    "results": ["kubernetes has 109000 stars", "..."]
  }
}
```

## How it works

| Step | What it does |
|---|---|
| `process-items` | `items: ["{{input.items}}"]` runs the step one time for each entry of the `items` list in the request. `{{item.org}}` is a field of the current entry. |
| `transform-results` | Runs one time for each result of `process-items` and prints a line. |
| `api-response` | Returns the count and the printed lines. |

- `{{item}}` is the current entry: a text, a number or an object.
- `get('process-items')` in a later step is the list of all the results.
- The entries run in order, one at a time.
- A request with no `items` list runs no step for it, and `totalItems` is 0.

## Next steps

- [Items iteration](https://kdeps.com/reference/workflow/items)
- [Batch processing tutorial](https://kdeps.com/examples/batch-processing)
