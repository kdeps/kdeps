# Work through a list

Send a list of GitHub repositories and get the star count of each in one answer. It needs no model.

![A list of three repositories goes in, and one answer has the star count of each](./screenshot.png)

## Run

```bash
kdeps install batch-processing
kdeps exec batch-processing --dev
```

## Try it

In another terminal:

```bash
curl -s http://localhost:16406/process \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"items": [{"org": "golang", "repo": "go"}, {"org": "nodejs", "repo": "node"}, {"org": "rust-lang", "repo": "rust"}]}'
```

The answer has one line for each repository, in the order of the request.

## How it works

| Step | What it does |
|---|---|
| `process-items` | `items: ["{{input.items}}"]` runs the step one time for each entry of the `items` list in the request. `{{item.org}}` is a field of the current entry. |
| `transform-results` | Runs one time for each result of `process-items` and prints a line. |
| `api-response` | Returns the count and the printed lines. |

- `{{item}}` is the current entry: a text, a number or an object.
- `get('process-items')` in a later step is the list of all the results.
- Up to four entries run at the same time (`parallel: true`). The results keep the order of the list.
- A request with no `items` list runs no step for it, and `totalItems` is 0.

## Next steps

- [Items iteration](https://kdeps.com/reference/workflow/items)
- [Batch processing tutorial](https://kdeps.com/examples/batch-processing)
