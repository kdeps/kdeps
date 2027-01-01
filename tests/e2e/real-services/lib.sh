# Temporary: helpers to run a small kdeps project one time and print its answer.
say() { printf '\n===== %s =====\n' "$*"; }
wf() {
  local dir=$1 name=$2; shift 2
  mkdir -p "$dir/resources"
  cat > "$dir/workflow.yaml" <<Y
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: $name
  version: "1.0.0"
  targetActionId: out
Y
  {
    echo "actionId: out"
    echo "flow:"
    echo "  requires: [$(IFS=,; echo "$*")]"
    echo "apiResponse:"
    echo "  response:"
    for s in "$@"; do echo "    $s: \"{{ output('$s') }}\""; done
  } > "$dir/resources/out.yaml"
}
# run1 DIR [ARGS] : kdeps run in DIR; the JSON answer on one line per step
run1() {
  local d=$1; shift
  ( cd "$d" && timeout 300 kdeps run "$@" > .run.log 2>&1; echo "[exit $?]" >> .run.log )
  python3 - "$d/.run.log" <<'P'
import json, sys
t = open(sys.argv[1], errors='replace').read()
head, sep, rest = t.partition('\nOutput:\n')
for l in head.split('\n'):
    if l.strip() and 'Running with full access' not in l and 'Installed components' not in l:
        print(l[:600])
if sep:
    body, _, tail = rest.rpartition('\n[exit')
    try:
        o = json.loads(body)
        for k, v in (o.items() if isinstance(o, dict) else [('answer', o)]):
            print('  %s: %s' % (k, json.dumps(v)[:900]))
    except Exception:
        print(body[:3000])
    print('[exit' + tail.rstrip())
P
}
