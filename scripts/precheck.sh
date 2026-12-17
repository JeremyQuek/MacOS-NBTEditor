#!/usr/bin/env bash
# Checks the system-wide requirements for building NBTEditor:
# macOS on Apple Silicon, Xcode Command Line Tools, Homebrew and Go.
# It installs nothing. For anything missing it prints the install command.

set -uo pipefail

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

echo "${BOLD}Checking system requirements…${RESET}"

# macOS on Apple Silicon. If this fails there's no point checking the rest.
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

# Xcode Command Line Tools (clang, make, git, codesign). Full Xcode not needed.
if xcode-select -p >/dev/null 2>&1 && command -v clang >/dev/null 2>&1; then
  ok "Xcode Command Line Tools ($(xcode-select -p))"
else
  missing "Xcode Command Line Tools not found" \
    "Install them:  xcode-select --install" \
    "(Click Install in the pop-up. The full Xcode app is not needed.)"
fi

# Homebrew
if command -v brew >/dev/null 2>&1; then
  ok "$(brew --version | head -n1)"
else
  missing "Homebrew not found" \
    'Install it:  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"' \
    "Then run the \"Next steps\" commands it prints to add brew to your PATH."
fi

# Go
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

echo
if ((failed)); then
  echo "Install the items marked ✗, then run ./scripts/precheck.sh again."
  exit 1
fi
echo "${GREEN}All system requirements are met.${RESET} Next:  ./scripts/setup.sh"
