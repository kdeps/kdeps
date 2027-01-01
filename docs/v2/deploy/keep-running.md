---
searchWords: restart reboot crash boot always running service systemd daemon background windows task scheduler scheduled task autostart startup
---

# Keep an agent running

`kdeps run` runs in the foreground. On a server, give it to a process manager: that starts the agent at boot, starts it again after a failure, and stops it cleanly.

## Linux: systemd

```ini
# /etc/systemd/system/my-agent.service
[Unit]
Description=my-agent (kdeps)
After=network-online.target
Wants=network-online.target

[Service]
User=kdeps
WorkingDirectory=/srv/my-agent
Environment=KDEPS_BIND_PORT=16395
ExecStart=/usr/local/bin/kdeps run workflow.yaml
Restart=on-failure
RestartSec=5
KillMode=mixed
TimeoutStopSec=75

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl enable --now my-agent
journalctl -u my-agent -f          # the log
curl http://localhost:16395/health
```

- **`ExecStart`** needs the full path of kdeps. The install script puts kdeps in `~/.local/bin` of the user who runs it. For `/usr/local/bin/kdeps`, install with `-b /usr/local/bin` (see [Installation](/reference/start/installation)), or write the path that `command -v kdeps` prints.
- **`User`** needs a home folder: kdeps keeps its settings, models and data in `~/.kdeps`.
- **`WorkingDirectory`** is the project. kdeps reads its `.env`, so put `KDEPS_API_AUTH_TOKEN` and the model keys there (`chmod 600 .env`).
- **`KDEPS_BIND_PORT`** makes a port in use an error. Without it, `kdeps run` takes the next free port, and your clients do not find the agent. It replaces the port of `workflow.yaml`.
- **Port 443**, for [HTTPS with kdeps](/deploy/tls-https): set `KDEPS_BIND_PORT=443` and add `AmbientCapabilities=CAP_NET_BIND_SERVICE` to `[Service]`. A user that is not root cannot open a port below 1024 without it.
- **`Restart=on-failure`** starts kdeps again when it exits with an error. kdeps starts a workflow that crashed again by itself. With `deploy.scale.min: 1`, a workflow that does not start makes `kdeps run` exit, and systemd starts it again.
- **`KillMode=mixed`** sends the stop to kdeps only. The default also stops the commands of the requests in progress.
- **`TimeoutStopSec`** is `deploy.limits.drain` (60 seconds by default) and 15 seconds more.

## macOS: launchd

launchd is part of macOS. Put the port and the token in the `.env` file of the project:

```ini
# ~/agents/my-agent/.env
KDEPS_BIND_PORT=16395
KDEPS_API_AUTH_TOKEN=a-long-random-text
```

Go to the project folder and make the service. The command fills in your user, the folder and the path of kdeps:

```bash
cd ~/agents/my-agent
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
```

```bash
sudo launchctl bootstrap system /Library/LaunchDaemons/my-agent.plist   # start, now and with the computer
tail -n 20 agent.log                                                    # the log
curl http://localhost:16395/health
```

```bash
sudo launchctl kickstart -k system/my-agent   # restart, after a change of workflow.yaml
```

```bash
sudo launchctl bootout system/my-agent        # stop
```

## Windows: Task Scheduler

Task Scheduler is part of Windows. Put the port and the token in the `.env` file of the project:

```ini
# C:\agents\my-agent\.env
KDEPS_BIND_PORT=16395
KDEPS_API_AUTH_TOKEN=a-long-random-text
```

Open PowerShell as administrator. Change the folder and the name to yours:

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

Stop it. `Stop-Process` stops every kdeps agent on the computer:

```powershell
Disable-ScheduledTask -TaskName my-agent
Stop-Process -Name kdeps -Force
```

Start it again with `Enable-ScheduledTask -TaskName my-agent`. To remove the task, stop the agent, then run `Unregister-ScheduledTask -TaskName my-agent`.

- **`$boot`** starts the agent with the computer, before anyone signs in. These commands were run on Windows Server 2025, but without a restart of the computer. Restart yours once and check `/health`.
- **`$minute`** starts the agent again in about a minute if it stopped. It does nothing while the agent runs. After a change of `workflow.yaml`, `Stop-Process -Name kdeps -Force` is thus the restart.
- **`S4U`** runs the agent as you, with your `~/.kdeps`, and with no window and no saved password.
- **Use `Stop-Process`, not `Stop-ScheduledTask`**: that one stops `cmd.exe` and leaves the agent running.
- **A stop is immediate.** A request in progress is lost.

## Docker

`kdeps build --to package` writes a `docker-compose.yml` with a restart policy, a health check and a stop time. The file is next to the package: with `--output dist/`, it is `dist/docker-compose.yml`. Run the command in that folder:

```bash
docker compose up -d
```

::: warning What a new container loses
The file has a volume only for a database of the project. Conversations of an agent loop, memory and sessions are in the container, and go when you replace the container.
:::

See [Docker](/deploy/docker).

## Kubernetes

`kdeps build --to k8s` writes the probes and the stop time. See [Kubernetes](/deploy/kubernetes).

## What happens when

| Event | What kdeps does |
|---|---|
| A stop (`systemctl stop`, `docker compose stop`, Ctrl+C; not `Stop-Process` on Windows) | Takes no new requests. The requests in progress get 60 seconds to finish. Change it with `deploy.limits.drain`. |
| No request for 5 minutes | Stops the workflow. The next request starts it again in less than a second. Set `deploy.scale.min: 1` to keep it up. |
| A health check | Answers, also when the agent is busy. It does not start a stopped workflow. |
| The workflow process crashes | Answers the open requests with a `502`. The next request starts the workflow again. |
| A changed `workflow.yaml` | The next start reads it. Start the service again after a change: `sudo systemctl restart my-agent`. |

## Read next

- [Look after a running agent](/deploy/operate) - the health check, the log of a failed request, the limits
- [Reliability](/reference/reliability) - what happens when something fails
- [Run limits and scale](/reference/workflow/configuration#run-limits) - `timeout`, `concurrency`, `drain`, `scale`
- [TLS and HTTPS](/deploy/tls-https) - your own domain
