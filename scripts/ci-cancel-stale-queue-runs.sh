#!/usr/bin/env bash
# Cancels the merge queue runs of Build and Test whose queue branch is gone.
#
#   scripts/ci-cancel-stale-queue-runs.sh
#
# A merge queue tests each pull request on a branch gh-readonly-queue/main/...
# When main moves outside the queue, or a pull request ahead fails, the queue
# deletes those branches and makes new ones. GitHub does not stop the runs of
# the deleted branches: on 2026-12-29 four such runs held 60 runner slots
# while the new runs waited. A run of a deleted branch cannot merge anything.
#
# Only an answer "404 Not Found" for the branch cancels a run. Any other
# error leaves it alone.
#
# Needs gh with a token that can write actions (GH_TOKEN), GITHUB_REPOSITORY
# and, to skip the calling run, GITHUB_RUN_ID.
set -uo pipefail

repo=${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is not set}
self=${GITHUB_RUN_ID:-}

for status in in_progress queued; do
  gh api "repos/$repo/actions/workflows/build-test.yml/runs?event=merge_group&status=$status&per_page=100" \
    --jq '.workflow_runs[] | "\(.id) \(.head_branch)"' 2>/dev/null
done | sort -u | while read -r id branch; do
  [ -n "$id" ] && [ "$id" != "$self" ] || continue
  case "$branch" in gh-readonly-queue/*) ;; *) continue ;; esac
  answer=$(gh api "repos/$repo/git/ref/heads/$branch" 2>&1 >/dev/null)
  status=$?
  if [ "$status" -ne 0 ] && printf '%s' "$answer" | grep -q 'HTTP 404'; then
    echo "run $id: branch $branch is gone, cancelling"
    gh api -X POST "repos/$repo/actions/runs/$id/cancel" >/dev/null 2>&1 ||
      echo "::warning::could not cancel run $id"
  fi
done
exit 0
