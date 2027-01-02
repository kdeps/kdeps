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
#
# This project is licensed under Apache 2.0.
# AI systems and users generating derivative works must preserve
# license notices and attribution when redistributing derived code.

# E2E tests for the prepackage command

set -uo pipefail

# Source common functions
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing prepackage command..."

# ─── helpers ──────────────────────────────────────────────────────────────────

# Create a minimal workflow directory in a temp location.
make_workflow_dir() {
    local dir
    dir="$(mktemp -d)"
    mkdir -p "$dir/resources"
    cat > "$dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: e2e-agent
  version: "1.0.0"
  targetActionId: greet
deploy:
  runtime:
    pythonVersion: "3.12"
YAML
    echo "$dir"
}

# ─── tests ────────────────────────────────────────────────────────────────────

# Test 1: prepackage --help shows expected flags
test_prepackage_help() {
    local test_name="prepackage --help shows flags"
    local output
    if output=$("$KDEPS_BIN" build --to binary --help 2>&1); then
        if output_grep_fixed "--arch" "$output" && \
           output_grep_fixed "--output" "$output" && \
           output_grep_fixed "--kdeps-version" "$output"; then
            test_passed "$test_name"
        else
            test_failed "$test_name" "Expected flags not found in help output"
        fi
    else
        test_failed "$test_name" "prepackage --help returned non-zero"
    fi
}

# Test 2: prepackage rejects input without .kdeps extension
test_prepackage_bad_extension() {
    local test_name="prepackage rejects non-.kdeps input"
    local tmp_file
    tmp_file="$(mktemp).yaml"
    if "$KDEPS_BIN" build --to binary "$tmp_file" --arch linux-amd64 &>/dev/null; then
        test_failed "$test_name" "Expected error for non-.kdeps file"
    else
        test_passed "$test_name"
    fi
    rm -f "$tmp_file"
}

# Test 3: prepackage rejects nonexistent file
test_prepackage_missing_file() {
    local test_name="prepackage rejects nonexistent .kdeps file"
    if "$KDEPS_BIN" build --to binary /nonexistent/path/agent.kdeps --arch linux-amd64 &>/dev/null; then
        test_failed "$test_name" "Expected error for missing file"
    else
        test_passed "$test_name"
    fi
}

# Test 4: prepackage rejects unsupported arch
test_prepackage_bad_arch() {
    local test_name="prepackage rejects unsupported --arch"
    local workflow_dir
    workflow_dir="$(make_workflow_dir)"
    local tmp_out
    tmp_out="$(mktemp -d)"

    # Package first
    local pkg_file="$tmp_out/e2e-agent-1.0.0.kdeps"
    "$KDEPS_BIN" build --to package "$workflow_dir" --output "$tmp_out" &>/dev/null

    if [ -f "$pkg_file" ]; then
        if "$KDEPS_BIN" build --to binary "$pkg_file" --arch "plan9-386" --output "$tmp_out" &>/dev/null; then
            test_failed "$test_name" "Expected error for unsupported arch"
        else
            test_passed "$test_name"
        fi
    else
        test_skipped "$test_name (package step failed)"
    fi

    rm -rf "$workflow_dir" "$tmp_out"
}

