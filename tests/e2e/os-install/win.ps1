param($K, $D)
$w = "$env:RUNNER_TEMP\w"; $py = (Get-Command python).Source; $n = $env:NEWEST
"newest: $n"; gh api "repos/ggml-org/whisper.cpp/releases/latest" --jq '.tag_name, .assets[].name'
$a = gh api "repos/ggml-org/whisper.cpp/releases/latest" --jq '.assets[].name' | Where-Object { $_ -match 'x64' -and $_ -match 'bin' -and $_ -notmatch 'cuda|cublas|blas|vulkan|arm|linux|ubuntu|macos|\.tar' } | Select-Object -First 1
"picked: $a"
curl.exe -fL -sS -o $HOME\whisper.zip "https://github.com/ggml-org/whisper.cpp/releases/latest/download/$a"; "curl exit $LASTEXITCODE"
Expand-Archive $HOME\whisper.zip $HOME\whisper; $e = Get-ChildItem -Recurse $HOME\whisper -Filter whisper-cli.exe; $e.FullName
New-Item -ItemType Directory -Force $HOME\.kdeps\models | Out-Null
curl.exe -fsSL -o $HOME\.kdeps\models\ggml-base.en.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
$env:NEED_PATH = "$env:SystemRoot\System32;$env:SystemRoot;$($e[0].DirectoryName)"; & $py $D\need.py $K $w\c transcribe_audio_offline
"--- scoop"; irm get.scoop.sh -OutFile i.ps1; ./i.ps1 -RunAsAdmin | Select-Object -Last 1; $env:PATH += ";$HOME\scoop\shims"; scoop search whisper; scoop install whisper-cpp | Select-Object -Last 3; (Get-Command whisper-cli -ErrorAction SilentlyContinue).Source
$env:NEED_PATH = "$env:SystemRoot\System32;$env:SystemRoot;$env:SystemRoot\System32\WindowsPowerShell\v1.0;$HOME\scoop\shims"; & $py $D\need.py $K $w\d transcribe_audio_offline
