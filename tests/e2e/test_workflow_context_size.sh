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

# E2E: context.contextLength sets the context of a local model. llama-server
# starts with it, the chats with one model share the largest size, and Ollama
# gets it with each request.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing the context size of local models..."
without_llm_override

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "context size - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi
case "$(uname -s)" in
MINGW* | MSYS* | CYGWIN*)
    # Go on Windows starts no file with no extension: the fake servers are shell scripts.
    test_skipped "context size - the fake model servers are shell scripts"
    return 0 2>/dev/null || exit 0
    ;;
esac

CS_DIR=$(mktemp -d)
CS_PID=""
trap 'kill $CS_PID 2>/dev/null; rm -rf "$CS_DIR"' EXIT
mkdir -p "$CS_DIR/bin" "$CS_DIR/gguf" "$CS_DIR/ollama"

# A fake llama-server: it notes its flags, then runs the mock LLM on its port.
cat > "$CS_DIR/bin/llama-server" <<EOF
#!/bin/sh
echo "\$*" >> "$CS_DIR/flags.txt"
while [ \$# -gt 0 ]; do [ "\$1" = --port ] && port=\$2; shift; done
exec python3 "$SCRIPT_DIR/helpers/mock_llm.py" "\$port" "$CS_DIR/gguf.log"
EOF
printf '#!/bin/sh\nexit 0\n' > "$CS_DIR/bin/ollama"
chmod +x "$CS_DIR/bin/llama-server" "$CS_DIR/bin/ollama"
printf 'GGUF' > "$CS_DIR/model.gguf"

cat > "$CS_DIR/gguf/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: context-gguf, version: "1.0.0", targetActionId: second}
resources:
  - actionId: first
    name: First
    chat:
      model: {name: "$CS_DIR/model.gguf", backend: gguf}
      context: {prompt: "hello"}
  - actionId: second
    name: Second
    flow: {requires: [first]}
    chat:
      model: {name: "$CS_DIR/model.gguf", backend: gguf}
      context: {prompt: "hello", contextLength: 20000}
EOF
OUT=$(KDEPS_LLAMA_SERVER_BIN="$CS_DIR/bin/llama-server" timeout 120 "$KDEPS_BIN" run "$CS_DIR/gguf/workflow.yaml" 2>&1 < /dev/null)
FLAGS=$(cat "$CS_DIR/flags.txt" 2>/dev/null)
# On a busy machine the fake server can be slow to answer, and kdeps then
# starts it once more without the GPU flag. That is still one server for both
# chats: a second server for the second chat would be a second line of the
# same kind, or a line with another size.
CS_GPU=$(echo "$FLAGS" | grep -c -- "--n-gpu-layers")
CS_CPU=$(echo "$FLAGS" | grep . | grep -vc -- "--n-gpu-layers")
CS_OTHER=$(echo "$FLAGS" | grep . | grep -vcE -- "--ctx-size 20000( |$)")
if echo "$OUT" | grep -q "MOCK REPLY" && [ "$((CS_GPU + CS_CPU))" -ge 1 ] && [ "$CS_GPU" -le 1 ] &&
    [ "$CS_CPU" -le 1 ] && [ "$CS_OTHER" -eq 0 ]; then
    test_passed "context size - llama-server starts once, with the largest size of the chats"
else
    test_failed "context size - llama-server starts once, with the largest size of the chats" "flags=$FLAGS out=$(echo "$OUT" | tail -8)"
fi

CS_PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
python3 "$SCRIPT_DIR/helpers/mock_llm.py" "$CS_PORT" "$CS_DIR/ollama.log" > /dev/null 2>&1 &
CS_PID=$!
for _ in $(seq 50); do curl -s -o /dev/null "http://127.0.0.1:${CS_PORT}/" && break; sleep 0.1; done
cat > "$CS_DIR/ollama/workflow.yaml" <<'EOF'
apiVersion: kdeps.io/v1
kind: Workflow
metadata: {name: context-ollama, version: "1.0.0", targetActionId: ask}
resources:
  - actionId: ask
    name: Ask
    chat:
      model: {name: fake, backend: ollama}
      context: {prompt: "hello", contextLength: 20000}
EOF
OUT=$(PATH="$CS_DIR/bin:$PATH" OLLAMA_HOST="127.0.0.1:${CS_PORT}" \
    timeout 120 "$KDEPS_BIN" run "$CS_DIR/ollama/workflow.yaml" 2>&1 < /dev/null)
if echo "$OUT" | grep -q "MOCK REPLY" && grep -q '"num_ctx": *20000' "$CS_DIR/ollama.log" &&
    grep -q '"truncate": *false' "$CS_DIR/ollama.log"; then
    test_passed "context size - Ollama gets the size, and drops no messages"
else
    test_failed "context size - Ollama gets the size, and drops no messages" "$(cat "$CS_DIR/ollama.log" 2>/dev/null) out=$(echo "$OUT" | tail -8)"
fi

echo ""
