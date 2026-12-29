#!/usr/bin/env bash
# Sends the newest commit of the checkout to main through a pull request.
#
#   scripts/ci-bot-pr.sh <branch> <title>
#
# For the jobs that commit a refreshed model catalog (nightly-release.yml,
# harvest-openrouter.yml). They pushed to main before. main has a merge queue:
# a push outside the queue needs a bypass of the rules, lands untested, and
# makes the queue start the runs of every waiting pull request again. This
# pushes HEAD to <branch>, opens a pull request for it (or updates the open
# one) and turns on auto-merge, which puts it in the queue when its checks
# pass.
#
# Needs gh with a token that is not the GITHUB_TOKEN of the job (GH_TOKEN): a
# pull request opened with that token starts no workflow, so its checks never
# run. Needs GITHUB_REPOSITORY, and a checkout whose push uses the same token.
set -euo pipefail

branch=${1:?usage: ci-bot-pr.sh <branch> <title>}
title=${2:?usage: ci-bot-pr.sh <branch> <title>}
repo=${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is not set}

git push --force origin "HEAD:refs/heads/$branch"

number=$(gh pr list --repo "$repo" --head "$branch" --base main --state open --json number --jq '.[0].number // empty')
if [ -z "$number" ]; then
  url=$(gh pr create --repo "$repo" --head "$branch" --base main --title "$title" \
    --body "Made by the workflow run $GITHUB_SERVER_URL/$repo/actions/runs/${GITHUB_RUN_ID:-}. It refreshes a model catalog and merges through the merge queue when its checks pass.")
  number=${url##*/}
fi
echo "pull request #$number"
# With a merge queue, the queue sets the merge method; --squash is for a
# repository with no queue.
gh pr merge "$number" --repo "$repo" --auto --squash
