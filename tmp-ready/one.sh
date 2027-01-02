#!/bin/bash
# one.sh NAME: installs, follows the README, then uses the page.
n=$1; here=$(cd "$(dirname "$0")" && pwd); repo=$(dirname "$here"); out=$RUNNER_TEMP/shots; mkdir -p "$out" "$HOME/work"; cd "$HOME/work" || exit 1
raw=https://raw.githubusercontent.com/kdeps/packages/main
case $n in
  store)
    for a in ai-radio food-body-tracker house-finder map-kiosk meal-planner property-maintenance reader-companion recruitment-agency story-video style-advisor videoke; do
      echo "################ $a"; timeout 600 kdeps install "$a" 2>&1 | tail -15; kdeps info "$a" 2>&1 | head -230; d=$(ls -d ~/.kdeps/agents/$a); ls -R "$d" | head -60; timeout 120 kdeps validate "$d" 2>&1 | tail -20; (cd "$d" && timeout 300 kdeps test . < /dev/null 2>&1 | tail -15)
    done; exit 0 ;;
  telegram-bot)
    cp -r "$repo/assets" "$HOME/assets"; grep -rl https://api.telegram.org "$HOME/assets" | xargs sed -i 's#https://api.telegram.org#http://127.0.0.1:18084#g'
    python3 "$here/telegram.py" > tg.log 2>&1 &
    kdeps install telegram-bot; echo "-- no token:"; timeout 60 kdeps run telegram-bot < /dev/null 2>&1 | tail -20
    KDEPS_ASSETS_SRC=$HOME/assets TELEGRAM_BOT_TOKEN=1:test timeout 600 kdeps run telegram-bot < /dev/null 2>&1 | tail -60; cat tg.log; exit 0 ;;
  prioritize)
    git clone -q --depth 1 https://github.com/kdeps/packages p; cd p/components/prioritize/example || exit 1
    kdeps install prioritize; kdeps test .; export KDEPS_API_AUTH_TOKEN=dev-token; kdeps run . > s.log 2>&1 < /dev/null & sleep 25; cat "$HOME/work/p/components/prioritize/example/s.log"
    cd "$HOME/work/p/components/prioritize/example"; export KDEPS_API_AUTH_TOKEN=dev-token
    for r in prioritize report; do curl -s -X POST http://127.0.0.1:17280/api/v1/$r -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H "Content-Type: application/json" -d @items.json | head -c 2500; echo; done
    node "$here/page.js" http://127.0.0.1:17280 "$out"; exit 0 ;;
esac
# What the page says to have first.
case $n in
  autoresearch-agent) mkdir my-experiment; git clone -q --depth 1 https://github.com/kdeps/packages p; cp p/workflows/autoresearch-agent/example/* my-experiment/ ;;
  skill-agent) mkdir -p ~/src; git clone -q https://github.com/kdeps/packages ~/src/my-project; cd ~/src/my-project; git config user.email a@b.c; git config user.name a; git checkout -q -b change
     printf 'def average(numbers):\n    total = 0\n    for n in numbers:\n        total += n\n    return total / len(numbers)\n\ndef load(path):\n    return eval(open(path).read())\n' > stats.py; git add stats.py; git commit -qm "add average and load"; cd ~/work ;;
  docchase-agent) mkdir -p example; curl -s $raw/workflows/docchase-agent/example/checklist.csv -o example/checklist.csv ;;
  noshow-agent) mkdir -p example; curl -s $raw/workflows/noshow-agent/example/calendar.csv -o example/calendar.csv ;;
  persona-agent) curl -sO $raw/workflows/persona-agent/example/survey.csv ;;
esac
if [ -d "$repo/examples/$n" ]; then
  readme=$repo/examples/$n/README.md
  port=$(grep -oP 'open http://localhost:\K\d+' "$readme" | head -1)
  echo "Buy milk and bread" > /tmp/note.txt
  case $n in
    batch-processing) more=("#items=golang/go
nosuchorgxyz/nope") ;;
    embedding-rag) more=("#query=flour") ;;
    mcp-tools) more=("#message=Which files are in /tmp?" "#message=What did I ask you before?") ;;
    scraper-native) more=("#url=https://en.wikipedia.org/wiki/Tea" "#url=https://kdeps.com" "#url=https://example.com/nope" "#url=en.wikipedia.org/wiki/Bread") ;;
    search-web-native) more=("#query=Who wrote The Old Man and the Sea?" "#query=What is the capital of Australia?") ;;
    voice-assistant) more=("#q=How many legs does a spider have?") ;;
    design-review) more=("#doc=Problem: users forget passwords. Design: add a reset link by email that expires after one hour. Out of scope: SMS. Errors: an unknown address gets the same answer.") ;;
    codeguard-agency) more=("#code=def add(a, b):
    return a + b") ;;
  esac
  printf 'node %q http://localhost:%s %q' "$here/form.js" "$port" "$out" > extra.sh; for m in "${more[@]}"; do printf ' %q' "$m" >> extra.sh; done; echo >> extra.sh
else
  readme=$(ls "$repo"/../packages-src/*/"$n"/README.md)
  port=$(grep -oP '127.0.0.1:\K17\d+' "$readme" | head -1)
  printf 'node %q http://127.0.0.1:%s %q\n' "$here/page.js" "$port" "$out" > extra.sh
fi
timeout 6000 python3 "$here/follow.py" "$n" "$readme" extra.sh
