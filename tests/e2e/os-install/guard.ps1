# Temporary experiment: what stays after a kdeps server is stopped on Windows.
function Say($m) { Write-Host "`n===== $m =====" }
function Left { Get-CimInstance Win32_Process | Where-Object { $_.Name -match 'kdeps|python' } }
function Show { Left | ForEach-Object { Write-Host ("{0} parent={1} {2}" -f $_.ProcessId, $_.ParentProcessId, $_.CommandLine) } }
$bin = "$env:USERPROFILE\.local\bin"; New-Item -ItemType Directory -Force $bin | Out-Null
Copy-Item .\kdeps.exe "$bin\kdeps.exe"; $env:Path = "$bin;$env:Path"
$work = Join-Path $env:RUNNER_TEMP ("q" + (Get-Random)); New-Item -ItemType Directory $work | Out-Null; Set-Location $work
kdeps --version
kdeps new my-agent | Out-Null; Set-Location my-agent
function Run-Agent([string]$mode) {
  Remove-Item "$work\run.log","$work\run.err" -ErrorAction SilentlyContinue
  $p = Start-Process -FilePath "$bin\kdeps.exe" -ArgumentList $mode -RedirectStandardOutput "$work\run.log" -RedirectStandardError "$work\run.err" -PassThru -NoNewWindow
  $i = 0; while ($i -lt 180) { if (Select-String -Path "$work\run.log","$work\run.err" -Pattern 'Server ready' -Quiet -ErrorAction SilentlyContinue) { break }; Start-Sleep 1; $i++ }
  Write-Host "ready after $i s"
  '{"q":"Hello!"}' | curl.exe -s -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" --data-binary '@-'
  Write-Host ""
  return $p
}
foreach ($mode in @('run --dev', 'run')) {
  Say "kdeps $mode, while it runs"
  $p = Run-Agent $mode; Show
  Say "hard stop of $($p.Id)"
  Stop-Process -Id $p.Id -Force
  foreach ($t in 1..8) { Start-Sleep 5; Write-Host "--- $($t*5) s after the stop"; Show }
  Get-ChildItem -Recurse -Force "$env:USERPROFILE\.kdeps" -Include *.port,*.log | ForEach-Object { Write-Host $_.FullName }
  Left | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; Start-Sleep 2
}
Say "guard log"
Get-ChildItem -Recurse -Force "$env:USERPROFILE\.kdeps" -Include *.log | ForEach-Object { Write-Host $_.FullName; Get-Content $_.FullName -Tail 20 }
