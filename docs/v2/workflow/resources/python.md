# python component

The `python` component runs a Python script in a managed virtualenv and returns its stdout, parsed as JSON when possible and as raw text otherwise.

<div v-pre>

```yaml
# resources/analyze.yaml
actionId: analyze
name: Analyze Data
component:
  name: python                     # from the components asset set
  with:
    script: |                      # inline Python; print JSON for structured output
      import json, os
      print(json.dumps({"rows": 3, "q": os.environ["Q"]}))
    env:                           # request data goes in here, not into the code
      Q: "{{ get('q') }}"
    timeout: 120s                  # hard stop; the call fails after it, no retry
```

</div>

Pass request data and other steps' output in `env:` and read it with `os.environ`. Pasted into the script with <span v-pre>`{{ }}`</span>, a quote in the data breaks the script and a caller can send code that runs: `kdeps validate` and `kdeps run` warn about it. An object or a list arrives as JSON text (`json.loads`), a missing value as an empty string.

## Read next

- [python component reference](/reference/resources/python) - every key, option and detail
- [exec component](/workflow/resources/exec) - shell command execution
- [Inline resources](/workflow/inline-resources) - `component:` in `before:` / `after:`
