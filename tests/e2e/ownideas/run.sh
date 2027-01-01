#!/usr/bin/env bash
# run.sh MODEL
cd "$(dirname "$0")" || exit 1
M=$1; export EMAIL_ADDRESS=me@example.com EMAIL_PASSWORD=none EMAIL_SAVE_TO=out GITHUB_TOKEN=none
grep -rl "name: llama3.2" . | xargs sed -i "s/name: llama3.2/name: $M/"
t() { echo; echo "##### $* (at ${SECONDS}s)"; }
srv() { (cd "$1" && exec kdeps run --dev > /tmp/srv.log 2>&1) & for _ in $(seq 600); do curl -s -o /dev/null "localhost:$2/health" && break; sleep 1; done; H="Authorization: Bearer $(kdeps config --token)"; }
post() { t "POST $1 $2"; curl -s -m 400 -b /tmp/cj -c /tmp/cj -H "$H" -H 'Content-Type: application/json' "localhost:$1" -d "$2"; }
t quiz; srv quiz 16396
post 16396/quiz '{"text":"Tea comes from the plant Camellia sinensis. It was first used in China as a medicine. Dutch traders brought it to Europe in 1610. Black tea is fully oxidized and green tea is not."}'
post 16396/answers '{"answers":[0,0,0]}'
tail -5 /tmp/srv.log; pkill kdeps
t issues; (cd issues && kdeps test)
exit 0
