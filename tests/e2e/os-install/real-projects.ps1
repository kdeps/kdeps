# Temporary: follows guide pages in PowerShell against the project of each page.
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
function Get-Tabs([string]$page) { Get-Blocks $page 'powershell [Windows (PowerShell)]' }
Say "system"; $PSVersionTable.PSVersion.ToString()
irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
$exe = (Get-Command kdeps).Source
$root = Join-Path $env:RUNNER_TEMP ("t" + (Get-Random)); New-Item -ItemType Directory $root | Out-Null
$script:n = 0
function Start-Bg([string[]]$a, [string]$pattern, [int]$max = 240) {
  $script:n++; $script:out = "$root\bg$($script:n).log"; $script:err = "$root\bg$($script:n).err"
  $p = Start-Process -FilePath $exe -ArgumentList $a -RedirectStandardOutput $script:out -RedirectStandardError $script:err -PassThru -NoNewWindow
  $i = 0; while ($i -lt $max) { if (Select-String -Path $script:out,$script:err -Pattern $pattern -Quiet -ErrorAction SilentlyContinue) { break }; if ($p.HasExited) { break }; Start-Sleep 1; $i++ }
  Write-Host "ready after about $i s (exited: $($p.HasExited))"
}
function Show-Log { Get-Content $script:out,$script:err -ErrorAction SilentlyContinue | Select-Object -Last 25 | Out-Host }
function Stop-Agent { Get-Process kdeps -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 3 }

# ---------- Call your agent
Say "call-your-agent: kdeps new my-agent, the token tab, kdeps run"
Set-Location $root; kdeps new my-agent | Out-Null; Set-Location my-agent
$tabs = @(Get-Tabs 'workflow\call-your-agent.md')
. ([scriptblock]::Create($tabs[0])); Write-Host "> $($tabs[0])"; "AGENT_TOKEN length $($env:AGENT_TOKEN.Length)"
Start-Bg @('run') 'Server ready|Ready!'
Show-Log
if (-not (Get-Process kdeps -ErrorAction SilentlyContinue)) { Say "kdeps run ended; second try with a terminal-free start of run --dev"; Start-Bg @('run','--dev') 'Server ready|Ready!'; Show-Log }
foreach ($b in (Get-Blocks 'workflow\call-your-agent.md' 'powershell')) { Say "call-your-agent: PowerShell section"; Try-It $b }
Say "call-your-agent: session tab (without the ...)"
Try-It (($tabs[1] -replace ' \.\.\.$', ' -H "Authorization: Bearer $env:AGENT_TOKEN"'))
Say "call-your-agent: a wrong token, to see that the token is checked"
Try-It 'curl.exe -s -o NUL -w "%{http_code}" http://localhost:16395/api/v1/chat -H "Authorization: Bearer wrong"'
Stop-Agent

# ---------- Databases, SQLite
Say "databases: project of the page"
Set-Location $root
$t = [IO.File]::ReadAllText("$docs\workflow\databases.md"); $t = $t.Substring(0, $t.IndexOf('## Change a part of a row'))
[IO.File]::WriteAllText("$root\db-page.md", $t)
python "$repo\tests\e2e\realmodel\page_project.py" "$root\db-page.md" orders; Set-Location orders
Try-It 'kdeps validate'
Try-It 'kdeps test'
Start-Bg @('run','--dev') 'Server ready|Ready!'
$dbtabs = @(Get-Tabs 'workflow\databases.md')
Say "databases: tab"; Try-It $dbtabs[0]
Try-It 'curl.exe -s http://localhost:16395/orders -H "Authorization: Bearer $(kdeps config --token)"'
Get-ChildItem data | Format-Table Name, Length | Out-Host
Stop-Agent

