#!/usr/bin/env bash
# Prints the PR run that already tested a source tree, or nothing.
#
#   scripts/ci-already-tested.sh <tree-sha>
#
# build-test.yml calls this on a push to main: a squash merge of an up-to-date
# PR has the same tree as the PR head, so the suite does not run again. It
# looks at the required checks, not at the conclusion of the run: a run ends
# some seconds after its last required check, and an auto-merge does not wait.
#
# Needs gh with a token (GH_TOKEN) and GITHUB_REPOSITORY.
set -euo pipefail

tree=${1:?usage: ci-already-tested.sh <tree-sha>}
repo=${GITHUB_REPOSITORY:-kdeps/kdeps}
# The required status checks of main.
required='["security-scan","docker-scan","lint","test","test-windows"]'

ids=$(gh api "repos/$repo/actions/workflows/build-test.yml/runs?event=pull_request&per_page=100" \
  --jq ".workflow_runs[] | select(.head_commit.tree_id == \"$tree\") | .id")
for id in $ids; do
  green=$(gh api "repos/$repo/actions/runs/$id/jobs?per_page=100" \
    --jq "$required - [.jobs[] | select(.conclusion == \"success\") | .name] | length == 0")
  if [ "$green" = true ]; then
    echo "$id"
    exit 0
  fi
done
