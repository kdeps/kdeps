---
searchWords: script py pip install package library module uv venv virtualenv version pandas requests ModuleNotFoundError
---

# python component

The `python` component runs a Python script in a managed virtualenv and returns its stdout, parsed as JSON when possible and as raw text otherwise.

## Install uv one time {#install-uv}

Each `python` step needs [uv](https://docs.astral.sh/uv/), also when the computer has Python already. The components `browser`, `browser_session`, `computer_use` and `ocr_pdf` need it too. It is a free program that does not come with kdeps:

::: code-group

```bash [macOS or Linux]
curl -LsSf https://astral.sh/uv/install.sh | sh
```

```powershell [Windows (PowerShell)]
irm https://astral.sh/uv/install.ps1 | iex
```

:::

Open a new terminal. `uv --version` prints a version when it is ready. Then start kdeps again.

You do not have to install Python: uv downloads it. For a server, a pipeline or another computer, see [Where the agent runs later](#where-the-agent-runs-later).

## Write the script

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

## Add a package

Write the packages that the script imports under `packages:`. kdeps installs them before the first run of the step:

```yaml
# resources/analyze.yaml (a part)
component:
  name: python
  with:
    packages: [requests, "pandas>=2.0"]
    script: |
      import requests
```

The step has an environment of its own, so a package that you installed with `pip install` is not in it. The error is then `ModuleNotFoundError: No module named 'requests'`. To give all steps the same packages, name them in [`workflow.yaml`](/reference/resources/python#packages-and-virtualenvs).

## Choose the Python version

A step uses Python 3.12, and uv downloads it if the computer does not have it. Your own Python and its packages stay as they are. For a different version, set [`pythonVersion`](/reference/resources/python#configuration).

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

## Where the agent runs later

| Place | What to do |
|---|---|
| Docker | Nothing. The image of `kdeps build` has uv |
| Server | [Install uv for all users](#uv-on-a-server) |
| GitHub or GitLab pipeline | Add uv to the [file of `kdeps export ci`](/workflow/teams#check-each-pull-request) |
| Another person's computer | Install uv there too, also for a [binary](/deploy/binaries) |

### uv on a server {#uv-on-a-server}

The [install command](#install-uv) puts uv in the home folder of your user. A service of another user, or one that does not get your `PATH`, does not find it there: a step that works in your terminal then fails with `uv is not installed` in the log. On the server, install uv for all users:

```bash
curl -LsSf https://astral.sh/uv/install.sh | sudo env UV_INSTALL_DIR=/usr/local/bin sh
```

Then restart the service, such as `sudo systemctl restart my-agent`.

## Read next

- [python component reference](/reference/resources/python) - every key, option and detail
- [exec component](/workflow/resources/exec) - shell command execution
- [Inline resources](/workflow/inline-resources) - `component:` in `before:` / `after:`
