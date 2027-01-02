# docs.sh MODEL: the sample files, then own files
M=$1; HERE=$(cd "$(dirname "$0")" && pwd); cp -r examples/ask-documents $HOME/ad; cd $HOME/ad || exit 1
kdeps model "$M" </dev/null
start() { (kdeps run --dev > $HOME/ad.log 2>&1 &); for i in $(seq 600); do grep -q "Server ready" $HOME/ad.log && break; sleep 1; done; echo "ready after $i s"; }
q() { t=$(date +%s.%N); out=$(curl -s -m 400 localhost:16408/ask -H 'content-type: application/json' -d "$(jq -n --arg q "$1" '{q:$q}')"); t=$(echo "$(date +%s.%N)-$t"|bc); ok=WRONG; grep -qiE "$2" <<< "$(jq -r '.data.answer' <<< "$out")" && ok=ok; printf '%-5s %5.1fs  %s => %s\n' $ok $t "$1" "$(jq -c '[.data.answer, [.data.sources[]? | (.source+" "+.place+": "+.quote)], .error.message]' <<< "$out" | cut -c1-420)"; }
start
q "What may a hotel cost in Paris?" 210
q "How many days of holiday do I get?" 27
q "Can I bring my dog?" "friday|yes"
q "Who do I call when I am ill?" "manager"
q "Do I need receipts for meals?" "no|not need"
q "Until when can I use the unused days of last year?" "july"
q "May I fly business class?" "no|economy"
q "Where do I send my receipts?" "finance@"
q "What is the wifi password?" "cannot find"
q "How many days a week can I work from home?" "two|2"
echo "=== own files"; rm docs/*; cp $HERE/own/* docs/; ls -la docs
q "Is kdeps free?" "free|open|apache|yes"
q "What does the message address already in use mean?" "port|program"
q "Does kdeps send my data somewhere?" "no|local|usage|only"
q "How do I stop an agent?" "ctrl|stop"
q "What is the capital of France?" "cannot find"
tail -30 $HOME/ad.log
