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

# E2E tests for kdeps model --dry-run and kdeps run --plan: each shows what the
# command does, changes no project file, starts nothing and downloads nothing.


# E2E tests for the model download check: kdeps compares a download with the
# sha256 in the catalog, keeps a file that matches and records it in
# downloads.jsonl, and removes a file that does not match. Also for a download
# whose connection breaks: kdeps continues it, in the same run and in the next.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing the model download check..."

KDEPS_BIN="${KDEPS_BIN:-kdeps}"
SUM_DIR=$(mktemp -d)
SUM_PID=""
CUT_PID=""
sum_cleanup() {
    if [ -n "$CUT_PID" ]; then
        kill "$CUT_PID" 2>/dev/null || true
        wait "$CUT_PID" 2>/dev/null || true
    fi
    if [ -n "$SUM_PID" ]; then
        kill "$SUM_PID" 2>/dev/null || true
        wait "$SUM_PID" 2>/dev/null || true
    fi
    rm -rf "$SUM_DIR"
}
trap sum_cleanup EXIT

# sum_project NAME MODEL writes a workflow with one chat step on MODEL and
# packages it into $SUM_DIR/NAME/out.
sum_project() {
    local dir="$SUM_DIR/$1"
    mkdir -p "$dir/src/resources" "$dir/out"
    cat >"$dir/src/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: $1
  version: "1.0.0"
  targetActionId: respond
YAML
    printf 'actionId: chat\nname: Chat\nchat:\n  model:\n    name: %s\n  context:\n    prompt: hi\n' "$2" \
        >"$dir/src/resources/chat.yaml"
    printf 'actionId: respond\nname: Respond\nflow:\n  requires: [chat]\napiResponse:\n  success: true\n' \
        >"$dir/src/resources/respond.yaml"
    "$KDEPS_BIN" build --to package "$dir/src" --output "$dir/out" >/dev/null 2>&1
}

# sum_prepackage NAME runs bundle prepackage --include-models on the package
# of NAME, which downloads its model into $SUM_DIR/models.
sum_prepackage() {
    local pkg goos goarch
    pkg=$(find "$SUM_DIR/$1/out" -name '*.kdeps' -type f | head -1)
    goos="$(go env GOOS 2>/dev/null || uname -s | tr '[:upper:]' '[:lower:]')"
    goarch="$(go env GOARCH 2>/dev/null || uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/')"
    HOME="$SUM_DIR/home" USERPROFILE="$SUM_DIR/home" KDEPS_MODELS_DIR="$SUM_DIR/models" \
        "$KDEPS_BIN" build --to binary "$pkg" --arch "$goos-$goarch" --include-models \
        --output "$SUM_DIR/$1/out" </dev/null 2>&1
}

sum_main() {
    local port sum out
    if ! command -v python3 >/dev/null 2>&1; then
        test_skipped "model check - no python3 for the local model server"
        return 0
    fi
    mkdir -p "$SUM_DIR/www" "$SUM_DIR/home/.kdeps" "$SUM_DIR/models"
    printf 'GGUF e2e weights' >"$SUM_DIR/www/e2e-ok.gguf"
    printf 'GGUF e2e weights' >"$SUM_DIR/www/e2e-bad.gguf"
    # -u: the "Serving HTTP on ... port N" line must reach the log at once (it is
    # block-buffered on a file without it).
    python3 -u -m http.server 0 --bind 127.0.0.1 --directory "$SUM_DIR/www" >"$SUM_DIR/http.log" 2>&1 &
    SUM_PID=$!
    port=""
    for _ in $(seq 1 20); do
        port=$(grep -oE 'port [0-9]+' "$SUM_DIR/http.log" 2>/dev/null | head -1 | grep -oE '[0-9]+')
        [ -n "$port" ] && break
        sleep 0.5
    done
    if [ -z "$port" ]; then
        test_failed "model check - local model server" "$(cat "$SUM_DIR/http.log")"
        return 0
    fi
    sum=$(python3 -c 'import hashlib,sys;print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' \
        "$SUM_DIR/www/e2e-ok.gguf")
    cat >"$SUM_DIR/home/.kdeps/gguf_versions.yaml" <<YAML
ggufs:
  - alias: "e2e-sum-ok"
    url: "http://127.0.0.1:$port/e2e-ok.gguf"
    sha256: "$sum"
  - alias: "e2e-sum-bad"
    url: "http://127.0.0.1:$port/e2e-bad.gguf"
    sha256: "0000000000000000000000000000000000000000000000000000000000000000"
YAML

    # The catalog sha256 matches: the model is kept and recorded as checked.
    if sum_project e2e-sum-ok e2e-sum-ok; then
        out=$(sum_prepackage e2e-sum-ok)
        if [ -f "$SUM_DIR/models/e2e-ok.gguf" ] &&
            grep -qF "\"file\":\"e2e-ok.gguf\"" "$SUM_DIR/models/downloads.jsonl" 2>/dev/null &&
            grep -qF "\"sha256\":\"$sum\"" "$SUM_DIR/models/downloads.jsonl" &&
            grep -qF '"checked":true' "$SUM_DIR/models/downloads.jsonl"; then
            test_passed "model check - a download with the catalog sha256 is kept and recorded in downloads.jsonl"
        else
            test_failed "model check - a download with the catalog sha256 is kept and recorded in downloads.jsonl" \
                "$(tail -5 <<<"$out") ledger: $(cat "$SUM_DIR/models/downloads.jsonl" 2>/dev/null)"
        fi
    else
        test_failed "model check - a download with the catalog sha256 is kept and recorded in downloads.jsonl" \
            "kdeps build --to package failed"
    fi

    # The catalog sha256 does not match: the model is removed and not bundled.
    if sum_project e2e-sum-bad e2e-sum-bad; then
        out=$(sum_prepackage e2e-sum-bad)
        if [ ! -e "$SUM_DIR/models/e2e-bad.gguf" ] &&
            grep -qF 'model "e2e-sum-bad" not bundled' <<<"$out" &&
            ! grep -qF 'e2e-bad.gguf' "$SUM_DIR/models/downloads.jsonl" 2>/dev/null; then
            test_passed "model check - a download that is not the catalog file is removed"
        else
            test_failed "model check - a download that is not the catalog file is removed" "$(tail -5 <<<"$out")"
        fi
    else
        test_failed "model check - a download that is not the catalog file is removed" "kdeps build --to package failed"
    fi
}

