#!/usr/bin/env bash
# Checks the docs and the README of this checkout against the newest release.
#
# The site shows the docs of main, and a person installs the newest release.
# A page that shows a command, a flag, a key or a function that the release
# does not have must say so, with the words "after X.Y.Z" (X.Y.Z = the newest
# release), for example: "--steps needs a kdeps release after 3.47.0."
#
# How: the docs tests of the release tag run against the pages of this
# checkout. Each page that they name must hold the words.
#
# Usage: scripts/check-docs-against-release.sh [TAG]
set -euo pipefail

root=$(git rev-parse --show-toplevel)
tag=${1:-$(git -C "$root" tag -l 'v*' | grep -v -- '-nightly' | sort -V | tail -1)}
version=${tag#v}
work=$(mktemp -d)
trap 'git -C "$root" worktree remove --force "$work/rel" >/dev/null 2>&1 || true; rm -rf "$work"' EXIT

git -C "$root" worktree add --detach "$work/rel" "$tag" >/dev/null 2>&1
rm -rf "$work/rel/docs/v2"
mkdir -p "$work/rel/docs"
cp -R "$root/docs/v2" "$work/rel/docs/v2"
rm -rf "$work/rel/docs/v2/node_modules" "$work/rel/docs/v2/.vitepress/dist" "$work/rel/docs/v2/.vitepress/cache"
cp "$root/README.md" "$work/rel/README.md"

echo "Docs of this checkout against kdeps ${version}..."
(cd "$work/rel" && go test ./cmd/ -count=1 \
  -run 'TestDocsCLIEveryPageNamesRealCommands|TestDocsExamplesValidate' 2>&1) >"$work/out.txt" || true

if ! grep -qE '^(ok|FAIL)[[:space:]]' "$work/out.txt"; then
  cat "$work/out.txt"
  echo "The tests of ${tag} did not run."
  exit 2
fi

# A finding starts with the file and the line of a page.
grep -oE '(docs/v2/[A-Za-z0-9_./-]+\.md|README\.md):[0-9]+: .*' "$work/out.txt" | sort -u >"$work/findings.txt" || true

bad=0
while IFS= read -r finding; do
  page=${finding%%:*}
  if ! grep -qF "after ${version}" "$root/$page"; then
    echo "  $finding"
    bad=$((bad + 1))
  fi
done <"$work/findings.txt"

total=$(wc -l <"$work/findings.txt" | tr -d ' ')
if [ "$bad" -gt 0 ]; then
  echo
  echo "${bad} of ${total} places show what kdeps ${version} does not have, on a page that does not say so."
  echo "Give a form that works on ${version}, or add a sentence with the words \"after ${version}\" to the page."
  exit 1
fi
echo "OK: ${total} places are newer than kdeps ${version}, and each page says so."
