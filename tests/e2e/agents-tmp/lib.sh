cd $HOME; export NO_PROXY=localhost,127.0.0.1
T() { date +%s; }
# start LOG CMD...: starts kdeps, waits for the ready line
start() { L=$1; shift; s=$(T); echo "\$ $*"; ("$@" > $L 2>&1 </dev/null &); for i in $(seq 900); do grep -qE "Server ready|Ready!" $L && break; sleep 1; done; echo "[ready after $(($(T)-s)) s]"; grep -vE '^\s*$' $L | cut -c1-200 | tail -25; }
stopk() { pkill -INT kdeps; sleep 14; pkill -9 kdeps; sleep 1; }
post() { s=$(T); r=$(curl -s -m 900 -w ' [http %{http_code}]' http://localhost:$1 -H 'content-type: application/json' -H "authorization: Bearer $KDEPS_API_AUTH_TOKEN" -d "$2"); echo "> $2" | cut -c1-300; echo "< ($(($(T)-s)) s) $r" | cut -c1-${3:-1500}; }
q() { post "$1" "$(jq -n --arg k "$2" --arg v "$3" '{($k):$v}')"; }
page() { node $HERE/page.js "$@"; }
mem() { ps -eo rss,comm --sort=-rss | head -4; du -sh ~/.kdeps/models 2>/dev/null; ls -la ~/.kdeps/models 2>/dev/null | awk '{print $5,$9}'; }
