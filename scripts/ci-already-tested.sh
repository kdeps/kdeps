#!/usr/bin/env bash
# Prints the PR run that already tested a source tree, or nothing.
#
#   scripts/ci-already-tested.sh <tree-sha> [<commit-sha>]
#
# build-test.yml calls this on a push to main: a squash merge of an up-to-date
# PR has the same tree as the PR head, so the suite does not run again. It
# looks at the required checks, not at the conclusion of the run: a run ends
# some seconds after its last required check, and an auto-merge does not wait.
#
# With the commit, it first reads the merge queue runs of the commit itself: a
# merge queue moves main to the commit that it tested, or to the last of
# several such commits (see below). Then it asks GitHub for
# the pull request that the commit merged and reads the runs of that pull
# request's head. That finds the run however
# many other pull requests ran since. Without it, or when that finds nothing,
# it looks through the newest 100 pull request runs.
#
# A run counts only when its E2E and Windows E2E jobs ran and passed: with a
# merge queue on main, a pull request run is the light set, and its required
# checks pass with those suites skipped.
#
# Needs gh with a token (GH_TOKEN) and GITHUB_REPOSITORY.
set -euo pipefail

tree=${1:?usage: ci-already-tested.sh <tree-sha> [<commit-sha>]}
commit=${2:-}
repo=${GITHUB_REPOSITORY:-kdeps/kdeps}
# The required status checks of main.
required='["security-scan","docker-scan","lint","test","test-windows"]'

runs="repos/$repo/actions/workflows/build-test.yml/runs?event=pull_request&per_page=100"
same_tree=".workflow_runs[] | select(.head_commit.tree_id == \"$tree\") | .id"

# Prints "full" when no required check of a run failed and its E2E and
# Windows E2E jobs passed, "skipped" when no required check failed and those
# suites did not run (a docs-only change; a skipped required check passes on
# GitHub too), and nothing otherwise.
run_state() {
  gh api "repos/$repo/actions/runs/$1/jobs?per_page=100" \
    --jq "[.jobs[] | select(.conclusion == \"success\") | .name] as \$ok
      | [.jobs[] | select(.conclusion == \"skipped\") | .name] as \$skipped
      | if (($required - \$ok - \$skipped) | length) != 0 then empty
        elif (\$ok | any(startswith(\"test-e2e\"))) and (\$ok | any(startswith(\"test-windows-e2e\"))) then \"full\"
        else \"skipped\" end" 2>/dev/null || true
}

ids=""
if [ -n "$commit" ]; then
  # The merge queue can move main by several pull requests at once. Each has
  # its own commit and its own queue run, on top of the one before it, and a
  # docs-only one skips the suites. So walk back from the commit: the suite
  # is tested when a commit with a full green queue run is reached through
  # commits whose queue runs are green with the suites skipped.
  c=$commit
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    info=$(gh api "repos/$repo/commits/$c" --jq '"\(.commit.tree.sha) \(.parents[0].sha // "")"' 2>/dev/null) || break
    c_tree=${info%% *}
    parent=${info#* }
    state=""
    found_id=""
    for id in $(gh api "${runs/event=pull_request/event=merge_group}&head_sha=$c" \
      --jq ".workflow_runs[] | select(.head_commit.tree_id == \"$c_tree\") | .id" 2>/dev/null || true); do
      state=$(run_state "$id")
      if [ -n "$state" ]; then found_id=$id; break; fi
    done
    if [ "$state" = full ]; then
      echo "$found_id"
      exit 0
    fi
    [ "$state" = skipped ] && [ -n "$parent" ] || break
    c=$parent
  done
  if heads=$(gh api "repos/$repo/commits/$commit/pulls" --jq '.[] | select(.merged_at != null) | .head.sha' 2>/dev/null); then
    for head in $heads; do
      if found=$(gh api "$runs&head_sha=$head" --jq "$same_tree" 2>/dev/null); then
        ids="$ids $found"
      fi
    done
  fi
fi
if [ -z "${ids// /}" ]; then
  ids=$(gh api "$runs" --jq "$same_tree")
fi
for id in $ids; do
  if [ "$(run_state "$id")" = full ]; then
    echo "$id"
    exit 0
  fi
done
