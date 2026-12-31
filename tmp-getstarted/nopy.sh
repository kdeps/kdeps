#!/bin/bash
# A Mac as it comes: no Xcode, no Command Line Tools, no Homebrew, no aria2c.
BIN=$1; W=$HOME/w; mkdir -p "$W/bin" "$W/home"; H=/Applications/hidden-tools
if [ "$BIN" = released ]; then curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- -b "$W/bin"; else cp "$BIN" "$W/bin/kdeps"; fi
unset DEVELOPER_DIR SDKROOT; LINK=$(readlink /var/db/xcode_select_link)
sudo mkdir -p $H; sudo mv /Applications/Xcode*.app /Library/Developer/CommandLineTools $H/; sudo rm -f /var/db/xcode_select_link
export HOME=$W/home PATH="$W/bin:/usr/bin:/bin:/usr/sbin:/sbin" TMPDIR=$W/home; cd "$HOME"
q(){ curl -sS -m 200 -w '\n[http %{http_code} in %{time_total}s]\n' -X POST http://127.0.0.1:16395/api/v1/chat "$@" -H 'Content-Type: application/json'; }
up(){ for i in $(seq 60); do curl -s -o /dev/null http://127.0.0.1:16395/ && return; sleep 1; done; echo NOT UP; }
xcode-select -p; echo "xcode-select exit $?"; python3 --version; echo "python3 exit $?"
kdeps doctor
kdeps install chatgpt-clone; kdeps run chatgpt-clone --dev >r2.log 2>&1 & sleep 5; up
echo "=== chatgpt-clone"; q -d '{"message":"What is the capital of France? One word."}'; tail -5 r2.log
if [ "$BIN" != released ]; then echo "=== tools are back"; sudo mv $H/* /Applications/ ; sudo mv /Applications/CommandLineTools /Library/Developer/; sudo ln -s "$LINK" /var/db/xcode_select_link; xcode-select -p
q -d '{"message":"What is the capital of France? One word."}'; ls -a ~/.kdeps/bin | grep fallback; fi
pkill -x kdeps; sleep 3; echo "=== my-agent"
kdeps new my-agent >/dev/null; cd my-agent; kdeps run --dev >../r.log 2>&1 & sleep 5; up; cat r.log | grep -v /295
q -H "Authorization: Bearer $(kdeps config --token)" -d '{"q":"Hello!"}'; pkill -x kdeps; true
