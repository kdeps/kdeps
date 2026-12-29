#!/usr/bin/env bash
# Installs the golangci-lint version in .golangci-lint-version into the Go bin
# folder, with five attempts, and adds that folder to the PATH of later steps.
#
#   scripts/install-golangci-lint.sh
#
# For the jobs of CI that lint (build-test.yml). Needs Go and curl.
set -euo pipefail

cd "$(dirname "$0")/.."
version="$(cat .golangci-lint-version)"
bin_dir="$(go env GOPATH)/bin"
for attempt in 1 2 3 4 5; do
  if curl -sSfL "https://raw.githubusercontent.com/golangci/golangci-lint/${version}/install.sh" | sh -s -- -b "$bin_dir" "$version"; then
    [ -z "${GITHUB_PATH:-}" ] || echo "$bin_dir" >> "$GITHUB_PATH"
    "$bin_dir/golangci-lint" version
    exit 0
  fi
  echo "golangci-lint install attempt $attempt failed; retrying in $((attempt * 15))s..."
  sleep $((attempt * 15))
done
exit 1
