#!/usr/bin/env bash
# Writes a comment on each open pull request that has a conflict with main.
#
#   scripts/ci-merge-conflicts.sh
#
# GitHub starts no run for a pull request with a conflict and sends nothing to
# its author. With auto-merge on, the pull request then waits for checks that
# never come: on 2027-01-02, pull request 2707 waited so for five hours.
#
# Drafts are left alone. A pull request gets one comment for each head commit,
# so a push that leaves a conflict gets a new one.
#
# Needs gh with a token that can write pull requests (GH_TOKEN) and
# GITHUB_REPOSITORY. DRY_RUN=1 prints and writes nothing.
set -euo pipefail

repo=${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is not set}

open=""
for page in 1 2 3 4 5 6 7 8 9 10; do
  # "<number> <draft>" for each pull request of the page
  list=$(gh api "repos/$repo/pulls?state=open&base=main&per_page=100&page=$page" --jq '.[] | "\(.number) \(.draft)"')
  open="$open $(sed -n 's/ false$//p' <<< "$list" | tr '\n' ' ')"
  [ "$(grep -c . <<< "$list")" -eq 100 ] || break
done

failed=0
for pr in $open; do
  # GitHub works out "mergeable" after the first question for it, and answers
  # null until then.
  state=null
  for _ in 1 2 3 4 5 6; do
    info=$(gh api "repos/$repo/pulls/$pr" --jq '"\(.mergeable) \(.head.sha) \(.state)"') || info="null - -"
    read -r state head pr_state <<< "$info"
    [ "$state" = null ] || break
    sleep 5
  done
  if [ "$state" != false ] || [ "$pr_state" != open ]; then
    echo "#$pr: mergeable=$state"
    continue
  fi
  marker="<!-- merge-conflict:$head -->"
  seen=$(gh api "repos/$repo/issues/$pr/comments?per_page=100" --paginate --jq ".[] | select(.body | contains(\"$marker\")) | .id") || { failed=1; continue; }
  if [ -n "$seen" ]; then
    echo "#$pr: conflict, comment is there"
    continue
  fi
  echo "#$pr: conflict, new comment"
  [ "${DRY_RUN:-}" != 1 ] || continue
  body=$(
    cat <<EOF
$marker
This pull request has a conflict with \`main\`. GitHub starts no checks for it and it cannot merge, also with auto-merge on.

Merge \`main\` into the branch, correct the conflict and push. The checks then start, and auto-merge continues if it is on.

---
_Written by the Merge Conflicts workflow._
EOF
  )
  gh api -X POST "repos/$repo/issues/$pr/comments" -f body="$body" >/dev/null || failed=1
done
exit "$failed"
