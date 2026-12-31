# Follows the commands of the five tutorials in the shell that runs this file.
function Say($m) { Write-Host "`n===== $m =====" }
function Try-It([string]$c) { Write-Host "`n> $c"; $global:LASTEXITCODE = 0
  try { Invoke-Expression $c | Out-Host } catch { Write-Host "[error] $($_.Exception.Message)" }; Write-Host "[exit $LASTEXITCODE]" }
$repo = (Get-Location).Path
$pages = "$repo\docs\v2\tutorials"
$build = "$repo\tests\e2e\realmodel\page_project.py"
Say "system"; $PSVersionTable.PSVersion.ToString()
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
$exe = (Get-Command kdeps).Source
$root = Join-Path $env:RUNNER_TEMP ("t" + (Get-Random)); New-Item -ItemType Directory $root | Out-Null
$script:srv = $null
function Start-Agent([string[]]$a, [int]$wait = 240, [string]$pattern = 'Server ready|Ready!') {
  Remove-Item "$root\run.log","$root\run.err" -ErrorAction SilentlyContinue
  $script:srv = Start-Process -FilePath $exe -ArgumentList $a -RedirectStandardOutput "$root\run.log" -RedirectStandardError "$root\run.err" -PassThru -NoNewWindow
  $i = 0; while ($i -lt $wait) { if (Select-String -Path "$root\run.log","$root\run.err" -Pattern $pattern -Quiet -ErrorAction SilentlyContinue) { break }; if ($script:srv.HasExited) { break }; Start-Sleep 1; $i++ }
  Write-Host "ready after about $i s (exited: $($script:srv.HasExited))"
  Get-Content "$root\run.log","$root\run.err" -ErrorAction SilentlyContinue | Where-Object { $_ -notmatch 'INFO\]|actionID:|duration_ms|^  name:' } | Select-Object -Last 30 | Out-Host
}
function Stop-Agent { Get-Process kdeps -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 3 }

Say "mkdir with two names"
Set-Location $root; New-Item -ItemType Directory mk | Out-Null; Set-Location mk
Try-It 'mkdir resources notes'
Try-It 'mkdir resources, notes'
Get-ChildItem | Format-Table Name | Out-Host

# ---------- page summarizer ----------
Say "page-summary: project as on the page"
Set-Location $root; python $build "$pages\page-summary.md" page-summary; Set-Location page-summary
Try-It 'kdeps validate'; Try-It 'kdeps test'
Say "page-summary: real model llama3.2"
Start-Agent @('run','--dev') 420
Try-It @'
'{"url":"https://kdeps.com/start/why-kdeps"}' | curl.exe -s -m 300 -X POST http://localhost:16395/summary -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" --data-binary '@-'
'@
Say "page-summary: the bash form of the page, as pasted"
Try-It @'
curl -X POST http://localhost:16395/summary `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" -d '{}'
'@
Say "page-summary: empty body, curl.exe"
Try-It @'
'{}' | curl.exe -s -X POST http://localhost:16395/summary -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" --data-binary '@-'
'@
Say "page-summary: curl.exe with -d and no stdin (does the quoting hold?)"
Try-It @'
curl.exe -s -X POST http://localhost:16395/summary -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" -d '{"url":"https://kdeps.com/start/why-kdeps"}'
'@
Stop-Agent
Say "page-summary: files saved with a byte order mark (Set-Content -Encoding UTF8 of 5.1)"
Get-ChildItem -Recurse -Include *.yaml | ForEach-Object { $t = Get-Content $_.FullName; Set-Content -Path $_.FullName -Value $t -Encoding UTF8 }
Try-It 'kdeps validate'; Try-It 'kdeps test'

