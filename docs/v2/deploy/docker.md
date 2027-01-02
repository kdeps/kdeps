# Docker deployment

`kdeps build` packages your workflow into a Docker image that starts an API server when run. kdeps generates the Dockerfile from your `workflow.yaml`.

```text
kdeps build -> Docker image -> docker run -> API
```

## Before you start

- Docker is installed and is running. `docker info` shows a `Server` section when it is.
- The project passes `kdeps validate`.

## Build and run

```bash
cd my-agent
kdeps build .          # makes the image my-agent:1.0.0
```

The name and the version of the image come from `metadata` in `workflow.yaml`. At the end, the command prints the `docker run` line for your project. An agent with an API needs a token, and the container reads it from your shell:

::: code-group

```bash [macOS or Linux]
export KDEPS_API_AUTH_TOKEN="$(kdeps config --token)"
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN my-agent:1.0.0
```

```powershell [Windows (PowerShell)]
$env:KDEPS_API_AUTH_TOKEN = kdeps config --token
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN my-agent:1.0.0
```

:::

`kdeps config --token` prints the token that `kdeps run` made. If it says `no api auth token yet`, the agent did not run on this computer: use a token of your own, for example `export KDEPS_API_AUTH_TOKEN="$(openssl rand -hex 32)"`.

Then call it as you do with `kdeps run`:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"q": "Hello"}'
```

```powershell [Windows (PowerShell)]
'{"q": "Hello"}' | curl.exe -X POST http://localhost:16395/api/v1/chat `
  -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

## On a server

On a server, run the container in the background, start it again with the server, and open its port for the server only:

```bash
docker run -d --name my-agent --restart unless-stopped \
  -p 127.0.0.1:16395:16395 -e KDEPS_API_AUTH_TOKEN my-agent:1.0.0
```

First [check who can use it](/deploy/online#_1-check-who-can-use-it). Then put HTTPS in front of it: see [Open it to the internet](/deploy/online#_5-open-it-to-the-internet).

- **The port.** `-p 16395:16395` opens the port to everyone, with no HTTPS. Docker opens it also when `ufw`, the firewall of Ubuntu, blocks it.
- **Routes with `public: true`** need no token, and in a container `hostIp: "127.0.0.1"` does not close them. With `-p 127.0.0.1:...` they stay on the server. kdeps prints this form, and writes it in `docker-compose.yml`, when `hostIp` is `127.0.0.1`.
- **The processor.** Build the image on the server, or on a computer with the same type of processor. An image from a Mac with an Apple chip does not start on most servers (`exec format error`).

## On a container host

A container host is a company that runs your image and gives it an address with HTTPS. You need no Caddy and no server. Each host has its own steps to send the image. Tell it this:

| The host asks for | Answer |
| :--- | :--- |
| The port | `16395`. If the host needs another one, write it as `portNum` in `workflow.yaml`, and build again. |
| The health check | `/health` |
| Variables | `KDEPS_API_AUTH_TOKEN`, and the key of your cloud model if you use one |
| A disk or a volume | `/home/kdeps/.kdeps`, to [keep the data](#keep-the-data) |
| The memory | 512 MB for PyBot or a cloud model. A local model needs 2 GB more than its size. |

Most hosts need an image for `linux/amd64`. First [check who can use it](/deploy/online#_1-check-who-can-use-it).

## Keep the data

What an agent saves is in the container, and goes with it when you replace the container. To keep it, give the folder a volume. An image from kdeps 3.49.0 or older cannot write there: build it again first.

```bash
docker run -p 16395:16395 -e KDEPS_API_AUTH_TOKEN \
  -v my-agent-state:/home/kdeps/.kdeps my-agent:1.0.0
```

- **`/home/kdeps/.kdeps`** is the `~/.kdeps` of the container: conversations, saved values, memory, reminders and the history of `kdeps usage`.
- **A [database](/workflow/databases) of the project** has a folder of its own. `kdeps build` prints its `-v` flag.
- **With Compose**, there is nothing to do: the `docker-compose.yml` of `kdeps build --to package` has both volumes. See [Docker compose](/reference/deploy/docker#docker-compose).

## When it does not work

| You see | Do this |
| :--- | :--- |
| `exec format error` | The image is for another type of processor. Build it on the server. |
| `API rate limit exceeded` | The build asks GitHub for the newest versions. Set `GITHUB_TOKEN` to a GitHub token (it needs no permissions), or try again in an hour. |
| `cannot reach Docker` | Start Docker (Docker Desktop, or the docker service), then build again. With no Docker, build [one binary](/deploy/binaries): `kdeps build --to binary`. |
| The container stops after a few seconds with exit code 1 | Set `KDEPS_API_AUTH_TOKEN`. `docker logs` shows `apiServer requires KDEPS_API_AUTH_TOKEN`. |
| The data is gone in a new container | The agent has no volume. See [Keep the data](#keep-the-data). |
| `permission denied` for a file or a folder that you mounted with `-v` | The container does not run as root: its user has the number `101` on Alpine and `999` on Ubuntu. Give it the folder, for example `sudo chown -R 101 ./data`. |

`docker logs` shows the kdeps output: `Server ready!`, the "Try it" command and errors.

## What is in the image

- **In:** the files of the project folder. Name what must stay out, such as your notes or a key file, in a `.kdepsignore` file, one name on each line.
- **Not in:** hidden files, such as `.env` and `.git`, and the [databases](/workflow/databases#keep-the-data-when-you-deploy) of the project. Give each value of `.env` with `-e`.
- The container runs as a user that is not root.

## Options that you use most

| Flag | What it does |
| :--- | :--- |
| `--tag NAME` | Gives the image a name of your own, for example `myregistry/my-agent:latest`. |
| `--gpu cuda` | Builds for a GPU. Also `rocm`, `intel` and `vulkan`. With no flag, the image is CPU-only on Alpine. |
| `--show-dockerfile` | Shows the Dockerfile that kdeps writes. |
| `--no-cache` | Builds with no Docker cache. |

`kdeps build` also takes a `.kdeps` file from [`kdeps build --to package`](/deploy/binaries), and an agency folder.

## Read next

- [Docker deployment reference](/reference/deploy/docker) - every key, option and detail
- [Kubernetes](/deploy/kubernetes) - run the image on a cluster
- [Workflow configuration](/workflow/configuration) - agent settings
- [Web server mode](/deploy/webserver) - serve frontends
