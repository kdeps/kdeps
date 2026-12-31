#!/bin/bash
# A Mac with no developer tools, no Homebrew, no aria2c: /usr/bin/python3 is a stub.
export DEVELOPER_DIR=/nonexistent; BIN=$1; W=$(mktemp -d)
P="$W/bin:/usr/bin:/bin:/usr/sbin:/sbin"; mkdir "$W/bin"
if [ "$BIN" = released ]; then curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- -b "$W/bin"; else cp "$BIN" "$W/bin/kdeps"; fi
export HOME=$W/home PATH=$P; mkdir "$HOME"; cd "$HOME"
python3 --version; echo "python3 exit $?"; which aria2c brew git
kdeps doctor
kdeps new my-agent >/dev/null; cd my-agent; kdeps run --dev >../r.log 2>&1 & sleep 60; cat r.log | tail -40
curl -sS -m 90 -w '\n[http %{http_code} in %{time_total}s]\n' -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $(kdeps config --token)" -d '{"q":"Hello!"}' -H 'Content-Type: application/json'
cd "$HOME/my-agent" && kdeps model llama3.2; sleep 4
curl -sS -m 300 -w '\n[http %{http_code} in %{time_total}s]\n' -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer $(kdeps config --token)" -d '{"q":"What is the capital of France? One word."}' -H 'Content-Type: application/json'
tail -c 2500 ../r.log; pkill -x kdeps; true
