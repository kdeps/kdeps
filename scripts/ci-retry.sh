#!/usr/bin/env bash
# Runs a command with a time limit, up to three times.
#
#   scripts/ci-retry.sh <seconds> <command> [<argument>...]
#
# For the network steps of CI (git fetch, downloads). A stalled connection
# has no time limit of its own: one git fetch held a pull request for 32
# minutes. A slow server stays slow for every attempt, so set the limit well
# above the usual time, and cache what comes from a slow server.
#
# Put sudo before this script, not in the command: a time limit run by the
# runner user does not stop a command that sudo started.
set -uo pipefail

limit=${1:?usage: ci-retry.sh <seconds> <command> [<argument>...]}
shift
[ $# -gt 0 ] || { echo "usage: ci-retry.sh <seconds> <command> [<argument>...]" >&2; exit 2; }

for attempt in 1 2 3; do
  # -k: a command that ignores TERM is killed 10 seconds later.
  timeout -k 10 "$limit" "$@" && exit 0
  status=$?
  if [ "$status" -eq 124 ] || [ "$status" -eq 137 ]; then
    echo "::warning::attempt $attempt of '$1' passed ${limit}s and was stopped"
  else
    echo "::warning::attempt $attempt of '$1' failed with status $status"
  fi
  [ "$attempt" -eq 3 ] || sleep $((attempt * 5))
done
exit "$status"
