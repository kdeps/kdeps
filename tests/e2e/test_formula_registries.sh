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

# E2E: formula registries. kdeps reads formulas from its local copy of each
# registry (~/.kdeps/registries/<owner>/<repo>), so search, info and install
# need no server. The copy here is written by hand, as kdeps upgrade --check leaves it;
# the package archive comes from a local HTTP server.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing formula registries..."

if ! command -v python3 > /dev/null 2>&1; then
    test_skipped "formula registries - python3 not on PATH"
    return 0 2>/dev/null || exit 0
fi

FR_DIR=$(mktemp -d)
FR_HOME="$FR_DIR/home"
mkdir -p "$FR_HOME" "$FR_DIR/www" "$FR_DIR/pkg"
trap 'kill "$FR_PID" 2>/dev/null; rm -rf "$FR_DIR"' EXIT

# A workflow package archive.
cat > "$FR_DIR/pkg/kdeps.pkg.yaml" <<'YEOF'
name: invoice-bot
version: 1.0.0
type: workflow
description: Reads invoices
YEOF
printf 'apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: invoice-bot\ndeploy:\n  apiServer:\n    portNum: 16395\n' > "$FR_DIR/pkg/workflow.yaml"
(cd "$FR_DIR/pkg" && tar -czf "$FR_DIR/www/invoice-bot-1.0.0.kdeps" kdeps.pkg.yaml workflow.yaml)

FR_PORT=$(python3 -c 'import socket; s=socket.socket(); s.bind(("",0)); print(s.getsockname()[1]); s.close()')
(cd "$FR_DIR/www" && python3 -m http.server "$FR_PORT" --bind 127.0.0.1 >/dev/null 2>&1) &
FR_PID=$!
for _ in 1 2 3 4 5 6 7 8 9 10; do
    curl -s -o /dev/null "http://127.0.0.1:$FR_PORT/" && break
    sleep 0.3
done

# The local copy of two registries.
write_formula() { # registry name type tarball description
    local dir="$FR_HOME/.kdeps/registries/$1"
    mkdir -p "$dir/formulas"
    echo "now" > "$dir/.fetched"
    printf 'name: %s\nversion: 1.0.0\ntype: %s\ntarball: %s\ndescription: %s\ntags: [e2e]\n' \
        "$2" "$3" "$4" "$5" > "$dir/formulas/$2.yaml"
}
write_formula kdeps/registry invoice-bot workflow "http://127.0.0.1:$FR_PORT/invoice-bot-1.0.0.kdeps" "Reads invoices"
write_formula acme/tools scraper component "http://127.0.0.1:$FR_PORT/missing.komponent" "Scrapes pages"
printf 'registries:\n  - acme/tools\n' > "$FR_HOME/config.yaml"

fr() { (cd "$FR_DIR" && HOME="$FR_HOME" USERPROFILE="$FR_HOME" KDEPS_CONFIG_PATH="$FR_HOME/config.yaml" \
    KDEPS_AGENTS_DIR="$FR_HOME/agents" "$KDEPS_BIN" "$@" 2>&1); }

OUT=$(fr search invoice)
if output_grep "invoice-bot +workflow +1.0.0" "$OUT" && ! output_grep "scraper" "$OUT"; then
    test_passed "formula registries - search matches a description, not other formulas"
else
    test_failed "formula registries - search" "$OUT"
fi

# Git Bash on Windows rewrites an argument that starts with / as a path; keep /^...
OUT=$(MSYS2_ARG_CONV_EXCL='/^' fr search '/^scr/')
if output_grep "acme/tools/scraper" "$OUT"; then
    test_passed "formula registries - /regex/ search finds a formula in another registry, named with it"
else
    test_failed "formula registries - regex search" "$OUT"
fi

OUT=$(fr info acme/tools/scraper)
if output_grep "Registry: +acme/tools" "$OUT" && output_grep "formulas/scraper.yaml" "$OUT"; then
    test_passed "formula registries - info owner/repo/name shows the formula and where it comes from"
else
    test_failed "formula registries - info" "$OUT"
fi

OUT=$(unset KDEPS_API_AUTH_TOKEN; fr install invoice-bot)
if output_grep "Downloading invoice-bot@1.0.0" "$OUT" && [ -f "$FR_HOME/agents/invoice-bot/workflow.yaml" ]; then
    test_passed "formula registries - install downloads the formula's archive and installs the agent"
else
    test_failed "formula registries - install" "$OUT"
fi

if output_grep "kdeps run invoice-bot --dev" "$OUT"; then
    test_passed "formula registries - the next step of an agent with an API makes its token"
else
    test_failed "formula registries - next step makes the API token" "$OUT"
fi

OUT=$(fr install invoice-bot@9.9.9)
if output_grep "the registry has version 1.0.0, not 9.9.9" "$OUT"; then
    test_passed "formula registries - a version the registry does not have is refused"
else
    test_failed "formula registries - pinned version" "$OUT"
