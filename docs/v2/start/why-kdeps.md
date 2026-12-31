# Why kdeps?

kdeps is an open-source runtime for AI workflows and agents. You write the steps as YAML files, and one binary runs them on your own machine. The models can run there too. A new project answers with PyBot, a built-in chatbot with fixed answers, until you pick a model: `kdeps model llama3.2` gives it a real local one.

Its advantage is that the whole agent is a folder of files. You review it in git, you test it with `kdeps test`, and you ship it together with its model as one binary, a container or a bootable ISO.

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

| | kdeps | Visual workflow builder | Agent framework (code) | Hosted agent platform |
| :--- | :--- | :--- | :--- | :--- |
| You write | YAML files | A flow in a web editor | Python or TypeScript | Settings in a web console |
| The logic lives in | Git | The database of the tool | Git | The servers of the vendor |
| Runs offline with a local model | Yes, by default | If you set it up | If you build it | No |
| Bill for each model call | No, with local models | Depends on the model | Depends on the model | Yes |
| You install | One binary | A server and its database | Your own app and server | Nothing |
| Queue, retries, auth, rate limits | Built in | Built in | You write them | Built in |
| Ships with its model as a binary or an ISO | Yes | No | If you build it | No |

Examples of each group in December 2026: n8n, Dify and Langflow are visual workflow builders. LangGraph and CrewAI are agent frameworks. Docker Agent also uses YAML files. It describes agents that hand work to each other, and it gets its models from a provider or a model server.

## When another tool is better

- **You want to draw the flow in a browser.** kdeps has no visual editor. A visual workflow builder is the correct tool.
- **You need hundreds of ready-made integrations.** kdeps has connectors for common services and a generic HTTP step. The large builders have more.
- **You need the strongest models.** A local model is weaker than the largest cloud models. kdeps can call a cloud model, but then your data leaves your network and you pay for each call.
- **Your logic needs a full programming language.** kdeps runs your Python and shell scripts as steps, but the flow is YAML. A code framework gives you more control.
- **You want a large community.** kdeps is a small project.

## Read next

- [Full text](/reference/start/why-kdeps) - the complete page
- [Quickstart](/workflow/quickstart) - build your first workflow API
- [Data sovereignty](/start/data-sovereignty) - your prompts stay on your servers
