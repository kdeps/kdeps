# exec component reference

This page lists every field and option. The [overview](/workflow/resources/exec) shows what it does and a first example.


The `exec` component runs a shell command and returns a structured result: `{success, exitCode, stdout, stderr, command, result, timedOut}`.

It is a kdeps component from the `components` asset set. Call it with a `component:` resource. You do not install it. It calls the `exec` tool of the kdeps API. This tool runs the native exec executor. kdeps rejects a workflow that uses `exec:` directly, as primary or in a `before:`/`after:` step.

It runs as a workflow step.

```d2
direction: right
call: "component: exec" {shape: oval}
api: "POST /tools/exec/call"
shell: "sh -c command\n(cmd /C on Windows)"
direct: "command + args\nexecuted directly"
out: "{success, exitCode,\nstdout, stderr, timedOut}" {shape: oval}
call -> api
api -> shell: "no args"
api -> direct: "args given"
shell -> out
direct -> out
```

## Configuration

<div v-pre>

```yaml
# resources/system-info.yaml
actionId: systemInfo
name: System Information
component:
  name: exec                       # from the components asset set; a components/exec/ of your own wins
  with:
    command: "uname -a && date"    # required; multiline scripts allowed
    timeout: 10s                   # hard stop; the call fails after it, no retry
```

</div>

