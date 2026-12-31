#!/usr/bin/env bash
# Compares two ways to answer from your own documents with a real local model:
# the agent loop (the model opens the files with tools) and RAG (an index, then
# one model call). Usage: run.sh WAY SIZE [RAGMODEL]   WAY: loop|rag  SIZE: small|large
HERE=$(cd "$(dirname "$0")" && pwd)
WAY=$1 SIZE=$2 MODEL=${3:-llama3.2}
WORK=$(mktemp -d)
cp -r "$HERE/project" "$WORK/p" && cd "$WORK/p" || exit 1
sed -i "s/RAGMODEL/$MODEL/" resources/ragAnswer.yaml
if [ "${SOFT:-}" = 1 ]; then
    python3 - <<'PY'
import re
p = "resources/ragAnswer.yaml"; s = open(p).read()
s = re.sub(r"          Answer the question.*\n          Never answer.*\n", "          Answer the question with the parts of the handbook below, in one short sentence.\n", s)
open(p, "w").write(s)
PY
    grep -A3 "role: system" resources/ragAnswer.yaml
fi
python3 "$HERE/make_docs.py" docs "$SIZE"
echo "--- documents: $(ls docs | wc -l) files, $(cat docs/* | wc -w) words"
now() { date +%s.%N; }
since() { python3 -c "import sys; print('%.1f' % (float(sys.argv[2]) - float(sys.argv[1])))" "$1" "$(now)"; }
post() { curl -s -m 1500 -X POST "http://localhost:16395$1" -H "Authorization: Bearer $(kdeps config --token)" -H "Content-Type: application/json" -d "$2"; }
kdeps validate || exit 1
t0=$(now)
(kdeps run --dev > "$WORK/server.log" 2>&1 &)
for _ in $(seq 1 1800); do grep -q "Server ready" "$WORK/server.log" && break; sleep 1; done
echo "--- ready after $(since "$t0") s"
if [ "$WAY" = rag ]; then
    t0=$(now); n=0
    while read -r body; do post /index "$body" > "$WORK/reply"; n=$((n + 1)); done < <(python3 "$HERE/chunks.py" docs)
    echo "--- indexed $n parts in $(since "$t0") s; last reply: $(cat "$WORK/reply")"
fi
right=0 total=0
while IFS='|' read -r size want question; do
    [ "$size" = large ] && [ "$SIZE" = small ] && continue
    for try in 1 2; do
        t0=$(now)
        post "/$WAY" "$(python3 -c 'import json,sys; print(json.dumps({"question": sys.argv[1]}))' "$question")" > "$WORK/reply"
        secs=$(since "$t0")
        answer=$(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print((d.get("data") or {}).get(sys.argv[2]) or json.dumps(d.get("error") or d)[:400])' "$WORK/reply" "$WAY" 2>/dev/null || head -c 400 "$WORK/reply")
        total=$((total + 1))
        if printf '%s' "$answer" | grep -qiF -- "$want"; then verdict=RIGHT; right=$((right + 1)); else verdict=WRONG; fi
        printf -- '--- %s | %ss | try %s | %s (want: %s)\n    %s\n' "$verdict" "$secs" "$try" "$question" "$want" "$(printf '%s' "$answer" | tr '\n' ' ' | cut -c1-500)"
        [ "$WAY" = rag ] && python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); [print("    part:", str(p)[:110]) for p in ((d.get("data") or {}).get("parts") or [])]' "$WORK/reply" 2>/dev/null
    done
done < "$HERE/questions.txt"
echo "=== $WAY $SIZE $MODEL: $right of $total right"
grep -i "tool\b\|tokens\|Run completed" -A1 "$WORK/server.log" | grep -i "slowest\|tokens\|read_file\|list_files" | cut -c1-220 | tail -80
pkill -INT -x kdeps
