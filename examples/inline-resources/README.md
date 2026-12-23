# Inline Resources Example

One resource holds the steps that run before and after its main step. Small
setup and cleanup steps need no files of their own.

`resources/main.yaml` runs these steps, in this order:

1. `before:` a shell command (`exec` component), then a table for the results (`sql` component)
2. the main step: `chat:` sends the input to a model
3. `after:` stores the input in the database (`sql`), then runs a Python script (`python`)
4. `apiResponse:` answers the caller

## Run it

```bash
cd examples/inline-resources
export KDEPS_SQL_CONNECTIONS_RESULTS_CONNECTION="sqlite://./results.db"
kdeps run --dev
```

The model `llama3.2:1b` is downloaded on the first run (about 1.1 GB). kdeps
makes the database file.

```bash
curl -X POST http://localhost:16396/api/v1/process \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"data": "test data"}'
```

```bash
sqlite3 results.db "SELECT * FROM results"
```

## Good to know

- An item of `before:` or `after:` is an expression, such as `set('name', get('q'))`, or a step: `component:`, `chat:` or `agent:`.
- When a step fails, the steps after it do not run and the resource fails. `flow.onError` can set a fallback.
- If another resource needs the result of a step, give that step its own resource.

See the [inline resources reference](https://kdeps.com/reference/workflow/inline-resources) for every option.
