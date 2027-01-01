#!/bin/sh
set -e
# Installs the kdeps CLI from its GitHub release. Started as godownloader
# output; maintained by hand since. Keep it plain POSIX sh: it also runs in
# Alpine, with no curl, no tput and no checksum tool but BusyBox.

usage() {
  cat <<EOF
install.sh: install the kdeps CLI from https://github.com/kdeps/kdeps/releases

Usage: sh install.sh [-b DIR] [-d] [VERSION]
  -b DIR   the folder to install into (default: ~/.local/bin)
  -d       print debug lines
  VERSION  a release, such as v3.40.0 or 3.40.0 (default: the newest stable
           release), or the word nightly for the newest nightly build

For all users of the computer:
  curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sudo sh -s -- -b /usr/local/bin
EOF
  exit "$1"
}

parse_args() {
  BINDIR=${BINDIR:-$HOME/.local/bin}
  while getopts "b:dh?x" arg; do
    case "$arg" in
      b) BINDIR="$OPTARG" ;;
      d) log_set_priority 10 ;;
      h) usage 0 ;;
      \?) usage 2 ;;
      x) set -x ;;
    esac
  done
  shift $((OPTIND - 1))
  TAG=$1
  CHANNEL=stable
  case "$TAG" in
    latest) TAG="" ;;
    nightly)
      TAG=""
      CHANNEL=nightly
      ;;
    [0-9]*) TAG="v${TAG}" ;;
  esac
  PINNED=$TAG
  # PATH and the shell file need the full path.
  case "$BINDIR" in
    /* | [A-Za-z]:*) ;;
    *) BINDIR="$(pwd)/${BINDIR}" ;;
  esac
}

# fetch_release downloads the archive of TAG into tmpdir and checks it.
# Status 1: TAG has no files (yet). A wrong checksum ends the script.
fetch_release() {
  TARBALL_URL=${GITHUB_DOWNLOAD}/${TAG}/${TARBALL}
  CHECKSUMS=${PROJECT_NAME}_${TAG#v}_checksums.txt
  log_debug "Starting the download of ${TARBALL_URL}"
  http_download "${tmpdir}/${TARBALL}" "${TARBALL_URL}" || return 1
  if ! http_download "${tmpdir}/${CHECKSUMS}" "${GITHUB_DOWNLOAD}/${TAG}/${CHECKSUMS}"; then
    # The checksums come last: a release without them is not complete.
    [ -n "$PINNED" ] || return 1
    log_info "kdeps ${TAG} has no checksums file; the download is not checked"
    return 0
  fi
  hash_sha256_verify "${tmpdir}/${TARBALL}" "${tmpdir}/${CHECKSUMS}" || {
    rm -rf "${tmpdir}"
    log_crit "The download is damaged or changed. Nothing was installed. Run the command again."
    exit 1
  }
}

# previous_release sets TAG to the newest other release of CHANNEL that has
# every file. A new release is the latest for some minutes before its files
# are there.
previous_release() {
  releases=$(http_copy "https://api.github.com/repos/${PREFIX}/releases?per_page=20" "Accept:application/json") || return 1
  for t in $(echo "$releases" | tr ',' '\n' |
    sed -n "s|.*\"browser_download_url\": *\"[^\"]*/download/\([^/\"]*\)/${PROJECT_NAME}_[^/\"]*_checksums.txt\".*|\1|p"); do
    case "$t" in
      *-nightly*) channel=nightly ;;
      *) channel=stable ;;
    esac
    if [ "$channel" = "$CHANNEL" ] && [ "$t" != "$TAG" ]; then
      TAG=$t
      return 0
    fi
  done
  return 1
}

no_download() {
  rm -rf "${tmpdir}"
  log_crit "kdeps ${1} has no download for ${OS}/${ARCH} (${TARBALL})."
  log_info "See the releases: https://github.com/${PREFIX}/releases"
  exit 1
}