fi

# An upgrade keeps the user's files, and a failed one keeps the installed agent.
FR_AGENT="$FR_HOME/agents/invoice-bot"
serve_registry() { # version sha256
    mkdir -p "$FR_DIR/reg/registry-HEAD/formulas" "$FR_DIR/www/kdeps/registry/tar.gz" "$FR_DIR/www/acme/tools/tar.gz"
    printf 'name: invoice-bot\nversion: %s\ntype: workflow\ntarball: http://127.0.0.1:%s/invoice-bot-1.1.0.kdeps\nsha256: %s\n' \
        "$1" "$FR_PORT" "$2" > "$FR_DIR/reg/registry-HEAD/formulas/invoice-bot.yaml"
    (cd "$FR_DIR/reg" && tar -czf "$FR_DIR/www/kdeps/registry/tar.gz/HEAD" registry-HEAD)
    (cd "$FR_HOME/.kdeps/registries/acme" && tar -czf "$FR_DIR/www/acme/tools/tar.gz/HEAD" tools)
}
export KDEPS_REGISTRY_ARCHIVE_URL="http://127.0.0.1:$FR_PORT"
sed 's/version: 1.0.0/version: 1.1.0/' "$FR_DIR/pkg/kdeps.pkg.yaml" > "$FR_DIR/pkg/new.yaml" &&
    mv "$FR_DIR/pkg/new.yaml" "$FR_DIR/pkg/kdeps.pkg.yaml"
(cd "$FR_DIR/pkg" && tar -czf "$FR_DIR/www/invoice-bot-1.1.0.kdeps" kdeps.pkg.yaml workflow.yaml)
echo "KEY=mine" > "$FR_AGENT/.env"

serve_registry 1.1.0 0000000000000000000000000000000000000000000000000000000000000000
OUT=$(fr upgrade invoice-bot)
if output_grep "sha256 mismatch" "$OUT" && [ -f "$FR_AGENT/workflow.yaml" ] && [ -f "$FR_AGENT/.env" ]; then
    test_passed "formula registries - a failed upgrade keeps the installed agent"
else
    test_failed "formula registries - a failed upgrade keeps the installed agent" "$OUT $(ls -A "$FR_AGENT")"
fi

serve_registry 1.1.0 "$(python3 -c 'import hashlib,sys; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$FR_DIR/www/invoice-bot-1.1.0.kdeps")"
OUT=$(fr upgrade --check)
if output_grep "invoice-bot 1.0.0 -> 1.1.0: kdeps upgrade invoice-bot" "$OUT"; then
    test_passed "formula registries - update lists a package with a newer version"
else
    test_failed "formula registries - update lists a package with a newer version" "$OUT"
fi

mkdir -p "$FR_DIR/www/assets" && echo '{"items":{}}' > "$FR_DIR/www/assets/index.json"
OUT=$(KDEPS_ASSETS_URL="http://127.0.0.1:$FR_PORT/assets" fr upgrade)
if output_grep "invoice-bot 1.0.0 -> 1.1.0: kdeps upgrade invoice-bot" "$OUT" && grep -q "1.0.0" "$FR_AGENT/kdeps.pkg.yaml"; then
    test_passed "formula registries - upgrade with no name lists the package and leaves it as it is"
else
    test_failed "formula registries - upgrade with no name lists the package" "$OUT"
fi

OUT=$(fr upgrade kdeps/registry/invoice-bot)
if output_grep "Upgraded invoice-bot 1.0.0 -> 1.1.0" "$OUT" && output_grep "Kept your .env" "$OUT" &&
    grep -q "KEY=mine" "$FR_AGENT/.env" && output_grep "invoice-bot +1.1.0" "$(fr list)"; then
    test_passed "formula registries - upgrade installs the new version and keeps the .env"
else
    test_failed "formula registries - upgrade" "$OUT"
fi

OUT=$(fr upgrade invoice-bot)
if output_grep "invoice-bot 1.1.0 is the newest version" "$OUT"; then
    test_passed "formula registries - upgrade says when there is nothing newer"
else
    test_failed "formula registries - upgrade says when there is nothing newer" "$OUT"
fi

OUT=$(fr uninstall ..)
if output_grep "cannot name a package" "$OUT" && [ -d "$FR_AGENT" ]; then
    test_passed "formula registries - uninstall refuses a path"
else
    test_failed "formula registries - uninstall refuses a path" "$OUT"
fi

