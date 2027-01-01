#!/usr/bin/env bash
# run.sh MODEL
cd "$(dirname "$0")" || exit 1
M=$1; export EMAIL_ADDRESS=me@example.com EMAIL_PASSWORD=none EMAIL_SAVE_TO=out GITHUB_TOKEN=none
grep -rl "name: llama3.2" . | xargs sed -i "s/name: llama3.2/name: $M/"
t() { echo; echo "##### $* (at ${SECONDS}s)"; }
srv() { (cd "$1" && exec kdeps run --dev > /tmp/srv.log 2>&1) & for _ in $(seq 600); do curl -s -o /dev/null "localhost:$2/health" && break; sleep 1; done; H="Authorization: Bearer $(kdeps config --token)"; }
post() { t "POST $1 $2"; curl -s -m 400 -b /tmp/cj -c /tmp/cj -H "$H" -H 'Content-Type: application/json' "localhost:$1" -d "$2"; }
t explain; echo "ModuleNotFoundError: No module named 'requests'" | (cd explain && kdeps run .)
t tidy; mkdir -p ~/Scans
printf 'Invoice 2026-118\nJansen Plumbing\nRepair of a tap 85.00\nTotal 102.85 EUR, please pay before 1 February.\n' > ~/Scans/a.txt
printf 'Dear Ann,\nThank you for the lovely weekend at the sea. We hope to see you again in June.\nLove, Piet\n' > ~/Scans/b.txt
printf 'Opening hours of the library\nMonday 9-17\nTuesday 9-17\nClosed on Sunday\n' > ~/Scans/c.txt
(cd tidy && kdeps run --tick inbox 2>&1 | grep -v WARN); find ~/Sorted -type f
t birthdays; (cd birthdays && kdeps run --tick morning 2>/dev/null; cat out/*.eml)
t recipes; srv recipes 16395
post 16395/recipes '{"text":"Pancakes for 4 people. You need 200 g flour, 2 eggs, 300 ml milk and a pinch of salt. Mix all and bake in butter."}'
post 16395/recipes '{"text":"Omelette: whisk 3 eggs with 50 ml milk, bake in 10 g butter, and serve. Serves 1."}'
t shopping; curl -s -H "$H" "localhost:16395/shopping?ids=1,2"; pkill kdeps; sleep 12
t quiz; srv quiz 16396
post 16396/quiz '{"text":"Tea comes from the plant Camellia sinensis. It was first used in China as a medicine. Dutch traders brought it to Europe in 1610. Black tea is fully oxidized and green tea is not."}'
post 16396/answers '{"answers":[0,1,2]}'
tail -5 /tmp/srv.log; pkill kdeps
t issues; (cd issues && kdeps test)
exit 0
