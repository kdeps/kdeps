---
searchWords: restart reboot crash boot always running service systemd daemon background macos mac launchd launchctl plist windows task scheduler scheduled task autostart startup always on server start when the computer starts start automatically turn on
---

# Keep an agent running (always on)

`kdeps run` stops when you close the terminal. Choose how long your agent must run:

| The agent must run | Do this |
| :--- | :--- |
| With the terminal closed, until the computer stops | [`kdeps run --background`](/workflow/background): one command, and nothing to set up |
| Always: also after a restart or a failure | This page: the service manager of your system starts it |

For an agent that other people use from another place, this page is one step of [Put your agent online from your own computer](/deploy/own-computer). On a new server, follow [Put your agent online](/deploy/online). Its [first step](/deploy/online#_1-check-who-can-use-it) is a list of what to check when other people can reach the agent.

Do [the first step](#port-and-token), then go to your system: [Linux](#linux-systemd), [macOS](#macos-launchd) or [Windows](#windows-task-scheduler). For a container, go to [Docker](#docker) or [Kubernetes](#kubernetes).

## Port and token

Put the port and the token in the `.env` file of the project, next to the model keys if you have any. kdeps reads this file each time it starts. If other people use the computer, keep the model keys in the vault: see [Secrets on a server](/workflow/secrets#on-a-server).

```ini
# .env
KDEPS_BIND_PORT=16395
KDEPS_API_AUTH_TOKEN=PASTE-YOUR-TOKEN-HERE
```

Make a token of your own with `openssl rand -hex 32`, or print the one of `kdeps run` with `kdeps config --token`. Everyone who knows or guesses the token can use the agent.

`KDEPS_BIND_PORT` replaces the port of `workflow.yaml` and makes a port in use an error. Without it, `kdeps run` takes the next free port, and your clients do not find the agent. For a second agent, use another port, and another name in place of `my-agent` below.

## Linux: systemd

Go to the project folder and make the service. The command fills in your user, the folder, the path of kdeps and your `PATH`, so the steps find the same programs as in your terminal:

```bash
chmod 600 .env
sudo tee /etc/systemd/system/my-agent.service > /dev/null <<EOF
[Unit]
Description=my-agent (kdeps)
After=network-online.target
Wants=network-online.target

[Service]
User=$USER
WorkingDirectory=$PWD
Environment="PATH=$PATH"
ExecStart=$(command -v kdeps) run workflow.yaml
Restart=on-failure
RestartSec=5
KillMode=mixed
TimeoutStopSec=75

[Install]
WantedBy=multi-user.target
EOF
sudo systemctl daemon-reload
sudo systemctl enable --now my-agent
```

The agent starts in about 15 seconds. Read its log and check it:

```bash
journalctl -u my-agent -n 20 --no-pager
curl http://localhost:16395/health
```

| To | Command |
|---|---|
| Restart, after a change of the project | `sudo systemctl restart my-agent` |
| Stop until the next start of the computer | `sudo systemctl stop my-agent` |
| Stop and do not start with the computer | `sudo systemctl disable --now my-agent` |

- **A user of its own** is safer on a server. Change `User`. The user needs a home folder, because kdeps keeps its settings, models and data in `~/.kdeps`, and it must be able to run kdeps: install with `-b /usr/local/bin` (see [Installation](/reference/start/installation)).
- **Port 443**, for [HTTPS with kdeps](/deploy/tls-https): set `KDEPS_BIND_PORT=443` and add `AmbientCapabilities=CAP_NET_BIND_SERVICE` to `[Service]`. A user that is not root cannot open a port below 1024 without it.
- **`KillMode=mixed`** sends the stop to kdeps only. The default also stops the commands of the requests in progress.
- **`TimeoutStopSec`** is `deploy.limits.drain` (60 seconds by default) and 15 seconds more.

## macOS: launchd

Go to the project folder and make the service. The command fills in your user, the folder and the path of kdeps:

```bash
chmod 600 .env
sudo tee /Library/LaunchDaemons/my-agent.plist > /dev/null <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
  <key>Label</key><string>my-agent</string>
  <key>UserName</key><string>$USER</string>
  <key>WorkingDirectory</key><string>$PWD</string>
  <key>ProgramArguments</key><array>
    <string>$(command -v kdeps)</string><string>run</string><string>workflow.yaml</string>
  </array>
  <key>EnvironmentVariables</key><dict>
    <key>HOME</key><string>$HOME</string>
    <key>PATH</key><string>$PATH</string>
  </dict>
  <key>StandardOutPath</key><string>$PWD/agent.log</string>
  <key>StandardErrorPath</key><string>$PWD/agent.log</string>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>ExitTimeOut</key><integer>75</integer>
</dict></plist>
EOF
sudo launchctl bootstrap system /Library/LaunchDaemons/my-agent.plist
```

The agent starts in about 15 seconds, and later with the computer, before anyone signs in. Read its log and check it:

```bash
tail -n 20 agent.log
curl http://localhost:16395/health
```

| To | Command |
|---|---|
| Restart, after a change of the project | `sudo launchctl kickstart -k system/my-agent` |
| Stop until the next start of the computer | `sudo launchctl bootout system/my-agent` |
| Start again | `sudo launchctl bootstrap system /Library/LaunchDaemons/my-agent.plist`. If it says `Bootstrap failed: 5`, the agent is still stopping: wait some seconds and run it again. |
| Remove | Stop it, then `sudo rm /Library/LaunchDaemons/my-agent.plist` |

- **The project folder** must not be in Documents, Desktop or Downloads. macOS keeps background programs out of these folders.
- **`ExitTimeOut`** is `deploy.limits.drain` (60 seconds by default) and 15 seconds more.

## Windows: Task Scheduler

Open PowerShell as administrator. Change the folder to yours:

```powershell
$run = "/c `"`"$((Get-Command kdeps).Source)`" run workflow.yaml >> agent.log 2>&1`""
$action = New-ScheduledTaskAction -Execute cmd.exe -Argument $run -WorkingDirectory C:\agents\my-agent
$boot = New-ScheduledTaskTrigger -AtStartup
$minute = New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Minutes 1)
$user = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType S4U
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName my-agent -Action $action -Trigger $boot, $minute -Principal $user -Settings $settings
```

The agent starts by itself. The first time takes one to two minutes. Read its log and check it:

```powershell
Get-Content C:\agents\my-agent\agent.log -Tail 20
curl.exe http://localhost:16395/health
```

| To | Command |
|---|---|
| Restart, after a change of the project | `kdeps stop my-agent`. The task starts the agent again in about a minute. |
| Stop | `Disable-ScheduledTask -TaskName my-agent; kdeps stop my-agent` |
| Start again | `Enable-ScheduledTask -TaskName my-agent` |
| Remove | Stop it, then `Unregister-ScheduledTask -TaskName my-agent` |

- **[`kdeps stop my-agent`](/workflow/background#stop-an-agent)** lets the agent finish its requests. With 3.49.0 or older, run `Stop-Process -Name kdeps -Force` in its place: it stops every kdeps agent on the computer, and a request in progress is lost. `Stop-ScheduledTask` leaves the agent running.
- **`$boot`** starts the agent with the computer, before anyone signs in. These commands were run on Windows Server 2025, but without a restart of the computer. Restart yours once and check `/health`.
- **`$minute`** starts the agent again in about a minute if it stopped. It does nothing while the agent runs.
- **`S4U`** runs the agent as you, with your `~/.kdeps`, and with no window and no saved password.

## Docker

`kdeps build --to package` writes a `docker-compose.yml` with a restart policy, a health check and a stop time. The file is next to the package: with `--output dist/`, it is `dist/docker-compose.yml`. Build the image, then start it from the folder of that file:

```bash
kdeps build --to package .     # writes docker-compose.yml
kdeps build .                  # makes the image that the file names
docker compose up -d           # reads KDEPS_API_AUTH_TOKEN from .env or the shell
```

The file has volumes for the databases of the project and for what the agent saves: conversations, memory, saved values and reminders. So this data stays when you replace the container. A file from kdeps 3.49.0 or older has a volume for the databases only: run `kdeps build --to package .` again.

See [Docker](/deploy/docker).

## Kubernetes

`kdeps build --to k8s` writes the probes and the stop time. See [Kubernetes](/deploy/kubernetes).

## What happens when

| Event | What kdeps does |
|---|---|
| A stop (`kdeps stop`, `systemctl stop`, `launchctl bootout`, `docker compose stop`, Ctrl+C; not `Stop-Process` on Windows) | Takes no new requests. The requests in progress get 60 seconds to finish. Change it with `deploy.limits.drain`. |
| No request for 5 minutes | Stops the workflow. The next request starts it again in less than a second. Set `deploy.scale.min: 1` to keep it up. |
| A health check | Answers, also when the agent is busy. It does not start a stopped workflow. |
| The workflow process crashes | Answers the open requests with a `502`. The next request starts the workflow again. |
| A changed `workflow.yaml` | The next start reads it. Restart the service after a change. |

## Read next

- [Get a message when an agent fails](/deploy/alerts) - also when a schedule fails in the night, or the computer is off
- [Look after a running agent](/deploy/operate) - the health check, the log of a failed request, the limits
- [Reliability](/reference/reliability) - what happens when something fails
- [Run limits and scale](/reference/workflow/configuration#run-limits) - `timeout`, `concurrency`, `drain`, `scale`
- [TLS and HTTPS](/deploy/tls-https) - your own domain
