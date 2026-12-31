$ErrorActionPreference = "Continue"; $ProgressPreference = "SilentlyContinue"
$PSVersionTable.PSVersion.ToString(); (Get-CimInstance Win32_OperatingSystem).Caption
$sh = (Get-Process -Id $PID).Path
function Say($m) { "`n=== $m [$(Get-Date -Format T)]" }
# A new terminal takes PATH from the registry.
function Fresh { $env:Path = [Environment]::GetEnvironmentVariable("Path","Machine") + ";" + [Environment]::GetEnvironmentVariable("Path","User") }
function Up { foreach ($i in 1..120) { curl.exe -s -o NUL http://localhost:16395/; if ($LASTEXITCODE -eq 0) { "up after $i tries"; return }; Start-Sleep 1 }; "NOT UP" }
function Post($body, $tok) {
  $a = @("-sS","-m","900","-w","\n[http %{http_code} in %{time_total}s]\n","-X","POST","http://localhost:16395/api/v1/chat","-H","Content-Type: application/json","--data-binary","@-")
  if ($tok) { $a += @("-H","Authorization: Bearer $tok") }
  $body | curl.exe @a
}
function Serve($dir, $cmd, $log) { Start-Process $sh -ArgumentList "-NoProfile","-Command","cd '$dir'; $cmd" -RedirectStandardOutput "$log.out" -RedirectStandardError "$log.err" -PassThru -WindowStyle Hidden }
function Stop-All { Stop-Process -Name kdeps -Force; Start-Sleep 3; Get-Process | Where-Object { $_.Path -like "*\.kdeps\*" -or $_.Name -like "*llama*" } | Select-Object Name,Path | Format-List | Out-String }
function Show($log) { foreach ($e in "out","err") { "--- $e"; Get-Content "$log.$e" -Tail 80 -Encoding UTF8 } }
Set-Location $env:USERPROFILE
Say "install"
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
Fresh; Say "new terminal"; (Get-Command kdeps).Source; kdeps --version
Say "step 2"; kdeps install chatgpt-clone; "exit $LASTEXITCODE"
$null = Serve $env:USERPROFILE "kdeps run chatgpt-clone --dev" "$env:TEMP\run2"
Up; curl.exe -s http://localhost:16395/ | Select-String "<title>"
Post '{"message":"What is the capital of France? One word."}'
Post '{"message":"And of Spain?"}'
Say "server output"; Show "$env:TEMP\run2"
Say "stop"; Stop-All
Say "step 3"; kdeps new my-agent; "exit $LASTEXITCODE"
$null = Serve "$env:USERPROFILE\my-agent" "kdeps run --dev" "$env:TEMP\run3"
Up; curl.exe -s http://localhost:16395/ | Select-String "<title>"
$tok = kdeps config --token; "token length $($tok.Length)"
Post '{"q":"Hello!"}' $tok
Say "switch model"; Push-Location my-agent; kdeps model llama3.2; "exit $LASTEXITCODE"; Pop-Location; Start-Sleep 4
Post '{"q":"What is the capital of France? One word."}' $tok
Say "server output"; Show "$env:TEMP\run3"
Say "stop"; Stop-All
exit 0
