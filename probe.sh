# Temporary: kdeps restart in a loop, with kdeps running next to it.
K="$PWD/kdeps.exe"; D=$(mktemp -d); export HOME="$D/h" USERPROFILE="$D/h" KDEPS_API_AUTH_TOKEN=t KDEPS_ASSETS_SRC="$PWD/assets"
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
"$K" run --background </dev/null
loop() { # NAME COUNT
  local ok=0 slow=0 bad=0
  for i in $(seq 1 "$2"); do
    timeout -k 5 20 "$K" restart > "$D/out" 2>&1 </dev/null; rc=$?
    if [ $rc = 0 ]; then ok=$((ok+1));
    else
      if [ $rc = 124 ] || [ $rc = 137 ]; then slow=$((slow+1)); else bad=$((bad+1)); fi
      if [ $((slow+bad)) -le 3 ]; then echo "--- $1 try $i: exit $rc"; cat "$D/out"; echo "--- running:"; "$K" running; cat "$HOME"/.kdeps/run/*.json; echo; echo "--- call:"; curl -s --max-time 5 -X POST http://127.0.0.1:18123/hello -H "Authorization: Bearer t" -d '{}'; echo " curl $?"; fi
      [ $slow -ge 4 ] && break
    fi
  done
  echo "RESULT $1: ok=$ok never-ended=$slow error=$bad"
}
loop alone 40
( while [ ! -e "$D/stop" ]; do cat "$HOME"/.kdeps/run/*.json >/dev/null 2>&1; "$K" running > /dev/null 2>&1; done ) &
loop with-kdeps-running 25
touch "$D/stop"; wait %2 2>/dev/null
"$K" logs --follow > "$D/follow" 2>&1 & sleep 2
loop with-logs-follow 3
"$K" stop --all --now
exit 0
