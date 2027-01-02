#!/bin/bash
# as the page says, for a normal user: what does each step say, then install, then again
set -u; HERE=$(cd "$(dirname "$0")" && pwd); W=$RUNNER_TEMP/w; PY=$(command -v python3)
if [ "$RUNNER_OS" = macOS ]; then
  # a PATH with no Homebrew and no python3, git
  B=$RUNNER_TEMP/bin; mkdir -p "$B"; for f in /usr/bin/* /bin/* /usr/sbin/* /sbin/*; do n=$(basename "$f"); case $n in python*|git*|pip*) ;; *) ln -sf "$f" "$B/$n" 2>/dev/null;; esac; done
  echo "===== 1 nothing installed, no Homebrew"; NEED_DOCTOR=1 NEED_PATH=$B "$PY" "$HERE/need.py" "$1" "$W/a" calculator git python ocr_image ocr_pdf speak_text_offline transcribe_audio_offline transcribe_audio load_document load_document_pandoc clipboard_copy bash_exec browser_cdp_open 2>&1
  echo "===== 2 with Homebrew: kdeps installs by itself"; time "$PY" "$HERE/need.py" "$1" "$W/b" ocr_image speak_text_offline 2>&1
  echo "===== 3 install"; for p in tesseract espeak-ng pandoc ffmpeg whisper-cpp git python3 uv; do s=$(date +%s); brew install -q $p >"$RUNNER_TEMP/$p.log" 2>&1; echo "brew install $p: exit $? $(( $(date +%s)-s )) s"; done
  for c in tesseract espeak-ng pandoc ffmpeg whisper-cli git python3 uv; do echo "$c $(command -v $c)"; done
  xcode-select -p
else
  echo "===== 1 as a user that needs a password for sudo"; "$PY" "$HERE/need.py" "$1" "$W/a" ocr_image speak_text_offline 2>&1
  echo "===== 3 install"; sudo apt-get update -qq; sudo apt-get install -yqq tesseract-ocr espeak-ng pandoc ffmpeg >/dev/null 2>&1; echo "apt exit $?"
  curl -LsSf https://astral.sh/uv/install.sh | sh >/dev/null 2>&1; export PATH=$HOME/.local/bin:$PATH
fi
mkdir -p ~/.kdeps/models; curl -fsSL -o ~/.kdeps/models/ggml-base.en.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin; ls -l ~/.kdeps/models
echo "===== 4 again"; "$PY" "$HERE/need.py" "$1" "$W/c" calculator git python ocr_image ocr_pdf speak_text_offline transcribe_audio_offline load_document load_document_pandoc browser clipboard_copy 2>&1
