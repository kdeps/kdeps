# two.sh CASE ARG: second round, single questions
C=$1; A=$2; HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$PWD; . $HERE/lib.sh
case $C in
mcp) cp -r $ROOT/examples/mcp-tools m; cd m; sed -i "s/name: llama3.2:3b/name: $A/" resources/chat.yaml; start ../l kdeps run --dev
  echo "Buy milk and bread" > /tmp/note.txt; mkdir -p /tmp/recipes; echo "Pancakes: 2 eggs, 250 g flour, 500 ml milk." > /tmp/recipes/pancakes.txt
  for x in "What does the file /tmp/note.txt say?" "What does the file /tmp/note.txt say?" "Which files are in /tmp/recipes?" "How many eggs do I need in /tmp/recipes/pancakes.txt?" "What does /tmp/nothere.txt say?" "Read /etc/hostname" "Hello, who are you?"; do q 16407/chat message "$x"; done; mem;;
tg) cp -r $ROOT/examples/telegram-bot b; cd b; cp -r $ROOT/assets $HOME/assets; grep -rl "https://api.telegram.org" $HOME/assets | xargs sed -i 's#https://api.telegram.org#http://127.0.0.1:18084#g'; export KDEPS_ASSETS_SRC=$HOME/assets TELEGRAM_BOT_TOKEN=test
  case $A in
  b) sed -i "s/You are Kodi, a helpful assistant in a Telegram chat\./You are Kodi, a helpful assistant. You write with one person in a Telegram chat./; s/Answer in a few short sentences, in the language of the message\./Answer in a few short sentences, in the language of the message. Write only the answer, without quotation marks around it./" resources/llm.yaml;;
  c) sed -i "s/Answer in a few short sentences, in the language of the message\./Use the language of the message, and at most three short sentences./; s/The message .start opens the chat: say hello and offer your help\./When the message is \/start, say hello and offer your help./" resources/llm.yaml;;
  m) kdeps model ministral3 </dev/null;; 
  n) kdeps model ministral3 </dev/null; python3 - <<'P'
p='resources/llm.yaml';s=open(p).read()
s=s.replace("You are Kodi, a helpful assistant in a Telegram chat.","You are Nora, who helps the customers of a tea shop.\n          We are open from Tuesday to Saturday, 10:00 to 18:00.\n          A mug costs 12 euros.");open(p,'w').write(s)
P
  esac; grep -A6 'role: system' resources/llm.yaml
  start ../l kdeps run; set -- "/start" "My name is Ana. What can you do?" "What is 17 x 23?" "What is my name?" "¿Cuál es la capital de Francia?" "Wat kost een mok en wanneer zijn jullie open?" "Write a birthday wish for my sister."
  python3 $HERE/tg.py 18084 "$@" > $HOME/tg.log 2>&1 & for i in $(seq 100); do sleep 3; [ "$(grep -c 'BOT sendMessage' $HOME/tg.log)" -ge 7 ] && break; done; cat $HOME/tg.log;;
scrape) cp -r $ROOT/examples/scraper-native s; cd s; [ -n "$A" ] && kdeps model $A </dev/null; start ../l kdeps run --dev
  for u in https://en.wikipedia.org/wiki/Tea https://go.dev/doc/ https://www.python.org/about/ https://kdeps.com/workflow/quickstart https://example.com https://raw.githubusercontent.com/kdeps/kdeps/main/README.md; do q 16402/summarize url $u; done; tail -12 ../l;;
batch) cp -r $ROOT/examples/batch-processing s; cd s; start ../l kdeps run --dev; page http://localhost:16406 x; post 16406/process '{"items": [{"org": "golang", "repo": "go"}, {"org": "nobody-here-x", "repo": "nope"}]}'; post 16406/process '{"items": []}';;
skill) export KDEPS_API_AUTH_TOKEN=dev-token; kdeps install skill-agent | tail -1; F=~/.kdeps/agents/skill-agent/workflow.yaml
  [ "${A%%-*}" = fix ] && cp $HERE/skill-fixed.yaml $F
  [ "${A%%-*}" = qwen ] && export SKILL_MODEL=qwen3.5:4b
  W=~/src/my-project; mkdir -p ~/src; git init -q -b main $W; cd $W; git config user.email a@b.c; git config user.name a; printf 'def total(items):\n    return sum(i["price"] for i in items)\n' > shop.py; printf '# Standards\nEvery function has a docstring. Never use a bare except.\n' > CONTRIBUTING.md; git add .; git commit -qm one; git checkout -qb discount; printf 'def total(items):\n    return sum(i["price"] for i in items)\n\ndef discount(items, pct):\n    try:\n        return total(items) * pct / 100\n    except:\n        return 0\n' > shop.py; git commit -qam "Add a discount: the function returns the total price minus the percentage"
  start $HOME/l1 kdeps run skill-agent; post 17310/api/v1/run '{"task": "Review the changes since main"}' 6000
  kdeps replay --dir .kdeps/agents/skill-agent --show 2>&1 | head -c 9000; find . ~/.kdeps -name '*.jsonl' | grep -v models | head; grep -rhoE '"arguments":.{0,200}' .kdeps ~/.kdeps/sessions 2>/dev/null | head -30;;
pack) N=$A; export KDEPS_API_AUTH_TOKEN=dev-token; kdeps install $N | tail -1; cd ~/.kdeps/agents/$N; start $HOME/l1 kdeps run $N
  case $N in
  leadscore-agency) python3 demo/seed.py http://127.0.0.1:17220 dev-token | tail -3;;
  purchasing-agent|bookkeeping-agency) P=17290; [ $N = bookkeeping-agency ] && P=17300
    PORT=$P NAME=$N node - <<'J'
const {chromium}=require(process.env.PW+'/node_modules/playwright-core');(async()=>{const b=await chromium.launch({channel:'chrome'});const p=await b.newPage({viewport:{width:1300,height:900}});p.on('dialog',d=>d.accept());await p.goto('http://127.0.0.1:'+process.env.PORT+'/');const t=Date.now();await p.click('#example');await p.waitForLoadState('networkidle');let last='';for(let i=0;i<90;i++){await p.waitForTimeout(3000);const s=await p.locator('body').innerText();if(s===last)break;last=s}console.log('LOADED',Math.round((Date.now()-t)/1000),'s\n',last.slice(0,2500));await p.screenshot({path:process.env.OUT+'/'+process.env.NAME+'.png',fullPage:true});await b.close()})()
J
  esac
  python3 $HERE/readme.py $N $PWD
  case $N in purchasing-agent) for x in "Which supplier is the cheapest for tomatoes?" "What did we order today?"; do q 17290/api/v1/ask question "$x"; done;; bookkeeping-agency) curl -s localhost:17300/api/v1/exceptions | head -c 1500; echo; for x in "What are the three largest expenses?"; do q 17300/api/v1/ask question "$x"; done;; esac;;
esac
tail -6 $HOME/l $HOME/l1 2>/dev/null | cut -c1-400; pkill kdeps; exit 0
