# Temporary: the PowerShell commands of the Windows troubleshooting entries.
function Say($m) { Write-Host "`n===== $m =====" }
$build = (Resolve-Path .\kdeps.exe).Path
Say "PowerShell $($PSVersionTable.PSVersion)"
Say "1. kdeps not on PATH: the message, then the PATH command of the page"
$bin = "$env:USERPROFILE\.local\bin"; New-Item -ItemType Directory -Force $bin | Out-Null; Copy-Item $build "$bin\kdeps.exe" -Force
try { kdeps --version } catch { Write-Host "[message] $($_.Exception.Message)" }
$before = [Environment]::GetEnvironmentVariable('Path', 'User')
if ($before -match '\.local\\bin') { Write-Host '(the folder is on the user PATH from the step before)' }
$dir = "$env:USERPROFILE\.local\bin"
$old = [Environment]::GetEnvironmentVariable('Path', 'User')
[Environment]::SetEnvironmentVariable('Path', ($old.TrimEnd(';') + ";$dir"), 'User')
Write-Host "user PATH before: $before"; Write-Host "user PATH after : $([Environment]::GetEnvironmentVariable('Path','User'))"
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
Write-Host "(new terminal)"; kdeps --version
Say "2. curl with headers, as on a bash page"
try { curl -X POST http://localhost:9 -H "Content-Type: application/json" -d '{"q":"Hello!"}' } catch { Write-Host "[message] $($_.Exception.Message)" }
Say "3. .env files"
$work = Join-Path $env:RUNNER_TEMP ("e" + (Get-Random)); New-Item -ItemType Directory $work | Out-Null; Set-Location $work
kdeps new my-agent | Out-Null; Set-Location my-agent
Add-Content resources/response.yaml "    seen: `"{{ env('MY_VALUE') }}`""
Get-Content resources/response.yaml | Out-Host
function Try-Env([string]$how) {
  $bytes = [System.IO.File]::ReadAllBytes("$PWD\.env"); $head = ($bytes[0..3] | ForEach-Object { $_.ToString('X2') }) -join ' '
  Write-Host "`n--- $how (first bytes: $head)"
  foreach ($exe in @("$env:USERPROFILE\.local\bin\kdeps.exe", $env:OLD_KDEPS)) {
    if (-not $exe) { continue }
    $out = cmd /c "`"$exe`" validate 2>&1" | Out-String
    $v = & $exe --version
    $warn = if ($out -match 'could not read .env') { 'could not read .env' } elseif ($out -match 'MY_VALUE') { 'MY_VALUE is missing' } else { 'reads it' }
    Write-Host "$v : $warn"
  }
  Remove-Item .env
}
echo "MY_VALUE=abc" > .env; Try-Env 'echo "MY_VALUE=abc" > .env'
Set-Content .env 'MY_VALUE=abc' -Encoding ascii; Try-Env "Set-Content .env 'MY_VALUE=abc' -Encoding ascii"
Set-Content .env 'MY_VALUE=abc' -Encoding UTF8; Try-Env "Set-Content .env 'MY_VALUE=abc' -Encoding UTF8"
"MY_VALUE=abc" | Out-File .env; Try-Env '"MY_VALUE=abc" | Out-File .env'