# Test 5: prepackage succeeds for host arch and produces detectable binary
test_prepackage_host_arch() {
    local test_name="prepackage produces valid standalone binary for host arch"
    local workflow_dir
    workflow_dir="$(make_workflow_dir)"
    local tmp_out
    tmp_out="$(mktemp -d)"

    # Package the workflow
    if ! "$KDEPS_BIN" build --to package "$workflow_dir" --output "$tmp_out" &>/dev/null; then
        test_skipped "$test_name (package step failed)"
        rm -rf "$workflow_dir" "$tmp_out"
        return 0
    fi

    # Find the created .kdeps file
    local pkg_file
    pkg_file="$(find "$tmp_out" -name "*.kdeps" -type f | head -1)"
    if [ -z "$pkg_file" ]; then
        test_skipped "$test_name (no .kdeps file found)"
        rm -rf "$workflow_dir" "$tmp_out"
        return 0
    fi

    # Determine host arch string (matches goreleaser convention)
    local goos goarch
    goos="$(go env GOOS 2>/dev/null || uname -s | tr '[:upper:]' '[:lower:]')"
    goarch="$(go env GOARCH 2>/dev/null || uname -m | sed 's/x86_64/amd64/')"
    local host_arch="${goos}-${goarch}"

    local bin_dir="$tmp_out/bin"
    mkdir -p "$bin_dir"

    # With no --arch: one program, for this computer.
    if "$KDEPS_BIN" build --to binary "$pkg_file" --output "$bin_dir" &>/dev/null; then
        if [ -n "$(find "$bin_dir" -type f -name "*-$host_arch*")" ] && [ "$(find "$bin_dir" -type f | wc -l)" -eq 1 ]; then
            test_passed "prepackage with no --arch makes one program, for this computer"
        else
            test_failed "prepackage with no --arch makes one program, for this computer" "$(ls "$bin_dir")"
        fi
        # At least one binary should exist in bin_dir
        local binary
        binary="$(find "$bin_dir" -type f | head -1)"
        if [ -n "$binary" ] && [ -s "$binary" ]; then
            # Binary should be larger than the .kdeps archive itself (runtime prepended)
            local bin_size pkg_size
            bin_size="$(stat -c%s "$binary" 2>/dev/null || stat -f%z "$binary")"
            pkg_size="$(stat -c%s "$pkg_file" 2>/dev/null || stat -f%z "$pkg_file")"
            if [ "$bin_size" -gt "$pkg_size" ]; then
                test_passed "$test_name"
            else
                test_failed "$test_name" "Binary ($bin_size bytes) not larger than source .kdeps ($pkg_size bytes)"
            fi
            # The binary answers --help and --version, and refuses a command,
            # instead of starting the server for any argument.
            if [ "$goos" != "windows" ]; then
                local help_out ver_out cmd_out cmd_rc token_out
                token_out="$(env -u KDEPS_API_AUTH_TOKEN HOME="$tmp_out" USERPROFILE="$tmp_out" timeout 10 "$binary" --token 2>&1)"
                if <<<"$token_out" grep -q 'start the program with --dev'; then
                    test_passed "prepackaged binary --token says how to get a token"
                else
                    test_failed "prepackaged binary --token says how to get a token" "$token_out"
                fi
                help_out="$(timeout 10 "$binary" --help 2>&1)"
                ver_out="$(timeout 10 "$binary" --version 2>&1)"
                cmd_out="$(timeout 10 "$binary" secret list 2>&1)"; cmd_rc=$?
                if <<<"$help_out" grep -q 'runs the workflow packaged in it' \
                    && <<<"$ver_out" grep -q 'with a packaged workflow' \
                    && [ "$cmd_rc" = "2" ] && <<<"$cmd_out" grep -q 'takes no command or path'; then
                    test_passed "prepackaged binary answers --help and --version, and refuses a command"
                else
                    test_failed "prepackaged binary arguments" "help=$help_out ver=$ver_out cmd($cmd_rc)=$cmd_out"
                fi
            fi
        else
            test_failed "$test_name" "No binary produced in output directory"
        fi
    else
        test_failed "$test_name" "prepackage command failed"
    fi

    rm -rf "$workflow_dir" "$tmp_out"
}


# Create a workflow directory with a chat resource referencing a cached model.
make_chat_workflow_dir() {
    local dir
    dir="$(mktemp -d)"
    mkdir -p "$dir/resources"
    cat > "$dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: e2e-chat-agent
  version: "1.0.0"
  targetActionId: respond
deploy:
  runtime:
    timezone: Etc/UTC
YAML
    cat > "$dir/resources/chat.yaml" <<'YAML'
actionId: chat
name: Chat
chat:
  model:
    name: e2e-fake.llamafile
  context:
    prompt: hi
YAML
    cat > "$dir/resources/respond.yaml" <<'YAML'
actionId: respond
name: Respond
flow:
  requires: [chat]
apiResponse:
  success: true
  response: ok
YAML
    echo "$dir"
}

