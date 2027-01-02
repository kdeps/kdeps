# python component

The `python` component runs a Python script in a managed virtualenv and returns its stdout, parsed as JSON when possible and as raw text otherwise.

kdeps makes that virtualenv with uv, which does not come with kdeps: [install uv](/reference/troubleshooting#uv-is-not-installed) one time.

<div v-pre>

```yaml
# resources/analyze.yaml
actionId: analyze
name: Analyze Data
component:
  name: python                     # a kdeps component
  with:
    script: |  # print JSON to return an object
      import json, os
      print(json.dumps({"rows": 3, "q": os.environ["Q"]}))
    env:                           # request data goes here
      Q: "{{ get('q') }}"
    timeout: 120s  # the call fails after this time
```

</div>

Pass request data and other steps' output in `env:` and read it with `os.environ`. Pasted into the script with <span v-pre>`{{ }}`</span>, a quote in the data breaks the script and a caller can send code that runs: `kdeps validate` and `kdeps run` warn about it. An object or a list arrives as JSON text (`json.loads`), a missing value as an empty string.

## Add it to a project

```bash
kdeps add python analyze
```

The command writes `resources/analyze.yaml` with each input as a line to fill in. It also adds `analyze` to the `requires:` list of the last step, so the new step runs first.

## Read the result

The script above prints `{"rows": 3, "q": "..."}`. Printed JSON becomes an object, so a later step reads its keys:

```yaml
# resources/response.yaml
flow:
  requires: [analyze]
apiResponse:
  response:
    rows: get('analyze').rows     # 3
    all: get('analyze')           # the full object
```

Output that is not JSON arrives as text. A script that exits with an error fails the step, and the error has the text of stderr.

## Read next

- [python component reference](/reference/resources/python) - every key, option and detail
- [exec component](/workflow/resources/exec) - shell command execution
- [Inline resources](/workflow/inline-resources) - `component:` in `before:` / `after:`
