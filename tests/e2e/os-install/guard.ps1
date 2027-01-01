# Temporary experiment: upgrade and uninstall on Windows while a model guard runs.
function Say($m) { Write-Host "`n===== $m =====" }
function Try-It([string]$c) { Write-Host "`n> $c"; $global:LASTEXITCODE = 0
  try { Invoke-Expression $c | Out-Host } catch { Write-Host "[error] $($_.Exception.Message)" }; Write-Host "[exit $LASTEXITCODE]" }
function Left { Get-CimInstance Win32_Process | Where-Object { $_.Name -match 'kdeps|python' } }
function Show { Left | ForEach-Object { Write-Host ("{0} parent={1} {2}" -f $_.ProcessId, $_.ParentProcessId, $_.CommandLine.Substring(0, [Math]::Min(110, $_.CommandLine.Length))) } }
$build = (Resolve-Path .\kdeps.exe).Path
$bin = "$env:USERPROFILE\.local\bin"; New-Item -ItemType Directory -Force $bin | Out-Null
Copy-Item $build "$bin\kdeps.exe"; $env:Path = "$bin;$env:Path"
$work = Join-Path $env:RUNNER_TEMP ("q" + (Get-Random)); New-Item -ItemType Directory $work | Out-Null; Set-Location $work
kdeps new my-agent | Out-Null; Set-Location my-agent
$env:KDEPS_YES = '1'
function Ask { '{"q":"Hello!"}' | curl.exe -s -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" --data-binary '@-'; Write-Host "" }
function Run-Agent([string]$exe) {
  Remove-Item "$work\run.log","$work\run.err" -ErrorAction SilentlyContinue
  $p = Start-Process -FilePath $exe -ArgumentList 'run','--dev' -RedirectStandardOutput "$work\run.log" -RedirectStandardError "$work\run.err" -PassThru -NoNewWindow
  $i = 0; while ($i -lt 180) { if (Select-String -Path "$work\run.log","$work\run.err" -Pattern 'Server ready' -Quiet -ErrorAction SilentlyContinue) { break }; Start-Sleep 1; $i++ }
  Write-Host "ready after $i s"
  if ($i -ge 180) { Get-Content "$work\run.log","$work\run.err" -Tail 30 | Out-Host }
  Ask | Out-Host
  return $p
}
function Stop-All { Left | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }; Start-Sleep 2 }

Say "B. this build: three upgrades while an agent of the first version runs"
Copy-Item $build "$bin\kdeps.exe" -Force
$p = Run-Agent "$bin\kdeps.exe"; Show
Try-It 'kdeps upgrade --self --target-version 3.47.0'; Try-It 'kdeps --version'
Write-Host "(this build again, in place of a release that has the change)"; Copy-Item $build "$bin\kdeps.exe" -Force
Try-It 'kdeps upgrade --self --target-version 3.46.0'; Try-It 'kdeps --version'
Copy-Item $build "$bin\kdeps.exe" -Force
Try-It 'kdeps upgrade --self --target-version 3.47.0'; Try-It 'kdeps --version'
Get-ChildItem -Force $bin | Format-Table Name,Length | Out-Host
Write-Host "the agent still answers:"; Ask | Out-Host; Show
Copy-Item $build "$bin\kdeps.exe" -Force

Say "C. kdeps model --stop while the agent runs"
Try-It 'kdeps model --stop'
Write-Host "the agent still answers:"; Ask | Out-Host
Say "C2. the agent is stopped hard, then kdeps model --stop at once, then the uninstall"
Stop-Process -Id $p.Id -Force -ErrorAction SilentlyContinue
Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -match 'kdeps.* run ' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
Show
Try-It 'kdeps model --stop'
Show
Try-It 'kdeps --version'
Get-ChildItem -Force $bin | Format-Table Name,Length | Out-Host
Set-Location $work
Try-It 'Remove-Item "$env:USERPROFILE\.local\bin\kdeps.exe"'
Try-It 'Remove-Item -Force "$env:USERPROFILE\.local\bin\.kdeps.exe.*"'
Try-It 'rm -r ~/.kdeps'
Try-It 'Get-ChildItem -Force "$env:USERPROFILE\.local\bin"'; Try-It 'Test-Path ~/.kdeps'

Say "D. Scoop: uninstall right after a hard stop, without and with kdeps model --stop"
$env:Path = ($env:Path -split ';' | Where-Object { $_ -ne $bin }) -join ';'
Invoke-RestMethod -Uri https://get.scoop.sh | Invoke-Expression
$env:Path = [Environment]::GetEnvironmentVariable('Path','User') + ';' + $env:Path
Try-It 'scoop bucket add kdeps https://github.com/kdeps/scoop-bucket'
Try-It 'scoop install kdeps'
$app = (Resolve-Path "$env:USERPROFILE\scoop\apps\kdeps\current").Path
Write-Host "(this build in place of the release, in $app)"; Copy-Item $build "$app\kdeps.exe" -Force
Set-Location "$work\my-agent"
$p = Run-Agent "$app\kdeps.exe"
Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -match 'kdeps.* run' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
Set-Location $work; Show
Try-It 'scoop uninstall kdeps'
Try-It 'kdeps model --stop'
Try-It 'scoop uninstall kdeps'
Try-It 'Get-Command kdeps'
Try-It 'rm -r ~/.kdeps'; Try-It 'Test-Path ~/.kdeps'

Say "A. 3.47.0 as it is: two upgrades while an agent runs"
New-Item -ItemType Directory -Force $bin | Out-Null; Copy-Item $build "$bin\kdeps.exe" -Force; $env:Path = "$bin;$env:Path"
Set-Location "$work\my-agent"
Try-It 'kdeps upgrade --self --target-version 3.47.0'; Try-It 'kdeps --version'
$p = Run-Agent "$bin\kdeps.exe"; Show
Try-It 'kdeps upgrade --self --target-version 3.48.0'; Try-It 'kdeps --version'
Try-It 'kdeps upgrade --self --target-version 3.47.0'; Try-It 'kdeps --version'
Get-ChildItem -Force $bin | Format-Table Name,Length | Out-Host
Stop-All; Remove-Item -Force "$bin\.kdeps.exe.*"