# this function wraps all the destructive operations
# if a curl|bash cuts off the end of the script due to
# network, either nothing will happen or will syntax error
# out preventing half-done work
execute() {
  tmpdir=$(mktemp -d)
  log_debug "downloading files into ${tmpdir}"
  if ! fetch_release; then
    newest=$TAG
    [ -z "$PINNED" ] && previous_release || no_download "$newest"
    log_info "The files of ${newest} are not there yet: installing ${TAG}. To get ${newest} later, run: kdeps upgrade --self"
    fetch_release || no_download "$TAG"
  fi
  (cd "${tmpdir}" && untar "${TARBALL}" >/dev/null)

  if ! mkdir -p "${BINDIR}" 2>/dev/null || [ ! -w "${BINDIR}" ]; then
    rm -rf "${tmpdir}"
    log_crit "You cannot write to ${BINDIR}. Use sudo, or another folder: sh -s -- -b DIR"
    exit 1
  fi
  for binexe in $BINARIES; do
    if [ "$OS" = "Windows" ]; then
      binexe="${binexe}.exe"
    fi
    install "${tmpdir}/${binexe}" "${BINDIR}/"
    log_debug "installed ${BINDIR}/${binexe}"
  done
  rm -rf "${tmpdir}"
  echo "${GREEN}Installed kdeps ${TAG#v} in ${BINDIR}${RESET}"
  setup_path
}

# setup_path makes the shell find kdeps, and says what to do next.
setup_path() {
  case ":${PATH}:" in
    *":${BINDIR}:"*)
      found=$(command -v kdeps || true)
      if [ -n "$found" ] && [ "${found%.exe}" != "${BINDIR}/kdeps" ]; then
        echo "${YELLOW}Another kdeps comes first in your PATH: ${found}. Remove it, or put ${BINDIR} before it.${RESET}"
      fi
      echo "Start: kdeps new my-agent"
      return
      ;;
  esac
  line="export PATH=\"${BINDIR}:\$PATH\""
  case "$(basename "${SHELL:-sh}")" in
    bash)
      rc="$HOME/.bashrc"
      # A macOS terminal starts a login shell, which reads no .bashrc.
      [ "$OS" = "Darwin" ] && rc="$HOME/.bash_profile"
      ;;
    zsh) rc="${ZDOTDIR:-$HOME}/.zshrc" ;;
    fish)
      rc="${XDG_CONFIG_HOME:-$HOME/.config}/fish/config.fish"
      line="set -gx PATH \"${BINDIR}\" \$PATH"
      ;;
    *) rc="$HOME/.profile" ;;
  esac
  if [ -f "$rc" ] && grep -qF "${BINDIR}" "$rc"; then
    echo "${rc} already adds ${BINDIR} to your PATH."
  elif mkdir -p "$(dirname "$rc")" 2>/dev/null && printf '\n%s\n' "$line" 2>/dev/null >>"$rc"; then
    echo "Added ${BINDIR} to your PATH in ${rc}."
  else
    echo "${YELLOW}Add ${BINDIR} to your PATH in ${rc}.${RESET}"
  fi
  echo "Open a new terminal, or run this in the current one:"
  echo "  ${line}"
  echo "Start: kdeps new my-agent"
}