# A repository on GitHub needs no formula.
mkdir -p "$FR_DIR/gh/bot-HEAD" "$FR_DIR/www/acme/bot/tar.gz"
printf 'apiVersion: kdeps.io/v1\nkind: Workflow\nmetadata:\n  name: hub-bot\n  version: 1.0.0\n' > "$FR_DIR/gh/bot-HEAD/workflow.yaml"
(cd "$FR_DIR/gh" && tar -czf "$FR_DIR/www/acme/bot/tar.gz/HEAD" bot-HEAD && cp "$FR_DIR/www/acme/bot/tar.gz/HEAD" "$FR_DIR/www/acme/bot/tar.gz/v1.0.0")
OUT=$(fr install https://github.com/acme/bot)
if output_grep "Installed hub-bot" "$OUT" && output_grep "kdeps run hub-bot" "$OUT" &&
    [ -f "$FR_HOME/agents/hub-bot/workflow.yaml" ]; then
    test_passed "formula registries - install takes the address of a GitHub repository"
else
    test_failed "formula registries - install takes the address of a GitHub repository" "$OUT"
fi

OUT=$(fr upgrade acme/bot@v1.0.0)
if output_grep "hub-bot 1.0.0: nothing new in acme/bot@v1.0.0" "$OUT"; then
    test_passed "formula registries - upgrade takes a tag of a GitHub repository"
else
    test_failed "formula registries - upgrade takes a tag of a GitHub repository" "$OUT"
fi

OUT="$(fr install acme/none) $(fr install invoice-bto) $(fr run hub-bto)"
if output_grep "no public repository acme/none" "$OUT" && output_grep 'did you mean "invoice-bot"' "$OUT" &&
    output_grep 'did you mean "hub-bot"' "$OUT"; then
    test_passed "formula registries - a wrong name gets a reason or a suggestion"
else
    test_failed "formula registries - a wrong name gets a reason or a suggestion" "$OUT"
fi
unset KDEPS_REGISTRY_ARCHIVE_URL

OUT=$(fr config)
if output_grep "Backend: " "$OUT" && output_grep "acme/tools +downloaded [n0-9]" "$OUT" && output_grep "kdeps/registry +downloaded [n0-9]" "$OUT"; then
    test_passed "formula registries - kdeps config lists each registry and its download time"
else
    test_failed "formula registries - kdeps config" "$OUT"
fi

# kdeps publish reads the manifest of a served release archive.
mkdir -p "$FR_DIR/rel/invoice-bot-1.0.0"
cp "$FR_DIR/pkg/kdeps.pkg.yaml" "$FR_DIR/pkg/workflow.yaml" "$FR_DIR/rel/invoice-bot-1.0.0/"
(cd "$FR_DIR/rel" && tar -czf "$FR_DIR/www/release.tar.gz" invoice-bot-1.0.0)
OUT=$(fr publish "http://127.0.0.1:$FR_PORT/release.tar.gz")
if output_grep "^name: invoice-bot" "$OUT" && output_grep "^type: workflow" "$OUT" && output_grep "^sha256: [0-9a-f]{64}" "$OUT"; then
    test_passed "formula registries - create writes a formula from an archive's manifest"
else
    test_failed "formula registries - create" "$OUT"
fi

# kdeps.pkg.yaml is optional: a new project can be published as it is.
(cd "$FR_DIR/rel" && HOME="$FR_HOME" USERPROFILE="$FR_HOME" "$KDEPS_BIN" new bill >/dev/null 2>&1 &&
    tar -czf "$FR_DIR/www/bill.tar.gz" bill)
OUT=$(fr publish "http://127.0.0.1:$FR_PORT/bill.tar.gz")
if output_grep "^name: bill" "$OUT" && output_grep "^version: 1.0.0" "$OUT" && output_grep "^type: workflow" "$OUT"; then
    test_passed "formula registries - create reads a project of kdeps new"
else
    test_failed "formula registries - create reads a project of kdeps new" "$OUT"
fi

# In a project folder, kdeps publish names the steps that are missing.
OUT=$(fr publish rel/bill)
if output_grep "git init -b main" "$OUT" && output_grep "git push -u origin HEAD v1.0.0" "$OUT"; then
    test_passed "formula registries - publish in a project folder prints the steps to GitHub"
else
    test_failed "formula registries - publish in a project folder" "$OUT"
fi

OUT=$(fr publish --no-fetch "https://github.com/acme/invoice-bot/archive/refs/tags/v2.0.0.tar.gz")
if output_grep "^version: 2.0.0" "$OUT" && output_grep "^github: acme/invoice-bot" "$OUT"; then
    test_passed "formula registries - create --no-fetch names the package from a GitHub release URL"
else
    test_failed "formula registries - create --no-fetch" "$OUT"
fi

OUT=$(KDEPS_EDITOR=true fr edit acme/tools/scraper)
if output_grep "github.com/acme/tools/blob/HEAD/formulas/scraper.yaml" "$OUT"; then
    test_passed "formula registries - edit opens the formula and prints where to publish the change"
else
    test_failed "formula registries - edit" "$OUT"
fi

OUT=$(fr commands --verbose)
if output_grep "^publish +" "$OUT" && output_grep "^upgrade +" "$OUT"; then
    test_passed "formula registries - kdeps commands lists every command"
else
    test_failed "formula registries - kdeps commands" "$OUT"
fi

echo ""
echo "Formula registry E2E tests complete."
