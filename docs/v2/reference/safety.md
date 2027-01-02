# Safety: what can go wrong when an agent acts

This page lists the ways a kdeps agent or workflow can cause harm, the control that limits each one, and the test that checks the control. Use it to choose a permission mode before you run kdeps on a machine or data you care about.

## The default is unrestricted

The default run mode is `danger-full-access`. In that mode, the agent can write files, run shell commands, and call any tool, without asking. The controls below that depend on the mode do nothing until you set a stricter one. When `KDEPS_PERMISSION_MODE` is not set, kdeps logs one warning per process, the first time a step or tool that can change state runs. `kdeps test` prints it below the results: the whole text on the first run of a project in a day, and one short line (`Running with full access. Limit it: ...`) on the later runs of that day. Set the variable, also to `danger-full-access`, to choose a mode and turn off the warning:

```bash
KDEPS_PERMISSION_MODE=workspace-write ./kdeps   # file writes and bash_exec, no other tools that change state
KDEPS_PERMISSION_MODE=ask ./kdeps               # asks before each call that can change state
KDEPS_PERMISSION_MODE=read-only ./kdeps         # reads, searches, and lookups only
```

[Permission modes](/reference/agent-loop/tools#permission-modes) explains each mode and the policy file.

## Bought packages

A package that you bought on kdeps.io is the one run that does not default to full access. With no `KDEPS_PERMISSION_MODE` set, it runs in ask mode, and in that run each workflow step that can change state asks you too. With no one to answer, kdeps refuses the step. `kdeps store trust NAME` ends the questions for the installed version of a package. A mode that you set counts as for any run. A bought agent that you put in an agency of your own follows the same rules when an `agent:` step calls it: its steps ask, and so do the steps of the agents that it calls. [What a paid package can do](/reference/registry/cli#what-a-paid-package-can-do) has the rules. (`store trust` is new after 3.50.0. In 3.50.0 and older, the command is `trust`.)

## Hazards and controls

| Hazard | Control | Needs a stricter mode | Checked by |
|---|---|---|---|
| The agent changes files or runs commands that you did not want | Permission modes and tiers refuse a call above the run mode | Yes | `pkg/agent/permission_test.go` |
| You do not know that kdeps runs unrestricted | A warning, once per process, when a step or tool that can change state runs with no mode set | No | `pkg/agent/permission_warning_internal_test.go` |
| A package that you bought runs commands that you did not expect | With no mode set, each of its steps and tool calls that can change state asks a person, and is refused with no one to answer. kdeps shows what the files of the package can do before you buy it and when you install it | No | `pkg/agent/permission_bought_internal_test.go`, `pkg/capabilities/capabilities_test.go` |
| A workflow stage (`exec`, `python`, `sql`, ...) runs with more access than the run allows | The stage gate checks each step by its component before it runs, and stops the workflow. `kdeps validate` names the steps that the mode refuses | Yes | `pkg/agent/permission_stage_test.go` |
| The agent reads or writes outside the project folder | In a chat with `loop:`, the path boundary asks before any path outside the working directory (or `KDEPS_WORKSPACE_ROOT`). When no one can answer, kdeps refuses. It checks each parameter that names a file. `/tmp` and the files in `~/.kdeps` that hold no keys and no settings are open | No, in every mode | `pkg/agent/tool_approval_test.go` |
| The agent reads your keys, or changes its own limits | kdeps asks before each file tool call on `config.yaml`, `secrets.age`, `policy/`, `tokens/`, `run/`, `events/`, `tools/` and other settings in `~/.kdeps`, also when the working directory contains them | No, in every mode | `pkg/api/tool_paths_internal_test.go` |
| The agent uses `http_request` to run a tool that the mode refuses, or to approve its own call | `http_request` cannot call the kdeps API of its own process (`http://kdeps.api`) | No, in every mode | `pkg/executor/http/process_api_test.go` |
| A stray key, a closed terminal, or a read error approves a call | Approval prompts fail closed: any key other than `y`, `a`, or Enter, and any read error, deny | No | `pkg/agent/tool_approval_test.go` |
| A broken or unknown user policy file grants more access | kdeps uses `default: deny` when it cannot read the file or a tier names an unknown mode. A tool with an unknown tier needs `danger-full-access`. `kdeps validate` and `kdeps doctor` name the mistakes | No | `pkg/agent/permission_policy_test.go`, `pkg/agent/permission_own_test.go` |
| The agent loops, calling the same tools again and again | Tool budgets block new calls after the limit | No | `pkg/agent/tool_budget_events_test.go` |
| A large request exhausts memory | The body size limit and preflight refuse oversized requests | No | `pkg/bodylimit/bodylimit_test.go`, `pkg/agent/request_body_preflight_test.go` |
| Untrusted input is run as an expression | Interpolated values are not parsed again as expressions | No | `pkg/parser/expression/interpolation_injection_test.go` |
| A secret appears in logs | The log shows the shape of a value and not its text. Each value that `secret()` gave is `[redacted]` in the log, in a recorded session, and in the address of a failed `http_request` | No | `pkg/executor/log_redact_test.go`, `pkg/secrets/hide_internal_test.go` |
| A key goes to another site with a redirect | `http_request` and the connectors send only standard headers, such as `Accept`, to the new host | No | `pkg/nethosts/redirect_test.go` |
| Malformed YAML or model output crashes kdeps | The parsers return an error, never a panic. Fuzz targets run in CI | No | `make fuzz` |

## Not covered

- kdeps does not sandbox `bash_exec`, `exec`, or `python`. In `workspace-write` and above, a command runs with the same rights as the kdeps process. Run kdeps in a container or as a user with limited rights when the agent can run commands.
- The questions of a bought package are not a sandbox, and the list of what it can do is not a review. A step that you let run, and each step of a package that you trust, has the rights of kdeps. The list is a reading of the files: a script can do what the list does not show.
- An `approve` from the JEV judge runs a call without asking you. JEV never refuses a call, and a tool on the `ask` tier always asks.
- The path boundary checks the parameters of a tool that name files. A shell command, a script or a step of `browser` can still touch any path that the process can reach, also your keys in `~/.kdeps`. Refuse `bash_exec` and `python` when that matters.
- A chat with `tools:` and no `loop:` has the path boundary only when `KDEPS_WORKSPACE_ROOT` is set. Its calls to the settings and keys in `~/.kdeps` always ask.

## Related

- [Security reference](/reference/security): authentication, TLS, rate limits, and body size limits for the API server
- [Reliability](/reference/reliability): what a workflow does when an upstream service fails
- [Approval tokens](/reference/agent-loop/approvals)
