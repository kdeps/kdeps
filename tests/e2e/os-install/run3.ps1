function Say($m) { Write-Host "`n===== $m =====" }
function Try-It([string]$c) { Write-Host "`n> $c"; $global:LASTEXITCODE = 0
  try { Invoke-Expression $c | Out-Host } catch { Write-Host "[error] $($_.Exception.Message)" }; Write-Host "[exit $LASTEXITCODE]" }
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
$work = Join-Path $env:RUNNER_TEMP ("q" + (Get-Random)); New-Item -ItemType Directory $work | Out-Null; Set-Location $work
kdeps new my-agent | Out-Null; Set-Location my-agent
$exe = (Get-Command kdeps).Source
$p = Start-Process -FilePath $exe -ArgumentList 'run','--dev' -RedirectStandardOutput "$work\run.log" -RedirectStandardError "$work\run.err" -PassThru -NoNewWindow
$i = 0; while ($i -lt 180) { if (Select-String -Path "$work\run.log","$work\run.err" -Pattern 'Server ready' -Quiet -ErrorAction SilentlyContinue) { break }; Start-Sleep 1; $i++ }
'{"q":"Hello!"}' | curl.exe -s -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" --data-binary '@-'
Stop-Process -Id $p.Id; Start-Sleep 3; Set-Location $work
Say "upgrade while the model server of the last run is still there"
$env:KDEPS_YES = '1'
Try-It 'kdeps upgrade --self --target-version 3.47.0'
Try-It 'kdeps upgrade --self --target-version 3.47.0'
Say "uninstall as written"
Try-It 'Remove-Item "$env:USERPROFILE\.local\bin\kdeps.exe"'
Try-It 'rm -r ~/.kdeps'
Say "the command that the page will give"
Try-It 'Get-Process kdeps | Format-Table Id,Name,Path'
Try-It 'Stop-Process -Name kdeps'
Start-Sleep 2
Try-It 'Get-Process python*,kdeps* | Format-Table Id,Name'
Try-It 'Remove-Item "$env:USERPROFILE\.local\bin\kdeps.exe"'
Try-It 'Remove-Item "$env:USERPROFILE\.local\bin\.kdeps.exe.old"'
Try-It 'rm -r ~/.kdeps'
Try-It 'Get-ChildItem -Force "$env:USERPROFILE\.local\bin"'
Try-It 'Test-Path ~/.kdeps'
Say "PATH"
Try-It @'
$dir = "$env:USERPROFILE\.local\bin"
$rest = [Environment]::GetEnvironmentVariable('Path', 'User') -split ';' | Where-Object { $_ -and $_ -ne $dir }
[Environment]::SetEnvironmentVariable('Path', ($rest -join ';'), 'User')
'@
Write-Host "user PATH at the end: $([Environment]::GetEnvironmentVariable('Path','User'))"
