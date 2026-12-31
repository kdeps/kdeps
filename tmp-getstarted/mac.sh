#!/bin/bash
# Each "terminal" is a new login zsh, as Terminal.app opens it.
sw_vers; uname -m; sysctl -n hw.memsize
unset GITHUB_TOKEN GH_TOKEN CI
say(){ echo; echo "=== $* [$(date +%T)]"; }
T(){ env -i HOME="$HOME" USER="$USER" TERM=xterm-256color SHELL=/bin/zsh /bin/zsh -l -i -c "$1"; }
post(){ curl -sS -m 900 -w '\n[http %{http_code} in %{time_total}s]\n' -X POST http://localhost:16395/api/v1/chat -H 'Content-Type: application/json' "${@}"; }
up(){ for i in $(seq 120); do curl -s -o /dev/null http://localhost:16395/ && { echo "up after ${i}s"; return; }; sleep 1; done; echo "NOT UP"; }
stop(){ pkill -INT -x kdeps; sleep 4; pgrep -fl 'kdeps|llamafile|\.kdeps' || echo "nothing left running"; }
cd "$HOME"
say install "$1"
if [ "$1" = brew ]; then T 'brew install kdeps/tap/kdeps'; else T 'curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh'; fi
echo "exit $?"
say new terminal; T 'which kdeps; kdeps --version'
say step 2; T 'kdeps install chatgpt-clone'; echo "exit $?"
(T 'script -q /tmp/run2.log kdeps run chatgpt-clone --dev' </dev/null >/dev/null 2>&1 &)
up; curl -s http://localhost:16395/ | grep -i '<title>'
post -d '{"message":"What is the capital of France? One word."}'
post -d '{"message":"And of Spain?"}'
say server output; tail -c 6000 /tmp/run2.log
say stop; stop
say step 3; T 'kdeps new my-agent'; echo "exit $?"
(T 'cd my-agent && script -q /tmp/run3.log kdeps run --dev' </dev/null >/dev/null 2>&1 &)
up; curl -s http://localhost:16395/ | grep -i '<title>'
TOK=$(T 'kdeps config --token'); echo "token length ${#TOK}"
post -H "Authorization: Bearer $TOK" -d '{"q":"Hello!"}'
say switch model; T 'cd my-agent && kdeps model llama3.2'; echo "exit $?"; sleep 4
post -H "Authorization: Bearer $TOK" -d '{"q":"What is the capital of France? One word."}'
say server output; tail -c 8000 /tmp/run3.log | sed 's/code=[0-9a-f]*/code=X/'
say stop; stop
true
