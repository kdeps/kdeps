---
description: Start an agent and get your terminal back. See which agents run on your computer and on which port, read the output of one, and stop or restart it by its name.
searchWords: background daemon detach nohup screen tmux close the terminal keep running ps status list running agents which agents run which port kill stop restart logs output tail follow port in use address already in use two agents at the same time turn off close kdeps double-click double click icon shortcut desktop start without terminal command file bat cmd
---

# Run agents in the background

`kdeps run` keeps your terminal until you press Ctrl+C. To start an agent and get the terminal back, add `--background`:

```bash
kdeps run --background
```

kdeps prints the start of the agent, as always. When the agent is ready, the command ends:

```text
Server ready!

Try it:
  curl -X POST http://localhost:16395/api/v1/chat \
    ...

my-agent runs in the background, until you stop it or the computer stops.
  See it:       kdeps running
  Its output:   kdeps logs my-agent
  Load changes: kdeps restart my-agent
  Stop it:      kdeps stop my-agent
```

If the computer has no API token yet, kdeps makes one. kdeps 3.50.0 does not: there, start the first agent with `kdeps run --background --dev`.

If the project keeps its keys in the [vault](/workflow/secrets), set `KDEPS_VAULT_PASSWORD` in the shell before this command. An agent in the background cannot ask you for the password.

The agent goes on when you close the terminal. It does not start again with the computer: for that, [give it to the service manager](/deploy/keep-running).

