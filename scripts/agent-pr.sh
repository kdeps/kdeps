#!/bin/sh
# Open a pull request with auto-merge, or cut the next patch or minor release.
# For AI agents that have a local checkout and an authenticated `gh`.
#
# Usage:
#   scripts/agent-pr.sh pr TITLE [BODY]          # PR from current branch, auto-merge squash
#   scripts/agent-pr.sh pr --branch NAME TITLE   # PR from a named branch
#   scripts/agent-pr.sh patch [COMMIT]           # v3.43.2 -> v3.43.3: fixes only
#   scripts/agent-pr.sh minor [COMMIT]           # v3.43.2 -> v3.44.0: new features
#   scripts/agent-pr.sh patch|minor --dry-run [COMMIT]   # print the tag and commit, push nothing
#
# patch and minor tag origin/main, or COMMIT when given (for example the
# newest commit with green checks when main has moved on), with
# scripts/release.sh and without a question. A major release is not offered:
# run scripts/release.sh with the version yourself.
#
# Requires: git, and for `pr` an authenticated gh and the branch already pushed.
# Auto-merge waits for required checks, then squash-merges. No confirmation forms.
set -eu

die() { echo "agent-pr: $*" >&2; exit 1; }

usage="usage: scripts/agent-pr.sh pr TITLE [BODY] | patch [--dry-run] [COMMIT] | minor [--dry-run] [COMMIT]"

need() {
  command -v "$1" >/dev/null 2>&1 || die "need $1 on PATH"
}
need git

# The scripts sit next to each other, so this works from any folder of the checkout.
here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)

cmd=${1:-}
[ $# -eq 0 ] || shift

case "$cmd" in
  pr)
    need gh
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
  patch|minor)
    dry=""
    ref=""
    while [ $# -gt 0 ]; do
      case "$1" in
        -n|--dry-run) dry=1 ;;
        -*) die "unknown option $1; $usage" ;;
        *) [ -z "$ref" ] || die "$usage"; ref=$1 ;;
      esac
      shift
    done
    # Next version from the newest release tag on origin (nightly tags do not count).
    tags=$(git ls-remote --tags origin 'refs/tags/v*') || die "cannot read the tags of origin"
    latest=$(echo "$tags" | awk '{print $2}' | sed 's|refs/tags/||' |
      grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -t. -k1.2,1n -k2,2n -k3,3n | tail -1)
    [ -n "$latest" ] || die "no release tag found"
    next=$(echo "$latest" | awk -F. -v kind="$cmd" '{
      if (kind == "minor") print $1 "." $2 + 1 ".0"
      else print $1 "." $2 "." $3 + 1
    }')
    echo "Next $cmd: $next (from $latest)"
    if [ -n "$dry" ]; then
      git fetch -q origin main || die "cannot fetch origin main"
      sha=$(git rev-parse -q --verify "${ref:-origin/main}^{commit}") || die "no commit $ref"
      echo "Dry run: would tag $(git log -1 --format='%h %s' "$sha")"
      echo "To release: scripts/agent-pr.sh $cmd${ref:+ $ref}"
      exit 0
    fi
    # release.sh says what to do when the push is refused.
    KDEPS_RELEASE_YES=1 sh "$here/release.sh" "$next" ${ref:+"$ref"}
    ;;
  *)
    die "$usage"
    ;;
esac
