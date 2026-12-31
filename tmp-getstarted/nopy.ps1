param($Bin)
$ErrorActionPreference = "Continue"; $ProgressPreference = "SilentlyContinue"
$py = Split-Path (Get-Command python).Source
$w = "$env:RUNNER_TEMP\w$(Get-Random)"; $null = mkdir "$w\bin","$w\stub3","$w\stub"
# The alias of the Microsoft Store: it prints one line and ends with 9009.
powershell -NoProfile -Command "Add-Type -OutputType ConsoleApplication -OutputAssembly '$w\stub\python3.exe' -TypeDefinition 'public class P{public static int Main(){System.Console.Error.WriteLine(\`"Python was not found; run without arguments to install from the Microsoft Store\`");return 9009;}}'"
Copy-Item "$w\stub\python3.exe" "$w\stub\python.exe"; Copy-Item "$w\stub\python3.exe" "$w\stub3\python3.exe"
if ($Bin -eq "released") { & ([scriptblock]::Create((irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1))) -BinDir "$w\bin" } else { Copy-Item $Bin "$w\bin\kdeps.exe" }
$sys = "$w\bin;$env:SystemRoot\System32;$env:SystemRoot;$env:SystemRoot\System32\WindowsPowerShell\v1.0"
function Post($q) { $t = kdeps config --token; $q | curl.exe -sS -m 300 -w "\n[http %{http_code} in %{time_total}s]\n" -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $t" -H "Content-Type: application/json" --data-binary "@-" }
foreach ($case in "installed","missing") {
  "=== python $case"
  if ($case -eq "installed") { $env:Path = "$w\stub3;$py;$sys" } else { $env:Path = "$w\stub;$sys" }
  python3 --version; "python3 exit $LASTEXITCODE"; python --version; "python exit $LASTEXITCODE"
  $env:USERPROFILE = "$w\$case"; $null = mkdir $env:USERPROFILE; Set-Location $env:USERPROFILE
  kdeps doctor
  kdeps new my-agent | Out-Null; Set-Location my-agent
  $p = Start-Process kdeps -ArgumentList "run","--dev" -RedirectStandardOutput "$w\$case.out" -RedirectStandardError "$w\$case.err" -PassThru -WindowStyle Hidden
  Start-Sleep 45; Get-Content "$w\$case.out","$w\$case.err" -Encoding UTF8 -Tail 40
  Post '{"q":"Hello!"}'
  if ($case -eq "missing") { kdeps model llama3.2; Start-Sleep 4; Post '{"q":"What is the capital of France? One word."}'; Get-Content "$w\$case.err" -Encoding UTF8 -Tail 25 }
  Stop-Process -Name kdeps -Force; Start-Sleep 3
}
exit 0
