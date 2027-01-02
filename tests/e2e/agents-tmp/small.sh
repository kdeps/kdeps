# small.sh NAME: the six examples from examples/, page, questions, README tips
N=$1; HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$PWD; . $HERE/lib.sh
copy() { cp -r ~/.kdeps/agents/$N $1; cd $1; }
echo "== install"; kdeps install $N; cd $HOME
case $N in
scraper-native)
  start l1 kdeps run $N --dev; page http://localhost:16402 $N
  U=16402/summarize
  for u in https://go.dev/doc/ https://www.python.org/about/ https://en.wikipedia.org/wiki/Tea https://example.com https://kdeps.com/workflow/quickstart https://no-such-site.example/ kdeps.com; do q $U url $u; done; mem; tail -5 l1; stopk
  echo "== tip: Dutch, one sentence"; copy my-summary; sed -i 's/Summarize the following web page content in 3-5 sentences\./Summarize the following web page content in Dutch, in one sentence./' resources/summarize.yaml; grep -n Summarize resources/summarize.yaml
  start ../l2 kdeps run --dev; for u in https://go.dev/doc/ https://www.python.org/about/; do q $U url $u; done
  echo "== tip: ministral3"; kdeps model ministral3 </dev/null; sleep 5; for u in https://go.dev/doc/ https://www.python.org/about/ https://en.wikipedia.org/wiki/Tea; do q $U url $u; done; tail -15 ../l2;;
search-web-native)
  start l1 kdeps run $N --dev; page http://localhost:16398 $N
  U=16398/search; Q=("What is the Go programming language?" "What is the capital of Australia?" "How do I boil an egg?" "Who won the men's 100 m at the 2024 Olympics?" "When does the Rijksmuseum open?")
  for x in "${Q[@]}"; do q $U query "$x"; done; mem; tail -5 l1; stopk
  echo "== tip: Dutch"; copy my-search; sed -i 's/^      Search results:/      Answer in Dutch, in two sentences.\n      Search results:/' resources/answer.yaml; cat resources/answer.yaml | tail -12
  start ../l2 kdeps run --dev; for x in "${Q[@]:0:3}"; do q $U query "$x"; done
  echo "== tip: ministral3"; kdeps model ministral3 </dev/null; sleep 5; for x in "${Q[@]}"; do q $U query "$x"; done; tail -15 ../l2;;
voice-assistant)
  echo "== no espeak-ng yet"; which espeak-ng; start l1 kdeps run $N --dev; page http://localhost:16405 $N; tail -8 l1
  stopk; sudo apt-get update -qq; sudo apt-get install -y -qq espeak-ng >/dev/null 2>&1; which espeak-ng
  copy my-voice; start ../l2 kdeps run --dev; page http://localhost:16405 $N-2
  v() { s=$(T); curl -s -m 600 -D h -o a.wav localhost:16405/api/v1/ask -H 'content-type: application/json' -d "$(jq -n --arg v "$1" '{q:$v}')"; echo "> $1 ($(($(T)-s)) s) $(head -1 h) $(file -b a.wav) $(stat -c %s a.wav)"; kdeps log 2>/dev/null | tail -1 | cut -c1-200; }
  for x in "Why is the sky blue?" "What is the capital of France?" "Tell me a joke."; do v "$x"; done; grep -iE 'speak|answer' ../l2 | tail; kdeps instrument show --help 2>&1 | head -5
  echo "== tip: tone"; sed -i 's/Answer in one or two short sentences\./You are a pirate. Answer in one short sentence, in Dutch./' resources/answer.yaml; cat resources/answer.yaml | tail -6; sleep 4; for x in "Why is the sky blue?" "What is the capital of France?"; do v "$x"; done
  echo "== tip: ministral3"; kdeps model ministral3 </dev/null; sleep 5; for x in "Why is the sky blue?" "What is the capital of France?"; do v "$x"; done; tail -25 ../l2;;
