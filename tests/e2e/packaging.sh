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

# Makes the packages that need no Docker to run, and starts them as the docs
# say: a binary on a clean system with no network, and bootable images in QEMU,
# with the command that kdeps prints. An image passes when the agent in it gives
# an answer.
#
# It needs Docker, QEMU and minutes, so packaging.yml runs it, not e2e.sh.
#
#   KDEPS_BIN=./kdeps bash tests/e2e/packaging.sh binary|iso|qcow2|raw|raw-arm|agency|server-iso|server-qcow2

set -uo pipefail
PART=$1
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
WORK="$(mktemp -d)"
ln -s "$(realpath "$KDEPS_BIN")" "$WORK/kdeps"
cd "$WORK" || exit 1
export HOME="$WORK/home" PATH="$WORK:$PATH" KDEPS_API_AUTH_TOKEN=test-token
mkdir -p "$HOME"
AGENT=http://localhost:16395
QEMU_PID=
LIMIT=180
[ -e /dev/kvm ] || LIMIT=900 # QEMU emulates the processor

stop() {
  [ -n "$QEMU_PID" ] || return 0
  kill "$QEMU_PID" 2>/dev/null
  wait "$QEMU_PID" 2>/dev/null
  QEMU_PID=
}
trap stop EXIT

fail() { echo "FAIL: $*"; exit 1; }
# build ARGS: kdeps build; the full log only when it fails
build() { kdeps build "$@" > build.log 2>&1 || { tail -60 build.log; fail "kdeps build $*"; }; }
ask() { curl -sS -m 90 -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H 'Content-Type: application/json' "$@"; }

# start TITLE URL [SED]: runs the QEMU command from build.log, changed by SED,
# and waits until URL gives an answer.
start() {
  sed -n '/Try it in QEMU/,/Then, when/p' build.log | sed '1d;$d' > run.sh
  [ -z "${3:-}" ] || sed -i "$3" run.sh
  sed -i '$ s/$/ -display none -serial file:serial.log/; s/^  qemu/exec qemu/' run.sh
  echo "== $1"; cat run.sh
  bash run.sh > qemu.log 2>&1 & QEMU_PID=$!
  local from=$SECONDS
  until curl -sf -m 5 "$2" > /dev/null; do
    if [ $((SECONDS-from)) -gt "$LIMIT" ] || ! kill -0 "$QEMU_PID" 2>/dev/null; then
      cat qemu.log; tr -d '\r' < serial.log | tail -60
      fail "$1: no answer in $((SECONDS-from))s"
    fi
    sleep 2
  done
  echo "PASS: $1 after $((SECONDS-from))s"
}

# image FORMAT: a new project in an image
image() {
  kdeps new my-agent > /dev/null
  build --to iso my-agent --format "$1" --output "my-agent.$1"
  sed -n '/Image built/,$p' build.log; ls -la "my-agent.$1"
  start "$1" "$AGENT/health"
  [ "$(uname -m)" = x86_64 ] || return 0 # an emulated ARM computer is too slow for a model
  ask -d '{"q":"Hello!"}' "$AGENT/api/v1/chat" | tee answer
  grep -q '"success": *true' answer || fail "$1: the agent gave no answer"
  echo
}

case $PART in
binary) # built first thing on a new computer, straight from the folder
  cp -r "$REPO/examples/agency" my-agency
  build --to binary my-agency --arch linux-amd64 --output out
  docker run -d --name packaged --network none -e KDEPS_API_AUTH_TOKEN \
    -v "$WORK/out:/out:ro" ubuntu:24.04 bash -c '/out/*' > /dev/null
  sleep 15
  docker logs packaged 2>&1 | tail -20
  docker exec packaged bash -c 'exec 3<>/dev/tcp/127.0.0.1/17100 && printf "GET /health HTTP/1.0\r\n\r\n" >&3 && cat <&3' | tee answer
  grep -q ' 200 ' answer || fail "the binary does not start with no network" ;;
iso | qcow2)
  image "$PART" ;;
raw | raw-arm) # one file for each kind of disk and firmware
  image raw; stop
  [ "$(uname -m)" = x86_64 ] || exit 0
  UEFI='s#-smp 2 .$#-smp 2 -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \\#'
  USB='s#-drive file=\(.*\),format=raw,if=virtio#-drive if=none,id=u,format=raw,file=\1 -device qemu-xhci -device usb-storage,drive=u#'
  start "raw, UEFI" "$AGENT/health" "$UEFI"; stop
  start "raw, SATA disk, BIOS" "$AGENT/health" 's#,if=virtio#,if=ide#'; stop
  start "raw, USB drive, UEFI, 1 GB" "$AGENT/health" "$UEFI;$USB;s/-m 4096/-m 1024/"; stop
  start "raw, USB drive, BIOS" "$AGENT/health" "$USB" ;;
agency)
  cp -r "$REPO/examples/agency" my-agency
  build --to iso my-agency --output my-agency.iso
  start "ISO of an agency" http://localhost:17100/health
  ask 'http://localhost:17100/api/v1/greet?name=Alice' | tee answer
  grep -q Alice answer || fail "the agency gave no answer" ;;
server-iso | server-qcow2) # a model server
  FORMAT=${PART#server-}
  kdeps model-server export iso --engine ollama --model llama3.2:1b \
    --format "$FORMAT" --output "llm.$FORMAT" > out.log 2>&1 || { tail -60 out.log; df -h /; fail "export $FORMAT"; }
  DRIVE="-cdrom llm.iso"
  [ "$FORMAT" = iso ] || DRIVE="-drive file=llm.$FORMAT,format=$FORMAT,if=virtio"
  cat > build.log <<E
Try it in QEMU:
  qemu-system-x86_64 -accel kvm -cpu host -m 6144 -smp 4 \\
    -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd \\
    $DRIVE -net nic -net user,hostfwd=tcp::8000-:8000
Then, when it has started
E
  start "model server, $FORMAT" http://localhost:8000/v1/models
  ask -d '{"model":"llama3.2:1b","messages":[{"role":"user","content":"Say hello"}]}' \
    http://localhost:8000/v1/chat/completions | tee answer
  grep -q '"content"' answer || fail "the model gave no answer" ;;
*) fail "no part $PART" ;;
esac
echo; echo "PASS: $PART"
