#!/usr/bin/env bash
# Fails when a versioned asset file changed between BASE and HEAD without a
# higher `version:` header. Bundle items (templates, docker, k8s, schemas,
# components) are
# versioned by their template.yaml, so any change inside a bundle directory
# needs a bump there.
#
# The file list is the three-dot diff (changes on HEAD since the merge
# base). A two-dot diff also lists files that only moved on the base, such
# as the nightly model registry, and then asks for a version bump the pull
# request did not cause.
#
# An example agent that the registry already has (Examples in
# pkg/registry/publish) is versioned by the version in its workflow.yaml, or
# in its agency.yaml.
#
# usage: scripts/check-asset-versions.sh <base-ref> <head-ref>
set -euo pipefail

base=${1:?base ref}
head=${2:?head ref}

# Every folder in assets/ counts, so a new set is checked from its first day.
flat_re='^assets/[^/]+/[^/]+\.yaml$'
bundle_re='^assets/([^/]+)/([^/]+)/'

example_re='^examples/([^/]+)/'

# The examples published at BASE: a new one has no version to raise yet.
examples=" $(git show "$base:pkg/registry/publish/examples.go" 2>/dev/null |
	sed -n 's/^[[:space:]]*"\([a-z0-9-]*\)",$/\1/p' | tr '\n' ' ' || true)"

version_at() { # <ref> <path> -> version or empty
	local indent=""
	[[ $2 =~ $example_re ]] && indent="  " # under metadata:
	git show "$1:$2" 2>/dev/null | sed -n 's/^'"$indent"'version:[[:space:]]*"\{0,1\}\([^"[:space:]]*\)"\{0,1\}[[:space:]]*$/\1/p' | head -n1
}

newer() { # <a> <b>: a is a strictly higher version than b
	[ "$1" != "$2" ] && [ "$(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -n1)" = "$1" ]
}

check() { # <file holding the version> <label>
	local file=$1 label=$2 old new
	new=$(version_at "$head" "$file")
	if [ -z "$new" ]; then
		echo "::error file=$file::$label has no version header"
		return 1
	fi
	old=$(version_at "$base" "$file")
	if [ -n "$old" ] && ! newer "$new" "$old"; then
		echo "::error file=$file::$label changed but its version stayed $old (now $new); bump it"
		return 1
	fi
	return 0
}

failed=0
seen=" "
while IFS= read -r f; do
	if [[ $f =~ $flat_re ]]; then
		check "$f" "$f" || failed=1
	elif [[ $f =~ $bundle_re ]]; then
		item="${BASH_REMATCH[1]}/${BASH_REMATCH[2]}"
		case $seen in *" $item "*) continue ;; esac
		seen="$seen$item "
		git cat-file -e "$head:assets/$item" 2>/dev/null || continue # bundle deleted
		check "assets/$item/template.yaml" "bundle $item" || failed=1
	elif [[ $f =~ $example_re ]]; then
		item="${BASH_REMATCH[1]}"
		case $examples in *" $item "*) ;; *) continue ;; esac
		case $seen in *" examples/$item "*) continue ;; esac
		seen="${seen}examples/$item "
		git cat-file -e "$head:examples/$item" 2>/dev/null || continue # example deleted
		project="examples/$item/workflow.yaml"
		git cat-file -e "$head:$project" 2>/dev/null || project="examples/$item/agency.yaml"
		check "$project" "example $item" || {
			echo "  (raise it in $project and in examples/$item/kdeps.pkg.yaml)"
			failed=1
		}
	fi
done < <(git diff --name-only --diff-filter=AMR "$base...$head")

if [ "$failed" -ne 0 ]; then
	exit 1
fi
echo "asset versions OK"
