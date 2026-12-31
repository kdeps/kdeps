# input-component

Shows a **local component**: `components/input/component.yaml` collects
named input slots and returns them as one object. kdeps loads every
component under `components/` with the workflow, so nothing is installed.

## Structure

```
input-component/
├── workflow.yaml
├── components/
│   └── input/component.yaml   # the input component: slots in, one object out
└── resources/
    ├── 01-collect.yaml   # calls the input component
    ├── 02-answer.yaml    # passes the collected inputs to the model
    └── 03-response.yaml  # returns the inputs and the answer
```

## Usage

```bash
kdeps run examples/input-component
```

## Requirements

None - the `llama3.2` model runs as a local llamafile (default `file` backend),
auto-downloaded to `~/.kdeps/models/` on first run (~1.1 GB).
To use ollama instead, set `KDEPS_DEFAULT_BACKEND=ollama` and run `ollama pull llama3.2`. With Ollama, `llama3.2` is the 3B model (about 2 GB), not the 1B model that kdeps runs by itself.

## The `input` component

It takes three slots, each optional:

| Slot | Purpose |
|------|---------|
| `query` | A query string |
| `text` | Plain text |
| `key` | A key name |

An empty slot is returned as `""`.

## How it works

```yaml
# resources/01-collect.yaml
component:
  name: input
  with:
    query: "What is the capital of France?"
    text: "The Eiffel Tower is in Paris."
    key: "location"
```

The component stores the slots with `set()` and returns them as its output:

```json
{"query": "What is the capital of France?", "text": "The Eiffel Tower is in Paris.", "key": "location"}
```

Read one field of the output:

```yaml
"{{ output('collectInputs').query }}"
```

`kdeps validate` checks each call against the component's `interface.inputs`:
a misspelled slot (`qeury:`) gets a warning that names `query`.

## Validate

```bash
kdeps validate examples/input-component
```
