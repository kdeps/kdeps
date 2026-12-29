# Why kdeps?

One `workflow.yaml` runs as an API, a listener, a file job, or a prompt. Each event starts one run. A `chat` with `loop:` is the step where the model picks tools. You pay for the hardware it runs on.

```d2
direction: right

api: "api\nHTTP request" {shape: oval}
listen: "listen\nchat bots, webhooks, websockets" {shape: oval}
file: "file\nstdin or path" {shape: oval}
prompt: "interactive\nterminal prompt" {shape: oval}
W: "workflow.yaml\nDAG, deterministic order"
L: "chat with loop:\nagent: tools, memory"

api -> W
listen -> W
file -> W
prompt -> W
W -> L: "when a step is an agent"
```

## kdeps fits when

- **The data must stay with you.** The model and the workflow run on your hardware, also with no network.
- **The agent must run with no one there.** A schedule or an event starts each run, and each run has limits.
- **You want to review the behavior.** The logic is YAML in git. A change is a pull request, and `kdeps test` checks it.
- **You do not want to write the server.** The queue, the retries, the auth and the rate limits come with kdeps.

## How kdeps compares

| | kdeps | Hosted agent platform | Agent code you write |
| :--- | :--- | :--- | :--- |
| Runs on your hardware, offline | Yes | No | If you build it |
| Bill for each model call | No, with local models | Yes | Depends on the model |
| Your data leaves your network | Only if a step sends it | Yes | Depends on the model |
| Logic that you review in a pull request | YAML | Usually a web editor | Code |
| Queue, retries, auth, rate limits | Built in | Built in | You write them |
| Ships as a binary or a bootable ISO | Yes | No | If you build it |

## Read next

- [Full text](/reference/start/why-kdeps) - the complete page
- [Quickstart](/workflow/quickstart) - build your first workflow API
- [Data sovereignty](/start/data-sovereignty) - your prompts stay on your servers
