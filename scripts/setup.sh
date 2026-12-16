#!/usr/bin/env bash
# First-time setup for building nbtexplorer.
#
# Basics (macOS on Apple Silicon, Xcode Command Line Tools, Homebrew, Go) are
# only checked: if one is missing the script stops and says how to install it.
# Project dependencies (Wails CLI, PATH entry, Go packages) are installed after
# a y/n prompt. Pass -y to answer yes to every prompt (used by CI).

set -euo pipefail

WAILS_VERSION="v2.10.2"
MIN_MACOS_MAJOR=11
MIN_GO_MINOR=22 # Go 1.22 or newer

ASSUME_YES=0
for arg in "$@"; do
  case "$arg" in
    -y | --yes) ASSUME_YES=1 ;;
    -h | --help)
      echo "Usage: ./scripts/setup.sh [-y]"
      echo "  -y, --yes   answer yes to every install prompt"
      exit 0
      ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 2
      ;;
  esac
done

cd "$(dirname "$0")/.."

if [[ -t 1 ]]; then
  GREEN=$'\033[32m' RED=$'\033[31m' DIM=$'\033[2m' BOLD=$'\033[1m' RESET=$'\033[0m'
else
  GREEN="" RED="" DIM="" BOLD="" RESET=""
fi

ok() { echo "  ${GREEN}✓${RESET} $*"; }
hint() { echo "    ${DIM}→${RESET} $*"; }

# Print a failed basic check with install instructions, then stop.
missing() {
  local what=$1
  shift
  echo "  ${RED}✗${RESET} $what"
  for line in "$@"; do
    hint "$line"
  done
  echo
  echo "Install the missing item above, then re-run ./scripts/setup.sh"
  exit 1
}

# ask "question" -> returns 0 for yes. Default is no; no terminal means no.
ask() {
  if [[ $ASSUME_YES -eq 1 ]]; then
    echo "  $1 [y/N] y (-y)"
    return 0
  fi
  if [[ ! -t 0 ]]; then
    echo "  $1 [y/N] n (no terminal; pass -y to accept)"
    return 1
  fi
  local reply
  read -r -p "  $1 [y/N] " reply
  [[ "$reply" =~ ^[Yy]([Ee][Ss])?$ ]]
}

# ---------------------------------------------------------------------------
echo "${BOLD}Checking basics…${RESET}"

# macOS
if [[ "$(uname -s)" != "Darwin" ]]; then
  missing "This project only builds on macOS (found $(uname -s))."
fi

# Apple Silicon. hw.optional.arm64 is 1 even inside a Rosetta shell.
if [[ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]]; then
  missing "This project only builds on Apple Silicon Macs (M1 or newer)."
fi

macos_version="$(sw_vers -productVersion)"
if ((${macos_version%%.*} < MIN_MACOS_MAJOR)); then
  missing "macOS $macos_version is too old (need $MIN_MACOS_MAJOR or newer)." \
    "Update from System Settings → General → Software Update."
fi
ok "macOS $macos_version (Apple Silicon)"

# Xcode Command Line Tools (provides clang, make, git). Full Xcode not needed.
if ! xcode-select -p >/dev/null 2>&1 || ! command -v clang >/dev/null 2>&1; then
  missing "Xcode Command Line Tools not found" \
    "Install them:  xcode-select --install" \
    "(Click Install in the pop-up. The full Xcode app is not needed.)"
fi
ok "Xcode Command Line Tools ($(xcode-select -p))"

# Homebrew
if ! command -v brew >/dev/null 2>&1; then
  missing "Homebrew not found" \
    'Install it:  /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"' \
    "Then follow the \"Next steps\" it prints to add brew to your PATH."
fi
ok "$(brew --version | head -n1)"

# Go
if ! command -v go >/dev/null 2>&1; then
  missing "Go not found" "Install it:  brew install go"
fi
go_version="$(go env GOVERSION)" # e.g. go1.25.3
go_minor="$(echo "$go_version" | sed -E 's/^go1\.([0-9]+).*/\1/')"
if [[ ! "$go_version" =~ ^go1\. ]] || ((go_minor < MIN_GO_MINOR)); then
  missing "$go_version is too old (need go1.$MIN_GO_MINOR or newer)" \
    "Upgrade it:  brew upgrade go"
fi
ok "Go ${go_version#go}"

# ---------------------------------------------------------------------------
echo
echo "${BOLD}Project dependencies…${RESET}"

gobin="$(go env GOBIN)"
[[ -n "$gobin" ]] || gobin="$(go env GOPATH)/bin"
wails_bin="$gobin/wails"

# Wails CLI, pinned
installed_wails=""
if [[ -x "$wails_bin" ]]; then
  installed_wails="$("$wails_bin" version 2>/dev/null | head -n1 || true)"
fi
if [[ "$installed_wails" == "$WAILS_VERSION" ]]; then
  ok "Wails $WAILS_VERSION"
else
  if [[ -n "$installed_wails" ]]; then
    question="Wails $installed_wails found, this project uses $WAILS_VERSION. Install $WAILS_VERSION?"
  else
    question="Wails CLI $WAILS_VERSION not found. Install it?"
  fi
  if ask "$question"; then
    go install "github.com/wailsapp/wails/v2/cmd/wails@$WAILS_VERSION"
    ok "Wails $("$wails_bin" version | head -n1)"
  else
    hint "Skipped. Install later:  go install github.com/wailsapp/wails/v2/cmd/wails@$WAILS_VERSION"
  fi
fi

# Go bin directory on PATH (the Makefile works without it; typing `wails` doesn't)
case ":$PATH:" in
  *":$gobin:"*) ok "$gobin is on your PATH" ;;
  *)
    path_line="export PATH=\"$gobin:\$PATH\""
    case "$(basename "${SHELL:-}")" in
      zsh) rc="$HOME/.zshrc" ;;
      bash) rc="$HOME/.bash_profile" ;;
      *) rc="" ;;
    esac
    if [[ -n "$rc" ]] && ask "$gobin is not on your PATH. Add it to $rc?"; then
      printf '\n# Go tools (added by nbtexplorer setup)\n%s\n' "$path_line" >>"$rc"
      ok "Added to $rc (open a new terminal for it to apply)"
    else
      hint "Add this to your shell profile yourself:  $path_line"
    fi
    ;;
esac

# Go module packages
if [[ -f go.mod ]]; then
  if ask "Download the project's Go packages now?"; then
    go mod download
    ok "Go packages downloaded"
  else
    hint "Skipped. They will download on the first build."
  fi
fi

echo
echo "${GREEN}All set.${RESET} Next:  make dev"
