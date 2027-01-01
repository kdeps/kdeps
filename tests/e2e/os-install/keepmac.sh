#!/bin/bash
# Runs the exact bash blocks of deploy/keep-running.md "macOS: launchd".
MODE=$1; ROOT=$PWD; U=http://localhost:16395
say() { printf '\n===== %s =====\n' "$*"; }
ok() { curl -s -m 2 $U/health | grep -q '"ok"'; }
waitfor() { local s=$SECONDS; while ((SECONDS-s < $2)); do if ok; then r=up; else r=down; fi; [ $r = $1 ] && { echo "$1 after $((SECONDS-s)) s"; return; }; sleep .5; done; echo "NOT $1 after $2 s"; }
ask() { curl -s -S -m 90 -w ' [%{http_code}]\n' -X POST $U/api/v1/chat -H "Authorization: Bearer $1" -H 'Content-Type: application/json' -d '{"q":"Hello!"}' 2>&1 | cut -c1-230; }
procs() { ps -axo pid,ppid,user,command | grep -E 'kdeps|pybot' | grep -vE 'grep|keepmac|actions-runner|Runner' | cut -c1-150; }
python3 - "$ROOT/docs/v2/deploy/keep-running.md" <<'P'
import re,sys
s=open(sys.argv[1]).read(); s=s[s.index('## macOS: launchd'):]; s=s[:s.index('\n## ',5)]
for i,b in enumerate(re.findall(r'```bash\n(.*?)```',s,re.S)): open(f'/tmp/b{i}.sh','w').write(b)
P
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh 2>&1 | tail -2
export PATH=$HOME/.local/bin:$PATH; kdeps --version; sw_vers | tail -2
mkdir -p ~/agents; cd ~/agents; kdeps new my-agent >/dev/null 2>&1; cd my-agent
printf 'KDEPS_BIND_PORT=16395\nKDEPS_API_AUTH_TOKEN=my-secret-token-123\n' > .env
if [ $MODE = stop ]; then
  printf 'actionId: slow\nname: Slow\ncomponent:\n  name: exec\n  with:\n    command: sleep 15\n    timeout: 60s\n' > resources/slow.yaml
  sed -i '' $'s/^    - llm$/    - llm\\\n    - slow/' resources/response.yaml; kdeps validate | tail -2
fi
say "1. make and start"; . /tmp/b0.sh; plutil -lint /Library/LaunchDaemons/my-agent.plist; . /tmp/b1.sh; waitfor up 120; procs; . /tmp/b1.sh 2>&1 | tail -12
if [ $MODE = stop ]; then
  say "2. stop while a request runs"; (s=$SECONDS; ask my-secret-token-123; echo "request ended after $((SECONDS-s)) s") & sleep 6
  s=$SECONDS; . /tmp/b3.sh; echo "bootout returned after $((SECONDS-s)) s, exit $?"; wait %1; waitfor down 30; sleep 14; echo "left:"; procs
  say "3. stays down; start again"; sleep 10; waitfor down 2; sudo launchctl bootstrap system /Library/LaunchDaemons/my-agent.plist; waitfor up 60
  sudo launchctl bootout system/my-agent; exit 0
fi
ask my-secret-token-123; ask wrong
say "2. kill: comes back"; pkill -9 kdeps; waitfor down 10; waitfor up 90; ask my-secret-token-123
say "3. restart block"; . /tmp/b2.sh; waitfor up 90; ask my-secret-token-123; procs
sudo launchctl print system/my-agent | grep -E 'state|runs|last exit'
. /tmp/b3.sh; waitfor down 30
say "4. without HOME and PATH in the plist"; sed -i '' '/EnvironmentVariables/,/<\/dict>/d' /tmp/b0.sh; rm agent.log; . /tmp/b0.sh; sudo launchctl bootstrap system /Library/LaunchDaemons/my-agent.plist; waitfor up 40; tail -5 agent.log
sudo launchctl bootout system/my-agent; exit 0
