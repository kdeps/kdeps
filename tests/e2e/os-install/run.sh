#!/usr/bin/env bash
# Follows start/installation and workflow/quickstart as written. Usage: run.sh brew|script
WAY=$1
say() { printf '\n===== %s =====\n' "$*"; }
try() { printf '\n$ %s\n' "$*"; eval "$@"; local rc=$?; echo "[exit $rc]"; return 0; }
say "system"; uname -a; echo "shell of the user: $SHELL"; python3 --version; sw_vers 2>/dev/null
say "1 install ($WAY)"
if [ "$WAY" = brew ]; then try 'brew install kdeps/tap/kdeps'
else
  for f in ~/.zshrc ~/.zprofile ~/.bashrc ~/.bash_profile ~/.profile; do [ -f "$f" ] && cp "$f" "$f.before"; done
  if [ -n "$LOCAL_INSTALL" ]; then try "sh '$LOCAL_INSTALL'"; else try 'curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh'; fi
  for f in ~/.zshrc ~/.zprofile ~/.bashrc ~/.bash_profile ~/.profile; do
    [ -f "$f" ] && { echo "--- lines new in $f:"; diff "$f.before" "$f" 2>/dev/null || diff /dev/null "$f"; }
  done
fi
say "kdeps in this same shell"; try 'command -v kdeps'
say "kdeps in a new shell"
case "$(uname)" in
  Darwin) try "zsh -l -i -c 'command -v kdeps; kdeps --version' </dev/null" ;;
  *) try "bash -l -i -c 'command -v kdeps; kdeps --version' </dev/null" ;;
esac
export PATH="$HOME/.local/bin:$PATH"
say "check"; try 'kdeps --version'; try 'kdeps doctor'
say "2 new"; cd "$(mktemp -d)" || exit 1; try 'kdeps new my-agent'; cd my-agent || exit 1; ls -la; cat resources/response.yaml
say "3 run"
kdeps run --dev > ../run.log 2>&1 &
PID=$!
for i in $(seq 1 180); do grep -q "Server ready" ../run.log && break; sleep 1; done
echo "ready after about $i s"; cat ../run.log
say "4 ask, with the printed command"
CMD=$(awk '/curl -X POST/{p=1} p{print} p&&/-d /{exit}' ../run.log)
echo "$CMD"; eval "$CMD"; echo "[exit $?]"
try 'kdeps config --token | head -c 8; echo ...'
try "curl -s -o /dev/null -w '%{http_code}\n' http://localhost:16395/"
say "6 change"
echo "    question: get('q')" >> resources/response.yaml; sleep 4
try "curl -s -X POST http://localhost:16395/api/v1/chat -H \"Authorization: Bearer \$(kdeps config --token)\" -H 'Content-Type: application/json' -d '{\"q\":\"What can you do?\"}'"
say "7 test"; try 'kdeps test'
say "8 add"; try 'kdeps add http_request fetch --with url=https://kdeps.com'; try 'kdeps add http_request fetch2 </dev/null'; ls resources
say "server log since start"; tail -n 25 ../run.log
kill $PID; sleep 3
say "processes left after the server stopped"; (ps -ef 2>/dev/null | grep -i 'kdeps\|pybot' | grep -v grep) || echo none
say "update"
try 'kdeps upgrade --self'
try 'kdeps upgrade --self --target-version 3.46.0'; try 'kdeps --version'
export KDEPS_YES=1
try 'kdeps upgrade --self --target-version 3.46.0'; try 'kdeps --version'
try 'kdeps --upgrade'; try 'kdeps --version'
try 'kdeps upgrade --self --target-version 3.47.0'; try 'kdeps --version'
say "uninstall"
cd ..; try 'kdeps clean </dev/null'; try 'kdeps backup </dev/null'; ls -la
if [ "$WAY" = brew ]; then try 'brew uninstall kdeps'; else try 'rm ~/.local/bin/kdeps'; fi
try 'rm -r ~/.kdeps'; hash -r; try 'command -v kdeps'; try 'ls -d ~/.kdeps'