| You want to | Do this |
| :--- | :--- |
| Start an agent and get the terminal back | `kdeps run --background` |
| See what runs, and its address | [`kdeps running`](#see-what-runs) |
| Read the output of an agent | [`kdeps logs my-agent`](#read-the-output) |
| Load a change | [`kdeps restart my-agent`](#load-a-change) |
| Start it with no terminal | [A file to double-click](#start-it-with-a-double-click) |
| Stop one agent, or all of them | [`kdeps stop my-agent`, `kdeps stop --all`](#stop-an-agent) |

In the folder of the project, you can leave out the name. In place of the name you can give the port, or the folder, such as `kdeps stop ./my-agent`.

To ask the agent something, in a release after 3.50.0: [`kdeps ask "Hello!"`](/workflow/ask-your-agent).

## See what runs

```bash
kdeps running
```

```text
NAME      ADDRESS                 STARTED         HOW              FOLDER
my-agent  http://localhost:16395  2 hours ago     background       /home/me/my-agent
shop      http://localhost:16396  12 minutes ago  kdeps run --dev  /home/me/shop
digest    (waits for events)      3 days ago      kdeps run        /home/me/digest

Stop one: kdeps stop NAME. The output of one in the background: kdeps logs NAME
```

The list has each `kdeps run` of your account on this computer: in a terminal, in the background, or started by a service manager. An agent in a container is not in it. `(waits for events)` is an agent with a [schedule or another listener](/workflow/input-sources) and no server.

The list also names an agent in the background that ended by itself, for example after a restart of the computer. `kdeps logs` shows why, `kdeps restart` starts it again, and `kdeps stop` takes it off the list.

For a script, `kdeps running --json` has the same as JSON, with the process number and the log file. This flag needs a kdeps release after 3.50.0: in 3.50.0 it is `--format` with the value `json`.

## Read the output

```bash
kdeps logs my-agent              # the last 50 lines
kdeps logs my-agent --follow     # and each new line, until Ctrl+C
kdeps logs my-agent --lines 500
```

With `--follow`, you can keep the output open in a second terminal: after a `kdeps restart` it goes on with the output of the new start.

You can read it after the agent ended too. The output of an agent that you started in a terminal is in that terminal.

The file is `~/.kdeps/projects/NAME-.../background/run.log`. Only your account can read it. At 10 MB it starts again, and the part before it is next to it as `run.log.1`. The output of the run before this one is there too. `kdeps clean background` deletes these files.

## Load a change

An agent in the background reads your files when it starts. After a change, start it again with the same flags:

```bash
kdeps restart my-agent
kdeps restart --all
```

kdeps checks the project first. With a mistake in it, or a value that is not set in this terminal, the command says what is wrong, and the agent that runs goes on as it was.

`kdeps restart` also starts an agent that you stopped. `--all` starts each agent in the background again, for example after an upgrade of kdeps, but not one that you stopped. For other flags, stop the agent and use `kdeps run --background` with the new ones.

The check before the stop, `--all`, and a folder in place of a name need a kdeps release after 3.50.0. kdeps 3.50.0 stops the agent first, so run `kdeps validate` before `kdeps restart`.

To load each change when you save it, start the agent with `kdeps run --background --dev`. Mistakes in a file are then in `kdeps logs`.

## Stop an agent

```bash
kdeps stop               # the agent of this folder
kdeps stop my-agent
kdeps stop 16396         # the one on this port
kdeps stop --all
```

The agent takes no new requests, and finishes those in progress: at most the time of [`deploy.limits.drain`](/reference/workflow/configuration#run-limits), 60 seconds by default. The command waits for it. `kdeps stop my-agent --now` ends the requests in progress.

The log says why the agent stopped, and names each request that the stop ended. Read it with `kdeps logs my-agent`.

`kdeps stop` also works for an agent in another terminal. When two agents have the same name, kdeps asks for the port.

::: warning Agents of a service manager
A service manager can start the agent again after `kdeps stop`: launchd on macOS does, and so does the Task Scheduler on Windows, in about a minute. systemd does not when you use the file of [Keep an agent running](/deploy/keep-running), which has the commands to stop an agent of each of them.
:::

## Start it with a double-click

For a person who does not use a terminal, make a file that starts the agent. Put it in the project folder.

::: code-group

```bash [macOS: Start my agent.command]
#!/bin/zsh -l
cd "$(dirname "$0")" || exit 1
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:$HOME/.local/bin"
kdeps run --dev
```

```bat [Windows: Start my agent.cmd]
@echo off
cd /d "%~dp0"
kdeps run --dev
pause
```

:::

On a Mac, run this one time in the project folder, so that the file can start:

```bash
chmod +x "Start my agent.command"
```

A double-click opens a window with the output of the agent. Open the link that it prints. To stop the agent, close the window.

- The first start asks if kdeps may send usage reports. Press Enter to answer no.
- The first start downloads the model. Leave the window open until `Server ready!`.
- Mail and browsers mark a file that they save, and macOS then refuses to open it. Make the file on the Mac where it is used.

To give a person the agent for a computer of their own, see [One file, for a colleague](/registry/#one-file-for-a-colleague).

## Two agents at the same time

Each agent needs a port. A new project has port 16395, so the second agent takes the next free one and says which agent has the first:

```text
Warning: port 16395 in use by your agent my-agent (kdeps stop my-agent), using port 16396 instead
```

On Windows, kdeps 3.50.0 and older can stop with `port 16395 is in use` in place of this warning.

The second agent can have another port after the next start. Give it a port of its own in `workflow.yaml`, with `deploy.apiServer.portNum`, or start it with `--port`:

```bash
kdeps run --background --port 16400
```

## What does not run in the background

`--background` does not work with a flag that needs the terminal or ends by itself: `--interactive`, `--share`, `--plan`, `--mcp`, `--a2a`, `--tick`, `--event`, `--file`, `--prompt` and `--skill`. A project needs an API, a web page or a listener. Without one, it runs one time, and the command says that the agent ended.

## See also

- [Keep an agent running](/deploy/keep-running) - start it with the computer, and again after a failure
- [Look after a running agent](/deploy/operate) - the health check, and the log of a failed request
- [Port in use](/reference/troubleshooting#port-in-use) - when another program has the port
- [Show your agent to other people](/workflow/share) - a link and a QR code
