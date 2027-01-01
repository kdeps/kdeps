#!/usr/bin/env bash
# Too little memory: low.sh MODEL SIZE_MB... (cgroup limits), then the whole computer full
. tests/e2e/leftover/lib.sh; MODEL=$1; shift; setup; sudo swapoff -a
new a "$MODEL"; t "$VER $MODEL with all memory"; start a /tmp/0.log; ready /tmp/0.log 200; clean /tmp/0.log 12; ask "What is the capital of France?"
ps -eo rss,comm,args --sort=-rss | head -3 | cut -c1-160; stop
one() { # LABEL wrapper...
  local lab=$1; shift; t "$lab"; sudo sh -c 'echo 3 > /proc/sys/vm/drop_caches; dmesg -C'; L=/tmp/l.log; start a $L "$@"; ready $L 150; clean $L 25
  ask "What is the capital of France?" 90; ask "Write two sentences about tea." 90; grep -vE 'Try it|^ *curl' $L | tail -n 6 | cut -c1-700
  sudo dmesg | grep -iE 'killed process' | cut -c1-200; su_ kdeps doctor 2>&1 | grep -iE 'memory|model'; stop; }
for mb in "$@"; do one "limit $mb MB" sudo systemd-run -q --scope -p MemoryMax=${mb}M -p MemorySwapMax=0; done
for mb in "$1" "$3"; do
  free=$(awk '/MemAvailable/{print int($2/1024)}' /proc/meminfo); sudo mount -o remount,size=15G /dev/shm; sudo dd if=/dev/zero of=/dev/shm/full bs=1M count=$((free-mb)) status=none; free -m | head -2
  one "other programs leave $mb MB free"; sudo rm /dev/shm/full
done