# ---------- Databases, PostgreSQL of the runner
Say "databases: PostgreSQL"
$svc = Get-Service postgresql* | Select-Object -First 1; $svc | Format-Table Name, Status | Out-Host
Set-Service $svc.Name -StartupType Manual; Start-Service $svc.Name; Start-Sleep 5
$env:Path = "$env:PGBIN;$env:Path"
$pg = $dbtabs[1] -replace 'user:password@db\.example\.com/orders', 'postgres:root@localhost/postgres'
Say "databases: the tab, with the setup file of the page as it is"
Try-It $pg
"variable length $($env:KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION.Length)"
Say "databases: with SERIAL PRIMARY KEY, as the page says"
(Get-Content db\001-orders.sql) -replace 'INTEGER PRIMARY KEY', 'SERIAL PRIMARY KEY' | Set-Content pg1.sql
Try-It 'psql "$env:KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION" -f pg1.sql'
Say "databases: with SERIAL and TIMESTAMP"
(Get-Content pg1.sql) -replace 'DATETIME', 'TIMESTAMP' | Set-Content pg2.sql
Try-It 'psql "$env:KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION" -f pg2.sql'
Try-It 'kdeps validate'
Start-Bg @('run','--dev') 'Server ready|Ready!'
Try-It $dbtabs[0]
Try-It 'curl.exe -s http://localhost:16395/orders/1 -H "Authorization: Bearer $(kdeps config --token)"'
Try-It 'psql "$env:KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION" -c "SELECT * FROM orders"'
Show-Log
Stop-Agent
Remove-Item Env:KDEPS_SQL_CONNECTIONS_MAIN_CONNECTION

# ---------- File upload example, by the rules of the examples index
Say "examples/file-upload by the table of the examples index"
Set-Location "$repo\examples\file-upload"
Set-Content report.pdf "%PDF-1.4 test"; Set-Content notes.txt "a note"
Try-It 'kdeps validate .'
$env:KDEPS_API_AUTH_TOKEN = "dev-token"
Start-Bg @('run','.') 'Server ready|Ready!'
Try-It @'
curl.exe -X POST http://localhost:16395/api/v1/upload `
  -H "Authorization: Bearer $env:KDEPS_API_AUTH_TOKEN" `
  -F "file=@./report.pdf" `
  -F "file=@./notes.txt"
'@
Stop-Agent
Remove-Item Env:KDEPS_API_AUTH_TOKEN

# ---------- kdeps worker
Say "subagent: the worker tab"
Set-Location $root
$w = @(Get-Tabs 'workflow\agent-loop\subagent.md')[0] -replace '"\.\.\."', '"0123456789abcdef0123456789abcdef"'
$lines = $w -split "`n"
. ([scriptblock]::Create($lines[0])); Write-Host "> $($lines[0])"; "KDEPS_WORKER_KEY length $($env:KDEPS_WORKER_KEY.Length)"
$wa = (($lines[1] -replace '#.*$', '').Trim() -split '\s+') | Select-Object -Skip 1
Write-Host "> kdeps $($wa -join ' ')"
Start-Bg $wa 'listen|8200|worker' 30
Start-Sleep 3; Show-Log
Try-It '(Test-NetConnection localhost -Port 8200 -WarningAction SilentlyContinue).TcpTestSucceeded'
Try-It 'curl.exe -s -w " %{http_code}" -X POST http://localhost:8200/v1/tasks'
Try-It 'curl.exe -s -w " %{http_code}" -X POST -H "Authorization: Bearer $env:KDEPS_WORKER_KEY" http://localhost:8200/v1/tasks'
Stop-Agent

# ---------- docker lines: what PowerShell hands to a program named docker
Say "deploy/docker: arguments and variable that docker gets"
$shim = "$root\shim"; New-Item -ItemType Directory $shim | Out-Null
Set-Content "$shim\main.go" @'
package main

import (
	"fmt"
	"os"
)

func main() {
	for i, a := range os.Args[1:] {
		fmt.Printf("arg %d: [%s]\n", i+1, a)
	}
	fmt.Printf("KDEPS_API_AUTH_TOKEN length in docker: %d\n", len(os.Getenv("KDEPS_API_AUTH_TOKEN")))
}
'@
Set-Content "$shim\go.mod" "module shim`n`ngo 1.21"
Push-Location $shim; go build -o docker.exe .; Pop-Location
$env:Path = "$shim;$env:Path"
Set-Location "$root\my-agent"
foreach ($page in 'deploy\docker.md') {
  foreach ($b in (Get-Tabs $page)) { if ($b -match 'docker') { Try-It $b } }
}
foreach ($b in (Get-Blocks 'deploy\docker.md' 'bash')) { if ($b -match '^docker|\ndocker') { Say "deploy/docker: bash block with docker, as it is"; Try-It $b } }
