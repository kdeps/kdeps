param($K, $D)
$ErrorActionPreference = 'Continue'; $py = (Get-Command python).Source; $w = "$env:RUNNER_TEMP\w"
$bare = "$env:SystemRoot\System32;$env:SystemRoot;$env:SystemRoot\System32\WindowsPowerShell\v1.0"
"===== 1 nothing installed"; $env:NEED_PATH = $bare; $env:NEED_DOCTOR = 1
& $py $D\need.py $K $w\a calculator git python ocr_image ocr_pdf speak_text_offline transcribe_audio_offline transcribe_audio load_document load_document_pandoc clipboard_copy bash_exec exec browser_cdp_open
$env:NEED_DOCTOR = ''
"where bash: $(& "$env:SystemRoot\System32\where.exe" bash)"
"===== 2 install with winget"; winget --version
$before = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
foreach ($id in 'whisper','tesseract','espeak','pandoc') { "--- search $id"; winget search $id --source winget --accept-source-agreements --disable-interactivity | Select-Object -Last 12 }
foreach ($id in 'Python.Python.3.12','Git.Git','UB-Mannheim.TesseractOCR','tesseract-ocr.tesseract','eSpeak-NG.eSpeak-NG','JohnMacFarlane.Pandoc','Gyan.FFmpeg','astral-sh.uv','ggml.whispercpp') {
  $t = Get-Date; winget install --id $id -e --source winget --accept-source-agreements --accept-package-agreements --disable-interactivity | Select-Object -Last 2; "winget $id exit $LASTEXITCODE $([int]((Get-Date)-$t).TotalSeconds) s" }
$after = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
"added to PATH:"; $after -split ';' | Where-Object { $_ -and ($before -split ';') -notcontains $_ }
Get-ChildItem 'C:\Program Files\Tesseract-OCR\tesseract.exe','C:\Program Files\eSpeak NG\espeak-ng.exe' -ErrorAction SilentlyContinue | ForEach-Object FullName
"===== 3 new terminal, only what the installers put on PATH"
$add = ($after -split ';' | Where-Object { $_ -and ($before -split ';') -notcontains $_ }) -join ';'
$links = "$env:LOCALAPPDATA\Microsoft\WinGet\Links"; "links:"; Get-ChildItem $links -ErrorAction SilentlyContinue | ForEach-Object Name
$env:NEED_PATH = "$bare;$add;$links;C:\Program Files\Git\cmd;C:\Program Files\Pandoc;$(Split-Path $py)"
New-Item -ItemType Directory -Force $HOME\.kdeps\models | Out-Null
curl.exe -fsSL -o $HOME\.kdeps\models\ggml-base.en.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
& $py $D\need.py $K $w\b calculator git python ocr_image ocr_pdf speak_text_offline transcribe_audio_offline load_document load_document_pandoc bash_exec clipboard_copy
"===== 4 with the two folders by hand"; $env:NEED_PATH += ';C:\Program Files\Tesseract-OCR;C:\Program Files\eSpeak NG'
& $py $D\need.py $K $w\c ocr_image ocr_pdf speak_text_offline
