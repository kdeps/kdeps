M=$1; HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$PWD
docker run -d -p 3025:3025 -p 3143:3143 -e GREENMAIL_OPTS='-Dgreenmail.setup.test.all -Dgreenmail.hostname=0.0.0.0 -Dgreenmail.auth.disabled' greenmail/standalone:2.1.2 >/dev/null; sleep 10
python3 $HERE/seed.py; cp -r $ROOT/examples/sort-email $HOME/se; cd $HOME/se
printf 'EMAIL_ADDRESS=me@example.com\nEMAIL_PASSWORD=none\nIMAP_HOST=localhost\nIMAP_PORT=3143\n' > .env
kdeps model "$M" </dev/null; time kdeps run --tick inbox 2>&1 | tail -8
(kdeps run > $HOME/se.log 2>&1 &); for i in $(seq 90); do sleep 5; [ "$(grep -c '^\[listen' $HOME/se.log)" -ge 19 ] && break; done; echo "after $((i*5)) s"
grep '^\[listen\|ERROR\|error' $HOME/se.log; grep -o "duration_ms: [0-9]*" $HOME/se.log | tr '\n' ' '; python3 $HERE/folders.py
