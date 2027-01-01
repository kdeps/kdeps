param([string]$Mode)
# Runs the exact blocks of deploy/keep-running.md "Windows: Task Scheduler". direct = kdeps.exe as the action, with a build of the checkout.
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
$k = "$env:USERPROFILE\.local\bin\kdeps.exe"
if ($Mode -eq 'direct') { New-Item -ItemType Directory -Force (Split-Path $k) | Out-Null; Copy-Item kdeps.exe $k; $env:Path = "$(Split-Path $k);$env:Path" }
else { irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex }
& $k --version
New-Item -ItemType Directory -Force C:\agents | Out-Null; Set-Location C:\agents
& $k new my-agent | Out-Null; Set-Location C:\agents\my-agent
Set-Content .env "KDEPS_API_AUTH_TOKEN=my-secret-token-123`nKDEPS_BIND_PORT=16395" -Encoding ascii
Write-Host "PowerShell $($PSVersionTable.PSVersion), user $env:USERNAME"
if ($Mode -eq 'direct') { $b[0] = $b[0] -replace '(?m)^\$action = .*$', "`$action = New-ScheduledTaskAction -Execute '$k' -Argument 'run workflow.yaml' -WorkingDirectory C:\agents\my-agent" }
if ($Mode -eq 'stop') {
  Set-Content resources\slow.yaml "actionId: slow`nname: Slow`ncomponent:`n  name: exec`n  with:`n    command: ping -n 21 127.0.0.1`n    timeout: 60s" -Encoding ascii
  (Get-Content resources\response.yaml) -replace '^    - llm$', "    - llm`n    - slow" | Set-Content resources\response.yaml -Encoding ascii
  & $k validate | Out-Host
}
Say '1. register, no start by hand'; Write-Host $b[0]
iex $b[0] | Out-Host; WaitFor $true 110; State; Show
if ($Mode -eq 'stop') {
  Say '2. stop while a request runs'
  $j = Start-Job { $t = Get-Date; '{"q":"Hello!"}' | curl.exe -s -S -m 90 -w ' [%{http_code}]' -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer my-secret-token-123" -H "Content-Type: application/json" --data-binary '@-' 2>&1 | ForEach-Object { "$_" }; "ended after $([int]((Get-Date)-$t).TotalSeconds) s" }
  Start-Sleep 9; $t = Get-Date; iex $b[2] | Out-Host; WaitFor $false 40
  while ((Procs) -and ((Get-Date) - $t).TotalSeconds -lt 60) { Start-Sleep 1 }; Write-Host "no process left after $([int]((Get-Date)-$t).TotalSeconds) s"; Show
  Receive-Job $j -Wait | Out-Host
  Start-Sleep 62; Write-Host "a minute later, health: '$(Health)'"; State
  Say '3. remove'; Unregister-ScheduledTask -TaskName my-agent -Confirm:$false; Write-Host "left: '$((Get-ScheduledTask | Where-Object TaskName -eq my-agent).TaskName)'"
  exit 0
}
Ask; Write-Host 'no token:'; curl.exe -s -w ' [%{http_code}]' -X POST http://localhost:16395/api/v1/chat -d '{}' | Out-Host
if ($Mode -eq 'direct') { Stop-ScheduledTask -TaskName my-agent; WaitFor $false 30; exit 0 }
Say '2. log and health block'; iex $b[1] | Out-Host
Say '3. one agent over a minute'; Start-Sleep 62; State; Show
Say '4. end all kdeps: starts again'; Stop-Process -Name kdeps -Force; WaitFor $false 10; WaitFor $true 100; State; Ask
exit 0
