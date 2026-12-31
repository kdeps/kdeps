# shell-exec

An API route that runs a shell command with the `exec` component and returns its result.

## Structure

```
shell-exec/
├── workflow.yaml
└── resources/
    ├── system-info.yaml    # runs the command
    └── final-result.yaml   # the reply
```

## Run

```bash
kdeps run examples/shell-exec --dev
```

In another terminal:

```bash
curl http://localhost:16395/api/v1/exec \
  -H "Authorization: Bearer $(kdeps config --token)"
```

```json
{
  "success": true,
  "data": {
    "system_info": {
      "command": "echo System Info: && whoami && hostname",
      "result": "System Info:\nyou\nyour-computer\n",
      "stdout": "System Info:\nyou\nyour-computer\n",
      "stderr": "",
      "exitCode": 0,
      "success": true,
      "timedOut": false
    },
    "workflow": "shell-exec",
    "timestamp": "2026-01-15T10:30:00Z"
  }
}
```

`stdout` has your user name and the name of your computer.

## How it works

`resources/system-info.yaml` gives the command to the `exec` component. `resources/final-result.yaml` reads the result with `output('systemInfo')` and puts it in the reply. The command runs for a GET only: for a POST, `system_info` is `null`.

The command is fixed text. Do not put text from a request into a command line: see [the exec component](https://kdeps.com/workflow/resources/exec).
