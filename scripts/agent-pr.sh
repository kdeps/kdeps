#!/bin/sh
# Open a pull request with auto-merge, or cut a patch release.
# For AI agents that have a local checkout and an authenticated `gh`.
#
# Usage:
#   scripts/agent-pr.sh pr TITLE [BODY]          # PR from current branch, auto-merge squash
#   scripts/agent-pr.sh pr --branch NAME TITLE   # PR from a named branch
#   scripts/agent-pr.sh patch                    # next patch tag on origin/main (uses scripts/release.sh)
#
# Requires: git, gh (authenticated), and the branch already pushed.
# Auto-merge waits for required checks, then squash-merges. No confirmation forms.
set -eu

die() { echo "agent-pr: $*" >&2; exit 1; }

need() {
  command -v "$1" >/dev/null 2>&1 || die "need $1 on PATH"
}
need git
need gh

cmd=${1:-}
shift || true

case "$cmd" in
  pr)
    branch=$(git rev-parse --abbrev-ref HEAD)
    title=""
    body=""
    while [ $# -gt 0 ]; do
      case "$1" in
        --branch) branch=$2; shift 2 ;;
        *) [ -z "$title" ] && title=$1 || body=$1; shift ;;
      esac
    done
    [ -n "$title" ] || die "usage: scripts/agent-pr.sh pr TITLE [BODY]"
    # Push the branch if it is not on origin.
    if ! git ls-remote --exit-code --heads origin "$branch" >/dev/null 2>&1; then
      git push -u origin "$branch" || die "cannot push $branch"
    fi
    # Create the PR if one does not already exist for this branch.
    url=$(gh pr list --head "$branch" --json url --jq '.[0].url' 2>/dev/null || true)
    if [ -z "$url" ]; then
      url=$(gh pr create --base main --head "$branch" --title "$title" --body "${body:-}" || die "cannot create PR")
    fi
    echo "$url"
    # Enable auto-merge (squash). It merges when required checks pass.
    gh pr merge --auto --squash "$url" || die "cannot enable auto-merge on $url"
    echo "Auto-merge enabled (squash). It merges when checks are green."
    ;;
  patch)
    # Next patch version from the newest non-nightly tag.
    git fetch -q origin main || die "cannot fetch"
    latest=$(git ls-remote --tags origin 'refs/tags/v*' |
      awk '{print $2}' | sed 's|refs/tags/||' |
      grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
    [ -n "$latest" ] || die "no release tag found"
    # shellcheck disable=SC2001
    next=$(echo "$latest" | sed 's/\([0-9]*\)$/'"$(echo "$latest" | sed 's/.*\.//' | awk '{print $1+1}')"'/')
    echo "Next patch: $next (from $latest)"
    KDEPS_RELEASE_YES=1 scripts/release.sh "$next"
    ;;
  *)
    die "usage: scripts/agent-pr.sh pr TITLE [BODY] | patch"
    ;;
esac
