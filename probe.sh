# Temporary: main and this branch, while other programs read the file of the run.
ROOT="$PWD"
cat > "$ROOT/hammer.py" <<'P'
import glob,os,sys,threading,time
end=time.time()+600
def f():
    while time.time()<end and not os.path.exists(sys.argv[2]):
        for p in glob.glob(sys.argv[1]+"/api-*.json"):
            try:
                with open(p) as h: h.read(); time.sleep(float(sys.argv[3]))
            except OSError: pass
        time.sleep(0.001)
t=[threading.Thread(target=f) for _ in range(3)]
[x.start() for x in t]; [x.join() for x in t]
P
trial() { # BINARY NAME HOLD COUNT
  K="$ROOT/$1"; D=$(mktemp -d); export HOME="$D/h" USERPROFILE="$(cygpath -w "$D/h")" KDEPS_API_AUTH_TOKEN=t KDEPS_ASSETS_SRC="$ROOT/assets"
  mkdir -p "$HOME" "$D/shop"; cd "$D/shop"
  cat > workflow.yaml <<'Y'
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: shop, version: "1.0.0", targetActionId: hello}
deploy:
  apiServer: {hostIp: "127.0.0.1", portNum: 18123, routes: [{path: /hello, methods: [POST]}]}
resources:
  - actionId: hello
    apiResponse: {success: true, response: {hello: "v1"}}
Y
  "$K" run --background </dev/null >/dev/null
  python3 "$ROOT/hammer.py" "$(cygpath -w "$HOME/.kdeps/run")" "$(cygpath -w "$D/stop")" "$3" & h=$!
  ok=0; never=0; bad=0
  for i in $(seq 1 "$4"); do
    timeout -k 5 20 "$K" restart > "$D/out" 2>&1 </dev/null; rc=$?
    case $rc in 0) ok=$((ok+1));; 124|137) never=$((never+1));; *) bad=$((bad+1));; esac
    if [ $rc != 0 ] && [ $((never+bad)) -le 2 ]; then echo "--- $2 try $i: exit $rc"; cat "$D/out"; "$K" running; curl -s --max-time 5 -X POST http://127.0.0.1:18123/hello -H "Authorization: Bearer t" -d '{}'; echo " curl $?"; fi
    [ $((never+bad)) -ge 4 ] && break
  done
  echo "RESULT $2 hold=$3: ok=$ok never-ended=$never error=$bad"
  touch "$D/stop"; wait $h; "$K" stop --all --now; cd "$ROOT"
}
trial old.exe main 0.0005 15; trial new.exe fixed 0.0005 15
trial old.exe main 0.01 10; trial new.exe fixed 0.01 10
export KDEPS_BIN="$ROOT/new.exe"; for i in 1 2 3; do bash tests/e2e/test_background.sh 2>&1 | grep -v PASSED; done
exit 0
