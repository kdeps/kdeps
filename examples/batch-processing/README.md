# Work through a list

Give a list of GitHub repositories in your browser and get the star count of each. It needs no model.

![The page: a list of three repositories, and the star count of each](./screenshot.png)

## Run

```bash
kdeps install batch-processing
kdeps run batch-processing --dev
```

Then open http://localhost:16406.

## Use it from a program

```bash
curl -s http://localhost:16406/process \
  -H "Content-Type: application/json" \
  -d '{"items": [{"org": "golang", "repo": "go"}, {"org": "nodejs", "repo": "node"}, {"org": "rust-lang", "repo": "rust"}]}'
```

The answer has one line for each repository, in the order of the request. For a repository that GitHub does not have, the line is `org/repo: Not Found`. GitHub answers 60 of these questions in an hour.

The page cannot hold a token, so `/process` has `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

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

- [Items iteration](https://kdeps.com/workflow/items)
- [Batch processing tutorial](https://kdeps.com/examples/batch-processing)
