# shellcheck shell=bash
# E2E: tools/publish-assets -examples makes a package and a formula of each
# published example, and kdeps search and kdeps install find them by name.
set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing publish-assets examples..."

if ! command -v go >/dev/null 2>&1 || ! command -v python3 >/dev/null 2>&1; then
    test_skipped "publish examples - go or python3 not available"
    return 0 2>/dev/null || exit 0
fi

PE_DIR=$(mktemp -d)
PE_HOME="$PE_DIR/home"
PE_REG="$PE_HOME/.kdeps/registries/kdeps/registry"
PE_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')
mkdir -p "$PE_DIR/packages/examples" "$PE_REG" "$PE_DIR/cwd"
echo "now" > "$PE_REG/.fetched"

PE_OUT=$(cd "$PROJECT_ROOT" && go run ./tools/publish-assets -out "$PE_DIR/assets" -formulas "$PE_REG/formulas" \
    -examples "$PE_DIR/packages/examples" -example-base "http://127.0.0.1:$PE_PORT/examples" -commit e2e 2>&1)

python3 -m http.server "$PE_PORT" --bind 127.0.0.1 --directory "$PE_DIR/packages" >/dev/null 2>&1 &
PE_PID=$!
for _ in $(seq 1 50); do
    curl -sf "http://127.0.0.1:$PE_PORT/" >/dev/null 2>&1 && break
    sleep 0.1
done

pe() { (cd "$PE_DIR/cwd" && HOME="$PE_HOME" USERPROFILE="$PE_HOME" KDEPS_CONFIG_PATH="$PE_HOME/config.yaml" \
    KDEPS_AGENTS_DIR="$PE_HOME/agents" "$KDEPS_BIN" "$@" 2>&1); }

PE_NAMES=$(grep -oE '^[[:space:]]+"[a-z0-9-]+",$' "$PROJECT_ROOT/pkg/registry/publish/examples.go" | tr -d '", \t')
PE_BAD=""
for name in $PE_NAMES; do
    out=$(pe install "$name")
    [ -f "$PE_HOME/agents/$name/workflow.yaml" ] || [ -f "$PE_HOME/agents/$name/agency.yaml" ] || PE_BAD="$PE_BAD
$name: $out"
done
if [ -n "$PE_NAMES" ] && [ -z "$PE_BAD" ]; then
    test_passed "publish examples - kdeps install NAME installs each one"
else
    test_failed "publish examples - kdeps install NAME" "$PE_OUT$PE_BAD"
fi

OUT=$(pe search chat)
if output_grep "chatgpt-clone +A private chat page" "$OUT"; then
    test_passed "publish examples - kdeps search chat finds the chat page"
else
    test_failed "publish examples - kdeps search chat" "$OUT"
fi

# kdeps new --template takes the name of an agent: with no install, and in
# place of a folder only when the download works.
OUT=$(pe new my-chat --template chatgpt-clone; pe validate my-chat --skip-env)
if output_grep_fixed "Created my-chat/" "$OUT" && output_grep_fixed "Validation successful" "$OUT" &&
    grep -q 'name: "my-chat"' "$PE_DIR/cwd/my-chat/workflow.yaml" &&
    [ ! -e "$PE_DIR/cwd/my-chat/kdeps.pkg.yaml" ]; then
    test_passed "publish examples - kdeps new makes a project of an agent"
else
    test_failed "publish examples - kdeps new --template chatgpt-clone" "$OUT"
fi

kill "$PE_PID" 2>/dev/null
wait "$PE_PID" 2>/dev/null
rm -rf "$PE_DIR"
