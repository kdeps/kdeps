---
searchWords: deploy deployment production hosting host server ship release
---

# kdeps deploy

kdeps deploy ships the project that you tested on your computer, with no change to its files. The same `workflow.yaml` runs as a process on a server, a Docker container, a Kubernetes deployment, one binary, or an image for a virtual machine.

## Select a way to ship

| You have | Use | Read |
| :--- | :--- | :--- |
| A computer at home or at work that stays on | `kdeps run`, and a tunnel that gives it an address | [From your own computer](/deploy/own-computer) |
| A new server and a domain name, for an agent that other people use | `kdeps run` behind HTTPS, from start to end | [Put your agent online](/deploy/online) |
| One server, and kdeps installed on it | `kdeps run` with systemd, launchd or Task Scheduler | [Keep an agent running](/deploy/keep-running) |
| Docker | `kdeps build` | [Docker](/deploy/docker) |
| A Kubernetes cluster | The image, and the manifests that kdeps writes | [Kubernetes](/deploy/kubernetes) |
| A machine with no Docker and no kdeps | `kdeps build --to binary`: one binary | [Standalone binaries](/deploy/binaries) |
| A machine with no network | A binary with the model inside | [Standalone binaries](/deploy/binaries) |
| A virtual machine or a computer with nothing on it | `kdeps build --to iso`, for an agent that stores no data | [Bootable image](/reference/deploy/cli#kdeps-export-iso) |

Not sure? [Compare the ways](/deploy/online#choose): what each one needs, and where the model runs.

## The steps

```text
validate -> package -> build an image or a binary -> run
```

```bash
kdeps validate workflow.yaml               # fails when a connection or API key is not set
kdeps build --to package .                 # -> my-agent-1.0.0.kdeps, and a docker-compose.yml
kdeps build my-agent-1.0.0.kdeps           # -> Docker image my-agent:1.0.0
kdeps build --to binary my-agent-1.0.0.kdeps --arch linux-amd64   # or one binary, no Docker
```

You write no Dockerfile. kdeps makes the image from `workflow.yaml`.

## Before you ship

- **Who can use it.** Some lines in a project let strangers use the agent and your model, such as `public: true`. Find them with the list in [Check who can use it](/deploy/online#_1-check-who-can-use-it).
- **The API token.** A server needs `KDEPS_API_AUTH_TOKEN`, and does not start without it. Do not put the token in `workflow.yaml`. The token guards the API routes only: the pages of a `webServer` are open.
- **The address.** With no `hostIp`, the server listens on every network interface. Behind a proxy on the same machine, set `hostIp: "127.0.0.1"`.
- **Secrets.** Keep API keys in the vault with `kdeps secret set NAME`, and give the server the vault password. See [Secrets](/workflow/secrets).
- **HTTPS.** Put the agent behind TLS when other machines call it. See [TLS and HTTPS](/deploy/tls-https).
- **Data.** Keep the folders with your data on a volume. See [Your data on disk](/workflow/data-on-disk).

## Read next

- [Put your agent online](/deploy/online) - a server, a domain name, HTTPS, and a token for each person
- [Keep an agent running](/deploy/keep-running) - Linux, macOS, Windows, restarts, stops and health checks
- [Get a message when an agent fails](/deploy/alerts) - Slack, Teams, Telegram, email, and a monitor for the computer itself
- [Look after a running agent](/deploy/operate) - the health check, the log of a failed request, the limits
- [Web server mode](/deploy/webserver) - serve a web page with the agent
- [A CI pipeline](/reference/deploy/) - validate, package, build and deploy for each tag, with GitHub Actions or GitLab CI
- [Packaging commands](/reference/deploy/cli) - `kdeps build` and `kdeps export`
