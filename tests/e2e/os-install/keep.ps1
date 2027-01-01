param([string]$Mode)
# Runs the exact blocks of deploy/keep-running.md "Windows: Task Scheduler".
function Say($m) { Write-Host "`n===== $m =====" }
function Procs { Get-CimInstance Win32_Process | Where-Object { $_.Name -match '^(kdeps|python)' -or $_.CommandLine -match 'agent\.log' } }
function Show { Procs | ForEach-Object { $c = "$($_.CommandLine)"; Write-Host ("{0} parent={1} session={2} {3}" -f $_.ProcessId, $_.ParentProcessId, $_.SessionId, $c.Substring(0, [Math]::Min(110, $c.Length))) } }
function Health { "$(curl.exe -s -m 2 http://localhost:16395/health)" }
function WaitFor([bool]$up, [int]$max) { $t = Get-Date; while (((Get-Date) - $t).TotalSeconds -lt $max) { if (((Health) -match '"ok"') -eq $up) { Write-Host ("up={0} after {1:n1} s" -f $up, ((Get-Date) - $t).TotalSeconds); return }; Start-Sleep -Milliseconds 400 }; Write-Host "NOT up=$up after $max s" }
function Ask { '{"q":"Hello!"}' | curl.exe -s -m 90 -w ' [%{http_code}]' -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer my-secret-token-123" -H "Content-Type: application/json" --data-binary '@-' | Out-Host }
function State { Write-Host "task: $((Get-ScheduledTask -TaskName my-agent).State) last result: $((Get-ScheduledTaskInfo -TaskName my-agent).LastTaskResult)" }
$page = (Get-Content -Raw docs/v2/deploy/keep-running.md -Encoding UTF8) -replace "`r", ''
$part = [regex]::Match($page, '(?s)## Windows: Task Scheduler(.*?)\n## Docker').Groups[1].Value
$b = [regex]::Matches($part, '(?s)```powershell\n(.*?)```') | ForEach-Object { $_.Groups[1].Value }
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
$k = "$env:USERPROFILE\.local\bin\kdeps.exe"; & $k --version
New-Item -ItemType Directory -Force C:\agents | Out-Null; Set-Location C:\agents
& $k new my-agent | Out-Null; Set-Location C:\agents\my-agent
Set-Content .env "KDEPS_API_AUTH_TOKEN=my-secret-token-123`nKDEPS_BIND_PORT=16395" -Encoding ascii
Write-Host "PowerShell $($PSVersionTable.PSVersion), user $env:USERNAME"
if ($Mode -eq 'log') {
  $b[0] = $b[0] -replace '(?m)^\$action = .*$', '$action = New-ScheduledTaskAction -Execute cmd.exe -Argument "/c `"`"$env:USERPROFILE\.local\bin\kdeps.exe`" run workflow.yaml >> agent.log 2>&1`"" -WorkingDirectory ''C:\agents\my-agent'''
}
Say '1. register, no start by hand: the minute trigger starts it'; Write-Host $b[0]
iex $b[0] | Out-Host; WaitFor $true 100; State; Show; Ask
Write-Host 'no token:'; curl.exe -s -w ' [%{http_code}]' -X POST http://localhost:16395/api/v1/chat -d '{}' | Out-Host
if ($Mode -eq 'log') {
  Say '2. read the log while it runs'; Get-Content agent.log -Tail 6 | Out-Host
  Say '3. stop: disable, then Stop-Process -Name kdeps'
  Disable-ScheduledTask -TaskName my-agent | Out-Null; Stop-Process -Name kdeps -Force; WaitFor $false 20; Start-Sleep 3; State; Show
  Start-Sleep 65; Write-Host "65 s later: '$(Health)'"; State
  Say '4. enable'; iex $b[3] | Out-Null; WaitFor $true 100; State
  exit 0
}
if ($Mode -eq 'crash') {
  Say '2. it stays one agent over a minute'; Start-Sleep 62; State; Show
  Say '3. kill all kdeps'; Stop-Process -Name kdeps -Force; WaitFor $false 10; WaitFor $true 100; State; Ask
  Say '4. Stop-ScheduledTask alone = restart'; Stop-ScheduledTask -TaskName my-agent; WaitFor $false 30; WaitFor $true 130; State; Ask
  exit 0
}
Say '2. stop while a request runs'
Set-Content resources\slow.yaml "actionId: slow`nname: Slow`nexec:`n  command: ping -n 21 127.0.0.1`n  timeout: 60s" -Encoding ascii
(Get-Content resources\response.yaml) -replace '^    - llm$', "    - llm`n    - slow" | Set-Content resources\response.yaml -Encoding ascii
& $k validate | Out-Host
iex $b[2] | Out-Null; WaitFor $false 30; iex $b[3] | Out-Null; WaitFor $true 100
$j = Start-Job { $t = Get-Date; '{"q":"Hello!"}' | curl.exe -s -S -m 90 -w ' [%{http_code}]' -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer my-secret-token-123" -H "Content-Type: application/json" --data-binary '@-' 2>&1 | ForEach-Object { "$_" }; "ended after $([int]((Get-Date)-$t).TotalSeconds) s" }
Start-Sleep 7; $t = Get-Date; iex $b[2] | Out-Host; WaitFor $false 40
while ((Procs) -and ((Get-Date) - $t).TotalSeconds -lt 60) { Start-Sleep 1 }; Write-Host "no process left after $([int]((Get-Date)-$t).TotalSeconds) s"; Show
Receive-Job $j -Wait | Out-Host; State
Say '3. disabled: stays down over a minute'; Start-Sleep 62; Write-Host "health: '$(Health)'"; State
Say '4. remove'; iex $b[4]; Write-Host "left: '$((Get-ScheduledTask -TaskName my-agent -ErrorAction SilentlyContinue).TaskName)'"
