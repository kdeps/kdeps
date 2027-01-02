param($K, $D)
$ErrorActionPreference = 'Continue'; $w = "$env:RUNNER_TEMP\w"
# a copy of Python for the driver: winget replaces the one of the runner
$src = Split-Path (Get-Command python).Source; Copy-Item -Recurse $src $env:RUNNER_TEMP\drv; $py = "$env:RUNNER_TEMP\drv\python.exe"
$sys = "$env:SystemRoot\System32;$env:SystemRoot;$env:SystemRoot\System32\WindowsPowerShell\v1.0"
function newpath { $m = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User'); ($m -split ';' | Where-Object { $_ -match 'Windows|WinGet|Pandoc|eSpeak|Tesseract|whisper|Git\\cmd' -and $_ -notmatch 'hostedtool' }) -join ';' }
foreach ($id in 'tesseract-ocr.tesseract','eSpeak-NG.eSpeak-NG','JohnMacFarlane.Pandoc','Gyan.FFmpeg','astral-sh.uv') { winget install --id $id -e --source winget --accept-source-agreements --accept-package-agreements --disable-interactivity | Select-Object -Last 1; "winget $id exit $LASTEXITCODE" }
"--- whisper"; $t = Get-Date
curl.exe -fL -sS -o $HOME\whisper.zip https://github.com/ggml-org/whisper.cpp/releases/latest/download/whisper-bin-x64.zip; "curl exit $LASTEXITCODE"
Expand-Archive $HOME\whisper.zip $HOME\whisper; Get-ChildItem -Recurse $HOME\whisper -Filter whisper-cli.exe | ForEach-Object FullName; Get-ChildItem $HOME\whisper | ForEach-Object Name
New-Item -ItemType Directory -Force $HOME\.kdeps\models | Out-Null
curl.exe -fsSL -o $HOME\.kdeps\models\ggml-base.en.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin; "$([int]((Get-Date)-$t).TotalSeconds) s"
"===== 3 new terminal"; $env:NEED_PATH = newpath; $env:NEED_PATH
& $py $D\need.py $K $w\b git python ocr_image ocr_pdf speak_text_offline load_document load_document_pandoc bash_exec
"===== 4 tesseract and whisper on PATH by the command of the page"
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ';C:\Program Files\Tesseract-OCR', 'User')
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ";$HOME\whisper\Release", 'User')
$env:NEED_PATH = newpath; & $py $D\need.py $K $w\c ocr_image ocr_pdf transcribe_audio_offline
"===== 5 bash of Git first on PATH"; $env:NEED_PATH = "C:\Program Files\Git\bin;" + (newpath); & $py $D\need.py $K $w\d bash_exec
"===== 6 no bash, no WSL starter: only git"; $env:NEED_PATH = 'C:\Program Files\Git\cmd'; & $py $D\need.py $K $w\e bash_exec