# cut_server writes a model server that ends each of the first connections
# after 3000 of the 10000 bytes, and logs the Range of each request.
cut_server() {
    cat >"$SUM_DIR/cut.py" <<'PY'
import http.server, sys
DATA = bytes((i * 31 + i // 251) % 256 for i in range(10000))
folder, breaks = sys.argv[1], int(sys.argv[2])
open(folder + "/cut.gguf", "wb").write(DATA)
class Host(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        global breaks
        asked = self.headers.get("Range")
        start = int(asked[6:-1]) if asked and self.headers.get("If-Range") == '"v1"' else 0
        print("ASKED", asked, flush=True)
        self.send_response(206 if start else 200)
        self.send_header("ETag", '"v1"')
        self.send_header("Content-Length", str(len(DATA) - start))
        if start:
            self.send_header("Content-Range", f"bytes {start}-{len(DATA) - 1}/{len(DATA)}")
        self.end_headers()
        breaks -= 1
        self.wfile.write(DATA[start:start + 3000] if breaks >= 0 else DATA[start:])
    def log_message(self, *args):
        pass
server = http.server.HTTPServer(("127.0.0.1", 0), Host)
print("port", server.server_port, flush=True)
server.serve_forever()
PY
}

cut_main() {
    local port out name
    name="model download - a connection that breaks continues where it stopped"
    command -v python3 >/dev/null 2>&1 || { test_skipped "$name (no python3)"; return 0; }
    if command -v aria2c >/dev/null 2>&1; then
        test_skipped "$name (aria2c is here, and kdeps uses it)"
        return 0
    fi
    cut_server
    python3 -u "$SUM_DIR/cut.py" "$SUM_DIR" 2 >"$SUM_DIR/cut.log" 2>&1 &
    CUT_PID=$!
    port=""
    for _ in $(seq 1 20); do
        port=$(grep -oE 'port [0-9]+' "$SUM_DIR/cut.log" 2>/dev/null | head -1 | grep -oE '[0-9]+')
        [ -n "$port" ] && break
        sleep 0.5
    done
    printf 'ggufs:\n  - alias: "e2e-cut"\n    url: "http://127.0.0.1:%s/e2e-cut.gguf"\n' "$port" \
        >"$SUM_DIR/home/.kdeps/gguf_versions.yaml"
    if ! sum_project e2e-cut e2e-cut; then
        test_failed "$name" "kdeps build --to package failed"
        return 0
    fi
    out=$(sum_prepackage e2e-cut)
    if cmp -s "$SUM_DIR/cut.gguf" "$SUM_DIR/models/e2e-cut.gguf" &&
        grep -qF "ASKED bytes=3000-" "$SUM_DIR/cut.log" && grep -qF "ASKED bytes=6000-" "$SUM_DIR/cut.log" &&
        [ ! -e "$SUM_DIR/models/e2e-cut.gguf.part" ] && [ ! -e "$SUM_DIR/models/e2e-cut.gguf.part.resume" ]; then
        test_passed "$name"
    else
        test_failed "$name" "$(tail -8 <<<"$out") host: $(cat "$SUM_DIR/cut.log")"
    fi
}

sum_main
cut_main
cd / || true