get_binaries() {
  case "$PLATFORM" in
    darwin/amd64) BINARIES="kdeps" ;;
    darwin/arm64) BINARIES="kdeps" ;;
    linux/amd64) BINARIES="kdeps" ;;
    linux/arm64) BINARIES="kdeps" ;;
    windows/386) BINARIES="kdeps" ;;
    windows/amd64) BINARIES="kdeps" ;;
    *)
      log_crit "platform $PLATFORM is not supported.  Make sure this script is up-to-date and file request at https://github.com/${PREFIX}/issues/new"
      exit 1
      ;;
  esac
}
tag_to_version() {
  # A release you name needs no lookup: its files are at a fixed address.
  [ -z "${TAG}" ] || return 0
  if [ "$CHANNEL" = nightly ]; then
    previous_release && return 0
    log_crit "GitHub did not answer with a nightly build. Try again, or name one from https://github.com/${PREFIX}/releases"
    exit 1
  fi
  log_debug "checking GitHub for the latest release"
  log_debug "will get github for "$OWNER/$REPO" and tag '${TAG}'"
  REALTAG=$(github_release "$OWNER/$REPO" "${TAG}") && true
  log_debug "REALTAG is '${REALTAG}'"

  if test -z "$REALTAG"; then
    log_crit "GitHub did not answer with the latest release. Try again, or name a version from https://github.com/${PREFIX}/releases"
    exit 1
  fi
  # A nightly build can be the latest on GitHub. Its name starts with the
  # stable release before it: vX.Y.Z-nightly<time> comes after vX.Y.Z.
  TAG="${REALTAG%%-nightly*}"
}
adjust_format() {
  # change format (tar.gz or zip) based on OS
  case ${OS} in
    windows) FORMAT=zip ;;
  esac
  true
}
adjust_os() {
  # adjust archive name based on OS
  case ${OS} in
    386) OS=i386 ;;
    amd64) OS=x86_64 ;;
    darwin) OS=Darwin ;;
    linux) OS=Linux ;;
    windows) OS=Windows ;;
  esac
  true
}
adjust_arch() {
  # adjust archive name based on ARCH
  case ${ARCH} in
    386) ARCH=i386 ;;
    amd64) ARCH=x86_64 ;;
    darwin) ARCH=Darwin ;;
    linux) ARCH=Linux ;;
    windows) ARCH=Windows ;;
  esac
  true
}

cat /dev/null <<EOF
------------------------------------------------------------------------
https://github.com/client9/shlib - portable posix shell functions
Public domain - http://unlicense.org
https://github.com/client9/shlib/blob/master/LICENSE.md
but credit (and pull requests) appreciated.
------------------------------------------------------------------------
EOF
is_command() {
  command -v "$1" >/dev/null
}
echoerr() {
  echo "$@" 1>&2
}
log_prefix() {
  echo "$0"
}
_logp=6
log_set_priority() {
  _logp="$1"
}
log_priority() {
  if test -z "$1"; then
    echo "$_logp"
    return
  fi
  [ "$1" -le "$_logp" ]
}

# check if stdout is a terminal...
if test -t 1; then
    # see if it supports colors...
    # tput is not on every system (Alpine): no colors then, not a stop.
    ncolors=$(tput colors 2>/dev/null || true)
    if test -n "$ncolors" && test $ncolors -ge 8; then
        RESET="$(tput sgr0)"
        RED="$(tput setaf 1)"
        GREEN="$(tput setaf 2)"
        YELLOW="$(tput setaf 3)"
        BLUE="$(tput setaf 4)"
        CYAN="$(tput setaf 6)"
    fi
fi

log_tag() {
  case $1 in
    2) echo  "${BLUE}crit${RESET}" ;;
    3) echo  "${RED}err${RESET}" ;;
    6) echo  "${YELLOW}info${RESET}" ;;
    7) echo  "${CYAN}debug${RESET}" ;;
    8) echo  "${GREEN}success${RESET}" ;;  # Added success tag
    *) echo "$1" ;;
  esac
}
# What a person reads has no prefix: an information line is the text, and a
# problem starts with "Error:". Only debug lines (-d) name the script.
log_debug() {
  log_priority 7 || return 0
  echoerr "$(log_prefix)" "$(log_tag 7)" "$@"
}
log_info() {
  log_priority 6 || return 0
  echoerr "$@"
}
log_err() {
  log_priority 3 || return 0
  echoerr "${RED}Error:${RESET}" "$@"
}
log_crit() {
  log_priority 2 || return 0
  echoerr "${RED}Error:${RESET}" "$@"
}

