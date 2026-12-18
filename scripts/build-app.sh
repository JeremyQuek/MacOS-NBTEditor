#!/usr/bin/env bash
# Builds NBTEditor.app from source in one go, without calling the other scripts.
# It checks every system requirement first and stops before installing or
# building anything if one is missing.

set -euo pipefail

WAILS_VERSION="v2.10.2"
MIN_MACOS_MAJOR=11
MIN_GO_MINOR=22 # Go 1.22 or newer

if [[ -t 1 ]]; then
  GREEN=$'\033[32m' RED=$'\033[31m' DIM=$'\033[2m' BOLD=$'\033[1m' RESET=$'\033[0m'
else
  GREEN="" RED="" DIM="" BOLD="" RESET=""
fi

failed=0
ok() { echo "  ${GREEN}✓${RESET} $*"; }
missing() {
  echo "  ${RED}✗${RESET} $1"
  shift
  for line in "$@"; do
    echo "    ${DIM}→${RESET} $line"
  done
  failed=1
}

# --- 1. System requirements -------------------------------------------------

echo "${BOLD}Checking system requirements…${RESET}"

if [[ "$(uname -s)" != "Darwin" ]]; then
  missing "This project only builds on macOS (found $(uname -s))."
  exit 1
fi
# hw.optional.arm64 is 1 even inside a Rosetta shell.
if [[ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]]; then
  missing "This project only builds on Apple Silicon Macs (M1 or newer)."
  exit 1
fi
macos_version="$(sw_vers -productVersion)"
if ((${macos_version%%.*} < MIN_MACOS_MAJOR)); then
  missing "macOS $macos_version is too old (need $MIN_MACOS_MAJOR or newer)" \
    "Update from System Settings → General → Software Update."
else
  ok "macOS $macos_version (Apple Silicon)"
fi

if xcode-select -p >/dev/null 2>&1 && command -v clang >/dev/null 2>&1; then
  ok "Xcode Command Line Tools ($(xcode-select -p))"
else
  missing "Xcode Command Line Tools not found" "Install them:  xcode-select --install"
fi

if command -v brew >/dev/null 2>&1; then
  ok "$(brew --version | head -n1)"
else
  missing "Homebrew not found" \
    'Install it:  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"'
fi

if ! command -v go >/dev/null 2>&1; then
  missing "Go not found" "Install it:  brew install go"
else
  go_version="$(go env GOVERSION)" # e.g. go1.25.3
  go_minor="$(echo "$go_version" | sed -E 's/^go1\.([0-9]+).*/\1/')"
  if [[ ! "$go_version" =~ ^go1\. ]] || ((go_minor < MIN_GO_MINOR)); then
    missing "$go_version is too old (need go1.$MIN_GO_MINOR or newer)" "Upgrade it:  brew upgrade go"
  else
    ok "Go ${go_version#go}"
  fi
fi

if ((failed)); then
  echo
  echo "${RED}Stopped.${RESET} Install the items marked ✗, then run this script again."
  exit 1
fi

# --- 2. Source --------------------------------------------------------------

cd "$(dirname "${BASH_SOURCE[0]}")/.."
echo
echo "${BOLD}Building from $(pwd)${RESET}"

# --- 3. Project dependencies ------------------------------------------------

echo
echo "${BOLD}Project dependencies…${RESET}"

gobin="$(go env GOBIN)"
[[ -n "$gobin" ]] || gobin="$(go env GOPATH)/bin"
wails_bin="$gobin/wails"

installed_wails=""
if [[ -x "$wails_bin" ]]; then
  installed_wails="$("$wails_bin" version 2>/dev/null | head -n1 || true)"
fi
if [[ "$installed_wails" != "$WAILS_VERSION" ]]; then
  echo "  Installing Wails CLI $WAILS_VERSION…"
  go install "github.com/wailsapp/wails/v2/cmd/wails@$WAILS_VERSION"
fi
ok "Wails $("$wails_bin" version | head -n1)"

go mod download
ok "Go packages downloaded"

# --- 4. Build ---------------------------------------------------------------

echo
echo "${BOLD}Building NBTEditor.app…${RESET}"
make build
rm -rf NBTEditor.app
mv build/bin/NBTEditor.app .

echo
echo "${GREEN}Done.${RESET} Built $(pwd)/NBTEditor.app"
open NBTEditor.app
