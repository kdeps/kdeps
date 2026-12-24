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

# E2E tests for kdeps doctor with a workflow: kdeps connects to each MCP
# server that a chat tool names and checks that the tools are there.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo ""
echo "Testing kdeps doctor with a workflow (MCP servers)..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "doctor mcp - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

DM_DIR=$(mktemp -d)
HTTP_PID=""
trap 'kill $HTTP_PID 2>/dev/null; rm -rf "$DM_DIR"' EXIT
HTTP_PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1])')
MOCK="$(to_native_path "$SCRIPT_DIR/helpers/mock_mcp.py")"
PY="$(to_native_path "$(command -v python3)")"

python3 "$SCRIPT_DIR/helpers/mock_mcp.py" --http "$HTTP_PORT" > /dev/null 2>&1 &
HTTP_PID=$!

# dm_project writes a project in folder $1 whose chat step calls the tools
# $3... on the MCP server that the mcp: lines $2 describe.
dm_project() {
    local dir="$DM_DIR/$1" mcp="$2" name
    shift 2
    mkdir -p "$dir/resources"
    cat > "$dir/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: doctor-mcp
  version: "1.0.0"
  targetActionId: chat
YAML
    {
        printf 'actionId: chat\nname: Chat\nchat:\n  model:\n    name: llama3.2:1b\n'
        printf '  context:\n    role: user\n    prompt: hi\n'
        [ "$#" -gt 0 ] && printf '  tools:\n    list:\n'
        for name in "$@"; do
            printf '      - name: %s\n        description: a tool\n        mcp: %s\n' "$name" "$mcp"
        done
    } > "$dir/resources/chat.yaml"
}

# dm_check runs kdeps doctor on $2 and checks that the output has $3 and the
# exit code is $4 (pass, fail or any).
dm_check() {
    local label="$1" path="$2" want="$3" code="$4" out rc
    out=$("$KDEPS_BIN" doctor "$path" </dev/null 2>&1)
    rc=$?
    if ! printf '%s\n' "$out" | grep -qF -- "$want"; then
        test_failed "doctor mcp - $label" "no line: $want; got: $(printf '%s\n' "$out" | grep -i mcp | head -5)"
        return
    fi
    if [ "$code" = fail ] && [ "$rc" -eq 0 ]; then
        test_failed "doctor mcp - $label" "kdeps doctor exited 0"
        return
    fi
    test_passed "doctor mcp - $label"
}

dm_main() {
    dm_project stdio "{server: \"$PY\", args: [\"$MOCK\"]}" echo getenv
    # The other checks depend on this computer, so only the MCP line counts.
    dm_check "a stdio server with the tools passes" "$DM_DIR/stdio" \
        "[PASS] MCP server $PY $MOCK: connected, has echo, getenv (2 tool(s) in all)" any

    dm_project missing "{server: \"$PY\", args: [\"$MOCK\"]}" echo search
    dm_check "a tool the server does not have fails" "$DM_DIR/missing/workflow.yaml" \
        "connected, but it has no tool search (it has: echo, getenv)" fail

    dm_project http "{url: \"http://127.0.0.1:$HTTP_PORT/mcp\"}" echo
    local up=0
    for _ in $(seq 1 50); do
        python3 -c "import socket;socket.create_connection(('127.0.0.1',$HTTP_PORT),1)" 2>/dev/null && { up=1; break; }
        sleep 0.1
    done
    [ "$up" = 1 ] || echo "  the mock MCP server did not start on port $HTTP_PORT"
    dm_check "a remote server (Streamable HTTP) passes" "$DM_DIR/http" \
        "[PASS] MCP server http://127.0.0.1:$HTTP_PORT/mcp: connected, has echo" any

    dm_project down "{url: \"http://127.0.0.1:1/mcp\"}" echo
    dm_check "a server that does not answer fails" "$DM_DIR/down" \
        "[FAIL] MCP server http://127.0.0.1:1/mcp: cannot connect:" fail

    dm_project none "{server: \"$PY\", args: [\"$MOCK\"]}"
    dm_check "a workflow with no MCP server says so" "$DM_DIR/none" \
        "[PASS] MCP servers: no chat tool names an MCP server or an A2A agent" any
}

dm_main
