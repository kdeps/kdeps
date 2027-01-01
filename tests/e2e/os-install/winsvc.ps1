# Keep an agent running on Windows with Task Scheduler: does it start, get its token, stop, start again.
function Say($m) { Write-Host "`n===== $m =====" }
function Left { Get-CimInstance Win32_Process | Where-Object { $_.Name -match 'kdeps|python' } }
function Show { Left | ForEach-Object { $c = "$($_.CommandLine)"; Write-Host ("{0} parent={1} {2} {3}" -f $_.ProcessId, $_.ParentProcessId, $_.Name, $c.Substring(0, [Math]::Min(100, $c.Length))) } }
function Health { try { (curl.exe -s -m 5 http://localhost:16395/health) } catch { 'no answer' } }
function Wait-Up([int]$max) { $i = 0; while ($i -lt $max) { $h = Health; if ($h -match '"ok"') { Write-Host "up after $i s: $h"; return $true }; Start-Sleep 1; $i++ }; Write-Host "not up after $max s"; return $false }
function Ask { '{"q":"Hello!"}' | curl.exe -s -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer my-secret-token-123" -H "Content-Type: application/json" --data-binary '@-'; Write-Host "" }
$build = (Resolve-Path .\kdeps.exe).Path
$bin = "$env:USERPROFILE\.local\bin"; New-Item -ItemType Directory -Force $bin | Out-Null; Copy-Item $build "$bin\kdeps.exe" -Force; $env:Path = "$bin;$env:Path"
$proj = "C:\agents\my-agent"; New-Item -ItemType Directory -Force C:\agents | Out-Null; Set-Location C:\agents
kdeps new my-agent | Out-Null; Set-Location $proj
Set-Content .env "KDEPS_API_AUTH_TOKEN=my-secret-token-123`nKDEPS_BIND_PORT=16395" -Encoding ascii
Write-Host "user: $env:USERNAME"

Say "1. the task as the page gives it"
$action = New-ScheduledTaskAction -Execute "$env:USERPROFILE\.local\bin\kdeps.exe" -Argument 'run workflow.yaml' -WorkingDirectory 'C:\agents\my-agent'
$trigger = New-ScheduledTaskTrigger -AtLogOn -User $env:USERNAME
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1)
Register-ScheduledTask -TaskName my-agent -Action $action -Trigger $trigger -Settings $settings | Format-List TaskName,State | Out-Host
Start-ScheduledTask -TaskName my-agent
Wait-Up 120 | Out-Null
Get-ScheduledTask -TaskName my-agent | Format-List State | Out-Host
Show
Write-Host "with the token of .env:"; Ask
Write-Host "with no token:"; curl.exe -s -X POST http://localhost:16395/api/v1/chat -H "Content-Type: application/json" -d "{}"; Write-Host ""
Say "2. a second start while it runs (KDEPS_BIND_PORT)"
$out = cmd /c "`"$bin\kdeps.exe`" run workflow.yaml 2>&1" | Select-Object -First 8; $out | Out-Host
Say "3. stop"
$t = Get-Date; Stop-ScheduledTask -TaskName my-agent; Write-Host "Stop-ScheduledTask took $([int]((Get-Date)-$t).TotalSeconds) s"
Write-Host "health: $(Health)"; Show
Start-Sleep 15; Write-Host "--- 15 s later"; Show
Get-ScheduledTask -TaskName my-agent | Format-List State | Out-Host
Get-ScheduledTaskInfo -TaskName my-agent | Format-List LastRunTime,LastTaskResult | Out-Host
Say "4. start again, then the kdeps process is ended hard: does the task start it again?"
Start-ScheduledTask -TaskName my-agent; Wait-Up 120 | Out-Null
Left | Where-Object { $_.CommandLine -match ' run ' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force }
Write-Host "health right after: $(Health)"
Wait-Up 150 | Out-Null
Get-ScheduledTask -TaskName my-agent | Format-List State | Out-Host
Get-ScheduledTaskInfo -TaskName my-agent | Format-List LastRunTime,LastTaskResult | Out-Host
Stop-ScheduledTask -TaskName my-agent; Left | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; Start-Sleep 12
Say "5. with a log file: cmd /c ... >> agent.log"
$action2 = New-ScheduledTaskAction -Execute 'cmd.exe' -Argument "/c `"`"$env:USERPROFILE\.local\bin\kdeps.exe`" run workflow.yaml >> agent.log 2>&1`"" -WorkingDirectory 'C:\agents\my-agent'
Set-ScheduledTask -TaskName my-agent -Action $action2 | Out-Null
Start-ScheduledTask -TaskName my-agent; Wait-Up 120 | Out-Null; Ask
Show
Stop-ScheduledTask -TaskName my-agent; Start-Sleep 2; Write-Host "health after stop: $(Health)"; Show
Start-Sleep 15; Write-Host "--- 15 s later"; Show
Write-Host "agent.log:"; Get-Content agent.log -Tail 15 | Out-Host
Say "6. remove the task"
Left | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
Unregister-ScheduledTask -TaskName my-agent -Confirm:$false
Get-ScheduledTask -TaskName my-agent -ErrorAction SilentlyContinue | Out-Host; Write-Host "removed"
