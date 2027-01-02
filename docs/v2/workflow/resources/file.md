# File component

The `file` component runs one filesystem operation (read, write, patch, list, delete, exists, mkdir, copy, move, append) and returns a structured result.

**Needs:** [Python 3](/workflow/programs#python) on the computer that runs kdeps.

```yaml
# resources/read.yaml
actionId: readConfig
name: Read Configuration
component:
  name: file                   # a kdeps component
  with:
    operation: read
    path: config.json          # working directory, else project
```

## Add it to a project

```bash
kdeps add file readConfig
```

The command writes `resources/readConfig.yaml` with each input as a line to fill in. It also adds `readConfig` to the `requires:` list of the last step, so the new step runs first.

## Read the result

Each operation gives `success` and its own fields. For `read`:

```yaml
# resources/response.yaml
flow:
  requires: [readConfig]
apiResponse:
  response:
    text: get('readConfig').content     # the text of the file
    size: get('readConfig').size        # in bytes
```

A file that is not there fails the step. To test for a file first, use `operation: exists`.

## Read next

- [File component reference](/reference/resources/file) - every key, option and detail
- [exec component](/workflow/resources/exec) - shell commands
- [Python resource](/workflow/resources/python) - complex data processing
