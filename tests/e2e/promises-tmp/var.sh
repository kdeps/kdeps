HERE=$(cd "$(dirname "$0")" && pwd); cp -r examples/ask-documents $HOME/ad; cd $HOME/ad; cp $HERE/own/* docs/
q() { t=$(date +%s.%N); out=$(curl -s -m 400 localhost:16409/ask -H 'content-type: application/json' -d "$(jq -n --arg q "$1" '{q:$q}')"); t=$(echo "$(date +%s.%N)-$t"|bc); printf 'Q %5.1fs %s => %s\n' $t "$1" "$(jq -c '[.data.answer, [.data.sources[]? | (.source+" "+.place+": "+.quote)], .error.message]' <<< "$out" | cut -c1-330)"; }
(kdeps run --dev > $HOME/ad.log 2>&1 &); for i in $(seq 600); do grep -q "Server ready" $HOME/ad.log && break; sleep 1; done
for v in "6 0" "3 0" "4 800" "6 800"; do set -- $v; sed -i "s/limit: .*/limit: $1/" resources/find.yaml; sed -i '/chunkSize/d' resources/load.yaml; [ $2 != 0 ] && echo "    chunkSize: $2" >> resources/load.yaml; sleep 4; echo "=== limit $1 chunkSize $2"
q "What may a hotel cost in Paris?"; q "How do I change the port of my agent?"; q "What does the message address already in use mean?"; q "Can I bring my dog?"; q "What can I do when the disk is full?"; done
grep -o "duration_ms.*" $HOME/ad.log | cut -c1-200
