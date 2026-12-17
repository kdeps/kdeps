#!/usr/bin/env bash
# Fails when the number of //nolint directives in Go code grows past the
# budget in .nolint-budget. The budget is a ratchet: when a change removes
# suppressions, the check asks for the budget to be lowered to match, so the
# count can only go down.
#
# Why: the golangci-lint config is strict, but every //nolint weakens it.
# This keeps that cost visible and stops it growing unnoticed (ISO/IEC
# 25010 maintainability, analysability).
#
# usage: scripts/check-nolint-budget.sh            check against the budget
#        scripts/check-nolint-budget.sh --update   write the current count
set -euo pipefail

cd "$(dirname "$0")/.."
budget_file=.nolint-budget

count=$(grep -rhoE '//[[:space:]]*nolint' --include='*.go' main.go cmd pkg tests | wc -l | tr -d ' ')

if [ "${1:-}" = "--update" ]; then
  echo "$count" > "$budget_file"
  echo "nolint budget set to $count"
  exit 0
fi

budget=$(tr -d '[:space:]' < "$budget_file")

if [ "$count" -gt "$budget" ]; then
  echo "nolint directives: $count, budget: $budget."
  echo "Fix the lint finding instead of suppressing it. If a suppression is"
  echo "truly needed, explain why in the pull request and raise $budget_file."
  echo "New directives in this change:"
  git diff --unified=0 "${BASE_REF:-origin/main}" -- '*.go' 2>/dev/null \
    | grep -E '^\+.*//[[:space:]]*nolint' || true
  exit 1
fi

if [ "$count" -lt "$budget" ]; then
  echo "nolint directives: $count, budget: $budget. Lower the budget to lock in"
  echo "the improvement: scripts/check-nolint-budget.sh --update"
  exit 1
fi

echo "nolint directives: $count (budget $budget)"
