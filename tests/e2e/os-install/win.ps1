param($K, $D)
$w = "$env:RUNNER_TEMP\w"; $py = (Get-Command python).Source
"newest:"; gh api "repos/ggml-org/whisper.cpp/releases?per_page=12" --jq '.[] | select(.prerelease|not) | "\(.tag_name) \(.published_at) \([.assets[].name | select(test("x64|win|Win32";"i"))] | join(" "))"'
New-Item -ItemType Directory -Force $HOME\.kdeps\models | Out-Null
curl.exe -fsSL -o $HOME\.kdeps\models\ggml-base.en.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
"--- v1.8.3 zip"; curl.exe -fL -sS -o $HOME\whisper.zip "https://github.com/ggml-org/whisper.cpp/releases/download/v1.8.3/whisper-bin-x64.zip"; "curl exit $LASTEXITCODE"
if (Test-Path $HOME\whisper.zip) { Expand-Archive $HOME\whisper.zip $HOME\whisper; (Get-ChildItem -Recurse $HOME\whisper -Filter whisper-cli.exe).FullName
$env:NEED_PATH = "$env:SystemRoot\System32;$env:SystemRoot;$HOME\whisper\Release"; & $py $D\need.py $K $w\c transcribe_audio_offline }
"--- scoop"; irm get.scoop.sh -OutFile i.ps1; ./i.ps1 -RunAsAdmin | Select-Object -Last 1; $env:PATH += ";$HOME\scoop\shims"; scoop search whisper; scoop install whisper-cpp | Select-Object -Last 3; "$((Get-Command whisper-cli -ErrorAction SilentlyContinue).Source)"
$env:NEED_PATH = "$env:SystemRoot\System32;$env:SystemRoot;$env:SystemRoot\System32\WindowsPowerShell\v1.0;$HOME\scoop\shims"; & $py $D\need.py $K $w\d transcribe_audio_offline