# ---------- ticket desk ----------
Say "ticket-desk"
Set-Location $root; python $build "$pages\ticket-desk.md" ticket-desk; Set-Location ticket-desk
Try-It 'kdeps validate'; Try-It 'kdeps test'; Try-It 'kdeps model pybot'
Start-Agent @('run','--dev')
Try-It @'
curl.exe -s http://localhost:16395/tickets -H "Authorization: Bearer $(kdeps config --token)"
'@
Try-It @'
'{"message":"The export button gives an error and I cannot send my invoices."}' | curl.exe -s -X POST http://localhost:16395/tickets -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" --data-binary '@-'
'@
Get-ChildItem db -ErrorAction SilentlyContinue | Format-Table Name,Length | Out-Host
Stop-Agent

# ---------- news digest ----------
Say "news-digest, steps 1 and 2"
Set-Location $root; python $build "$pages\news-digest.md" news-digest 2; Set-Location news-digest
Try-It 'kdeps validate'; Try-It 'kdeps model pybot'
Try-It 'kdeps run --tick morning'
Say "news-digest, whole page: test, and the schedule in the background"
Set-Location $root; python $build "$pages\news-digest.md" news-digest-full; Set-Location news-digest-full
Try-It 'kdeps test'
Say ".env written with echo and > (UTF-16 in 5.1)"
Try-It '"EMAIL_ADDRESS=you@example.com" > .env'
Try-It 'Format-Hex .env | Select-Object -First 2'
Try-It 'kdeps validate'
Say ".env written with Set-Content"
Try-It 'Set-Content .env "EMAIL_ADDRESS=you@example.com`nEMAIL_PASSWORD=abcd efgh ijkl mnop"'
Try-It 'kdeps validate'
Try-It 'kdeps model pybot'
Start-Agent @('run') 60
Stop-Agent

# ---------- notes helper ----------
Say "notes-helper"
Set-Location $root; python $build "$pages\notes-helper.md" notes-helper; Set-Location notes-helper
Get-ChildItem -Force | Format-Table Name | Out-Host
Try-It 'kdeps validate'; Try-It 'kdeps test'
Try-It 'cat notes/wifi.md'
Say "notes-helper: the loop of the page in PowerShell"
Try-It @'
mkdir harness
foreach ($name in 'accuracy','autonomy','code','edit-workflow','errors','honesty','internals','narration','output','safety','scope','use-kdeps-tools') {
  Set-Content "harness/$name.yaml" "name: $name`nkind: preamble-section`ndisabled: true"
}
'@
Try-It 'Get-ChildItem harness | Measure-Object | Select-Object Count'
Try-It 'Get-Content harness/code.yaml'
Try-It 'kdeps validate'; Try-It 'kdeps test'
Try-It 'kdeps model pybot'
Start-Agent @('run','--dev')
Try-It @'
'{"user":"ann","question":"What is the wifi password of the office?"}' | curl.exe -s -m 120 -X POST http://localhost:16395/ask -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" --data-binary '@-'
'@
Stop-Agent

# ---------- telegram bot ----------
Say "telegram-bot"
Set-Location $root; python $build "$pages\telegram-bot.md" helpdesk-bot; Set-Location helpdesk-bot
Try-It 'kdeps test'
Set-Content .env "TELEGRAM_BOT_TOKEN=1234567890:AAHfake"
Try-It 'kdeps validate'; Try-It 'kdeps model pybot'
Say "telegram-bot: --event as on the page"
Try-It @'
kdeps run . --event '{"message": {"chat": {"id": 42}, "text": "When are you open?"}}'
'@
Say "telegram-bot: --event with backslashes before the quotes"
Try-It @'
kdeps run . --event '{\"message\": {\"chat\": {\"id\": 42}, \"text\": \"When are you open?\"}}'
'@
Say "telegram-bot: --event from a file"
Set-Content event.json '{"message": {"chat": {"id": 42}, "text": "When are you open?"}}'
Try-It 'kdeps run . --event "@event.json"'
Try-It 'kdeps run . --event @event.json'
Say "telegram-bot: kdeps run"
Start-Agent @('run') 60
Stop-Agent
