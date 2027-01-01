#!/usr/bin/env bash
# The vision pages with a real model of Ollama: vision.sh MODEL
set -u; MODEL=$1; export NO_COLOR=1 KDEPS_API_AUTH_TOKEN=dev-token; R=$PWD
bash install.sh -b /tmp/stable 3.48.0 >/dev/null 2>&1; export PATH=/tmp/stable:$PATH
t() { printf '\n##### %s\n' "$*"; }
curl -fsSL https://ollama.com/install.sh | sh >/dev/null 2>&1; ollama --version; time ollama pull "$MODEL" >/dev/null 2>&1; ollama list
mkdir -p /tmp/v; cd /tmp/v; for f in coffee.png chelsea.png; do curl -fsSLO https://raw.githubusercontent.com/scikit-image/scikit-image/main/skimage/data/$f; done; ls -la
ask() { local s=$SECONDS; curl -sS -m 700 -w ' [%{http_code}]\n' localhost:16395/api/v1/vision -H "Authorization: Bearer dev-token" "$@" 2>&1 | cut -c1-1200; echo "(answer after $((SECONDS-s)) s)"; }
up() { kdeps run . "${@:2}" > /tmp/$1.log 2>&1 & P=$!; for _ in $(seq 90); do grep -q 'Server ready' /tmp/$1.log && break; sleep 1; done; }
down() { kill $P; wait $P 2>/dev/null; grep -vE '^ *$|^ *curl|^ *-H' /tmp/$1.log | cut -c1-500 | tail -n ${2:-25}; }
t "page example, as written (model $MODEL)"; python3 $R/tests/e2e/leftover2/blocks.py $R/docs/v2/examples/vision.md page; cd page; sed -i "s/llama3.2-vision/$MODEL/" resources/*.yaml
kdeps validate . | tail -12; up page; ask -F "q=What is in this picture?" -F file=@../coffee.png; ask -F "q=What is in this picture?" -F file=@../chelsea.png; down page
t "the same with timeout 10m"; sed -i "s/^    name: $MODEL/&\n    timeout: 10m/" resources/vision-llm.yaml; cat resources/vision-llm.yaml | head -9; up p2; ask -F "q=What is in this picture?" -F file=@../coffee.png;  ask -F "q=Is there an animal? Which one?" -F file=@../chelsea.png; down p2 12
cd ..; t "project examples/vision"; cp -r $R/examples/vision ex; cd ex; sed -i "s/name: llama3.2-vision.*/name: $MODEL\n    timeout: 10m/" resources/vision-llm.yaml; kdeps validate . | tail -5; up ex --dev
ask -F "q=What is in this picture?" -F file=@../coffee.png; ask -F "q=Compare these images" -F "file[]=@../coffee.png" -F "file[]=@../chelsea.png"; down ex 12
cd ..; t "pictures.md snippet: no backend"; cp -r page nob; cd nob; python3 - <<'P'
import re; p="workflow.yaml"; s=open(p).read(); s=s[:s.index("  runtime:")]; open(p,"w").write(s)
P
kdeps validate . | tail -8; up nob; ask -F "q=What?" -F file=@../coffee.png; down nob 12
