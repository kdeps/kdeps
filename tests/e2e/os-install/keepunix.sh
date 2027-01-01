#!/bin/bash
# Runs the exact bash blocks and table commands of deploy/keep-running.md. $1 = Linux or macOS
PAGE=$PWD/docs/v2/deploy/keep-running.md; U=http://localhost:16395
say() { printf '\n===== %s =====\n' "$*"; }
waitfor() { local s=$SECONDS; while ((SECONDS-s < $2)); do if curl -s -m 2 $U/health | grep -q '"ok"'; then r=up; else r=down; fi; [ $r = $1 ] && { echo "$1 after $((SECONDS-s)) s"; return; }; sleep .5; done; echo "NOT $1 after $2 s"; }
ask() { curl -s -S -m 90 -w ' [%{http_code}]\n' -X POST $U/api/v1/chat -H "Authorization: Bearer $1" -H 'Content-Type: application/json' -d '{"q":"Hello!"}' 2>&1 | sed -E 's/"meta".*\}/.../' ; }
python3 - "$PAGE" "$1" <<'P'
import re,sys
s=open(sys.argv[1]).read(); s=s[s.index(f'## {sys.argv[2]}: '):]; s=s[:s.index('\n## ',5)]
for i,b in enumerate(re.findall(r'```bash\n(.*?)```',s,re.S)): open(f'/tmp/b{i}.sh','w').write(b)
for i,c in enumerate(re.findall(r'^\| .*`(sudo .*?)` \|$',s,re.M)): open(f'/tmp/t{i}.sh','w').write(c+'\n'); print(i,c)
P
curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh 2>&1 | tail -2
export PATH=$HOME/.local/bin:$PATH; kdeps --version
mkdir -p ~/agents; cd ~/agents; kdeps new my-agent >/dev/null 2>&1; cd my-agent
printf 'KDEPS_BIND_PORT=16395\nKDEPS_API_AUTH_TOKEN=my-secret-token-123\n' > .env
say "make and start"; . /tmp/b0.sh; waitfor up 90; . /tmp/b1.sh 2>/dev/null; ask my-secret-token-123; ask wrong
say "kill: comes back"; sudo pkill -9 -x kdeps; waitfor down 10; waitfor up 90; ask my-secret-token-123
say "0 restart"; . /tmp/t0.sh; waitfor up 60; ask my-secret-token-123
say "1 stop"; . /tmp/t1.sh; waitfor down 30
if [ $1 = Linux ]; then
  sudo systemctl start my-agent; waitfor up 60
  say "2 disable"; . /tmp/t2.sh; waitfor down 30; systemctl is-enabled my-agent
else
  say "2 start at once after the stop"; . /tmp/t2.sh; echo "exit $?"; sleep 12; curl -s -m 2 $U/health || { echo "again, 12 s later"; . /tmp/t2.sh; echo "exit $?"; }; waitfor up 60
  say "3 remove"; . /tmp/t1.sh; . /tmp/t3.sh; waitfor down 30; ls /Library/LaunchDaemons | grep my-agent
fi
exit 0
