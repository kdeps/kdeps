#!/bin/bash
# two.sh WHAT
w=$1; here=$(cd "$(dirname "$0")" && pwd); repo=$(dirname "$here"); out=$RUNNER_TEMP/shots; mkdir -p "$out" "$HOME/work"; cd "$HOME/work" || exit 1
export KDEPS_API_AUTH_TOKEN=dev-token
K=kdeps
up() { # DIR [VAR=VALUE...] : start, wait
  local d=$1; shift
  env "$@" "$K" run "$d" > "s-$(basename "$d").log" 2>&1 < /dev/null &
  P=$!
  for _ in $(seq 900); do grep -q 'eady!' "s-$(basename "$d").log" && break; kill -0 $P 2>/dev/null || break; sleep 1; done
  tail -5 "s-$(basename "$d").log"
}
post() { echo "\$ $1 $2"; local t=$SECONDS; curl -s -m 2400 -X POST "$1" -H "Authorization: Bearer dev-token" -H 'Content-Type: application/json' -d "$2" -c jar -b jar | head -c "${3:-2500}"; echo; echo "--- $((SECONDS-t)) s"; }
get() { echo "\$ GET $1"; curl -s "$1" -H "Authorization: Bearer dev-token" | head -c "${2:-2500}"; echo; }
case $w in
  mcp[a-f])
    echo "Buy milk and bread" > /tmp/note.txt; mkdir -p /tmp/recipes; echo "Pancakes: 2 eggs, 200 g flour, 400 ml milk" > /tmp/recipes/pancakes.txt
    (cd "$repo" && go build -o /tmp/kdeps-new .)
    v=${1#mcp}; for v in $v; do
      echo "######## $v"; K=kdeps; [ $v = c ] && K=/tmp/kdeps-new; rm -f jar; d="$here/mcp-$v"; [ $v = f ] && d="$repo/examples/mcp-tools"; up "$d"
      for q in "What does the file /tmp/note.txt say?" "Which files are in /tmp?" "What did I ask you before?" "What is in /tmp/recipes/pancakes.txt?" "How many eggs do I need for that?" "Hello!" "What does /tmp/missing.txt say?"; do post http://127.0.0.1:16407/chat "{\"message\": \"$q\"}" 900; done
      if [ $v = c ]; then for p in $(ss -ltnp | grep -o '127.0.0.1:[0-9]* .*' | grep -v ':16407 ' | grep -o '^127.0.0.1:[0-9]*' | cut -d: -f2); do echo "port $p"; for m in '[{"role":"user","content":"Hello!"},{"role":"user","content":"Answer now."}]' '[{"role":"system","content":"Be kind."},{"role":"user","content":"Hello!"},{"role":"user","content":"Answer now."}]'; do curl -s -m 60 http://127.0.0.1:$p/v1/chat/completions -H 'Content-Type: application/json' -d "{\"model\":\"x\",\"messages\":$m}" | head -c 600; echo; done; done; fi; kill -INT $P; sleep 8; grep -i "warn\|Tool call" s-mcp-*.log -A1 | tail -30
    done ;;
  scraper)
    up "$repo/examples/scraper-native"
    for u in https://go.dev/doc/ https://en.wikipedia.org/wiki/Tea https://en.wikipedia.org/wiki/Bread https://kdeps.com https://en.wikipedia.org/wiki/Amsterdam https://www.python.org https://example.com https://raw.githubusercontent.com/golang/go/master/README.md; do post http://127.0.0.1:16402/summarize "{\"url\": \"$u\"}"; done ;;
  telegram)
    cp -r "$repo/assets" "$HOME/assets"; grep -rl https://api.telegram.org "$HOME/assets" | xargs sed -i 's#https://api.telegram.org#http://127.0.0.1:18084#g'
    python3 "$here/telegram.py" > tg.log 2>&1 &
    export KDEPS_ASSETS_SRC=$HOME/assets TELEGRAM_BOT_TOKEN=1:test; up "$repo/examples/telegram-bot"; sleep 75; cat s-telegram-bot.log tg.log ;;
  skill*)
    git clone -q https://github.com/kdeps/packages p; cd p || exit 1; git config user.email a@b.c; git config user.name a; git checkout -q -b change
    printf 'def average(numbers):\n    total = 0\n    for n in numbers:\n        total += n\n    return total / len(numbers)\n\ndef load(path):\n    return eval(open(path).read())\n' > stats.py; git add stats.py; git commit -qm "add average and load"
    up "$here/pk/workflows/skill-agent"
    [ "$w" = skill ] && post http://127.0.0.1:17310/api/v1/run '{"task": "Review the changes since main"}' 6000
    kdeps replay --dir "$here/pk/workflows/skill-agent" --show 2>&1 | head -c 5000
    [ "$w" = skill2 ] && post http://127.0.0.1:17310/api/v1/run '{"task": "Review the changes of the last commit (HEAD~1..HEAD)"}' 6000
    grep -A1 "Tool call\|WARN" s-skill-agent.log ;;
  competitor*)
    up "$here/pk/agencies/competitor-agency"; U=http://127.0.0.1:17230/api/v1
    post $U/competitors '{"name":"Tidechat","notes":"Free plan for up to 10 people. Pro costs $7 a user a month. Made for small business and enterprise teams. No on-premise version."}' 900
    post $U/competitors '{"name":"Zulip"}' 900
    post $U/competitors '{"name":"Bigtalk","notes":"Chat for enterprise only. Price on request."}' 900
    get $U/map 3000
    post $U/ask '{"question":"Which segment has the most competitors?"}'; post $U/ask '{"question":"Which competitors have no free plan, and what do they charge?"}'; post $U/ask '{"question":"Who sells to small business?"}'; post $U/ask '{"question":"How many competitors do we have, and what are their weaknesses?"}'; grep -A1 'Tool call' s-competitor-agency.log ;;
  books)
    for a in bookkeeping-agency docchase-agent; do kdeps install $a | tail -1; done
    up docchase-agent DOCCHASE_BOOKS_URL=http://127.0.0.1:17300
    up bookkeeping-agency BOOKS_DOCCHASE_URL=http://127.0.0.1:17330 BOOKS_DOCCHASE_TOKEN=dev-token
    node "$here/books.js" "$out"; tail -40 s-bookkeeping-agency.log s-docchase-agent.log | grep -v INFO ;;
  purchasing)
    kdeps install purchasing-agent | tail -1; up purchasing-agent; U=http://127.0.0.1:17290
    node "$here/purchasing.js" "$out"
    post $U/api/v1/stock '{"note": "We are down to two kg of tomatoes, out of basil, and olive oil is at 6 l.", "counted_by": "Ana"}'
    post $U/api/v1/orders '{}'; post $U/api/v1/decisions '{"order": 2, "decision": "approve"}'; post $U/api/v1/decisions '{"order": 2, "decision": "approve", "approver": "Maria"}'
    for q in "Which supplier is cheapest for parmesan?" "What waits for my approval?" "What did the policy refuse?"; do post $U/api/v1/ask "{\"question\": \"$q\"}"; done; get $U/api/v1/audit ;;
  leads)
    for a in frontdesk-agency; do kdeps install $a | tail -1; done
    up "$here/pk/agencies/leadscore-agency"; up frontdesk-agency FRONTDESK_LEADSCORE_URL=http://127.0.0.1:17220/api/v1/leads FRONTDESK_LEADSCORE_TOKEN=dev-token
    post http://127.0.0.1:17200/api/v1/inquiry '{"message": "Hello, we would like a quote for a new boiler for our office. We want it installed within two weeks. You can reach me at tom@example.com.", "name": "Tom Baker", "channel": "email"}'
    get http://127.0.0.1:17220/api/v1/leads ;;
esac