telegram-bot)
  echo "== no token"; timeout 60 kdeps run $N </dev/null 2>&1 | tail -8
  cp -r $ROOT/assets $HOME/assets; grep -rl "https://api.telegram.org" $HOME/assets | xargs sed -i 's#https://api.telegram.org#http://127.0.0.1:18084#g'
  export KDEPS_ASSETS_SRC=$HOME/assets TELEGRAM_BOT_TOKEN=test
  chat() { python3 $HERE/tg.py 18084 "$@" > $HOME/tg.log 2>&1 & for i in $(seq 200); do sleep 3; [ "$(grep -c 'BOT sendMessage' $HOME/tg.log)" -ge $# ] && break; done; cat $HOME/tg.log; pkill -f tg.py; }
  start l1 kdeps run $N; chat "/start" "My name is Ana. What can you do?" "What is 17 x 23?" "What is my name?" "¿Cuál es la capital de Francia?"; tail -6 l1; mem; stopk
  echo "== tip: who it is, facts"; copy my-bot; python3 - <<'P'
p='resources/llm.yaml';s=open(p).read()
s=s.replace("You are Kodi, a helpful assistant in a Telegram chat.","You are Nora, who helps the customers of a tea shop.\n          We are open from Tuesday to Saturday, 10:00 to 18:00.\n          A mug costs 12 euros.");open(p,'w').write(s)
P
  rm -rf ~/.kdeps/sessions; start ../l2 kdeps run; chat "/start" "When are you open?" "Are you open on Monday?" "What does a mug cost?" "Wanneer zijn jullie open?"; stopk
  echo "== tip: ministral3"; kdeps model ministral3 </dev/null; start ../l3 kdeps run; chat "/start" "When are you open?" "Are you open on Monday?" "What does a mug cost?" "Wanneer zijn jullie open?"; tail -12 ../l3;;
mcp-tools)
  start l1 kdeps run $N --dev; echo "Buy milk and bread" > /tmp/note.txt; page http://localhost:16407 $N
  mkdir -p /tmp/recipes; echo "Pancakes: 2 eggs, 250 g flour, 500 ml milk." > /tmp/recipes/pancakes.txt
  U=16407/chat; for x in "What does the file /tmp/note.txt say?" "Which files are in /tmp/recipes?" "How many eggs do I need in /tmp/recipes/pancakes.txt?" "What does /tmp/nothere.txt say?" "Read /etc/hostname" "Hello, who are you?"; do q $U message "$x"; done; mem; tail -8 l1; stopk
  echo "== tip: another folder"; mkdir -p ~/Documents; echo "The wifi password is tulip42." > ~/Documents/wifi.txt; copy my-mcp; sed -i "s#\"/tmp\"#\"$HOME/Documents\"#" resources/chat.yaml; grep args resources/chat.yaml; start ../l2 kdeps run --dev
  for x in "What is in $HOME/Documents/wifi.txt?" "Which files are in $HOME/Documents?" "What is the wifi password?"; do q $U message "$x"; done;;
design-review)
  start l1 kdeps run $N --dev; page http://localhost:16400 $N
  U=16400/api/v1/review; s=$(T)
  echo "== README curl"; bash -c 'curl -s -c cookies.txt -b cookies.txt http://localhost:16400/api/v1/review -H "Content-Type: application/json" -d "{\"doc\": \"Problem: the API reads the same rows on every request. Design: put a cache in front of the database. Retries: TBD\"}"; echo; curl -s -c cookies.txt -b cookies.txt http://localhost:16400/api/v1/review -H "Content-Type: application/json" -d "{\"answer\": \"2\"}"'; echo; echo "$(($(T)-s)) s"
  q $U doc "$(cat $ROOT/tests/e2e/agents-tmp/good-design.txt)"; q $U doc "We will make it faster."; mem; tail -5 l1;;
embedding-rag)
  start l1 kdeps run $N --dev; page http://localhost:16403 $N
  for t in "Go is a compiled language made at Google." "Bread needs flour, water, salt and yeast." "Our office is closed on public holidays."; do q 16403/index text "$t"; done
  for t in "compiled language" "bread" "holiday" "When is the office closed?" "programming" "zebra"; do q 16403/search query "$t"; done; ls; tail -5 l1;;
batch-processing)
  start l1 kdeps run $N --dev; page http://localhost:16406 $N
  post 16406/process '{"items": [{"org": "golang", "repo": "go"}, {"org": "nodejs", "repo": "node"}, {"org": "rust-lang", "repo": "rust"}]}'
  post 16406/process '{"items": [{"org": "golang", "repo": "go"}, {"org": "nobody-here-x", "repo": "nope"}]}'; tail -5 l1;;
codeguard-agency)
  start l1 kdeps run $N --dev; page http://localhost:16408 $N
  U=16408/api/v1/review; post $U '{"language": "python", "code": "import subprocess\ndef ping(host):\n    subprocess.call(\"ping -c 1 \" + host, shell=True)"}' 2500
  post $U '{"code": "def add(a, b):\n    \"\"\"Add two numbers.\"\"\"\n    return a + b\n"}' 2500
  post $U '{"language":"javascript","code":"const express=require(\"express\");const app=express();const API_KEY=\"sk-live-123456\";app.get(\"/u\",(req,res)=>{db.query(\"SELECT * FROM users WHERE id=\"+req.query.id,(e,r)=>res.send(r))});eval(process.argv[2]);"}' 2500; mem; tail -5 l1;;
chatgpt-clone)
  start l1 kdeps run $N --dev
  echo "== README curl, first message with the download"; time curl -s -c c -b c http://localhost:16395/api/v1/chat -H "Content-Type: application/json" -d '{"message": "What is AI?"}' | cut -c1-900
  for m in llama3.2:1b llama3.2:1b-q6 llama3.2:3b ministral3 qwen3.5:0.8b qwen3.5:2b llama3.1:8b; do post 16395/api/v1/chat "{\"model\":\"$m\",\"message\":\"Name the three largest cities of Japan, one line each.\"}" 700; done; mem; tail -5 l1;;
esac
pkill kdeps; exit 0
