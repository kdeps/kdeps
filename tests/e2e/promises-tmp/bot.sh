M=$1; HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$PWD; cd $HOME
kdeps new my-bot --template telegram-bot </dev/null >/dev/null; cd my-bot; kdeps test | tail -3
printf 'We sell tea and mugs.\nWe are open from Tuesday to Saturday, 10:00 to 18:00.\nA mug costs 12 euros. We send orders within three days.\nThe shop is at Mill Street 4 in Utrecht.\n' > notes.txt
python3 - <<'P'
p='resources/llm.yaml';s=open(p).read()
s=s.replace('          You are a helpful assistant in a Telegram chat.\n','          You are the help desk of a small shop, in a Telegram chat.\n          Facts about the shop:\n          {{ file(\'notes.txt\') }}\n')
open(p,'w').write(s)
P
kdeps model "$M" </dev/null
cp -r $ROOT/assets $HOME/assets; grep -rl "https://api.telegram.org" $HOME/assets | xargs sed -i 's#https://api.telegram.org#http://127.0.0.1:18084#g'
export KDEPS_ASSETS_SRC=$HOME/assets TELEGRAM_BOT_TOKEN=test
(kdeps run > $HOME/bot.log 2>&1 &); for i in $(seq 300); do grep -q "Ready!" $HOME/bot.log && break; sleep 1; done; echo "ready $i"
python3 $HERE/tg.py 18084 "/start" "When are you open?" "And on Sunday?" "What does a mug cost?" "Where is the shop?" "Do you sell bicycles?" "¿A qué hora cierran?" > $HOME/tg.log 2>&1 &
for i in $(seq 120); do sleep 2; [ "$(grep -c BOT $HOME/tg.log)" -ge 7 ] && break; done; cat $HOME/tg.log; tail -5 $HOME/bot.log
