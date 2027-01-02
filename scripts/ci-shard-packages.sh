#!/usr/bin/env bash
# Prints the Go packages of one shard, so that every package is in exactly one.
#
#   scripts/ci-shard-packages.sh <k>/<n> "<long packages>" <pattern>...
#
# The packages are dealt out one by one. The long ones come first, in the given
# order (longest first, as folders of this module), so that each shard gets
# its part of them and starts with them. Dealt out by name alone, the long ones
# met in one shard by chance, and each new package moved them around: one
# Windows unit shard then took 284 seconds and the other 134.
# A package that is not on the list is never lost: it is dealt out after them.
set -euo pipefail

shard=${1:?usage: ci-shard-packages.sh <k>/<n> "<long packages>" <pattern>...}
long=$2
shift 2
module=$(go list -m)
all=$(go list "$@")
first=""
for p in $long; do
  # A package that was moved only makes the shards less even: no failure.
  if grep -qxF "$module/$p" <<< "$all"; then
    first+="$module/$p"$'\n'
  else
    echo "::warning::no package $p: correct the list of long packages" >&2
  fi
done
rest=$(grep -vxF "${first:-none}" <<< "$all")
printf '%s%s\n' "$first" "$rest" | awk -v k="${shard%/*}" -v n="${shard#*/}" 'NR % n == k % n'
