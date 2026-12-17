# Safety: what can go wrong when an agent acts

This page lists the ways a kdeps agent or workflow can cause harm, the control that limits each one, and the test that checks the control. Use it to choose a permission mode before you run kdeps on a machine or data you care about.

## The default is unrestricted

The default run mode is `danger-full-access`. In that mode, the agent can write files, run shell commands, and call any tool, without asking. The controls below that depend on the mode do nothing until you set a stricter one. When `KDEPS_PERMISSION_MODE` is not set, kdeps logs one warning per process, the first time a step or tool that can change state runs. Set the variable, also to `danger-full-access`, to choose a mode and turn off the warning:

```bash
KDEPS_PERMISSION_MODE=workspace-write ./kdeps   # file writes and bash_exec, no other tools that change state
KDEPS_PERMISSION_MODE=ask ./kdeps               # asks before each call that can change state
KDEPS_PERMISSION_MODE=read-only ./kdeps         # reads, searches, and lookups only
```

[Permission modes](/reference/agent-loop/tools#permission-modes) explains each mode and the policy file.

## Hazards and controls

| Hazard | Control | Needs a stricter mode | Checked by |
|---|---|---|---|
| The agent changes files or runs commands that you did not want | Permission modes and tiers refuse a call above the run mode | Yes | `pkg/agent/permission_test.go` |
| You do not know that kdeps runs unrestricted | A warning, once per process, when a step or tool that can change state runs with no mode set | No | `pkg/agent/permission_warning_internal_test.go` |
| A workflow stage (`exec`, `python`, `sql`, ...) runs with more access than the run allows | The stage gate checks each stage before it runs and stops the workflow | Yes | `pkg/agent/permission_stage_test.go` |
| The agent reads or writes outside the project folder | The path boundary asks before any path outside the working directory (or `KDEPS_WORKSPACE_ROOT`). With no terminal, kdeps refuses | No, in every mode | `pkg/agent/tool_approval_test.go` |
| A stray key, a closed terminal, or a read error approves a call | Approval prompts fail closed: any key other than `y`, `a`, or Enter, and any read error, deny | No | `pkg/agent/tool_approval_test.go` |
| A broken or unknown user policy file grants more access | kdeps uses `default: deny` when it cannot parse the file, and rejects an unknown tier or mode | No | `pkg/agent/permission_policy_test.go` |
| The agent loops, calling the same tools again and again | Tool budgets block new calls after the limit | No | `pkg/agent/tool_budget_events_test.go` |
| A large request exhausts memory | The body size limit and preflight refuse oversized requests | No | `pkg/bodylimit/bodylimit_test.go`, `pkg/agent/request_body_preflight_test.go` |
| Untrusted input is run as an expression | Interpolated values are not parsed again as expressions | No | `pkg/parser/expression/interpolation_injection_test.go` |
| A secret appears in logs | Log values are redacted | No | `pkg/executor/log_redact_test.go` |
| Malformed YAML or model output crashes kdeps | The parsers return an error, never a panic. Fuzz targets run in CI | No | `make fuzz` |

## Not covered

- kdeps does not sandbox `bash_exec`, `exec`, or `python`. In `workspace-write` and above, a command runs with the same rights as the kdeps process. Run kdeps in a container or as a user with limited rights when the agent can run commands.
- An `approve` from the JEV judge runs a call without asking you. JEV never refuses a call, and a tool on the `ask` tier always asks.
- The path boundary checks only the `file_path` and `path` arguments. A shell command can still touch any path that the process can reach.

## Related

- [Security reference](/reference/security): authentication, TLS, rate limits, and body size limits for the API server
- [Reliability](/reference/reliability): what a workflow does when an upstream service fails
- [Approval tokens](/reference/agent-loop/approvals)
