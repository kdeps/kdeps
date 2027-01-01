#!/usr/bin/env bash
# The corrected pages, as written
set -u; export NO_COLOR=1 KDEPS_API_AUTH_TOKEN=dev-token; R=$PWD
t() { printf '\n##### %s\n' "$*"; }
bash install.sh -b /tmp/stable 3.48.0 >/dev/null 2>&1; export PATH=/tmp/stable:$PATH
if [ "$1" = mem ]; then
  kdeps new a >/dev/null; cd a; kdeps model llama3.2; (timeout 60 kdeps run --dev >/dev/null 2>&1); sleep 12; sudo swapoff -a
  for mb in 400 250; do t "limit $mb MB, the system stops only the model"; timeout 100 sudo systemd-run -q --scope -p MemoryMax=${mb}M -p MemorySwapMax=0 -p OOMPolicy=continue sudo -u $USER -H env PATH=$PATH KDEPS_API_AUTH_TOKEN=dev-token bash -c 'kdeps run --dev & sleep 60; curl -s -X POST localhost:16395/api/v1/chat -H "Authorization: Bearer dev-token" -d "{\"q\":\"hi\"}"; kill %1' 2>&1 | grep -vE "curl|-H" | cut -c1-700; done; exit; fi
mkdir -p /tmp/v; cd /tmp/v; for f in coffee.png chelsea.png; do curl -fsSLO https://raw.githubusercontent.com/scikit-image/scikit-image/v0.24.0/skimage/data/$f; done
mkdir page; python3 $R/tests/e2e/leftover2/blocks.py $R/docs/v2/examples/vision.md all >/dev/null; python3 - <<P
import re; b=[x for x in re.findall(r"\`\`\`yaml\n(.*?)\`\`\`", open("$R/docs/v2/examples/vision.md").read(), re.S) if "(part)" not in x]
import pathlib
for x in b:
    p=pathlib.Path("page", x.split("\n")[0][2:]); p.parent.mkdir(parents=True, exist_ok=True); p.write_text(x)
P
ask() { local s=$SECONDS; curl -sS -m 700 -w ' [%{http_code}]\n' localhost:16395/api/v1/vision -H "Authorization: Bearer dev-token" "$@" 2>&1 | cut -c1-700; echo "(answer after $((SECONDS-s)) s)"; }
for d in page $R/examples/vision; do t "$d"; (cd $d; kdeps validate . | tail -2); kdeps run $d > /tmp/l 2>&1 & P=$!; for _ in $(seq 200); do grep -q 'Server ready' /tmp/l && break; sleep 1; done
ask -F "q=What is in this picture?" -F file=@coffee.png; ask -F "q=Which animal is this?" -F file=@chelsea.png; [ $d = page ] || ask -F "q=Compare these pictures" -F "file[]=@coffee.png" -F "file[]=@chelsea.png"; kill $P; sleep 3; grep -iE "error|warn|not start" /tmp/l | cut -c1-300; done
