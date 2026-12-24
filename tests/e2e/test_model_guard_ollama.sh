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

# E2E: an Ollama that kdeps starts runs under a model guard, and stops
# models.linger (10s) after kdeps exits. A fake ollama on PATH serves the
# mock LLM for `ollama serve`. models.parallel reaches Ollama as
# OLLAMA_NUM_PARALLEL.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the model guard with Ollama..."
without_llm_override

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "model guard ollama - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi
case "$(uname -s)" in
MINGW* | MSYS* | CYGWIN*)
    # Go on Windows starts no file with no extension: the fake ollama is a shell script.
    test_skipped "model guard ollama - the fake ollama is a shell script"
    return 0 2>/dev/null || exit 0
    ;;
esac

free_port() { python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])'; }

OG_DIR=$(mktemp -d)
trap 'rm -rf "$OG_DIR"' EXIT
OG_PORT=$(free_port)
mkdir -p "$OG_DIR/bin" "$OG_DIR/wf/resources"
cat > "$OG_DIR/bin/ollama" <<EOF
#!/bin/sh
# A fake ollama: serve runs the mock LLM on OLLAMA_HOST; list tells if it answers.
addr=\${OLLAMA_HOST#http://}
case "\$1" in
serve) echo "\${OLLAMA_NUM_PARALLEL:-unset}" > "$OG_DIR/parallel.txt"; exec python3 "$SCRIPT_DIR/helpers/mock_llm.py" "\${addr##*:}" "$OG_DIR/requests.log" ;;
list) curl -s -o /dev/null --max-time 2 "http://\$addr/" ;;
*) exit 0 ;;
esac
EOF
chmod +x "$OG_DIR/bin/ollama"

cat > "$OG_DIR/wf/resources/llm.yaml" <<'EOF'
actionId: llm
name: Chat
chat:
  model:
    name: fake
    backend: ollama
  context:
    prompt: "{{ input('message') }}"
EOF
cat > "$OG_DIR/wf/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: guard-ollama
  version: "1.0.0"
  targetActionId: llm
deploy:
  input:
    sources: [interactive]
EOF

# The executor defaults set models.parallel: 3.
OG_ASSETS="$OG_DIR/assets"
mkdir -p "$OG_ASSETS"
for f in "$KDEPS_ASSETS_SRC"/*; do [ "$(basename "$f")" = defaults ] || ln -s "$f" "$OG_ASSETS/"; done
cp -R "$KDEPS_ASSETS_SRC/defaults" "$OG_ASSETS/defaults"
sed -i.bak 's/^  parallel: 0 /  parallel: 3 /' "$OG_ASSETS/defaults/executors.yaml"

ollama_up() { [ "$(curl -s -o /dev/null -w '%{http_code}' --max-time 3 "http://127.0.0.1:${OG_PORT}/" 2>/dev/null)" = "200" ]; }

OUT=$(cd "$OG_DIR/wf" && printf 'hello\n/quit\n' | PATH="$OG_DIR/bin:$PATH" \
    KDEPS_MODELS_DIR="$OG_DIR/models" KDEPS_DEFAULT_BACKEND=ollama \
    KDEPS_ASSETS_DIR="$OG_DIR/store" KDEPS_ASSETS_SRC="$OG_ASSETS" \
    OLLAMA_HOST="127.0.0.1:${OG_PORT}" KDEPS_LLM_BASE_URL="http://127.0.0.1:${OG_PORT}/v1" \
    timeout 120 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
if echo "$OUT" | grep -q 'MOCK REPLY'; then
    test_passed "model guard ollama - a chat answers from the Ollama kdeps started"
else
    test_failed "model guard ollama - a chat answers from the Ollama kdeps started" "$(echo "$OUT" | tail -15)"
fi

if [ "$(cat "$OG_DIR/parallel.txt" 2>/dev/null)" = "3" ]; then
    test_passed "model guard ollama - models.parallel reaches ollama serve"
else
    test_failed "model guard ollama - models.parallel reaches ollama serve" \
        "OLLAMA_NUM_PARALLEL=$(cat "$OG_DIR/parallel.txt" 2>/dev/null)"
fi

STOPPED=""
for _ in $(seq 1 30); do
    if ! ollama_up; then
        STOPPED=1
        break
    fi
    sleep 1
done
if [ -n "$STOPPED" ]; then
    test_passed "model guard ollama - Ollama stops after kdeps exits"
else
    test_failed "model guard ollama - Ollama stops after kdeps exits" "port $OG_PORT still answers"
    pkill -f "mock_llm.py ${OG_PORT}" 2>/dev/null
fi

echo ""
echo "model guard ollama E2E tests complete."
