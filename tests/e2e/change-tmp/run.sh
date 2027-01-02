# run.sh PART: wishes of somebody who changes a ready-made agent, with a real model
P=$1; cd $HOME; export NO_PROXY=localhost
start() { (kdeps run --dev > $HOME/run.log 2>&1 &); for i in $(seq 600); do grep -q "Server ready" $HOME/run.log && break; sleep 1; done; echo "ready after $i s"; }
ask() { curl -s -m 400 localhost:$1/$2 -H 'content-type: application/json' -d "$3"; }
qs() { for q in "What may a hotel cost in Paris?" "How many days of holiday do I get?" "May I fly business class?" "Who painted the Mona Lisa?"; do echo "  $q => $(ask 16409 ask "$(jq -n --arg q "$q" '{q:$q}')" | jq -c '[.data.answer,(.data.sources|length),.error.message]')"; done; }
if [ $P = docs ]; then
  kdeps install ask-documents; cp -r ~/.kdeps/agents/ask-documents my-documents; cd my-documents; start
  echo "== as it is"; qs
  n=0; while IFS= read -r note; do echo "== note: $note"; cp ~/.kdeps/agents/ask-documents/resources/reply.yaml resources/reply.yaml; printf '        note: %s\n' "$note" >> resources/reply.yaml; sleep 3; qs; done <<'N'
Answer in one friendly sentence, as to a new colleague.
Write for a child of eight years. Use short words.
Answer in Dutch.
Always answer in German, also when the question is in English.
N
else
  kdeps install chatgpt-clone; cp -r ~/.kdeps/agents/chatgpt-clone my-chat; cd my-chat
  sed -i "s/You are a helpful AI assistant. Respond clearly and concisely./You are Nora, who helps the customers of a tea shop. Answer in at most two sentences. We are open from Tuesday to Saturday, 10:00 to 18:00./" resources/llm.yaml; grep systemPrompt resources/llm.yaml
  start
  for m in llama3.2:1b llama3.2:3b; do echo "== $m"; for q in "Who are you?" "When are you open?" "Are you open on Sunday?" "Wanneer zijn jullie open?"; do echo "  $q => $(ask 16395 api/v1/chat "$(jq -n --arg q "$q" --arg m $m '{message:$q,model:$m}')" | jq -c '[.data.message,.data.model,.error.message]')"; done; done
  cp -r ~/.kdeps/agents/chatgpt-clone ../c2; cd ../c2; kdeps stop my-chat chatgpt-clone; pkill kdeps
  sed -i 's/"llama3.2:1b", "llama3.2:1b-q6"/"ministral3", "llama3.2:1b", "llama3.2:1b-q6"/' resources/llm.yaml; start
  echo "== ministral3 in the list"; for q in "Who are you?" "Name three teas."; do echo "  $q => $(ask 16395 api/v1/chat "$(jq -n --arg q "$q" '{message:$q,model:"ministral3"}')" | jq -c '[.data.message,.data.model,.error.message]')"; done
fi
tail -20 $HOME/run.log
