# Follows start/installation and workflow/quickstart as written. Usage: run.ps1 ps|scoop
param([string]$Way)
function Say($m) { Write-Host "`n===== $m =====" }
function Try-It([string]$c) {
  Write-Host "`n> $c"
  $global:LASTEXITCODE = 0
  try { Invoke-Expression $c | Out-Host } catch { Write-Host "[error] $($_.Exception.Message)" }
  Write-Host "[exit $LASTEXITCODE]"
}
function Reload-Path { $env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User') }
Say "system"; $PSVersionTable.PSVersion.ToString(); (Get-CimInstance Win32_OperatingSystem).Caption
Try-It 'python3 --version'; Try-It 'python --version'; Try-It 'Get-Command curl | Format-List CommandType,Definition'
Try-It 'Get-ExecutionPolicy -List | Out-String'
$userPathBefore = [Environment]::GetEnvironmentVariable('Path','User')
Say "1 install ($Way)"
if ($Way -eq 'scoop') {
  if (-not (Get-Command scoop -ErrorAction SilentlyContinue)) {
    Write-Host "(scoop itself is not on the runner: installing it the way scoop.sh says)"
    Invoke-RestMethod -Uri https://get.scoop.sh | Invoke-Expression; Reload-Path
  }
  Try-It 'scoop bucket add kdeps https://github.com/kdeps/scoop-bucket'
  Try-It 'scoop install kdeps'
} else {
  Try-It 'irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex'
}
Say "kdeps in this same window"; Try-It 'Get-Command kdeps | Format-List Source'
Say "kdeps in a new window (PATH read again)"; Reload-Path; Try-It 'Get-Command kdeps | Format-List Source'
Write-Host "user PATH before: $userPathBefore"; Write-Host "user PATH after : $([Environment]::GetEnvironmentVariable('Path','User'))"
Say "check"; Try-It 'kdeps --version'; Try-It 'kdeps doctor'
Say "2 new"
$work = Join-Path $env:RUNNER_TEMP ("q" + (Get-Random)); New-Item -ItemType Directory $work | Out-Null; Set-Location $work
Try-It 'kdeps new my-agent'; Try-It 'cd my-agent'; Get-ChildItem -Force | Out-Host; Get-Content resources/response.yaml | Out-Host
Say "3 run"
$exe = (Get-Command kdeps).Source
$p = Start-Process -FilePath $exe -ArgumentList 'run','--dev' -RedirectStandardOutput "$work\run.log" -RedirectStandardError "$work\run.err" -PassThru -NoNewWindow
$i = 0; while ($i -lt 180) { if ((Test-Path "$work\run.log") -and (Select-String -Path "$work\run.log","$work\run.err" -Pattern 'Server ready' -Quiet)) { break }; Start-Sleep 1; $i++ }
Write-Host "ready after about $i s"; Get-Content "$work\run.log","$work\run.err" | Out-Host
Say "4 ask, with the printed command"
$lines = Get-Content "$work\run.log","$work\run.err"; $cmd = @(); $on = $false
foreach ($l in $lines) { if ($l -match 'curl') { $on = $true }; if ($on) { if ($l.Trim() -eq '') { break }; $cmd += $l } }
$printed = ($cmd -join "`n"); Write-Host "printed command:`n$printed"
Try-It $printed
Say "4b the bash command of the page, pasted in PowerShell"
Try-It @'
curl -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" -d '{"q":"Hello!"}'
'@
Try-It '(kdeps config --token).Substring(0,8)'
Say "6 change"
Add-Content resources/response.yaml "    question: get('q')"; Start-Sleep 4
Try-It @'
'{"q":"What can you do?"}' | curl.exe -s -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" -d '@-'
'@
Say "7 test"; Try-It 'kdeps test'
Say "8 add"; Try-It 'kdeps add http_request fetch --with url=https://kdeps.com'; Get-ChildItem resources | Out-Host
Say "server log"; Get-Content "$work\run.log","$work\run.err" -Tail 25 | Out-Host
Stop-Process -Id $p.Id; Start-Sleep 3
function Left { Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -match 'kdeps|pybot' -and $_.ProcessId -ne $PID -and $_.CommandLine -notmatch 'run\.ps1' } }
Say "processes left after the server was stopped (hard stop, not Ctrl+C)"; Left | Format-List ProcessId,Name,CommandLine | Out-Host
Say "update"
Try-It 'kdeps upgrade --self'
Try-It 'kdeps upgrade --self --target-version 3.46.0'; Try-It 'kdeps --version'
$env:KDEPS_YES = '1'
Try-It 'kdeps upgrade --self --target-version 3.46.0'; Try-It 'kdeps --version'
Try-It 'kdeps --upgrade'; Try-It 'kdeps --version'
Try-It 'kdeps upgrade --self --target-version 3.47.0'; Try-It 'kdeps --version'
Say "uninstall"
Set-Location $work; Try-It 'kdeps clean'; Try-It 'kdeps backup'; Get-ChildItem | Out-Host
if ($Way -eq 'scoop') { Try-It 'scoop uninstall kdeps' } else { Try-It 'Remove-Item "$env:USERPROFILE\.local\bin\kdeps.exe"' }
Try-It 'rm -r ~/.kdeps'
Say "again, after the processes that are left are stopped"
Left | ForEach-Object { Write-Host "stopping $($_.ProcessId) $($_.Name)"; Stop-Process -Id $_.ProcessId -Force }; Start-Sleep 2
if ($Way -eq 'scoop') { Try-It 'scoop uninstall kdeps' } else { Try-It 'Remove-Item "$env:USERPROFILE\.local\bin\kdeps.exe"' }
Try-It 'rm -r ~/.kdeps'
Try-It 'Get-Command kdeps'; Try-It 'Test-Path ~/.kdeps'
Write-Host "user PATH at the end: $([Environment]::GetEnvironmentVariable('Path','User'))"
