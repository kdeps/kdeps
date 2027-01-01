#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# E2E tests for the first run of a new project:
#   - the PyBot download prints progress (percent, time left) before
#     "Server ready!", one line at most each 5 seconds in a log;
#   - a model that does not start points to kdeps doctor;
#   - kdeps doctor prints one fix command for each check that does not pass,
#     and each kdeps fix command exists.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing the first run (PyBot progress, kdeps doctor)..."

# These runs start the real PyBot path, not the mock LLM.
without_llm_override

KDEPS_BIN="${KDEPS_BIN:-kdeps}"
KDEPS_BIN_ABS="$(command -v "$KDEPS_BIN" 2>/dev/null || echo "$KDEPS_BIN")"
FR_DIR="$(mktemp -d)"
FR_PIDS=()
cleanup_first_run() {
    for pid in "${FR_PIDS[@]}"; do kill "$pid" 2>/dev/null || true; done
    sleep 1
    for pid in "${FR_PIDS[@]}"; do kill -9 "$pid" 2>/dev/null || true; done
    rm -rf "$FR_DIR"
    restore_llm_override
}
trap cleanup_first_run EXIT

if ! command -v python3 >/dev/null 2>&1; then
    test_skipped "first run - python3 is not on PATH (the fake download server needs it)"
    return 0 2>/dev/null || exit 0
fi

# Each part runs with its own clean HOME, as a new user.
fr_env() {
    local home="$1"
    shift
    mkdir -p "$home"
    env HOME="$home" USERPROFILE="$home" KDEPS_SKIP_BOOTSTRAP=1 \
        KDEPS_CONFIG_PATH="$home/.kdeps/config.yaml" KDEPS_MODELS_DIR="$home/.kdeps/models" "$@"
}

# fr_run_until_ready starts kdeps run in the folder $1 and waits for
# "Server ready!" in the log $2 (or for kdeps to stop). Extra env: $3...
fr_run_until_ready() {
    local dir="$1" log="$2"
    shift 2
    # exec: the pid is kdeps itself, so kill stops it and not only a subshell.
    (cd "$dir" && exec env KDEPS_API_AUTH_TOKEN=first-run "$@" "$KDEPS_BIN_ABS" run workflow.yaml </dev/null >"$log" 2>&1) &
    local pid=$!
    FR_PIDS+=("$pid")
    for _ in $(seq 1 180); do
        grep -qF "Server ready!" "$log" 2>/dev/null && break
        kill -0 "$pid" 2>/dev/null || break
        sleep 1
    done
    # FR_PROBE, when set, runs while the server is still up.
    if [ -n "${FR_PROBE:-}" ] && kill -0 "$pid" 2>/dev/null; then
        "$FR_PROBE" "$log"
    fi
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
}

# ── 1. The PyBot download shows progress ────────────────────────────────────

