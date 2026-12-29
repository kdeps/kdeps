# config-namespace

Demonstrates the **config namespace** feature — reading global settings from
`~/.kdeps/config.yaml`, workflow metadata, and resource data directly inside
kdeps expressions.

## Namespace objects

Five namespaces are injected into every expression environment:

| Namespace | Source |
|-----------|--------|
| `config`  | `~/.kdeps/config.yaml` |
| `workflow`| current `workflow.yaml` metadata |
| `resource`| resources loaded into the workflow |
| `component` | components loaded into the workflow |
| `agency`  | current agency (when running inside an agency) |

## Usage in YAML

```yaml
# Direct property access
model: "{{ config.llm.model }}"
name:  "{{ workflow.metadata.name }}"

# get() with namespace path — supports a fallback default
model: "{{ get('config.llm.model', 'llama3.2') }}"

# set() mutates the value at runtime
component:
  name: exec
  with:
    command: "echo '{{ set(\"config.llm.model\", \"gpt-6.2-sol\") }}'"
```

## Run

```bash
kdeps run examples/config-namespace
curl http://localhost:16395/api/v1/config \
  -H "Authorization: Bearer $(kdeps config --token)"
```

Expected response (the `data` part):

```json
{
  "workflow_name": "config-namespace",
  "workflow_version": "1.0.0",
  "timezone": "",
  "model_from_exec": {
    "stdout": "llama3.2\n",
    "exitCode": 0,
    "success": true
  }
}
```

`timezone` is empty until `defaults.timezone` has a value in `~/.kdeps/config.yaml`: the setting is there with an empty value, so the fallback of `get()` does not apply. `model_from_exec` is the full result of the `exec` step; the model name is in `stdout`.

## Configuration

Values read from `~/.kdeps/config.yaml`. If the file is absent or a field is
unset, the `get()` fallback default is used instead.
