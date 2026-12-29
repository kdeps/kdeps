#!/bin/sh
# Tag a kdeps release so the Release workflow runs.
#
#   scripts/release.sh v3.21.0            # tag origin/main
#   scripts/release.sh v3.21.0 <commit>   # tag that commit
#
# GitHub starts no workflow for a tag on a commit whose message carries a
# skip-CI marker. The script
# steps back past such commits, shows what it will tag, and pushes the tag
# after you confirm (KDEPS_RELEASE_YES=1 skips the question). When origin
# refuses the push, it removes the local tag and prints the command to run in
# a checkout that may push tags.
set -eu

die() { echo "release: $*" >&2; exit 1; }

TAG=${1:-}
REF=${2:-origin/main}
case "$TAG" in
  v[0-9]*.[0-9]*.[0-9]*) ;;
  *) die "usage: scripts/release.sh vX.Y.Z [commit]" ;;
esac
case "$TAG" in *-nightly*) die "nightly tags come from the nightly workflow" ;; esac

# Fetch main only: a fetch with --tags fails when an old local tag differs
# from origin ("would clobber existing tag"), and set -e then stops here
# with no message.
git fetch -q origin main || die "cannot fetch origin main"
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null ||
  git ls-remote --exit-code --tags origin "refs/tags/$TAG" >/dev/null 2>&1; then
  die "$TAG already exists"
fi

# skips_ci reports whether commit's message stops GitHub workflows.
skips_ci() {
  git log -1 --format=%B "$1" |
    grep -qiE '\[(skip ci|ci skip|no ci|skip actions|actions skip)\]|^skip-checks: *true'
}

sha=$(git rev-parse "$REF^{commit}")
while skips_ci "$sha"; do
  echo "Not tagging $(git log -1 --format='%h %s' "$sha"): its message stops workflows."
  sha=$(git rev-parse "$sha^")
done

echo "Tagging $TAG at $(git log -1 --format='%h %s' "$sha")"
if [ "${KDEPS_RELEASE_YES:-}" != "1" ]; then
  printf "Push %s to origin? [y/N] " "$TAG"
  read -r answer
  case "$answer" in y|Y|yes) ;; *) die "not pushed" ;; esac
fi
git tag -a "$TAG" "$sha" -m "$TAG"
if ! git push origin "$TAG"; then
  # Keep no local tag that origin does not have: the next try would stop at
  # "already exists".
  git tag -d "$TAG" >/dev/null
  echo "release: origin refused the tag $TAG, so nothing is released." >&2
  echo "release: this account or session may not push tags (a cloud agent session gets a 403)." >&2
  echo "release: run this in a checkout that may push tags, such as a maintainer's computer:" >&2
  echo "  git fetch origin main && sh scripts/release.sh $TAG $sha" >&2
  exit 1
fi
echo "Pushed $TAG. The Release workflow builds it: https://github.com/kdeps/kdeps/actions/workflows/release.yml"