# A fake PyBot tree, served slowly (about 12 seconds) from a local server. The
# assets are a copy of the checkout's, with models/pybot.yaml pointed at it.
ASSETS="$FR_DIR/assets"
cp -R "$KDEPS_ASSETS_SRC" "$ASSETS"
mkdir -p "$FR_DIR/tree/pybot-e2e/bot"
head -c 400000 /dev/urandom >"$FR_DIR/tree/pybot-e2e/bot/weights.bin"
echo "print('fake pybot')" >"$FR_DIR/tree/pybot-e2e/bot/runtime.py"
tar -czf "$FR_DIR/pybot.tar.gz" -C "$FR_DIR/tree" pybot-e2e
python3 "$SCRIPT_DIR/helpers/slow_download.py" "$FR_DIR/pybot.tar.gz" "$FR_DIR/port" 12 $$ &
FR_PIDS+=("$!")
for _ in $(seq 1 50); do [ -s "$FR_DIR/port" ] && break; sleep 0.1; done
SUM=$(python3 -c 'import hashlib,sys;print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$FR_DIR/pybot.tar.gz")
python3 - "$ASSETS/models/pybot.yaml" "http://127.0.0.1:$(cat "$FR_DIR/port")/pybot.tar.gz" "$SUM" <<'PY'
import re, sys
p, url, s = sys.argv[1:]
t = open(p).read()
t = re.sub(r'(?m)^(\s*url:).*$', lambda m: m.group(1) + ' "' + url + '"', t, count=1)
t = re.sub(r'(?m)^(\s*sha256:).*$', lambda m: m.group(1) + ' "' + s + '"', t, count=1)
t = re.sub(r'(?m)^(\s*dir:).*$', lambda m: m.group(1) + ' "pybot-e2e"', t, count=1)
open(p, "w").write(t)
PY

H1="$FR_DIR/home1"
if (cd "$FR_DIR" && fr_env "$H1" KDEPS_ASSETS_SRC="$ASSETS" "$KDEPS_BIN_ABS" new agent >"$FR_DIR/new.log" 2>&1); then
    fr_run_until_ready "$FR_DIR/agent" "$FR_DIR/run1.log" \
        HOME="$H1" USERPROFILE="$H1" KDEPS_SKIP_BOOTSTRAP=1 KDEPS_ASSETS_SRC="$ASSETS" \
        KDEPS_CONFIG_PATH="$H1/.kdeps/config.yaml" KDEPS_MODELS_DIR="$H1/.kdeps/models"
    LOG="$FR_DIR/run1.log"
    lines=$(grep -c "Downloading PyBot" "$LOG")
    first=$(grep -n "Downloading PyBot" "$LOG" | head -1 | cut -d: -f1)
    last=$(grep -n "Downloading PyBot" "$LOG" | tail -1 | cut -d: -f1)
    ready=$(grep -n "Server ready!" "$LOG" | head -1 | cut -d: -f1)
    if [ "${lines:-0}" -ge 2 ] && [ "${lines:-0}" -le 6 ]; then
        test_passed "first run - the PyBot download prints $lines progress lines in a log"
    else
        test_failed "first run - the PyBot download prints 2 to 6 progress lines in a log" "$lines lines: $(tail -20 "$LOG")"
    fi
    if grep -q "Downloading PyBot.*%), about [0-9hms]* left" "$LOG" && grep -q "Downloading PyBot.*(100%)" "$LOG"; then
        test_passed "first run - progress lines show the percent and the time left"
    else
        test_failed "first run - progress lines show the percent and the time left" "$(grep "PyBot" "$LOG")"
    fi
    if ! grep "Downloading PyBot" "$LOG" | grep -q $'\r'; then
        test_passed "first run - no carriage returns in the progress lines of a log"
    else
        test_failed "first run - no carriage returns in the progress lines of a log" "found \\r"
    fi
    if [ -n "$first" ] && [ -n "$ready" ] && [ "$last" -lt "$ready" ]; then
        test_passed "first run - the download lines come before Server ready!"
    else
        test_failed "first run - the download lines come before Server ready!" "first=$first last=$last ready=$ready: $(tail -20 "$LOG")"
    fi
else
    test_failed "first run - kdeps new" "$(tail -5 "$FR_DIR/new.log")"
fi

# ── 2. A model that does not start points to kdeps doctor ───────────────────

H2="$FR_DIR/home2"
# fr_probe_not_started: the printed curl command answers 503
# MODEL_NOT_STARTED with kdeps doctor, not a plain 500.
fr_probe_not_started() {
    local log="$1" url data
    url=$(grep -oE 'curl -X POST http://[^ ]+' "$log" | head -1 | sed 's/^curl -X POST //')
    data=$(grep -oE "\-d '[^']*'" "$log" | head -1 | sed "s/^-d '//; s/'\$//")
    [ -n "$data" ] || data='{"q":"Hello"}'
    FR_BODY=$(curl -s -w '\n%{http_code}' -X POST "$url" -H "Authorization: Bearer first-run" \
        -H "Content-Type: application/json" -d "$data" --max-time 30)
}
FR_BODY=""
if (cd "$FR_DIR" && mkdir -p p2 && cd p2 && fr_env "$H2" "$KDEPS_BIN_ABS" new agent >"$FR_DIR/new2.log" 2>&1); then
    # Offline with no PyBot download: PyBot cannot start.
    FR_PROBE=fr_probe_not_started fr_run_until_ready "$FR_DIR/p2/agent" "$FR_DIR/run2.log" \
        HOME="$H2" USERPROFILE="$H2" KDEPS_SKIP_BOOTSTRAP=1 KDEPS_OFFLINE_MODE=true \
        KDEPS_CONFIG_PATH="$H2/.kdeps/config.yaml" KDEPS_MODELS_DIR="$H2/.kdeps/models"
    if grep -q "pybot did not start" "$FR_DIR/run2.log" && grep -qF "run: kdeps doctor" "$FR_DIR/run2.log"; then
        test_passed "first run - a model that does not start points to kdeps doctor"
    else
        test_failed "first run - a model that does not start points to kdeps doctor" "$(tail -15 "$FR_DIR/run2.log")"
    fi
    if [ "$(tail -1 <<<"$FR_BODY")" = "503" ] && grep -q '"MODEL_NOT_STARTED"' <<<"$FR_BODY" &&
        grep -qF "Run: kdeps doctor" <<<"$FR_BODY"; then
        test_passed "first run - a served chat on a model that did not start answers 503 MODEL_NOT_STARTED"
    else
        test_failed "first run - a served chat on a model that did not start answers 503 MODEL_NOT_STARTED" \
            "$(head -c 400 <<<"$FR_BODY")"
    fi
else
    test_failed "first run - kdeps new (offline part)" "$(tail -5 "$FR_DIR/new2.log")"
fi

# ── 3. kdeps doctor prints one fix command per problem ──────────────────────

H3="$FR_DIR/home3"
OUT=$(fr_env "$H3" KDEPS_OFFLINE_MODE=true "$KDEPS_BIN_ABS" doctor --verbose 2>&1) || true
for check in "Disk:" "RAM:" "Port:" "PyBot:" "Network: skipped"; do
    if output_grep_fixed "$check" "$OUT"; then
        test_passed "doctor - reports $check"
    else
        test_failed "doctor - reports $check" "$OUT"
    fi
done
if output_grep_fixed "PyBot: not downloaded yet" "$OUT"; then
    test_passed "doctor - a clean HOME says PyBot is not downloaded yet"
else
    test_failed "doctor - a clean HOME says PyBot is not downloaded yet" "$OUT"
fi
if ! output_grep_fixed "fix: ollama serve" "$OUT"; then
    test_passed "doctor - a new user is not told to start Ollama"
else
    test_failed "doctor - a new user is not told to start Ollama" "$OUT"
fi

# No python3 on PATH in offline mode: PyBot fails, with one install command.
NOPY="$FR_DIR/nopy"
mkdir -p "$NOPY"
ln -s "$KDEPS_BIN_ABS" "$NOPY/kdeps"
OUT=$(fr_env "$H3" KDEPS_OFFLINE_MODE=true PATH="$NOPY" "$NOPY/kdeps" doctor 2>&1)
rc=$?
if [ "$rc" -ne 0 ] && output_grep_fixed "[FAIL] PyBot: needs python3" "$OUT" &&
    grep -A1 -F "[FAIL] PyBot" <<<"$OUT" | grep -qE "fix: (brew install python|sudo apt-get install -y python3|winget install)"; then
    test_passed "doctor - no python3 fails with one install command"
else
    test_failed "doctor - no python3 fails with one install command" "exit $rc: $OUT"
fi

# With a network, kdeps downloads a Python for PyBot, so PyBot does not fail.
OUT=$(fr_env "$H3" PATH="$NOPY" "$NOPY/kdeps" doctor --verbose 2>&1) || true
if compgen -G "/lib/ld-musl-*" >/dev/null; then
    test_skipped "doctor - no python3: kdeps downloads one for PyBot (no build for musl)"
elif output_grep_fixed "[PASS] PyBot: no Python 3 on PATH: the next kdeps run downloads one for PyBot" "$OUT"; then
    test_passed "doctor - no python3: kdeps downloads one for PyBot"
else
    test_failed "doctor - no python3: kdeps downloads one for PyBot" "$OUT"
fi

# A busy default port: a warning with a kdeps run --port fix.
python3 -c 'import socket,sys,time
s=socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
try:
    s.bind(("127.0.0.1",16395)); s.listen(1)
except OSError:
    pass
time.sleep(60)' &
FR_PIDS+=("$!")
sleep 1
OUT=$(fr_env "$H3" KDEPS_OFFLINE_MODE=true "$KDEPS_BIN_ABS" doctor 2>&1) || true
if output_grep_fixed "[WARN] Port: 16395 is in use" "$OUT" && output_grep_fixed "fix: kdeps run --port 16396" "$OUT"; then
    test_passed "doctor - a busy port prints kdeps run --port"
else
    test_failed "doctor - a busy port prints kdeps run --port" "$OUT"
fi

# Each kdeps fix command that doctor printed exists: the command and its flags.
bad=""
while IFS= read -r fix; do
    # shellcheck disable=SC2086 # split the printed command into words
    set -- $fix
    shift
    if ! fr_env "$H3" "$KDEPS_BIN_ABS" "$@" --help >/dev/null 2>&1; then
        bad="$bad [$fix]"
    fi
done < <(sed -n 's/^ *fix: \(kdeps .*\)$/\1/p' <<<"$OUT")
if [ -z "$bad" ]; then
    test_passed "doctor - each kdeps fix command exists"
else
    test_failed "doctor - each kdeps fix command exists" "unknown:$bad"
fi

echo ""
echo "First run E2E: done"
