# exec component

The `exec` component runs a shell command and returns a structured result: `{success, exitCode, stdout, stderr, command, result, timedOut}`.

```yaml
# resources/system-info.yaml
actionId: systemInfo
name: System Information
component:
  name: exec                       # a kdeps component
  with:
    command: "uname -a && date"  # required; can be many lines
    timeout: 10s  # the call fails after this time
```

## Add it to a project

```bash
kdeps add exec systemInfo
```

The command writes `resources/systemInfo.yaml` with each input as a line to fill in. It also adds `systemInfo` to the `requires:` list of the last step, so the new step runs first.

## Read the result

A later step reads the fields of the result:

```yaml
# resources/response.yaml
flow:
  requires: [systemInfo]
apiResponse:
  response:
    text: get('systemInfo').stdout  # what the command printed
    code: get('systemInfo').exitCode      # 0
```

A command that exits with a code other than 0 fails the step. See [Error handling](/workflow/error-handling) to go on after a failure.

## Read next

- [exec component reference](/reference/resources/exec) - every key, option and detail
- [Python resource](/workflow/resources/python) - complex data processing
- [HTTP client](/workflow/resources/http-client) - API calls (preferred over curl)