uname_os() {
  os=$(uname -s | tr '[:upper:]' '[:lower:]')
  case "$os" in
    cygwin_nt*) os="windows" ;;
    mingw*) os="windows" ;;
    msys_nt*) os="windows" ;;
  esac
  echo "$os"
}
uname_arch() {
  arch=$(uname -m)
  case $arch in
    x86_64) arch="amd64" ;;
    x86) arch="386" ;;
    i686) arch="386" ;;
    i386) arch="386" ;;
    aarch64) arch="arm64" ;;
    armv5*) arch="armv5" ;;
    armv6*) arch="armv6" ;;
    armv7*) arch="armv7" ;;
  esac
  echo ${arch}
}
uname_os_check() {
  os=$(uname_os)
  case "$os" in
    darwin) return 0 ;;
    dragonfly) return 0 ;;
    freebsd) return 0 ;;
    linux) return 0 ;;
    android) return 0 ;;
    nacl) return 0 ;;
    netbsd) return 0 ;;
    openbsd) return 0 ;;
    plan9) return 0 ;;
    solaris) return 0 ;;
    windows) return 0 ;;
  esac
  log_crit "uname_os_check '$(uname -s)' got converted to '$os' which is not a GOOS value. Please file bug at https://github.com/client9/shlib"
  return 1
}
uname_arch_check() {
  arch=$(uname_arch)
  case "$arch" in
    386) return 0 ;;
    amd64) return 0 ;;
    arm64) return 0 ;;
    armv5) return 0 ;;
    armv6) return 0 ;;
    armv7) return 0 ;;
    ppc64) return 0 ;;
    ppc64le) return 0 ;;
    mips) return 0 ;;
    mipsle) return 0 ;;
    mips64) return 0 ;;
    mips64le) return 0 ;;
    s390x) return 0 ;;
    amd64p32) return 0 ;;
  esac
  log_crit "uname_arch_check '$(uname -m)' got converted to '$arch' which is not a GOARCH value.  Please file bug report at https://github.com/client9/shlib"
  return 1
}
untar() {
  tarball=$1
  case "${tarball}" in
    *.tar.gz | *.tgz) tar --no-same-owner -xzf "${tarball}" ;;
    *.tar) tar --no-same-owner -xf "${tarball}" ;;
    *.zip)
      # Git Bash on Windows has no unzip: PowerShell is on each Windows.
      if is_command unzip; then
        unzip -q "${tarball}"
      elif is_command powershell.exe; then
        powershell.exe -NoProfile -Command "Expand-Archive -LiteralPath '${tarball}' -DestinationPath ."
      else
        log_err "unzip is missing: install it, then run the command again"
        return 1
      fi
      ;;
    *)
      log_err "untar unknown archive format for ${tarball}"
      return 1
      ;;
  esac
}
http_download_curl() {
  local_file=$1
  source_url=$2
  header=$3
  if [ -z "$header" ]; then
    log_debug "Executing: curl -sL -w '%{http_code}' -o \"$local_file\" \"$source_url\""
    code=$(curl -sL -w '%{http_code}' -o "$local_file" "$source_url")
  else
    log_debug "Executing: curl -sL -w '%{http_code}' -H \"$header\" -o \"$local_file\" \"$source_url\""
    code=$(curl -sL -w '%{http_code}' -H "$header" -o "$local_file" "$source_url")
  fi
  rc=$?
  log_debug "http_download_curl received HTTP status $code, return code $rc"
  if [ "$rc" -ne 0 ] || [ "$code" != "200" ]; then
    log_err "Failed to download from $source_url (HTTP ${code:-none})"
    return 1
  fi
  return 0
}
http_download_wget() {
  local_file=$1
  source_url=$2
  header=$3
  if [ -z "$header" ]; then
    wget -q -O "$local_file" "$source_url"
  else
    wget -q --header "$header" -O "$local_file" "$source_url"
  fi
}
http_download() {
  log_debug "http_download $2"
  if is_command curl; then
    http_download_curl "$@"
    return
  elif is_command wget; then
    http_download_wget "$@"
    return
  fi
  log_crit "http_download unable to find wget or curl"
  return 1
}
http_copy() {
  tmp=$(mktemp)
  http_download "${tmp}" "$1" "$2" || return 1
  body=$(cat "$tmp")
  rm -f "${tmp}"
  echo "$body"
}
github_release() {
  owner_repo=$1
  version=$2
  test -z "$version" && version="latest"
  giturl="https://github.com/${owner_repo}/releases/${version}"
  log_debug "will get github releases from ${giturl}"
  json=$(http_copy "$giturl" "Accept:application/json")
  log_debug "json release info is $json"
  test -z "$json" && return 1
  version=$(echo "$json" | tr -s '\n' ' ' | sed 's/.*"tag_name":"//' | sed 's/".*//')
  log_debug "Version found : '$version'"
  test -z "$version" && return 1
  echo "$version"
}
hash_sha256() {
  TARGET=${1:-/dev/stdin}
  if is_command gsha256sum; then
    hash=$(gsha256sum "$TARGET") || return 1
    echo "$hash" | cut -d ' ' -f 1
  elif is_command sha256sum; then
    hash=$(sha256sum "$TARGET") || return 1
    echo "$hash" | cut -d ' ' -f 1
  elif is_command shasum; then
    hash=$(shasum -a 256 "$TARGET" 2>/dev/null) || return 1
    echo "$hash" | cut -d ' ' -f 1
  elif is_command openssl; then
    hash=$(openssl dgst -sha256 "$TARGET") || return 1
    echo "${hash##* }"
  else
    return 2
  fi
}
hash_sha256_verify() {
  TARGET=$1
  checksums=$2
  if [ -z "$checksums" ]; then
    log_err "hash_sha256_verify checksum file not specified in arg2"
    return 1
  fi
  BASENAME=${TARGET##*/}
  # The whole name: the list also has <archive>.sbom.json.
  want=$(sed -n "s/^\([0-9a-fA-F]*\)[[:space:]]*[*]\{0,1\}${BASENAME}\$/\1/p" "${checksums}")
  if [ -z "$want" ]; then
    log_err "hash_sha256_verify unable to find checksum for '${TARGET}' in '${checksums}'"
    return 1
  fi
  got=$(hash_sha256 "$TARGET") && rc=0 || rc=$?
  if [ "$rc" -eq 2 ]; then
    log_info "Found no sha256sum, shasum or openssl; the download is not checked"
    return 0
  fi
  if [ "$want" != "$got" ]; then
    log_err "hash_sha256_verify checksum for '$TARGET' did not verify ${want} vs $got"
    return 1
  fi
}
cat /dev/null <<EOF
------------------------------------------------------------------------
End of functions from https://github.com/client9/shlib
------------------------------------------------------------------------
EOF

PROJECT_NAME="kdeps"
OWNER=kdeps
REPO="kdeps"
BINARY=kdeps
FORMAT=tar.gz
OS=$(uname_os)
ARCH=$(uname_arch)
PREFIX="$OWNER/$REPO"

# use in logging routines
log_prefix() {
	echo "$PREFIX"
}
PLATFORM="${OS}/${ARCH}"
log_debug "Running for ${PLATFORM}"
GITHUB_DOWNLOAD=https://github.com/${OWNER}/${REPO}/releases/download

uname_os_check "$OS"
uname_arch_check "$ARCH"

parse_args "$@"

get_binaries

tag_to_version

adjust_format
adjust_os
adjust_arch

log_info "Downloading kdeps ${TAG#v} for ${OS}/${ARCH}..."

NAME=${PROJECT_NAME}_${OS}_${ARCH}
TARBALL=${NAME}.${FORMAT}

execute
