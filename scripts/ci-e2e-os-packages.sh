#!/usr/bin/env bash
# Installs the OS packages that the E2E scenarios and some Go tests use
# (wkhtmltopdf, espeak, espeak-ng, tesseract, imagemagick) on an Ubuntu runner.
# The downloaded packages stay in ~/e2e-debs, which the workflow caches for
# each runner image: with them there, the install needs no network. The apt
# mirror of the runner is sometimes slow (this step took 5 minutes twice in
# one afternoon).
# Build and Test runs it in the Linux suites, and in the e2e-debs-cache job
# that saves the cache from main.

set -euo pipefail
debs="$HOME/e2e-debs"
if ls "$debs"/*.deb >/dev/null 2>&1 && sudo dpkg -i "$debs"/*.deb; then
  echo "Installed from the package cache."
  exit 0
fi
rm -rf "$debs"; mkdir -p "$debs/partial"
pkgs="espeak espeak-ng tesseract-ocr imagemagick"
# sudo is outside ci-retry.sh: the time limit then stops apt itself.
# Stopping a download is safe; the install after it has no limit.
sudo scripts/ci-retry.sh 300 apt-get update
# Ubuntu 26.04 dropped wkhtmltopdf. The jammy build still runs there.
# If it cannot be installed, the pdf e2e test skips.
# awk reads to the end: when it stopped at the first match, apt-cache could
# fail on the closed pipe (exit code 100) and end this script.
candidate=$(apt-cache policy wkhtmltopdf | awk '/Candidate:/ && !found {print $2; found = 1}')
if [ -n "$candidate" ] && [ "$candidate" != "(none)" ]; then
  wk=wkhtmltopdf
else
  wk="$debs/wkhtmltox.deb"
  scripts/ci-retry.sh 90 curl -fsSL -o "$wk" \
    https://github.com/wkhtmltopdf/packaging/releases/download/0.12.6.1-3/wkhtmltox_0.12.6.1-3.jammy_amd64.deb
fi
apt_get="apt-get -o Dir::Cache::archives=$debs"
# shellcheck disable=SC2086 # pkgs and apt_get are lists
if sudo scripts/ci-retry.sh 300 $apt_get install -y --download-only $pkgs "$wk"; then
  sudo $apt_get install -y $pkgs "$wk"
else
  echo "::warning::wkhtmltopdf is unavailable on this image; the pdf e2e test skips"
  rm -f "$debs/wkhtmltox.deb"
  sudo scripts/ci-retry.sh 300 $apt_get install -y --download-only $pkgs
  sudo $apt_get install -y $pkgs
fi
sudo rm -rf "$debs/partial" "$debs/lock"
sudo chown -R "$(id -u):$(id -g)" "$debs"
