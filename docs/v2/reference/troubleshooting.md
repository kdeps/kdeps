---
searchWords: no space left on device disk full permission denied address already in use not enough memory out of memory unexpected EOF error errors message meaning problem fix not working fails failed debug help rerun replay step input output received returned Windows PowerShell not recognized as the name of a cmdlet not recognized as a name of a cmdlet Cannot bind parameter Headers Access is denied Access to the path is denied instances of kdeps are still running Close them and try again Remove-Item could not read .env irm is not recognized as an internal or external command export is not recognized sudo lsof source The token && is not a valid statement separator parameter name rf The process cannot access the file because it is being used by another process connectex No connection could be made because the target machine actively refused it There is not enough space on the disk read-only file system cmd.exe Command Prompt something is wrong nothing happens it is not working it does not work any more blank page white page it asks for a token
---

# Troubleshooting

Common errors, what they mean, and how to fix them.

## Start here

Do these three things first. They find most problems.

```bash
kdeps doctor              # checks the setup: config, Python, disk, memory, port, network
kdeps validate            # checks the project: names the file, the line and the correction
kdeps run --dev --debug   # runs with the full log
```

| You see | Go to |
| :--- | :--- |
| `command not found: kdeps`, or `The term 'kdeps' is not recognized` | [kdeps: command not found](#kdeps-command-not-found) |
| On Windows: `Access is denied`, `being used by another process`, `Cannot bind parameter 'Headers'`, `The term 'export' is not recognized` | [Errors in PowerShell on Windows](#errors-in-powershell-on-windows) |
| `401` with `authentication required` | [API answers 401](#api-answers-401-authentication-required) |
| `workflow.yaml not found`, or a YAML error | [Project errors](#project-errors) |
| `"ask" is not a kdeps command or a file`, or `unknown flag` | [Your kdeps does not have the command](#not-a-kdeps-command) |
| `does not use "checks"`, or `# does not exist` | [A comment came with the command](#a-comment-came-with-the-command) |
| `the agent did not start in the background`, `no agent NAME runs` | [Background agents](#background-agent-errors) |
| `There is no earlier version` | [kdeps undo](#kdeps-undo-errors) |
| `license key`, `not signed in as a seller` | [Buying and selling errors](#buying-and-selling-errors) |
| `400`, `404` or `405` from your API | [Validation errors](#validation-errors) and [API answers 404 or 405](#api-answers-404-not-found-or-405-method-not-allowed) |
| `Step NAME failed` | The part after it names the cause: [HTTP client](#http-client-errors), [Python](#python-errors), [Exec](#exec-errors) or [Expression](#expression-errors) errors |
| `no python interpreter found`, `tesseract not found in PATH`, `uv is not installed` | [A step needs a program that is not there](#a-step-needs-a-program) |
| `no space left on device` | [The disk is full](#the-disk-is-full) |
| `permission denied`, `Access is denied`, `read-only file system` | [Your account may not use a folder](#your-account-may-not-use-a-folder) |
| `NAME does not exist` after `kdeps run` | [kdeps run: the name does not exist](#kdeps-run-the-name-does-not-exist) |
| `the download stopped`, or a download line that stands still | [A model download stops halfway](#a-model-download-stops-halfway) |
| A model that does not start or is not found | [LLM / chat errors](#llm-chat-errors) |
| `not enough memory`, `out of memory`, a model that stops by itself, or a short question that takes a minute | [Not enough memory](#the-computer-runs-out-of-memory) |
| `504` with `MODEL_TIMEOUT` | [The model did not answer in time](#the-model-did-not-answer-in-time) |
| A value that is empty, or a text such as `input('q')` in the reply | [Expression errors](#expression-errors) and [A value with no braces](/workflow/expressions#a-value-with-no-braces) |
| An answer that is slow | [Find out why an answer is slow](#find-out-why-an-answer-is-slow) |

To see what each step returned, run `kdeps replay --show`. To try again with the same input after a change, run `kdeps replay`. Both need `kdeps run --dev`: [Debug an agent on your computer](/workflow/debug). To go back to the version that worked, run [`kdeps undo`](/workflow/undo).

## Project errors

### kdeps: command not found

```
kdeps: command not found
zsh: command not found: kdeps
```

In PowerShell on Windows the message is:

```text
kdeps : The term 'kdeps' is not recognized as the name of a cmdlet, function, script file, or operable program.
The term 'kdeps' is not recognized as a name of a cmdlet, function, script file, or executable program.
```

The shell does not find the `kdeps` program.

Fix: open a new terminal. If that does not help, add the install folder to `PATH`: see [Command not found](/reference/start/installation#command-not-found). It has the command for PowerShell too.

When the message names another word, such as `export` or `sudo`, the command is not for PowerShell: see the next section.

### Errors in PowerShell on Windows

| You see | Cause | Fix |
| :--- | :--- | :--- |
| `'irm' is not recognized as an internal or external command` | This is the Command Prompt (`cmd.exe`), and the command is for PowerShell. | Open PowerShell and run the command there. |
| `Cannot bind parameter 'Headers'` after a `curl` command | In Windows PowerShell 5.1, `curl` is another command, `Invoke-WebRequest`. | Write `curl.exe`, and use the command that kdeps prints when the agent starts. See [PowerShell on Windows](/workflow/call-your-agent#powershell). |
| `The term 'export' is not recognized`, or the same for `NAME=value`, `source` or `sudo` | The command is for macOS or Linux. | To set a variable, write `$env:NAME = "value"` on a line of its own. For `sudo`, open PowerShell with **Run as administrator**. |
| `The token '&&' is not a valid statement separator in this version` | Windows PowerShell 5.1 does not know `&&`. | Run the commands one after the other. PowerShell 7 knows `&&`. |
| `A parameter cannot be found that matches parameter name 'rf'` | `rm` is another command in PowerShell. | Write `rm -r -Force FOLDER`. |
| `rename ...kdeps.exe ....kdeps.exe.old: Access is denied` from `kdeps upgrade --self` | An agent, or the model program that it left, still runs the version before the last update. kdeps kept the version that you had: nothing is broken. | Stop your agents, wait 10 seconds, then run the command again. kdeps 3.49.0 and newer do not have this error. See [Update kdeps](/reference/start/installation#update-kdeps). |
| `The following instances of "kdeps" are still running` from `scoop uninstall kdeps` or `scoop update kdeps` | An agent runs, maybe in the background. After it stops, the program that holds its local model, or PyBot, stays for 10 more seconds. | Run `kdeps stop --all`, then `kdeps model --stop`. Then run the command again. See [Uninstall kdeps](/reference/start/installation#remove-kdeps). |
| `The process cannot access the file ... because it is being used by another process`, or `Access to the path ... is denied`, from `rm -r ~/.kdeps` or `Remove-Item` | The same programs have a file in `.kdeps` open. | The same fix. If these commands say that nothing runs, or you removed `kdeps.exe` already, run `Stop-Process -Name kdeps`: it stops every kdeps program. |
| `could not read .env`, or the first variable of `.env` is missing | Windows PowerShell 5.1 writes `echo "KEY=value" > .env` as UTF-16 text, and `-Encoding UTF8` puts a mark before the first name. kdeps 3.48.0 and older do not read them. PowerShell 7 writes a file that every kdeps reads. | kdeps 3.49.0 and newer read this file. On an older kdeps, make the file with an editor, such as Notepad, or with `Set-Content .env 'KEY=value' -Encoding ascii`. |

### workflow.yaml not found

```
Error: workflow.yaml not found in directory: /home/you
Error: no agency.yaml, component.yaml, or workflow.yaml found in .
Error: invalid workflow directory: no workflow file found in .
Error: no workflow.yaml in .: run kdeps add in a project folder (kdeps new NAME makes one)
```

The command ran in a folder that is not a kdeps project. `kdeps run`, `kdeps test`, `kdeps validate` and `kdeps build` add the same line below the error: it gives the fix. In kdeps 3.50.0, `kdeps undo` and `kdeps history` give the last message, which names `kdeps add`. The cause is the same.

Fix: go into the project folder (`cd my-agent`), or give its path: `kdeps run my-agent --dev`. To make a project, run `kdeps new my-agent`.

### Not a kdeps command, or unknown flag {#not-a-kdeps-command}

```
Error: "ask" is not a kdeps command or a file. Did you mean kdeps add?
Error: unknown flag: --background
```

The command has a typing error, or your kdeps is older than the command. These docs also have commands of the next release, with the note "after 3.50.0" next to them.

Fix: run `kdeps --version`. `kdeps undo`, `--share`, `--background`, `kdeps running`, `kdeps stop` and `kdeps logs` need kdeps 3.50.0. To get the newest release, run `kdeps upgrade --self`. `kdeps commands` lists the commands that you have.

### kdeps does not use "checks": a comment came with the command {#a-comment-came-with-the-command}

```
Error: kdeps doctor does not use "checks"
Error: 12 problems:
  #: # does not exist: give a workflow.yaml or its folder
```

You copied a line such as `kdeps doctor   # checks the setup` with the mouse. In the Terminal of a Mac and in the Command Prompt of Windows, `#` does not start a comment, so kdeps 3.50.0 and older get its words too.

Fix: run only the part before the `#`. The copy button of a code block on this site leaves the comment out.

### kdeps new: directory already exists

```
Error: directory already exists: my-agent (use --force to overwrite)
```

Fix: to work on that project, go to its folder: `cd my-agent`. For a new project, use another name.

::: warning
`--force` deletes the folder with all your files in it, and `kdeps undo` cannot bring them back. Use it only for a folder that you do not need. On Windows, while an agent of that folder runs, it deletes the files too, and then stops with `The process cannot access the file`.
:::

### kdeps run: the name does not exist

```
Error: "my-agnt" does not exist: give a workflow.yaml, its folder, or an installed agent (see kdeps list); did you mean "my-agent"?
Error: "chatgpt-clone" does not exist: give a workflow.yaml, its folder, or an installed agent (see kdeps list)
If it is an agent on kdeps.io, install it first: kdeps install chatgpt-clone
```

When kdeps.io has no agent of that name either, the last line is `No agent of kdeps.io has this name. Find one: kdeps search NAME` (after 3.50.0).

`kdeps run` starts a project folder, a `workflow.yaml` or an agent that is installed on this computer. It does not install an agent.

Releases up to 3.48.0 print only the first part, up to `(see kdeps list)`.

Fix: correct the name. For an agent on kdeps.io, run `kdeps install NAME` first. `kdeps list` shows the installed agents.

### failed to parse YAML

```
Error: resources/llm.yaml:3: failed to parse YAML: did not find expected key: a quote is opened on this line and not closed
Error: resources/llm.yaml:29: failed to parse YAML: found character that cannot start any token: the line starts with a tab; indent with spaces
Error: resources/llm.yaml:3: failed to parse YAML: mapping values are not allowed in this context
```

The number after the file name is the line to correct. The last part of the message says what is wrong there. Releases up to 3.48.0 do not have that part, and can name a line above the mistake.

The file is not correct YAML. The usual causes are a line with wrong indentation, a tab in the place of spaces, a key with no `:` after it, and a value that starts with a special character such as `@`, `*` or `{` with no quotes. `mapping values are not allowed` is a text with a second colon, such as `name: Chat: first`, or a line that starts too far to the right.

Fix: open the file that the message names. Indent with spaces only, and put quotes around a value that starts with a special character or has a colon in it: `name: "Chat: first"`. An [editor](/reference/editors) marks the line while you type.

```
Error: notes.txt:1: failed to parse YAML: this is not a kdeps file: a kdeps file has keys, such as apiVersion: and kind:, and this file is a text or a list
```

The file that the command got is not a workflow, a resource or another kdeps file. Give the `workflow.yaml` or its folder.

### Port in use

```
Warning: port 16395 in use, using port 16396 instead
```

This is not an error. A different program, or a second `kdeps run`, has the port, so kdeps uses the next free one. Use the address that `kdeps run` prints. To get the first port back, stop the other program. The warning names your agent that has the port, [`kdeps running`](/workflow/background) lists them all, and `kdeps stop` stops one.

```
Error: server cannot start: port 16395 is in use: another program, or another kdeps run, has it.
Error: server error: port 16395 is in use: your agent my-agent has it. Stop that agent (kdeps stop my-agent), or set another port in KDEPS_BIND_PORT
```

`KDEPS_BIND_PORT` is set, in the shell or in `.env`. Then kdeps takes no other port. On Windows, kdeps 3.50.0 and older also stop with this error when `KDEPS_BIND_PORT` is not set and another agent runs: start the second agent with a port of its own, such as `kdeps run --port 16400`.

Stop the program that has the port, or set another port. To find the program, run `lsof -i :16395` on macOS or Linux, or `Get-NetTCPConnection -LocalPort 16395` in PowerShell. Releases up to 3.48.0 print `bind: address already in use`, or `Only one usage of each socket address` on Windows.

On a Mac and on Windows, kdeps can also start with no error on a port that another program has. The two then share it: `http://localhost:16395` goes to one, and `http://127.0.0.1:16395` to the other. If a strange page or a `404` answers in place of your agent, find the other program with the command above, and give your agent another port.

```
Error: port 80 is below 1024, and this system keeps those ports for the administrator.
```

On Linux, only an administrator may open a port below 1024. On a Mac, this is so when `hostIp` is `127.0.0.1`. Set a higher `portNum` in `workflow.yaml`, or run `kdeps run --port 16395`. For a service on port 443, see [Keep an agent running](/deploy/keep-running#linux-systemd). Releases up to 3.48.0 print `no available port found in range 80-179` or `bind: permission denied`.

### The disk is full

```
Error: ... no space left on device
Error: ... There is not enough space on the disk.
```

The second message is from Windows. kdeps could not write a file. The cause is not your project or your network.

Fix: free some space, then run the command again. `kdeps clean` shows what kdeps keeps and how large it is, and removes nothing until you name it: `kdeps clean models --dry-run` lists each model. To keep the models on another disk, run `kdeps config --set llm.models_dir=FOLDER`.

If `kdeps new` stopped halfway, add `--force` to the next try: the folder is there already. `--force` deletes it and makes it again.

### The kdeps assets are not installed {#kdeps-assets-are-not-installed}

kdeps needs its parts, such as the schemas, and cannot download them.

- **On your computer:** connect to the network and run the command again, or run the `kdeps install ...` command of the message.
- **In a binary of `kdeps build --to binary`, on a machine with no network:** the binary was built from a folder (kdeps 3.50.0 and older). Package the project first and build from the `.kdeps` file: see [`kdeps build --to binary`](/reference/deploy/cli#kdeps-bundle-prepackage).

### Permission denied: your account may not use a folder {#your-account-may-not-use-a-folder}

```
Error: failed to generate project: failed to create directory: mkdir my-agent: permission denied
Your account may not use /opt. Work in a folder of your own, such as one in your home folder.
Error: failed to generate project: failed to create directory: mkdir my-agent: read-only file system
Error: failed to generate project: ... open my-agent\README.md: Access is denied.
```

The last message is from Windows. The one before it is from a Mac, in a folder of the system such as `/` or `/usr`.

Releases up to 3.48.0 print only the first line.

Fix: go to a folder of your own (`cd ~`) and run the command again. On macOS and Linux, do not run kdeps with `sudo`: the files that it makes then belong to the administrator, and the next run without `sudo` fails. If that happened, make them yours again: `sudo chown -R "$(id -un)" ~/.kdeps`.

### kdeps test: eval(s) failed

```
FAIL  rejects an empty question: expected status 401, got 400
Error: 1 eval(s) failed
```

A case under `evals:` in `workflow.yaml` got a different result. The `FAIL` line gives the name of the case, the value it expected and the value it got.

Fix: correct the step, or correct the case if the new result is the one you want. See [Answer quality](/workflow/quality).

A `note:` line below a failed case names an expression that gave no value. See [A field of the answer is null](#a-field-of-the-answer-is-null).

## Background agent errors

More about these commands: [Run agents in the background](/workflow/background).

### The agent did not start in the background

```
Error: the agent did not start in the background: its output above says why
```

The cause is the error above this line. Correct that one and run the command again.

In kdeps 3.50.0, the error above can be `apiServer requires KDEPS_API_AUTH_TOKEN`: see [the next section](#apiserver-requires-kdeps-api-auth-token). `kdeps restart` of 3.50.0 stops the agent before it reads your files. Thus, after this error, the agent does not run. Correct the file, then run `kdeps restart` again.

After 3.50.0, `kdeps restart` checks the project first, and says `my-agent was not restarted`. The agent goes on as it was.

```
Error: the agent ended before it was ready for a request. An agent in the background needs an API, a web page or a listener. Its output is above
```

The project ran one time and ended, because nothing in it waits for a request. Run it without `--background`, or add `deploy.apiServer` to `workflow.yaml`.

```
Error: --background does not work with --share: start kdeps run in a terminal for that
```

Start the agent without `--background`. The same message comes for `--interactive`, `--prompt` and other flags that need the terminal.

### apiServer requires KDEPS_API_AUTH_TOKEN {#apiserver-requires-kdeps-api-auth-token}

```
Error: apiServer requires KDEPS_API_AUTH_TOKEN or api_auth_token in ~/.kdeps/config.yaml
```

`kdeps run` without `--dev` does not make an API token, and this computer has none.

Fix on your own computer: start the agent one time with `kdeps run --dev`, or with `kdeps run --background --dev`. kdeps makes a token and keeps it. On a server or in a container, set `KDEPS_API_AUTH_TOKEN` to a long random text. `openssl rand -hex 32` makes one. In PowerShell: `[guid]::NewGuid().ToString("N") + [guid]::NewGuid().ToString("N")`.

### The agent runs in the background already

```
Error: my-agent runs in the background already at http://localhost:16395. To start it again after a change: kdeps restart my-agent. To stop it: kdeps stop my-agent
```

You do not need to start it. To load a change, run `kdeps restart my-agent`.

### No agent runs, or kdeps does not find it

```
Error: No agent runs on this computer
Error: no agent runs from this folder. Say which one to stop: kdeps stop my-agent, or kdeps stop --all
Error: no agent my-agnt runs; did you mean "my-agent"?
Error: no agent ran in the background yet. Start one: kdeps run --background
Error: several agents have the name my-agent. Give the number of the one that you mean: kdeps stop 16395 (/home/me/a), kdeps stop 16396 (/home/me/b)
```

Without a name, `kdeps stop`, `kdeps logs` and `kdeps restart` take the agent of the folder that you are in.

Fix: run `kdeps running`, and give the name or the port from its list. `kdeps logs` and `kdeps restart` know only agents that you started with `--background`. The output of another agent is in its own terminal.

`kdeps ask` (after 3.50.0) says `the agent of this folder does not run` for the same cause. Start the agent with `kdeps run --background`.

## kdeps undo errors

```
Error: There is no earlier version. kdeps keeps one each time kdeps run --dev loads a change, and before each command that changes the project.
Error: No other version answered a request of kdeps run --dev or passed its tests. To see the versions: kdeps history
Error: no version "9" is kept. To see them: kdeps history
Error: No version is kept: KDEPS_KEEP_VERSIONS is false. Unset it to keep the versions from now on.
Nothing is different from version 5 (11:05:44).
```

- **There is no earlier version**: kdeps did not see your changes. It keeps none for `kdeps run` without `--dev`, and the history starts again when you move or rename the folder.
- **No other version answered**: `kdeps undo --working` needs a version that answered a request or passed `kdeps test`. Run `kdeps history`, and go to a version by its number: `kdeps undo 3`.
- **KDEPS_KEEP_VERSIONS is false**: take that variable out of your shell.
- **Nothing is different from version 5**, each time that you run `kdeps undo`: a fault of kdeps 3.50.0, in a project where a step read a file such as `notes.txt` and does not read it now. Run `kdeps history`, and go to the version by its number, such as `kdeps undo 3`.
- **Access is denied**, on Windows: another program has one of the files open. Close it, then run `kdeps undo` again.

See [Go back after a change](/workflow/undo).

## Dependency errors

### Resource 'x' requires 'y', which waits for it

```
Error: resources/fetch.yaml:3:14: resource 'fetch' requires 'parse', which waits for it: fetch -> parse -> fetch; remove one of these requires
```

Two or more resources form a circular [`requires`](/reference/glossary#requires) chain (A requires B, B requires A). `kdeps validate` and `kdeps run` stop with this error, which shows the full chain.

Fix: remove one of the `requires` edges to break the cycle. If both resources genuinely need each other's output, merge them into a single resource.

### Resource 'x' depends on unknown resource 'y'

```
Error: resources/response.yaml:5:7: resource 'response' depends on unknown resource 'fetchh'; did you mean "fetch"?
```

A `requires` field references an actionId that does not exist in the workflow. The error starts with the file, the line and the column, and names the closest actionId when one is close.

Fix: check for typos in the `requires` list, or add the missing resource. ActionIds are case-sensitive.

### Target action 'x' not found in resources

```
Error: workflow.yaml:9:19: target action 'respond' not found in resources; did you mean "response"?
```

`targetActionId:` under `metadata:` names a resource that does not exist.

Fix: make sure that the actionId in [`targetActionId`](/reference/glossary#targetactionid) matches exactly (case-sensitive) one of the resources in the workflow.

## Validation errors

### Read the place of a mistake

```
Error: 2 problems:
  workflow.yaml:13:5: deploy.apiServer.portNum: Invalid type. Expected: integer, given: string.
  resources/llm.yaml:25:5: chat.context: Additional property promt is not allowed; did you mean "prompt"?
```

Each mistake starts with the file, the line and the column. Most terminals and editors open that place on a click. `kdeps validate`, `kdeps run` and `kdeps test` show the mistakes of all files at once.

A warning is a probable mistake that does not stop the project. `kdeps validate` then ends with `Validation successful, with 1 warning: read it above.` Read each warning: a step that reads `get('lm')` where the step is `llm` loads, and fails at the first request. `kdeps run --dev` prints the same warnings when it starts and after each save:

```text
  Reloaded, with warnings:
    resources/response.yaml:18:12: get('lm') names no step; did you mean get('llm')?
```

When kdeps knows the correction, as here, the last line is `To let kdeps correct what it can: kdeps validate --fix`. That command makes the change and shows it (after 3.50.0). `kdeps undo` takes it back.

Mistakes in the YAML of a file come first. kdeps checks the rules between steps, such as `flow.requires`, only when it can read every file, so a second run can show more.

### Unknown or moved resource key

```
  warning: resources/test.yaml:4: resource.restrictToRoutes moved to resource.validations.routes; kdeps ignores it, and a later release will reject it (see /reference/stability)
  warning: resources/test.yaml:6: unknown key resource.apiRespons (did you mean resource.apiResponse?); kdeps ignores it, ...
```

`kdeps validate` and `kdeps run` warn about a resource key that kdeps does not know, and ignore the key. The run goes on without that setting, so a misspelled `apiResponse` or an old `restrictToRoutes` does nothing. A later release will reject these keys; see [Current deprecations](/reference/stability#current-deprecations). A key from an older layout names where its setting lives now:

| Old key | Use instead |
|---|---|
| `restrictToRoutes` | `validations.routes` |
| `restrictToHttpMethods` | `validations.methods` |
| `allowedHeaders` | `validations.headers` |
| `allowedParams` | `validations.params` |
| `skipCondition` | `validations.skip` |
| `preflightCheck` | `validations.check` and `validations.error` |
| `sql`, `git`, `file` | `component: {name: sql, with: ...}` (and so on) |

The same warning comes for a wrong key under `validations:`: `unknown key validations.method (did you mean validations.methods?)`. For a wrong input of a component, the warning lists its inputs: `component "http_request" has no input "body" (inputs: url, query, method, timeout, headers, data, ...)`. A wrong key under `chat:` or `component:` is an error: `chat: Additional property modell is not allowed; did you mean "model"?`. An [editor](/reference/editors) can mark such a key while you type.

A top-level `requires`, `items`, `loop` or `onError` is an error, not a warning: `Error: resources/test.yaml:5:1: requires is now flow.requires`. Write it under `flow:`. `kdeps validate --fix` makes these changes for you. See [Update an old project](/workflow/update-project).

The keys of `deploy.apiServer`, `deploy.webServer`, `deploy.runtime` and `session` in `workflow.yaml` get the same warning. For example, a rate limit holds for the whole server, so a `rateLimit:` on one route does nothing:

```
  warning: workflow.yaml:9: unknown key deploy.apiServer.routes.rateLimit (known keys: background, description, methods, path, public); kdeps ignores it, ...
```

Fix: move the setting to the key the message names. For an unknown key, use the key that the message suggests, or pick one from the known keys that it lists.

When the misspelled key is the one that says what the step does (`chat`, `component`, `apiResponse`), an error comes after the warning: `invalid resource 'llm': resource must specify at least one execution type (chat, agent, component, apiResponse, before, after)`. Correct the key from the warning, and the error goes away.

The keys of an `agent:` step and of `metadata` in `agency.yaml` get the same warning.

### An agent: step calls an unknown agent

```
Error: agents/front/workflow.yaml: 'ask' calls the agent "writr", which is not the metadata.name of an agent here; did you mean "writer"? (agents: front, writer)
```

The `name:` of an `agent:` step is the `metadata.name` in the `workflow.yaml` of the other agent. It is not the name of its folder.

Fix: use one of the names that the message lists. If the message says that the agent is not in the `agents:` list, add its folder to `agency.yaml`.

The warning `this workflow is not an agent of an agency` means that the workflow has an `agent:` step, but no folder above it has an `agency.yaml`. Then there is no other agent to call.

### Input validation failed

```json
{"success":false,"error":{"code":"VALIDATION_ERROR","message":"Input validation failed","resourceId":"llm","details":{"errors":[{"field":"q","message":"expected string, got number","type":"type","value":5}]}}}
```

The request breaks a rule under `validations.rules` or `validations.required` of the step that `resourceId` names. `details.errors` gives the field and the cause.

Fix: send the field with the type that the message expects. See [Validation](/workflow/validation).

### Preflight check failed

```json
{"success":false,"error":{"code":"PREFLIGHT_FAILED","message":"'q' is required"}}
```

An expression under `validations.check` gave false. The message and the status code are those of `validations.error` in the same step.

Fix: send a request that makes each check true. For the project of `kdeps new`, send a `q` that is not empty: `-d '{"q":"Hello!"}'`.

A check with a mistake in it stops `kdeps validate` and `kdeps run`: see [The expression is not valid](#the-expression-is-not-valid).

## Expression errors

### Step x failed: response field has an error

```json
{"success":false,"error":{"code":"INTERNAL_ERROR","message":"Step response failed: response field \"answer\" has an error: cannot fetch name from <nil> (1:26) ..."}}
```

kdeps cannot evaluate an expression of the step that the message names. The message has three parts: the step (`response`), the place of the expression in that step (the field `answer` of `apiResponse.response`; a field inside a field is `user.name` or `items[0].id`), and the cause. For an expression in another place, the middle part names that place, such as `failed to evaluate prompt` or `failed to evaluate URL`.

Releases up to 3.47.0 write more words before the same cause: `Step response failed: failed to evaluate API response: failed to evaluate response field 'answer': failed to evaluate expression: expression execution failed: cannot fetch ...`. The cause, which is the last part, is what you need.

The terminal of `kdeps run --dev` shows the same error on lines of its own, with a mark below the place of the mistake:

```
[ERROR] workflow execution failed
  error:
    step response failed: response field "answer" has an error: cannot fetch name from <nil> (1:26)
     | get('fetch').data.author.name
     | .........................^ (get("fetch") has the keys body, data, headers, status, statusCode)
```

Common causes:
- **Nil access**: the most frequent cause; see [cannot fetch X from &lt;nil&gt;](#cannot-fetch-x-from-lt-nil-gt)
- **A value of the wrong type**: see [the next section](#invalid-operation-or-interface-conversion)
- **Unknown function**: see [The expression is not valid](#the-expression-is-not-valid)

### invalid operation, or interface conversion {#invalid-operation-or-interface-conversion}

```
invalid operation: float64 > string (1:12)
interface conversion: interface {} is nil, not string (1:1)
```

- **invalid operation**: the expression compares or adds two values of different types, such as a number (`float64`) and a text (`string`) in `get('age') > 'old'`. Compare with a number: `get('age') > 18`.
- **is nil, not string**: a function got no value. `lower(get('title'))` fails when the request has no `title`. Give a value for that case: `lower(get('title') ?? '')`.

### The expression is not valid, or calls what is not a function of kdeps {#the-expression-is-not-valid}

<div v-pre>

```
Error: resources/response.yaml:16:17: the expression "get('q)" is not valid: literal not terminated (1:8). A quote does not close. ...
Error: resources/response.yaml:16:19: the expression "upper(get('q')" is not valid: unexpected token EOF (1:14). A ) is missing
Error: resources/response.yaml:16:17: the expression ... is not valid: unrecognized character: U+2019 (1:5)
Error: resources/llm.yaml:12:7: an expression calls Get(), which is not a function of kdeps; did you mean get()?
```

</div>

A quote or a parenthesis of the expression does not close, or a text editor changed the straight quotes to curly ones. In the last message, the name of a function is wrong. Small and capital letters count: [all functions](/reference/function-list).

Fix: correct the line that the message names, and type the quotes again: `get('q')`. kdeps 3.50.0 and older find this only between <span v-pre>`{{ }}`</span>. For a value such as `answer: get('q)`, `kdeps validate` finds nothing there, and the request fails.

### cannot fetch X from &lt;nil&gt;

```
cannot fetch message from <nil> (1:13)
 | get('llmm').message.content
 | ............^ (get("llmm") is empty: no step with that actionId has run and the request has no field llmm. If llmm is a step, add it to flow.requires of this step, so that it runs first. If it is there already, its routes, methods or skip left it out of this run: write get("llmm")?.field)
```

The expression reads a field of a value that is not there. The note in parentheses says what each `get('name')` of the expression returned:

- **is empty**: no step with that actionId ran and the request has no such field. Check the name. `kdeps validate` warns about a name that is close to an actionId: `get('llmm') names no step; did you mean get('llm')?` A read with no field after it, such as `get('lmm')`, can be a value of the request, so it gets this warning only when the step names `llm` in `flow.requires` and does not read it: `get('lmm') names no step; did you mean get('llm')?`. For a name that is close to no step, such as a step that you removed, the warning lists the steps: `get('summarize'): the project has no step summarize (steps: fetch, response)`. If the name is a value of the request that has fields, name it under `validations` (`required:` or `rules:`), and the warning goes. If the name is correct, the step did not run before this one: add it to `flow.requires` of the step that reads it. `kdeps validate` warns about it: `get('llm') reads the output of step llm, but response does not require it`.
- **has the keys ...**: the value is there, and a field name after it is wrong or has no value. The note lists the keys of the first level. In `get('fetch').data.author.name`, `data` is there and `author` is not. To see the whole value, [record the run](#record-a-session-for-a-model-to-debug).

With `kdeps run --dev`, the API response shows this message. Without `--dev`, the response says only `Step response failed` and the log has the message.

### A field of the answer is null: an expression gave no value {#a-field-of-the-answer-is-null}

```json
{"data":{"answer":null},"success":true}
```

The request has no error, but a field has no value. The usual cause is a wrong field name at the end of an expression. `get('fetch').data.titel` gives no value, because the data that the step `fetch` got has `title` and no `titel`.

`kdeps test` shows a `note:` line below the failed case:

```text
  FAIL  reads the title: jsonPath "$.data.answer": expected "T", got null
        status: 200
        body: {"data":{"answer":null},"success":true}
        note: get('fetch').data.titel is empty: get('fetch').data has no field titel; did you mean title? (it has n, title)
```

The terminal of `kdeps run` shows the same text as a warning, one time for each request:

```text
[ WARN] An expression gave no value
  expression: "get('fetch').data.titel"  cause: "get('fetch').data has no field titel; did you mean title? (it has n, title)"
```

Fix: use one of the fields that the note lists.

For the reply of a chat step, `kdeps validate`, `kdeps test` and `kdeps run` stop with the mistake before a request:

```text
Error: resources/response.yaml:13:10: get('llm').message.contnt: message of the chat step llm has no field contnt; did you mean get('llm').message.content?
```

For the result of a component that names its fields with `interface.outputFields`, it finds a wrong first field. `http_request`, `exec`, `sheet_read`, `table_query`, `feed_read`, `search_local`, `data_read`, the calendar tools, the PDF, picture, archive and site tools, the write tools such as `sheet_write` and `pdf_write`, `email_send`, `compare_files`, `office_texts`, `jev_decide`, and the `later_` and `file_server_` tools name their fields. For a result that is a list, such as the emails of `email_read`, it finds a field read on the list: `get('mail').subject` is an error that names `get('mail')[0].subject`. `kdeps explain NAME` prints the fields of a component, such as `kdeps explain http_request`:

```text
Error: resources/response.yaml:14:12: get('fetch').boddy: the output of the step fetch (http_request) has no field boddy; did you mean get('fetch').body?
```

The result of some components is a text, such as the result of `read_file`, `list_files`, `sql_query` and `web_scraper`. A read of a field on it fails at a run with `cannot fetch content from string`. `kdeps validate` finds that read too:

```text
Error: resources/response.yaml:15:12: get('page').content: the output of the step page (read_file) is text, which has no field content. Read get('page'), or fromJSON(get('page')) for a field of a text with JSON
```

If the step got an answer such as 404 and has no `failOnError`, the note says so: `the step fetch got HTTP 404 and the run went on`. The result is then the error page of the server, not your data. See [HTTP client](/reference/resources/http-client).

- kdeps writes the note for an expression that is only a field read on the output of a step, such as `get('fetch').data.title`. The expression can be in a field of the response or in `{{ }}`, such as in a prompt.
- If a step can have no such field, give a value for that case: `get('fetch').data.title ?? ''`. Then kdeps writes no note.
- A wrong name before the last field is an error: see [cannot fetch X from &lt;nil&gt;](#cannot-fetch-x-from-lt-nil-gt).

### The file has 2 YAML documents

```text
Error: resources/response.yaml: failed to parse resource: the file has 2 YAML documents (a line with --- divides them), and kdeps reads one from a file, so the others would be lost. Put each one in its own file
```

A resource file holds one step. A line with only `---` starts a second YAML document, and kdeps does not read it. Move each step to its own file in `resources/`. The docs show two files in one block with `---` between them: the comment above each part, such as `# resources/fetch.yaml`, names its file.

### An environment variable gives the text env

`get('API_KEY', 'env')` does not read the environment. The second argument of `get` is a source (such as `'header'` or `'session'`) or a default value, and `env` is not a source. Thus the result is the text `env` when nothing has the name `API_KEY`. Write `env('API_KEY')`. `kdeps validate` warns about it:

```text
warning: resources/call.yaml:8:12: get('API_KEY', 'env') does not read the environment: 'env' is the value that get gives when nothing has the name API_KEY. To read the variable, write env('API_KEY')
```

### file() reads a file that is not in the project

`kdeps validate` gives this warning:

```text
warning: resources/llm.yaml:7:9: file('faq.txt') reads a file that is not in the project: the step fails when it runs. Add faq.txt (the path starts at the folder of workflow.yaml), or correct the path
```

The step reads a file by a fixed path, and no file is at that path. The run then stops in that step with `file not found`. A case of `kdeps test` that mocks the step still passes, so the tests do not show it.

Add the file, or correct the path. A path starts at the folder of `workflow.yaml`; in an agency, at the folder of that agent. kdeps does not warn about a pattern such as `file('*.pdf')`, about a path that an expression gives, or about a path that another step of the project names, because that step can write the file before it is read.

### get() reads a value that a skipped step stores

`kdeps validate` gives this warning:

```text
warning: resources/response.yaml:9:18: get('code') reads a value that set() stores, but each step that stores it can be skipped or runs only for some routes or methods. When no step stored it, get('code') reads a query value, body field or header named code from the request, so a caller can set the value. Write get('code', 'memory'), which reads only a stored value
```

A step with `skip:`, or a step of another route, has the line `set('code', 404)`. On a request for which that step does not run, nothing is stored. `get('code')` then looks in the request, and gives a query value, a body field or a header named `code`. Thus a caller who sends `?code=...` sets the value.

Write `get('code', 'memory')`. It reads only what `set()` stored in this run, and gives `nil` when there is nothing:

<div v-pre>

```yaml
apiResponse:
  statusCode: "{{ default(get('code', 'memory'), 200) }}"
```

</div>

The same warning comes for `get('code', 200)` and for the name `code` alone in an expression. A second argument that is not a source is a default, and `get()` gives it only after it looked in the request. A name alone reads what `get('code')` reads.

**The name of a step is safe.** `get('order')` of a step `order` that did not run gives `nil`, and not a request field named `order`. kdeps 3.48.0 and newer work in this way, so `kdeps validate` no longer warns about `get('order')`. In 3.47.0 and older, `get('order')` read the request when the step had no output, and only `output('order')` was safe. `output('order')` is still the clear way to read a step. The one exception is a name that a `validations` block declares as a request field (`required`, `rules`, `params`, `headers`): `get()` reads the request for it, also when a step has the same name.

The warning does not come when:

- The name is a request field in `validations` (`required`, `rules`, `params`, `headers`). `get()` is then the correct way to read it.
- A step that runs on every request for the reading step stores the value with `set()`, or the reading step stores it itself.
- The read names its source: `get('code', 'memory')`, `get('q', 'body')`.
- The step that reads has `validations.params`. `get()` then refuses a name that is not in the list.
- The step that reads runs only when the storing step runs: it has the same `skip:` lines, and the same or fewer routes and methods.
- The `skip:` line reads `item` in a step with `items:`. It leaves out one item, and the step still runs.

`kdeps validate` cannot see these reads. Examine them yourself:

- **A name that an expression makes**, such as `get('code' + string(n))`. Give the source: `get('code' + string(n), 'memory')`.
- **A value that `set()` keeps for a later request**: `set('user', id, 'session')` or `set('last', n, 'saved')`. When nothing is kept, `get('user')` reads the request. Write `get('user', 'session')` or `get('last', 'saved')`.

The warning is not an error: `kdeps validate` still ends with code `0`.

### Missing value in string interpolation

<div v-pre>

If `{{ get('missingKey') }}` leaves a gap in a text, or gives `null` when it is the whole value, the key does not exist in any data source. Use `default(get('missingKey'), 'fallback')` to provide a default.

</div>

## LLM / chat errors

### Model not found or not started

```
Error: unknown model "llama9": use a local model (kdeps model --list), a cloud model id, or set the backend (kdeps model llama9 --backend NAME)
- llama3.2 did not start: failed to download model from huggingface.co: dial tcp: lookup huggingface.co: no such host
- lama3 did not start: llamafile "lama3" not found in cache (~/.kdeps/models); did you mean "llama3"?
- pybot did not start: pybot: pybot needs Python 3, and no Python 3 on PATH starts
```

kdeps does not know the model name, or it cannot download or start the model.

`kdeps run` prints two more lines below a model that did not start: what to do about it, and that the server starts all the same. The first chat request tries again. Below `Server ready!`, one line names each model that is not running:

```
  - llama3.2 did not start: failed to download model from huggingface.co: dial tcp: lookup huggingface.co: no such host
    Check the internet connection to huggingface.co. Behind a proxy: kdeps config --set network.proxy=http://HOST:PORT
    The server starts without it. The first chat request tries again.

Server ready!
  llama3.2 is not running, so chat requests fail until it starts (see above).
```

Until the model starts, a chat request gets the answer `503` with the code `MODEL_NOT_STARTED`.

`kdeps validate` finds a mistyped local model name before the run, with its file and line. `kdeps doctor` checks that the computer can reach `huggingface.co`, the host that local language models download from (the `Model downloads` check).

Fix:
- **unknown model**: `kdeps model --list` lists the local models. For a cloud model, use the id from its provider. For Ollama, add `--backend ollama` and run `ollama pull NAME` first
- **failed to download model**: the computer cannot reach the download host. Check the network, or set the proxy ([Company network](/workflow/company-network)). When a proxy or a certificate of a company is the cause, the line below the failure says so
- **download failed (HTTP 404)**: no file is at the address of the model. The message has the full address. Set a model name from `kdeps model --list`
- **the address gives a web page or JSON**: the address is the page of the model file, not the file. On Hugging Face, the link of the file has `/resolve/` where the link of its page has `/blob/`. kdeps 3.48.0 and older save the page as the model, and the error is `server process exited (code 127)`. On these, also delete the file of that name in `~/.kdeps/models`
- **the download stopped**: see [A model download stops halfway](#a-model-download-stops-halfway)
- **no space left on device**: the model does not fit on the disk. See [The disk is full](#the-disk-is-full)
- **not enough memory**: the model is larger than the free memory. See [The computer runs out of memory](#the-computer-runs-out-of-memory)
- **not found in cache**: the model name in the chat step is not a model name of kdeps, an address or a file in the models folder. Set a name with `kdeps model NAME`
- **needs Python 3**: the stand-in model PyBot is a Python program, and the computer has no Python 3 that starts. kdeps then downloads one for PyBot, but not in offline mode and not on Alpine Linux, and the download can fail (the message then says why). kdeps 3.48.0 and older never download one. The line below the failure has the command that installs Python. Open a new terminal after the install. Or select a language model, which needs no Python: `kdeps model llama3.2`. On Windows, a `python3` that only opens the Microsoft Store is not Python; kdeps 3.47.0 and older take it for Python also when Python is installed, so there, turn it off: Settings, Apps, Advanced app settings, App execution aliases

### A model download stops halfway

```
  The connection to huggingface.co broke. kdeps keeps the 260.00 MB that it has, and continues in 1s
  - llama3.2 did not start: the download stopped: dial tcp 3.170.185.35:443: connect: connection refused
    The connection to huggingface.co broke. Run again: the download continues, 260.00 MB of 1.04 GB are there already
```

The internet connection broke during the download. kdeps tries again 5 times by itself. When the network goes silent and gives no error, the line can stand still for a minute before each new try.

Fix: when the connection is back, send a chat request, or stop `kdeps run` and start it again. The download goes on from the part that is there. Ctrl+C keeps that part too. When the message says that the download starts from the beginning, the server cannot send the rest of a file.

**kdeps 3.48.0 and older** do not try again by themselves, and the error is `the download stopped: download write failed`. When the network goes silent, the line stands still and no error comes: press Ctrl+C and run again. The download then starts from the beginning, but not on a computer with [aria2](https://aria2.github.io): there it goes on.

### The computer runs out of memory

Most times there is no message about memory. The model starts, but it is very slow: a short question takes a minute, or gets `504` with `MODEL_TIMEOUT`. The computer then reads the model from the disk again and again, because it does not fit in the memory.

In a test, `ministral3` (3.2 GB) answered a short question in 1 to 5 seconds with 5 GB of free memory. With 2 GB free, the first answer came after 50 seconds and the next one timed out. More time for the step does not solve that.

Look at the free memory while `kdeps run` is stopped. A model needs about 2 GB more than its size:

| System | Free memory |
| :--- | :--- |
| Linux | `free -h`, the column `available` |
| macOS | Activity Monitor, Memory: `Memory Used` against `Physical Memory` |
| Windows | Task Manager, Performance, Memory: `Available` |

`kdeps doctor` and `kdeps model` compare the model with all the memory of the computer, not with the part that is free.

Fix: close other programs, or pick a smaller model. `kdeps model --list` shows the size of each. In a container, raise the memory limit. PyBot needs almost no memory: `kdeps model pybot`.

With still less memory, the system stops the model, and the message says so:

```
- llama3.2 did not start: not enough memory: ...
```

kdeps 3.48.0 and older do not name the memory here. On Linux their message has `server process exited (code 255)`.

### The model did not answer in time

```json
{"success":false,"error":{"code":"MODEL_TIMEOUT","message":"Model llama3.2 failed (timed out): request timeout: API call exceeded deadline. The local model was too slow for the time limit of the step. Give the step more time (chat.model.timeout, such as 5m), send less text, or pick a smaller model with: kdeps model --list (https://kdeps.com/reference/troubleshooting#the-model-did-not-answer-in-time)"}}
```

The model call took longer than its time limit, which is 60 seconds when the step sets none. The status is `504`. The terminal of `kdeps run` has the same advice in the `next:` field of the error line.

If a short question is slow too, the cause is the memory: see [The computer runs out of memory](#the-computer-runs-out-of-memory).

With a local model on a computer with no graphics card, the cause is otherwise almost always a long prompt or a picture. The model reads the whole prompt before it writes a word. On 4 processor cores, `llama3.2` reads about 80 tokens in a second and `qwen3.5:4b` about 19. A web page of 5,000 words is 7,000 tokens or more.

Fix:

- Give the step the time that the prompt needs:

  ```yaml
  chat:
    model:
      name: llama3.2
      timeout: 5m
  ```

- Send less text. In the prompt, `truncateWords(get('fetch').body, 800)` keeps the first 800 words of a fetched page.
- Use a smaller local model or a cloud model: `kdeps model --list`.

The log of `kdeps run --dev` has `input_tokens` for each model call that finished. This is the size of its prompt.

**How many times kdeps tries.** For a chat step with no `loop:` on a llamafile or a GGUF model, kdeps makes one call and then gives the error. The local model server answers one call at a time and does not stop a call when kdeps gives up, so a second try waits behind the first one. For a hosted model, Ollama or an agent loop, kdeps tries 3 more times. A step that sets `model.retries` gets that count for every model.

**kdeps 3.47.0 and older** try 4 times with a local model too. In a test with the 60 second limit and a prompt that the model reads in 100 seconds, the error came after 4 minutes, and the next request, a small one, failed after 4 more minutes, because the model server still worked on the calls that kdeps gave up. To free the model server at once, stop `kdeps run`, wait 15 seconds and start it again: the model server stops 10 seconds after the last kdeps that uses it. In the test, the first request after such a restart was answered in 0.4 seconds.

### A local model needs the Command Line Tools of Apple

```
a local model on a Mac with an Apple chip needs the Command Line Tools of Apple: run xcode-select --install
```

kdeps 3.48.0 gives this error on a Mac with an Apple chip (M1 or newer) that has no Command Line Tools. On kdeps 3.47.0 and older the error has `xcrun: error` or `No developer tools were found` in it. A llamafile compiles a small loader the first time it starts, and for that it needs the tools. A newer kdeps brings the loader, so the model starts without the tools.

Fix: run `xcode-select --install`, finish the install in the window that opens, and send the message again. Or upgrade to kdeps 3.49.0 or newer, with `kdeps upgrade --self`.

On kdeps 3.47.0 and older, also run `rm ~/.kdeps/bin/.llamafile_cpu_fallback`: after the failure, that version uses only the processor, not the graphics chip, until the file is gone.

### A local model is slow on a Mac with an Apple chip

A llamafile compiles its code for the graphics chip with the Command Line Tools of Apple. Without the tools, kdeps 3.49.0 and newer run the model on the processor only, and `kdeps doctor --verbose` tells you so in the line `Apple tools`.

Fix: run `xcode-select --install`, finish the install in the window that opens, and start `kdeps run` again. A GGUF model uses the graphics chip without the tools. See [GGUF backend](/reference/start/local-models#gguf-backend-llama-cpp).

### A llamafile that you start yourself fails (WSL, exec format error)

```
error: APE is running on WIN32 inside WSL. You need to run: sudo sh -c 'echo -1 > /proc/sys/fs/binfmt_misc/WSLInterop'
```

kdeps starts a llamafile in a way that works on WSL 1 and WSL 2, so you only see this when you run the file yourself. You do not need the command in the error.

Fix: put `sh` before the file, such as `sh ~/.kdeps/models/<model>.llamafile --version`. The same helps when a program of yours, such as a Python script or a systemd unit, starts the file and gets `Exec format error` on Linux.

### Missing API key

```
Error: missing runtime configuration: anthropic API key
```

A chat step uses a cloud model, and its provider's API key is not set.
`kdeps validate` and `kdeps run` print the variable to set.

`kdeps validate` stops with this error. `kdeps run` prints the variable and starts the server all the same, because other steps can work without the key. The line below `Server ready!` says that the key is not set:

```
Server ready!
  The anthropic API key is not set, so the steps that use it fail until it is set (see above).
```

Fix: set it in one of these places (the first one set wins):
- the shell: `export ANTHROPIC_API_KEY=...`
- `.env` next to `workflow.yaml`: `ANTHROPIC_API_KEY=...`
- `~/.kdeps/config.yaml`, under `llm:` (`kdeps config --edit`): `anthropic_api_key: "..."`

To keep the key out of plain text, store it in the vault. See [The key of a hosted model](/workflow/secrets#the-key-of-a-hosted-model).

When the message ends with `environment variable NAME`, an `env('NAME')` in the project has no value. Set `NAME` in the shell or in `.env`. See [Secrets and API keys](/workflow/secrets#environment-variables).

### API answers 401 "authentication required"

```json
{"success":false,"error":{"code":"UNAUTHORIZED","message":"authentication required: send the header Authorization: Bearer TOKEN ..."}}
```

Every route of `apiServer` except `/health` needs the server's token.

Fix: send it as a Bearer token. On the machine that runs the server,
`kdeps config --token` prints it:

```bash
curl -H "Authorization: Bearer $(kdeps config --token)" ...
```

In PowerShell on Windows, write `curl.exe`, not `curl`. For a request with a JSON body, use the command that kdeps prints when the agent starts: it sends the body on stdin, because PowerShell changes the quotes of a JSON text that is an argument.

To use your own token, set `KDEPS_API_AUTH_TOKEN` before `kdeps run`. `/health` is exempt. The `/_kdeps/*` management routes use `KDEPS_MANAGEMENT_TOKEN`. See [Security reference](/reference/security).

### API answers 400 "the request body is not valid JSON"

The body has a JSON content type, or starts with `{` or `[`, but it does not
parse. The message gives the parse error.

Fix: send a JSON object, for example `-d '{"q":"Hello!"}'`. In a shell, put the
body in single quotes so that the shell keeps the double quotes.

### API answers 404 NOT_FOUND or 405 METHOD_NOT_ALLOWED

```json
{"success":false,"error":{"code":"NOT_FOUND","message":"no route POST /api/v1/chta; this server's routes: POST /api/v1/chat, GET /health"}}
{"success":false,"error":{"code":"METHOD_NOT_ALLOWED","message":"/api/v1/chat takes POST, not GET"}}
```

A 404 lists the routes of the server. A 405 names the methods of the path and
sets the `Allow` header. Fix the path or the method, or add the route under
`apiServer.routes` in `workflow.yaml`.

When the project also serves a web page at `/`, as the project of `kdeps new`
does, a wrong method for the path of a route gets the same 405. A wrong path
gets the plain text `404 page not found` from the web server. That response
does not name the routes. The terminal of `kdeps run` does:

```
[ WARN] 404 for POST /api/v1/chta: no route and no file in the public folder has this path. The routes: POST /api/v1/chat, GET /health, HEAD /health
```

Compare the path and the method of the request with that list. The fix is the
same.

## Buying and selling errors

### A license key is missing or not known

```
Error: kdeps has no license key.
Error: kdeps.io does not know this license key.
Error: your license key does not cover invoice-agency ($15 a month): the subscription ended, or you did not buy it.
```

- **No license key**, or **does not know**: run `kdeps store activate` and paste the key from the email of kdeps.io. When `KDEPS_KEY` is set, kdeps uses that key and not the saved one. Lost the key? Ask for a new one at `https://kdeps.io/license/lost`.
- **Does not cover**: run `kdeps store license` to see what the key covers. To buy the package, run `kdeps store buy NAME`. An agent that you installed before goes on.

### A bought agent needs your yes, and no one is here to answer

```
the step x (exec) of the bought package invoice-agency can change something, so it needs your yes, and no one is here to answer. ...
```

A bought agent asks before each step that can change something. In the background, in a container or on a schedule, nobody can answer, so kdeps refuses the step.

Fix: run `kdeps store trust NAME`. It shows what the agent can do and asks you one time. See [What a paid package can do](/reference/registry/cli#what-a-paid-package-can-do). (`store trust` is new after 3.50.0. In 3.50.0 and older, the command is `trust`.)

### kdeps publish does not put the package on sale

```
Error: you are not signed in as a seller.
Error: the lowest price is 5 US dollars
Error: a free package comes from a release on GitHub: kdeps publish OWNER/REPO@TAG.
Error: kdeps.io has the upload of my-agent 1.0.0, and did not put it on sale: ...
```

- **Not signed in**: run `kdeps store seller login`. When you did that before, the sign-in ended, or `KDEPS_SELLER_TOKEN` has an old token.
- **A free package comes from a release**: to sell a file, add a price: `kdeps publish FILE --monthly 15`.
- **Did not put it on sale**: the end of the message says why. Correct that, and run the same command again. For a name that another package has, change `metadata.name` and build the package again.

See [Sell your agent](/registry/sell).

## HTTP client errors

### Step x did not finish in time

```json
{"success":false,"error":{"code":"INTERNAL_ERROR","message":"Step fetch did not finish in time: http_request component: HTTP request failed: Get \"https://api.example.com/slow\": context deadline exceeded (Client.Timeout exceeded while awaiting headers)"}}
```

The call of the step took longer than its timeout.

Fix: increase the timeout on the resource:
```yaml
# resources/example.yaml
component:
  name: http_request
  with:
    url: https://api.example.com/slow
    timeout: 60s  # increase from default 30s
```

### Step x could not reach a service it calls

```json
{"success":false,"error":{"code":"INTERNAL_ERROR","message":"Step fetch could not reach a service it calls: http_request component: HTTP request failed: Get \"http://127.0.0.1:9000/x\": dial tcp 127.0.0.1:9000: connect: connection refused"}}
```

The target URL is not accepting connections. On Windows, the message ends with `No connection could be made because the target machine actively refused it`. When it ends with `no such host`, the name in the URL is wrong, or the computer has no network.

Fix:
- Verify the URL is correct and the service is running
- Behind the proxy of a company, set the proxy and the certificate: [Company network](/workflow/company-network)
- Check network connectivity from the kdeps host
- If the service is behind a VPN or firewall, make sure that kdeps can connect to it

## A step needs a program that is not there {#a-step-needs-a-program}

```text
Error: step s failed: feed_read component: no python interpreter found in PATH: no Python 3 that starts is on PATH
Error: step s failed: ocr_image component: tesseract not found in PATH (install tesseract-ocr)
Error: step s failed: load_document component: loader pandoc: pandoc not found in PATH (install pandoc)
```

Some steps run another program. `kdeps validate` does not tell you that it is missing, and `kdeps doctor` looks only for Python. A `git` step on Windows says `FileNotFoundError: [WinError 2] The system cannot find the file specified`. `bash_exec` says only `exit status 1` there.

Fix: [Programs that some steps need](/workflow/programs) has the command for each program. Open a new terminal and start kdeps again.

On Linux, `Component OS package installation failed` with `are you root?` can come first. kdeps tried to install the program, and your account cannot do that. Run the command of that page with `sudo`.

## Python errors

### Python script failed

```json
{"success":false,"error":{"code":"INTERNAL_ERROR","message":"Step analyze failed: python component: python execution failed: exit status 1, stderr: Traceback (most recent call last):\n  script: line 1, in <module>\nModuleNotFoundError: No module named 'pandas'\n"}}
```

The Python script returned a non-zero exit code. The message holds what the script wrote to stderr.

Fix: read the last line of the traceback. Common causes:
- Missing Python package: add it to `packages:` under `with:` of the step, such as `packages: [pandas]`. The step runs in an environment of its own, so a package that you installed with `pip` is not in it
- Syntax error in inline script
- Python version incompatibility

### uv is not installed

```text
failed to ensure venv: failed to create venv: uv is not installed, and kdeps builds the Python environment of this step with it. ...
```

The end of the message is `exec: "uv": executable file not found in $PATH`, or `in %PATH%` on Windows. Releases up to 3.47.0 print only that part.

Each `python` step needs uv, also one without `packages`, and also when the computer has Python. So do components such as `browser` and `ocr_pdf`. `kdeps validate` and `kdeps doctor` do not tell you that it is missing.

Fix: [install uv](/workflow/resources/python#install-uv), open a new terminal and start kdeps again.

If `uv --version` works in your terminal and the agent runs as a service, the service does not find uv: [install it for all users](/workflow/resources/python#uv-on-a-server).

## Exec errors

### A command of an exec step is not found

```json
{"success":false,"error":{"code":"INTERNAL_ERROR","message":"Step systemInfo failed: exec component: command failed: exit status 127: sh: 1: mycommand: not found"}}
```

On a Mac, the message ends with `sh: mycommand: command not found`. On Windows it is `exit status 1: 'mycommand' is not recognized as an internal or external command`.

The shell command is not available on the system. If the shell does not find `kdeps`, see [Command not found](/reference/start/installation#command-not-found).

Fix: install the command or use the full path. Verify the command works in a regular shell first. On Windows, an `exec` step runs in the Command Prompt (`cmd.exe`), not in PowerShell, so try it there.

## Loop errors

### The loop stopped at maxIterations

```
[ WARN] The loop stopped at maxIterations, and its while condition is still true
```

A `loop.while` condition never became false, and the safety cap (1000 by default) stopped the loop. The run goes on with the result of the last turn.

Fix:
- Check the `while` expression - is it ever becoming false?
- Increase `maxIterations` if you genuinely need more iterations
- Add an `every` delay to slow the loop if it is running too fast

## Debugging

### Enable debug logging

```bash
kdeps run workflow.yaml --debug
```

Shows detailed execution logs including expression evaluation, dependency resolution, and resource dispatch.

### Follow one request in the log

Every response has `meta.requestID` (and the `X-Request-ID` header). The log entries of that request carry the same `request_id`. Without a flag, the log has one entry for a request, at its end (see [Find out why an answer is slow](#find-out-why-an-answer-is-slow)). `kdeps run --verbose` adds the entries of each step, and a finished step says how long it took:

```text
07:05:32.358 [ INFO] Executing resource
  name: "Fetch the price list"  actionID: "fetch"  request_id: "c1b399e3-..."
07:05:32.364 [ INFO] Resource completed
  actionID: "fetch"  output: "object (5 keys)"  duration_ms: 6  request_id: "c1b399e3-..."
```

So `grep c1b399e3 log` shows one request's steps when several run at once. The `--events` and `--instrument` events of a step carry `requestId`, and `resource.completed` and `resource.failed` carry `durationMs`. After a step that called a model they also carry `usage`, with the tokens (see [Usage and cost](/workflow/usage)).

### Find out why an answer is slow

At the end of each run, the log has the time of the run and its slowest steps:

```text
07:05:35.420 [ INFO] Run completed
  route: "POST /api/v1/prices"  duration_ms: 3062  slowest: "fetch 2011ms, summarize 1043ms"  request_id: "c1b399e3-..."
```

A request that a check of a step refuses (`validations:`) has one entry too. It is not an error of the server:

```text
07:05:36.102 [ INFO] Request refused
  route: "POST /api/v1/prices"  status: 400  error: "'q' is required"  request_id: "5d0e7a11-..."
```

- Do the times of the steps add up to the time of the run? Then the steps wait for each other. See [Independent resources](/reference/workflow/execution-flow#independent-resources) for what runs at the same time, and how to change it.
- Is the slow step a list? Run its [items at the same time](/workflow/items#items-at-the-same-time).
- Does the model get the same question again and again? Keep its answer with [`model.cache`](/reference/resources/llm#keep-answers).

### See what each step received and returned {#record-a-session-for-a-model-to-debug}

`--instrument=<name>` records any kdeps run into a folder a model can read and fix from. Bare `--instrument` names it by its start time. Put the name after `=`. With a space, kdeps uses the next word as the name, also when that word is the workflow path.

```bash
kdeps run workflow.yaml --instrument=billing-bug      # agent loop run, recorded
kdeps run workflow.yaml --instrument=api-500
```

```text
Recording instrumented session billing-bug in /home/me/.kdeps/instrument/billing-bug
...
Instrumented session billing-bug saved in /home/me/.kdeps/instrument/billing-bug
  See what each step received and returned: kdeps instrument show billing-bug --steps
  Give it to a model to debug: kdeps instrument show billing-bug (or read .../session.md)
```

The terminal looks as usual (the call-chain trace goes to the file, not the screen, unless `--debug`). The folder holds:

```text
~/.kdeps/instrument/billing-bug/
  session.md     # the command, folder, start and end, event counts, and how to read the other two files
  events.ndjson  # one JSON object per line: prompt, model_request, model_response, tool_call, workflow, step_input, step_output, session_start/_end
  trace.log      # every log line (debug level) and call-chain trace, timestamped
```

```json
{"ts":"2026-10-17T12:18:39Z","kind":"tool_call","called_as":"bash","name":"bash_exec","arguments":"{\"cmd\":\"echo $((6*7))\"}","result":"42","duration_ms":41}
{"ts":"2026-10-17T12:18:40Z","kind":"tool_call","name":"read_file","arguments":"{\"file_path\":\"/nonexistent/x.txt\"}","error":"{\"error\":\"path /nonexistent/x.txt is outside the working directory\"}","duration_ms":0}
{"ts":"2026-10-17T12:18:41Z","kind":"tool_call","name":"read_file","loop":"judge:critic","arguments":"{}","error":"{\"error\":\"tool \\\"read_file\\\" not found; tools offered this turn: judge_verdict\"}","duration_ms":0}
{"ts":"2026-10-17T12:18:42Z","kind":"workflow","event":"resource.failed","workflowId":"chatbot","actionId":"llm","detail":"connection refused"}
```

A workflow step records what it was given and what it returned, so you can see why a later step failed without adding `get('fetch')` to the response:

```json
{"ts":"2026-10-17T12:18:43Z","kind":"step_input","actionId":"fetch","component":"http_request","inputs":{"url":"http://prices.local/list","headers":{"Authorization":"[redacted]"}}}
{"ts":"2026-10-17T12:18:43Z","kind":"step_output","actionId":"fetch","output":{"statusCode":200,"data":{"products":[{"price":3}]}}}
```

`step_input` holds the `with:` inputs of a component step after `{{ }}` and expressions. `step_output` holds the value that `get('<actionId>')` reads. A value whose key names a credential (Authorization, cookie, token, secret, password, api key) is recorded as `[redacted]`. A count of tokens, such as `promptTokens`, stays a number. The log shows only each output's shape (`object (5 keys)`). When a request fails, the error line says to run again with `--instrument`, or under `--dev` to run `kdeps replay`.

- A `model_request` has all data that kdeps sends to the model. kdeps records the system prompt and tool list one time. Then it records `{"unchanged_since_request": N}` until they change.
- kdeps records a workflow `chat` call, and the internal calls of the agent loop (such as compaction), with `"source": "workflow"`. It records the messages and tool names, then the reply or error.
- A judge's tool call has `"loop": "judge:<name>"`. No `loop` means the main agent loop. A judge calling a tool it was not given stops, and its review counts as approved.
- Strings over 64 KiB are cut with a note of how much. A new session with the same name replaces the old session.

```bash
kdeps instrument list                 # saved sessions, newest first
kdeps instrument show billing-bug     # session.md + events.ndjson, ready to paste or pipe to a model (--trace adds trace.log)
kdeps instrument show billing-bug --steps   # for a person: each step, what it received and what it returned
kdeps instrument path billing-bug     # the folder, to point a model's read_file at
kdeps instrument remove billing-bug
```

(`remove` is new after 3.50.0. In 3.50.0 and older, it is `rm`.)

`--steps` prints a short list in place of the files. Each request has a block, and each step has its name and its data:

```text
Request 1, 12:18:43
  fetch
    received  {"url":"http://prices.local/list","headers":{"Authorization":"[redacted]"}}
    returned  {"statusCode":200,"data":{"products":[{"price":3}]}}
    took      12 ms
  llm
    asked     Add the prices: [{"price":3}] (model llama3.2)
    answered  The total is 3.
    returned  {"done":true,"message":{"content":"The total is 3.","role":"assistant"},"model":"llama3.2"}
    took      840 ms
```

A value longer than 300 characters is cut. `kdeps instrument show billing-bug` without `--steps` has every value in full. To see only the steps in full, read their lines in the file, also while the agent runs:

::: code-group

```bash [macOS or Linux]
grep '"kind":"step_' ~/.kdeps/instrument/billing-bug/events.ndjson
```

```powershell [Windows (PowerShell)]
Select-String -Path ~/.kdeps/instrument/billing-bug/events.ndjson -Pattern '"kind":"step_' | ForEach-Object Line
```

:::

kdeps 3.48.0 and older have no `kdeps replay`. There, a recording is the way to see the data of a step.

## See also

- [Execution flow](/workflow/execution-flow) - how the DAG resolves and runs
- [Validation & control flow](/workflow/validation) - skip and check logic
- [Expression functions reference](/reference/expression-functions) - all available functions
- [CLI reference](/reference/cli) - all flags and commands