| Input | Type | Required | Default | Description |
|-------|------|----------|---------|-------------|
| `command` | string | yes | - | The shell command to run. Supports multiline scripts |
| `args` | array | no | - | Arguments for `command`. When set, `command` runs directly instead of through a shell |
| `workingDir` | string | no | process working directory | The directory the command runs in. kdeps looks for a relative path in the working directory, then in the project folder. A folder that does not exist fails the call |
| `env` | object | no | - | Extra environment variables for this execution; the process environment is inherited |
| `timeout` | string | no | `KDEPS_EXEC_TIMEOUT`, else [`30s`](/reference/advanced-config#built-in-time-limits) | Maximum time allowed (e.g. `30s`, `1m`). A bare number is seconds |
| `failOnError` | bool | no | `true` | `false`: a command that exits non-zero or times out returns its result, and the workflow goes on |

## Shell or direct execution

Without `args`, the command string runs through `sh -c` on Unix and `cmd /C` on Windows, so pipes, `&&`, globs, and redirections work.

With `args`, kdeps runs the command directly with an argv array and no shell. This prevents quoting problems and shell injection:

<div v-pre>

```yaml
# resources/grep-logs.yaml
actionId: grepLogs
component:
  name: exec
  with:
    command: grep                       # executed directly, not through sh
    args: ["-c", "ERROR", "/var/log/app.log"]
```

</div>

## Output

```json
{
  "success": true,
  "exitCode": 0,
  "stdout": "Linux kdeps 6.8.0\nWed Oct 21 09:00:00 UTC 2026\n",
  "stderr": "",
  "command": "uname -a && date",
  "result": "Linux kdeps 6.8.0\nWed Oct 21 09:00:00 UTC 2026\n",
  "timedOut": false
}
```

Read fields with `get('systemInfo').stdout`, `get('systemInfo').exitCode`, and so on.

| Key | Type | Description |
|-----|------|-------------|
| `success` | bool | `true` when the command exited 0 |
| `exitCode` | integer | Process exit code; `-1` on timeout |
| `stdout` | string | Captured standard output |
| `stderr` | string | Captured standard error |
| `command` | string | The full command line that ran, arguments included |
| `result` | string | Same as `stdout`; kept for compatibility with simple consumers |
| `timedOut` | bool | `true` when the timeout killed the command |
| `error` | string | Why the command failed; only there when `success` is `false` |

By default a non-zero exit does not return this map: the call fails with `command failed: ...` and `onError:` on the resource decides what happens next.

### When the exit code is an answer

`grep`, `diff`, and test runners use the exit code to answer a question. Set `failOnError: false` to read it. The call then returns the map with `success: false`, also when the command times out:

<div v-pre>

```yaml
# resources/run-tests.yaml
actionId: runTests
component:
  name: exec
  with:
    command: make test
    timeout: 5m
    failOnError: false

---
# resources/response.yaml
actionId: response
flow:
  requires: [runTests]
apiResponse:
  success: true
  response:
    passed: "{{ get('runTests').success }}"
    exitCode: "{{ get('runTests').exitCode }}"
    log: "{{ get('runTests').stdout }}"
```

</div>

A command that cannot start (a program that is not installed, called with `args`) and output over the limit still fail the call.

## Examples

**Multi-line script:**

<div v-pre>

```yaml
# resources/report.yaml
actionId: report
component:
  name: exec
  with:
    command: |
      echo "Starting process..."
      date
      uname -a
      echo "Done!"
    timeout: 30s
```

</div>

**Pass request data** in `env:`. Do not put `{{ }}` in the command: a caller can send text that runs as code.

<div v-pre>

```yaml
# resources/lookup.yaml
actionId: lookup
component:
  name: exec
  with:
    env:
      USER_ID: "{{ get('user_id') }}"
    command: curl -s "https://api.example.com/users/$USER_ID"
    timeout: 30s
```

</div>

**Structured output - echo JSON, then parse it:**

<div v-pre>

```yaml
# resources/git-info.yaml
actionId: gitInfo
component:
  name: exec
  with:
    command: |
      echo "{\"branch\": \"$(git rev-parse --abbrev-ref HEAD)\", \"commit\": \"$(git rev-parse --short HEAD)\"}"
    workingDir: /app
    timeout: 30s

---
# resources/response.yaml
actionId: response
flow:
  requires: [gitInfo]
apiResponse:
  success: true
  response:
    branch: "{{ fromJSON(get('gitInfo').stdout).branch }}"
    commit: "{{ fromJSON(get('gitInfo').stdout).commit }}"
```

</div>

**Run with extra environment variables:**

<div v-pre>

```yaml
# resources/whoami.yaml
actionId: whoami
component:
  name: exec
  with:
    command: "echo \"$DEPLOY_ENV\""
    env:
      DEPLOY_ENV: "staging"
```

</div>

## Environment variables

The command inherits the kdeps process environment, so `runtime.env` values are visible:

```yaml
# In workflow.yaml
deploy:
  runtime:
    env:
      API_TOKEN: "secret-token"
      DEBUG: "true"
```

```yaml
# In a resource
component:
  name: exec
  with:
    command: |
      echo "Token: $API_TOKEN"
      if [ "$DEBUG" = "true" ]; then
        echo "Debug mode enabled"
      fi
```

`env:` adds or overrides variables for that one execution.

## Errors and timeouts

| Error | Cause |
|-------|-------|
| `exec: command is required` | `command` is missing or whitespace |
| `command failed: exit status 3: ...` | The command exited non-zero. The message ends with the last part of stderr, or of stdout when stderr is empty |
| `command timed out after 30s` | `timeout` expired; the command and the programs it started were killed |
| `workingDir: /x is not a folder` | `workingDir` does not exist |
| `exec stdout exceeds output limit of N bytes` | Output crossed `KDEPS_EXEC_MAX_OUTPUT_BYTES` |

To handle a command that fails and not stop the workflow, use `onError:`:

<div v-pre>

```yaml
# resources/optional-step.yaml
actionId: optionalStep
component:
  name: exec
  with:
    command: "exit 3"
flow:
  onError:
    action: continue
```

</div>

## Security notes

When user input reaches a command, prefer `args:` over string interpolation - it never goes through a shell:

<div v-pre>

```yaml
# Dangerous -- command injection possible
command: "echo {{ get('user_input') }}"

# Safer -- no shell, each value is one argument
command: echo
args: ["{{ get('user_input') }}"]
```

</div>

Validate input as well:

```yaml
validations:
  check:
    - get('user_input') matches '^[a-zA-Z0-9_-]+$'
```

The `exec` tool of the workflow has no agent guardrails. It does not check `KDEPS_ALLOW_BASH` or the bash command blocklist, as `bash_exec` does in a chat loop. A workflow YAML is trusted configuration. Treat `command:` as code that you ship.

## See also

- [Python resource](/workflow/resources/python) - complex data processing
- [HTTP client](/workflow/resources/http-client) - API calls (preferred over curl)
- [Workflow configuration](/workflow/configuration) - OS package settings
