#!/usr/bin/env bash
# Installs what the Linux suites of Build and Test use besides Go: uv, the
# Python packages, Chromium, the OS packages and the npm packages.
# The installs wait for the network and the disk most of the time, so they run
# side by side. Each one prints its output as a group when it ends. The script
# fails when one of them failed.

set -uo pipefail
cd "$(dirname "$0")/.."
logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT

install_uv() {
  scripts/ci-retry.sh 60 bash -o pipefail -c \
    'curl -LsSf https://astral.sh/uv/0.11.20/install.sh | sh'
}

# The tools that several E2E scenarios need (scraper, calendar, pdf, tts,
# browser). Without them those tests skip, and with them they run.
# No --with-deps for Chromium: the libraries it needs are on the runner image.
# --with-deps only added 22 MB of fonts from the apt mirror, which takes 15
# seconds on a good day and took 14 minutes on a slow one.
install_python() {
  scripts/ci-retry.sh 120 python3 -m pip install --quiet \
    pyyaml requests beautifulsoup4 icalendar pdfkit playwright &&
    PATH="$PATH:$HOME/.local/bin" scripts/ci-retry.sh 180 playwright install chromium
}

install_os() { scripts/ci-e2e-os-packages.sh; }

# puppeteer, for the browser test of the ChatGPT Clone example.
install_npm() { npm ci; }

run() {
  local start=$SECONDS code=0
  "install_$1" > "$logs/$1" 2>&1 || code=$?
  # One write for the group, so that two groups do not mix.
  printf '::group::%s: exit code %s, %s s\n%s\n::endgroup::\n' \
    "$1" "$code" "$((SECONDS - start))" "$(cat "$logs/$1")"
  return "$code"
}

pids=()
names=(uv python os npm)
for name in "${names[@]}"; do
  run "$name" &
  pids+=($!)
done
failed=0
for i in "${!pids[@]}"; do
  if ! wait "${pids[$i]}"; then
    echo "::error::install of ${names[$i]} failed"
    failed=1
  fi
done
exit "$failed"