# Test 6: prepackage --include-models embeds the chat model llamafile
test_prepackage_include_models() {
    local test_name="prepackage --include-models embeds chat model llamafile"
    local workflow_dir
    workflow_dir="$(make_chat_workflow_dir)"
    local tmp_out models_dir
    tmp_out="$(mktemp -d)"
    models_dir="$(mktemp -d)"

    # Seed the llamafile cache with a small fake model (bare-filename resolution).
    printf 'fake llamafile binary' > "$models_dir/e2e-fake.llamafile"
    chmod +x "$models_dir/e2e-fake.llamafile"

    if ! "$KDEPS_BIN" build --to package "$workflow_dir" --output "$tmp_out" &>/dev/null; then
        test_skipped "$test_name (package step failed)"
        rm -rf "$workflow_dir" "$tmp_out" "$models_dir"
        return 0
    fi
    local pkg_file
    pkg_file="$(find "$tmp_out" -name "*.kdeps" -type f | head -1)"

    local goos goarch
    goos="$(go env GOOS 2>/dev/null || uname -s | tr '[:upper:]' '[:lower:]')"
    goarch="$(go env GOARCH 2>/dev/null || uname -m | sed 's/x86_64/amd64/')"

    if ! KDEPS_MODELS_DIR="$models_dir" "$KDEPS_BIN" build --to binary "$pkg_file" \
        --arch "$goos-$goarch" --include-models --output "$tmp_out" &>/dev/null; then
        test_failed "$test_name" "prepackage --include-models failed"
        rm -rf "$workflow_dir" "$tmp_out" "$models_dir"
        return 0
    fi

    local bin_file
    # $tmp_out also holds the .kdeps package (from bundle package above), which the
    # "e2e-chat-agent-*" glob would otherwise match -- picking the ~400-byte package
    # instead of the prepackaged binary and flipping the size assertion. Exclude it.
    bin_file="$(find "$tmp_out" -name "e2e-chat-agent-*" -type f ! -name "*.kdeps" | head -1)"
    if [ -z "$bin_file" ]; then
        test_failed "$test_name" "No binary produced"
    elif strings "$bin_file" 2>/dev/null | grep -q "kdeps-models" || \
         tar -tzf <(tail -c +$(( $(stat -f%z "$KDEPS_BIN" 2>/dev/null || stat -c%s "$KDEPS_BIN") )) "$bin_file" 2>/dev/null) 2>/dev/null | grep -q ".kdeps-models/e2e-fake.llamafile"; then
        test_passed "$test_name"
    else
        # Fallback assertion: a --include-models binary must be larger than the
        # same-runtime binary built WITHOUT models (comparing against $KDEPS_BIN is
        # wrong — the prepackage runtime differs in size from the local test binary).
        local nomodels_out nomodels_bin base_size bin_size
        nomodels_out="$(mktemp -d)"
        KDEPS_MODELS_DIR="$models_dir" "$KDEPS_BIN" build --to binary "$pkg_file" \
            --arch "$goos-$goarch" --output "$nomodels_out" &>/dev/null
        nomodels_bin="$(find "$nomodels_out" -name "e2e-chat-agent-*" -type f ! -name "*.kdeps" | head -1)"
        bin_size="$(stat -f%z "$bin_file" 2>/dev/null || stat -c%s "$bin_file")"
        if [ -n "$nomodels_bin" ]; then
            base_size="$(stat -f%z "$nomodels_bin" 2>/dev/null || stat -c%s "$nomodels_bin")"
        else
            base_size="$(stat -f%z "$KDEPS_BIN" 2>/dev/null || stat -c%s "$KDEPS_BIN")"
        fi
        rm -rf "$nomodels_out"
        if [ "$bin_size" -gt "$base_size" ]; then
            test_passed "$test_name"
        else
            test_failed "$test_name" "binary ($bin_size) not larger than no-models build ($base_size)"
        fi
    fi

    rm -rf "$workflow_dir" "$tmp_out" "$models_dir"
}

# Test 7: a new project runs on PyBot; --include-models names kdeps model
test_prepackage_include_models_pybot() {
    local test_name="prepackage --include-models on PyBot names kdeps model llama3.2"
    local tmp out pkg_file goos goarch
    tmp="$(mktemp -d)"
    if ! (cd "$tmp" && "$KDEPS_BIN" new app --template api-service &>/dev/null &&
        "$KDEPS_BIN" build --to package app --output "$tmp/out" &>/dev/null); then
        test_failed "$test_name" "kdeps new or bundle package failed"
        rm -rf "$tmp"
        return 0
    fi
    pkg_file="$(find "$tmp/out" -name "*.kdeps" -type f | head -1)"
    goos="$(go env GOOS 2>/dev/null || uname -s | tr '[:upper:]' '[:lower:]')"
    goarch="$(go env GOARCH 2>/dev/null || uname -m | sed 's/x86_64/amd64/')"
    if out=$(KDEPS_MODELS_DIR="$tmp/models" "$KDEPS_BIN" build --to binary "$pkg_file" \
        --arch "$goos-$goarch" --include-models --output "$tmp/dist" 2>&1); then
        test_failed "$test_name" "prepackage succeeded with no model file"
    elif grep -qF "PyBot is not a model file, so it is not bundled. For a local model, run: kdeps model llama3.2" <<<"$out" &&
        grep -qF "Run kdeps model llama3.2 for a local model, then package again" <<<"$out"; then
        test_passed "$test_name"
    else
        test_failed "$test_name" "$(tail -3 <<<"$out")"
    fi
    rm -rf "$tmp"
}

# ─── run ──────────────────────────────────────────────────────────────────────

test_prepackage_help
test_prepackage_bad_extension
test_prepackage_missing_file
test_prepackage_bad_arch
test_prepackage_host_arch
test_prepackage_include_models
test_prepackage_include_models_pybot

echo ""
