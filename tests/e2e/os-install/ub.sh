apt-get update -qq; apt-get install -yqq curl ca-certificates python3 whisper.cpp ffmpeg >/dev/null 2>&1; echo "apt $?"; command -v whisper-cli
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- -b /opt/rel 3.50.0 | tail -1
mkdir -p ~/.kdeps/models; curl -fsSL -o ~/.kdeps/models/ggml-base.en.bin https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
python3 tests/e2e/os-install/need.py /opt/rel/kdeps /tmp/w transcribe_audio_offline
