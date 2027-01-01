#!/usr/bin/env bash
# Pictures with a model that kdeps downloads itself: vis.sh MODEL
set -u; MODEL=$1; export NO_COLOR=1 KDEPS_API_AUTH_TOKEN=dev-token; R=$PWD
bash install.sh -b /tmp/stable 3.48.0 >/dev/null 2>&1; export PATH=/tmp/stable:$PATH
t() { printf '\n##### %s\n' "$*"; }
mkdir -p /tmp/v; cd /tmp/v; for f in coffee.png chelsea.png; do curl -fsSLO https://raw.githubusercontent.com/scikit-image/scikit-image/v0.24.0/skimage/data/$f; done
python3 $R/tests/e2e/leftover2/blocks.py $R/docs/v2/examples/vision.md page; cd page
sed -i "s/llama3.2-vision/$MODEL/; /backend: ollama/d" resources/*.yaml
ask() { local s=$SECONDS; curl -sS -m 700 -w ' [%{http_code}]\n' localhost:16395/api/v1/vision -H "Authorization: Bearer dev-token" "$@" 2>&1 | cut -c1-900; echo "(answer after $((SECONDS-s)) s)"; }
t "$MODEL, default time limit"; kdeps validate . | tail -3; kdeps run . --dev > /tmp/l 2>&1 & P=$!; cd /tmp/v; for _ in $(seq 200); do grep -q 'Server ready' /tmp/l && break; sleep 1; done
ask -F "q=What is in this picture?" -F file=@coffee.png
t "with timeout 10m"; cd page; sed -i "s/^    name: $MODEL/&\n    timeout: 10m/" resources/vision-llm.yaml; sleep 4; cd ..
ask -F "q=What is in this picture?" -F file=@coffee.png; ask -F "q=Which animal is this?" -F file=@chelsea.png; ask -F "q=What is in this picture?" -F file=@chelsea.png
t "two pictures"; sed -i "s/get('file', 'filepath')/info('files')/" page/resources/vision-llm.yaml; sleep 4; ask -F "q=Compare these pictures" -F "file[]=@coffee.png" -F "file[]=@chelsea.png"
kill $P; tr '\r' '\n' < /tmp/l | grep -vE 'Downloading|Loading' | cut -c1-400 | tail -40; tail -c 1500 ~/.kdeps/models/*.server.log
