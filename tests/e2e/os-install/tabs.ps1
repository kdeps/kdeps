# Runs the exact text of each "Windows (PowerShell)" tab of the pages.
function Say($m) { Write-Host "`n===== $m =====" }
function Try-It([string]$c) { Write-Host "`n> $c"; $global:LASTEXITCODE = 0
  try { Invoke-Expression $c | Out-Host } catch { Write-Host "[error] $($_.Exception.Message)" }; Write-Host "[exit $LASTEXITCODE]" }
$repo = (Get-Location).Path
$docs = "$repo\docs\v2"
$build = "$repo\tests\e2e\realmodel\page_project.py"
function Get-Blocks([string]$page, [string]$open) {
  $text = [IO.File]::ReadAllText("$docs\$page") -replace "`r", ""
  $rx = [regex]('(?ms)^```' + [regex]::Escape($open) + '\n(.*?)^```')
  $rx.Matches($text) | ForEach-Object { $_.Groups[1].Value.TrimEnd() }
}
function Get-Tabs([string]$page) { Get-Blocks $page 'powershell [Windows (PowerShell)]' }
Say "system"; $PSVersionTable.PSVersion.ToString()
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
$exe = (Get-Command kdeps).Source
$root = Join-Path $env:RUNNER_TEMP ("t" + (Get-Random)); New-Item -ItemType Directory $root | Out-Null
function Start-Agent([string[]]$a) {
  Remove-Item "$root\run.log","$root\run.err" -ErrorAction SilentlyContinue
  $p = Start-Process -FilePath $exe -ArgumentList $a -RedirectStandardOutput "$root\run.log" -RedirectStandardError "$root\run.err" -PassThru -NoNewWindow
  $i = 0; while ($i -lt 240) { if (Select-String -Path "$root\run.log","$root\run.err" -Pattern 'Server ready|Ready!' -Quiet -ErrorAction SilentlyContinue) { break }; if ($p.HasExited) { break }; Start-Sleep 1; $i++ }
  Write-Host "ready after about $i s (exited: $($p.HasExited))"
}
function Stop-Agent { Get-Process kdeps -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 3 }

foreach ($t in 'page-summary','ticket-desk','news-digest','notes-helper','telegram-bot') {
  Say "${t}: the first block of the page (folders)"
  Set-Location $root; New-Item -ItemType Directory "mk-$t" | Out-Null; Set-Location "mk-$t"
  $first = @(Get-Blocks "tutorials\$t.md" 'bash')[0]
  Try-It $first
  Get-ChildItem | Format-Table Name | Out-Host

  Say "${t}: project of the page"
  Set-Location $root; python $build "$docs\tutorials\$t.md" "p-$t"; Set-Location "p-$t"
  $tabs = @(Get-Tabs "tutorials\$t.md")
  Write-Host "$($tabs.Count) PowerShell tabs"
  $hasChat = Select-String -Path resources\*.yaml -Pattern '^chat:' -Quiet
  if ($hasChat) { kdeps model pybot | Out-Null }
  foreach ($b in $tabs) { if ($b -notmatch 'curl\.exe') { Say "${t}: tab without curl"; Try-It $b; Try-It 'Get-ChildItem harness | Measure-Object | Select-Object Count'; Try-It 'kdeps validate' } }
  if ($t -eq 'telegram-bot') {
    Set-Content .env "TELEGRAM_BOT_TOKEN=1234567890:AAHfake"
    $bash = (Get-Blocks "tutorials\$t.md" 'bash') | Where-Object { $_ -match '--event' }
    $json = [regex]::Match($bash, "'(.*)'").Groups[1].Value
    Set-Content event.json $json; Get-Content event.json | Out-Host
    foreach ($b in (Get-Blocks "tutorials\$t.md" 'powershell')) { Say "${t}: plain powershell block"; Try-It $b }
    continue
  }
  if (-not ($tabs | Where-Object { $_ -match 'curl\.exe' })) { continue }
  Start-Agent @('run','--dev')
  foreach ($b in $tabs) { if ($b -match 'curl\.exe') { Say "${t}: tab"; Try-It $b } }
  Stop-Agent
}

Say "other pages, against a new project with --instrument=prices"
Set-Location $root; kdeps new my-agent | Out-Null; Set-Location my-agent
Start-Agent @('run','--dev','--instrument=prices')
foreach ($page in 'workflow\quickstart.md','workflow\debug.md','workflow\watch.md','workflow\answer-from-documents.md') {
  foreach ($b in (Get-Tabs $page)) {
    Say "${page}"
    $b = ($b -split "`n" | Where-Object { $_ -notmatch '^(irm |scoop |kdeps run --dev)' }) -join "`n"
    if ($b.Trim()) { Try-It $b }
  }
}
Stop-Agent
