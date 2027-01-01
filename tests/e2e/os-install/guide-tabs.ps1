# Temporary: runs the exact text of each PowerShell block of the guide pages
# against a server that records what arrived.
function Say($m) { Write-Host "`n===== $m =====" }
function Try-It([string]$c) { Write-Host "`n> $c"; $global:LASTEXITCODE = 0
  try { Invoke-Expression $c | Out-Host } catch { Write-Host "[error] $($_.Exception.Message)" }; Write-Host "[exit $LASTEXITCODE]" }
$repo = (Get-Location).Path
$docs = "$repo\docs\v2"
function Get-Blocks([string]$page, [string]$open) {
  $text = [IO.File]::ReadAllText("$docs\$page") -replace "`r", ""
  $rx = [regex]('(?ms)^```' + [regex]::Escape($open) + '\n(.*?)^```')
  $rx.Matches($text) | ForEach-Object { $_.Groups[1].Value.TrimEnd() }
}
Say "system"; $PSVersionTable.PSVersion.ToString()
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
$exe = (Get-Command kdeps).Source
$root = Join-Path $env:RUNNER_TEMP ("t" + (Get-Random)); New-Item -ItemType Directory $root | Out-Null
Set-Location $root; kdeps new my-agent | Out-Null; Set-Location my-agent
# one start, so that `kdeps config --token` has a token
$p = Start-Process -FilePath $exe -ArgumentList 'run','--dev' -RedirectStandardOutput "$root\run.log" -RedirectStandardError "$root\run.err" -PassThru -NoNewWindow
$i = 0; while ($i -lt 240) { if (Select-String -Path "$root\run.log","$root\run.err" -Pattern 'Server ready|Ready!' -Quiet -ErrorAction SilentlyContinue) { break }; Start-Sleep 1; $i++ }
Get-Process kdeps -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 3
Say "token length"; (kdeps config --token).Length
$log = "$root\echo.log"
$srv = Start-Process python -ArgumentList "$repo\tests\e2e\os-install\echo.py",$log -PassThru -NoNewWindow
Start-Sleep 3
Set-Content example.csv "id,total`n1,2"; Set-Content contract.docx "x"; Set-Content invoice.pdf "x"; Set-Content invoices.zip "x"; Set-Content photo.jpg "x"; Set-Content report.pdf "x"; Set-Content notes.txt "x"
$skip = '^(kdeps run|kdeps worker|docker run|psql )'
$pages = 'workflow\call-your-agent.md','workflow\ask-tables.md','workflow\data-files.md','workflow\databases.md','workflow\lists.md','workflow\websites.md','workflow\office-files.md','workflow\pdf.md','workflow\zip-and-email.md','workflow\resources\transcribe.md','workflow\file-servers.md','workflow\letters.md','workflow\resources\email.md','workflow\agent-loop\tools.md','workflow\agent-loop\subagent.md','deploy\docker.md','examples\index.md'
foreach ($page in $pages) {
  $blocks = @(Get-Blocks $page 'powershell [Windows (PowerShell)]') + @(Get-Blocks $page 'powershell')
  foreach ($b in $blocks) {
    Say $page
    $b = ($b -split "`n" | Where-Object { $_ -notmatch $skip }) -join "`n"
    if ($b.Trim()) { Try-It $b }
  }
}
Say "values set by the blocks"
Get-ChildItem Env: | Where-Object { $_.Name -match 'AGENT_TOKEN|KDEPS_|EMAIL_SAVE_TO|FILE_SERVER_URL' } | ForEach-Object { "$($_.Name) length $($_.Value.Length) starts $($_.Value.Substring(0, [Math]::Min(12, $_.Value.Length)))" }
"SESSION=$SESSION"; "TOKEN length $($TOKEN.Length)"
Get-ChildItem test-server -Recurse | Format-Table FullName | Out-Host
Get-ChildItem $HOME\.kdeps\models | Format-Table Name, Length | Out-Host

Say "rules of the examples table, on commands of example pages"
Try-It 'mkdir -p envdemo/components/translator'
Try-It 'mkdir -p envdemo/components/summarizer'
Try-It 'mkdir envdemo/resources'
Get-ChildItem envdemo -Recurse | Format-Table FullName | Out-Host
Try-It @'
curl.exe -X POST http://localhost:16395/api/v1/vision `
  -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN" `
  -F "q=What is in this picture?" `
  -F "file=@./photo.jpg"
'@
Try-It @'
'{"username": "admin", "password": "secret"}' | curl.exe -c cookies.txt -X POST http://localhost:16395/api/v1/login `
  -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN" `
  -H "Content-Type: application/json" --data-binary '@-'
'@
Try-It @'
curl.exe -b cookies.txt http://localhost:16395/api/v1/session `
  -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN"
'@
Try-It @'
'{"data": "{\"a\": 1, \"b\": [2, 3]}", "operation": "convert"}' | curl.exe -X POST http://localhost:16396/format `
  -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN" `
  -H "Content-Type: application/json" --data-binary '@-'
'@
Try-It 'curl.exe "http://localhost:16395/report?since=2024-03-01" -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN"'
Say "the forms that the pages now avoid, to show that they fail"
Try-It 'curl -X POST http://localhost:16395/old-form -H "Content-Type: application/json" -d ''{"q": "Hello"}'''
Try-It 'curl.exe -s -X POST http://localhost:16395/old-form-exe -H "Content-Type: application/json" -d ''{"q": "Hello"}'''
Try-It 'export KDEPS_API_AUTH_TOKEN=dev-token'
Try-It 'cd . && echo and-works'
Say "what the server got"
Get-Content $log
Stop-Process -Id $srv.Id -Force
